package models

import "time"

type URL struct {
	ID        int64     `json:"id"  db:"id"`
	Code      string    `json:"code"  db:"code"`
	URL       string    `json:"url"  db:"url"`
	CreatedAt time.Time `json:"created_at"  db:"created_at"`
	ClickCount int64    `json:"click_count" db:"click_count"`       // счетчик переходов (опционально)
}

type ShortenRequest struct {
	URL string `json:"url" validate:"required,url"` // валидация: обязательное поле и формат URL
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
	Code     string `json:"code"`
}

type ErrorResponse struct {
	Error     string `json:"error"`
	Code      int    `json:"code"`
	RequestID string `json:"request_id,omitempty"` // ID запроса для трейсинга
}
