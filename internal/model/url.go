package model

import "time"

type URL struct {
	ID          string    `json:"id" db:"id"`
	ShortCode   string    `json:"short_code" db:"short_code"`
	OriginalURL string    `json:"original_url" db:"original_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type CreateURLRequest struct {
	OriginalURL string `json:"original_url" binding:"required"`
}

type CreateURLResponse struct {
	ShortURL string `json:"short_url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
