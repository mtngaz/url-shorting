package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"url-shorting/internal/config"
	"url-shorting/internal/models"
	"url-shorting/internal/repository"
	"url-shorting/internal/utils"

	"github.com/go-playground/validator/v10"
)

var (
	ErrFailedToGenerateUniqueCode = errors.New("failed to generate unique code ")
)

// URLService определяет интерфейс бизнес-логики для работы с URL
type URLService interface {
	// ShortenURL создает короткую ссылку для переданного URL
	ShortenURL(ctx context.Context, req *models.ShortenRequest) (*models.ShortenResponse, error)
	// GetOriginalURL получает оригинальный URL по короткому коду
	GetOriginalURL(ctx context.Context, code string) (string, error)
}

type urlService struct {
	repo     repository.URLRepository
	config   *config.Config
	validate *validator.Validate
}

func NewURLService(repo repository.URLRepository, cfg *config.Config) URLService {
	return &urlService{
		repo:     repo,
		config:   cfg,
		validate: validator.New(),
	}
}

// ShortenURL реализует логику сокращения URL
// Обрабатывает коллизии кодов с повторными попытками
func (s *urlService) ShortenURL(ctx context.Context, req *models.ShortenRequest) (*models.ShortenResponse, error) {
	if err := s.validate.Struct(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	var shortCode string
	var err error

	for attempt := 0; attempt < s.config.Shortener.MaxRetries; attempt++ {
		shortCode, err = utils.GenerateShortCode(s.config.Shortener.CodeLength)
		if err != nil {
			return nil, fmt.Errorf("failed to generate code: %w", err)
		}

		exists, err := s.repo.Exists(ctx, shortCode)
		if err != nil {
			return nil, fmt.Errorf("failed to check code existence: %w", err)
		}

		if !exists {
			err := s.repo.WithTransaction(ctx, func(txCtx context.Context) error {
				return s.repo.Save(txCtx, shortCode, req.URL)
			})

			if err != nil {
				return nil, fmt.Errorf("failed to save url: %w", err)
			}

			break
		}

		if attempt == s.config.Shortener.MaxRetries-1 {
			return nil, ErrFailedToGenerateUniqueCode
		}
	}

	shortURL := fmt.Sprintf("%s/%s", s.config.Shortener.BaseURL, shortCode)

	return &models.ShortenResponse{
		ShortURL: shortURL,
		Code:     shortCode,
	}, nil
}

// GetOriginalURL получает оригинальный URL по короткому коду
func (s *urlService) GetOriginalURL(ctx context.Context, code string) (string, error) {
	url, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("code %s not found", code)
		}

		return "", fmt.Errorf("failed to get url: %w", err)
	}

	go func() {
		bgCtx := context.Background()
		if incErr := s.repo.IncrementClickCount(bgCtx, code); incErr != nil {
			fmt.Printf("failed to increment click count for code %s: %v\n", code, incErr)
		}
	}()

	return url.URL, nil
}
