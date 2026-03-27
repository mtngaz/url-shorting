package service

import (
	"context"
	"errors"
	"testing"
	"url-shorting/internal/config"
	"url-shorting/internal/models"

	"github.com/stretchr/testify/mock"
)

type MockURLRepository struct {
	mock.Mock
}

func (m *MockURLRepository) Save(ctx context.Context, code, url string) error {
	args := m.Called(ctx, code, url)
	return args.Error(0)
}

func (m *MockURLRepository) GetByCode(ctx context.Context, code string) (*models.URL, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*models.URL), nil
}

func (m *MockURLRepository) Exists(ctx context.Context, code string) (bool, error) {
	args := m.Called(ctx, code)
	return args.Bool(0), args.Error(1)
}

func (m *MockURLRepository) IncrementClickCount(ctx context.Context, code string) error {
	args := m.Called(ctx, code)
	return args.Error(0)
}

func (m *MockURLRepository) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	args := m.Called(ctx, fn)
	return args.Error(0)
}

func TestURLService_ShortenURL(t *testing.T) {
	cfg := &config.Config{
		Shortener: config.ShortenerConfig{
			BaseURL:    "http://localhost:8080",
			CodeLength: 6,
			MaxRetries: 3,
		},
	}

	tests := []struct {
		name        string
		request     *models.ShortenRequest
		setupMock   func(mockRepo *MockURLRepository)
		wantErr     bool
		wantErrType string
	}{
		{
			name: "successful shorten",
			request: &models.ShortenRequest{
				URL: "https://example.com",
			},
			setupMock: func(mockRepo *MockURLRepository) {
				mockRepo.On("Exists", mock.Anything, mock.
					AnythingOfType("string")).
					Return(false, nil)

				mockRepo.On("WithTransaction", mock.Anything, mock.Anything).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name: "invalid url",
			request: &models.ShortenRequest{
				URL: "not-a-valid-url",
			},
			setupMock: func(mockRepo *MockURLRepository) {
				// Не ожидаем вызовов репозитория
			},
			wantErr:     true,
			wantErrType: "validation failed",
		},
		{
			name: "empty url",
			request: &models.ShortenRequest{
				URL: "",
			},
			setupMock: func(mockRepo *MockURLRepository) {
				// Не ожидаем вызовов репозитория
			},
			wantErr:     true,
			wantErrType: "validation failed",
		},
		{
			name: "duplicate code with retry",
			request: &models.ShortenRequest{
				URL: "https://example.com",
			},
			setupMock: func(mockRepo *MockURLRepository) {
				mockRepo.On("Exists", mock.Anything, mock.AnythingOfType("string")).
					Return(true, nil).
					Twice()

				mockRepo.On("Exists", mock.Anything, mock.AnythingOfType("string")).
					Return(false, nil).
					Once()

				mockRepo.On("WithTransaction", mock.Anything, mock.Anything).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name: "all retries exhausted",
			request: &models.ShortenRequest{
				URL: "https://example.com",
			},
			setupMock: func(mockRepo *MockURLRepository) {
				// Все попытки - дубликаты
				mockRepo.On("Exists", mock.Anything, mock.AnythingOfType("string")).
				Return(true, nil).
				Times(3)
			},
			wantErr:     true,
			wantErrType: "failed to generate unique code",
		},
		{
			name: "database error on exists check",
			request: &models.ShortenRequest{
				URL: "https://example.com",
			},
			setupMock: func(mockRepo *MockURLRepository) {
				mockRepo.On("Exists", mock.Anything, mock.AnythingOfType("string")).
				Return(false, errors.New("database error"))
			},
			wantErr:     true,
			wantErrType: "failed to check code existence",
		},
	}
}
