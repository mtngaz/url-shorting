package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	testPool  *pgxpool.Pool
	testRepo  URLRepository
	container *postgres.PostgresContainer
)

func setupTestDatabase(t *testing.T) (URLRepository, func()) {
	ctx := context.Background()

	postgresContainer, err := postgres.Run(ctx,
		"postgres:15-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)

	require.NoError(t, err)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	_, err = pool.Exec(ctx,
		`CREATE TABLE IF NOT EXISTS urls (
			id BIGSERIAL PRIMARY KEY,
			code VARCHAR(10) NOT NULL UNIQUE,
			url TEXT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			click_count BIGINT DEFAULT 0
		)
	`)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `
		CREATE INDEX idx_urls_code ON urls(code);
		CREATE INDEX idx_urls_created_at ON urls(created_at)
	`)
	require.NoError(t, err)

	repo := NewRepository(pool)

	cleanup := func() {
		pool.Close()
		postgresContainer.Terminate(ctx)
	}

	return repo, cleanup
}

func TestURLRepository_Save(t *testing.T) {
	repo, cleanup := setupTestDatabase(t)
	defer cleanup()

	ctx := context.Background()

	tests := []struct {
		name    string
		code    string
		url     string
		wantErr bool
	}{
		{
			name:    "valid url",
			code:    "abc123",
			url:     "https://example.com",
			wantErr: false,
		},
		{
			name:    "duplicate code",
			code:    "abc123",
			url:     "https://example2.com",
			wantErr: true, // нарушение уникальности
		},
		{
			name:    "empty code",
			code:    "",
			url:     "https://example.com",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Save(ctx, tt.code, tt.url)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestURLRepository_GetByCode(t *testing.T) {
	repo, cleanup := setupTestDatabase(t)
	defer cleanup()

	ctx := context.Background()

	testCode := "test123"
	testURL := "https://test.com"
	err := repo.Save(ctx, testCode, testURL)
	require.NoError(t, err)

	tests := []struct {
		name      string
		code      string
		wantURL   string
		wantFound bool
	}{
		{
			name:      "existing code",
			code:      testCode,
			wantURL:   testURL,
			wantFound: true,
		},
		{
			name:      "non-existing code",
			code:      "nonexist",
			wantURL:   "",
			wantFound: false,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			url, err := repo.GetByCode(ctx, tt.code)

			if tt.wantFound {
				assert.NoError(t, err)
				assert.NotNil(t, url)
				assert.Equal(t, tt.wantURL, url.URL)
				assert.Equal(t, tt.code, url.Code)
			} else {
				assert.Error(t, err)
				assert.Nil(t, url)
			}
		})
	}
}

func TestURLRepository_Exists(t *testing.T) {
	repo, cleanup := setupTestDatabase(t)
	defer cleanup()

	ctx := context.Background()

	// Подготовка данных
	testCode := "exists123"
	err := repo.Save(ctx, testCode, "https://exists.com")
	require.NoError(t, err)

	tests := []struct {
		name     string
		code     string
		wantBool bool
	}{
		{
			name:     "existing code",
			code:     testCode,
			wantBool: true,
		},
		{
			name:     "non-existing code",
			code:     "notexists",
			wantBool: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists, err := repo.Exists(ctx, tt.code)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantBool, exists)
		})
	}
}

func TestURLRepository_IncrementClickCount(t *testing.T) {
	repo, cleanup := setupTestDatabase(t)
	defer cleanup()

	ctx := context.Background()

	// Подготовка данных
	testCode := "click123"
	err := repo.Save(ctx, testCode, "https://click.com")
	require.NoError(t, err)

	// Получаем начальное значение
	url, err := repo.GetByCode(ctx, testCode)
	require.NoError(t, err)
	initialClicks := url.ClickCount

	// Инкрементируем
	err = repo.IncrementClickCount(ctx, testCode)
	assert.NoError(t, err)

	// Проверяем увеличение
	url, err = repo.GetByCode(ctx, testCode)
	assert.NoError(t, err)
	assert.Equal(t, initialClicks+1, url.ClickCount)

	err = repo.IncrementClickCount(ctx, "nonexist")
	assert.Error(t, err)
}

func TestURLRepository_WithTransaction(t *testing.T) {
	repo, cleanup := setupTestDatabase(t)
	defer cleanup()

	ctx := context.Background()

	t.Run("succeful transaction", func(t *testing.T) {
		err := repo.WithTransaction(ctx, func(txCtx context.Context) error {
			err1 := repo.Save(txCtx, "txcode1", "https://tx1.com")
			if err1 != nil {
				return  err1
			}

			err2 := repo.Save(txCtx, "txcode2", "https://tx2.com")
			return err2
		})
		assert.NoError(t, err)

		url1, err := repo.GetByCode(ctx, "txcode1")
		assert.NoError(t, err)
		assert.NotNil(t, url1)

		url2, err := repo.GetByCode(ctx, "txcode2")
		assert.NoError(t, err)
		assert.NotNil(t, url2)
	})

	t.Run("failed transaction rollback", func(t *testing.T) {
		err := repo.WithTransaction(ctx, func(txCtx context.Context) error {
			err1 := repo.Save(txCtx, "txfail1", "https://txfail1.com")
			if err1 != nil {
				return err1
			}
			// Пытаемся сохранить дубликат - должно вызвать ошибку
			err2 := repo.Save(txCtx, "txfail1", "https://txfail2.com")
			return err2
		})
		assert.Error(t, err)
		
		

		// Проверяем, что первая запись не сохранилась (транзакция откатилась)
		url, err := repo.GetByCode(ctx, "txfail1")
		fmt.Println(url, "___________________________________________________")
		assert.Error(t, err)
		assert.Nil(t, url)
	})
}
