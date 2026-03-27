package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"url-shorting/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// URLRepository определяет интерфейс для работы с хранилищем URL
// Использование интерфейса позволяет легко тестировать и заменять реализацию
type URLRepository interface {
	// Save сохраняет новый URL и возвращает ошибку при дубликате кода
	Save(ctx context.Context, code, url string) error
	// GetByCode возвращает URL по коду, если не найден возвращает sql.ErrNoRows
	GetByCode(ctx context.Context, code string) (*models.URL, error)
	// Exists проверяет существование кода в базе
	Exists(ctx context.Context, code string) (bool, error)
	IncrementClickCount(ctx context.Context, code string) error
	// WithTransaction выполняет функцию в контексте транзакции
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type urlRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) URLRepository {
	return &urlRepository{
		pool: pool,
	}
}

// Exists проверяет существование кода в базе данных
// Используется для проверки коллизий при генерации кода
func (u *urlRepository) Exists(ctx context.Context, code string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM urls WHERE code = $1)`

	var exists bool
	err := u.pool.QueryRow(ctx, query, code).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}

	return exists, nil
}

// GetByCode извлекает URL по короткому коду
func (u *urlRepository) GetByCode(ctx context.Context, code string) (*models.URL, error) {
	query := `
		SELECT id, code, url, created_at, click_count
		FROM urls
		WHERE code = $1
	`

	var url models.URL
	err := u.pool.QueryRow(ctx, query, code).Scan(
		&url.ID,
		&url.Code,
		&url.URL,
		&url.CreatedAt,
		&url.ClickCount,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		return nil, fmt.Errorf("failed to get url by code: %w", err)
	}

	return &url, nil
}

// Save сохраняет URL в базу данных
// Использует контекст для поддержки отмены операций и таймаутов
func (u *urlRepository) Save(ctx context.Context, code string, url string) error {
	query := `
		INSERT INTO urls (code, url, created_at)
		VALUES ($1, $2, $3)
	`

	var err error
	if tx, ok := ctx.Value("tx").(pgx.Tx); ok {
		_, err = tx.Exec(ctx, query, code, url, time.Now())
	} else {
		_, err = u.pool.Exec(ctx, query, code, url, time.Now())

	}

	if err != nil {
		return fmt.Errorf("failed to save url: %w", err)
	}

	return nil
}

// IncrementClickCount увеличивает счетчик переходов
func (r *urlRepository) IncrementClickCount(ctx context.Context, code string) error {
	query := `UPDATE urls SET click_count = click_count + 1 WHERE code = $1`

	res, err := r.pool.Exec(ctx, query, code)
	if err != nil {
		return fmt.Errorf("failed to increment click count: %w", err)
	}

	// В pg Exec не возвращает ошибку при отсутствии строк, но тесты/контракт хотят ошибку.
	rowsAffected := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("code %s not found", code)
	}

	return nil
}

// WithTransaction выполняет функцию внутри транзакции
// Автоматически делает commit при успехе или rollback при ошибке
func (u *urlRepository) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	txCtx := context.WithValue(ctx, "tx", tx)

	err = fn(txCtx)
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("transaction error: %v, rollback error: %v", err, rbErr)
		}

		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}