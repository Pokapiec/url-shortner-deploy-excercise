package repository

import (
	"context"
	"fmt"

	"url_shortener/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type URLRepository interface {
	Create(ctx context.Context, url *model.URL) error
	FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error)
	FindByOriginalURL(ctx context.Context, originalURL string) (*model.URL, error)
}

type PostgresURLRepository struct {
	db *pgxpool.Pool
}

func NewPostgresURLRepository(db *pgxpool.Pool) *PostgresURLRepository {
	return &PostgresURLRepository{db: db}
}

func (r *PostgresURLRepository) Create(ctx context.Context, url *model.URL) error {
	query := `
		INSERT INTO urls (id, short_code, original_url, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (original_url) DO NOTHING
		RETURNING short_code
	`

	var returnedShortCode string
	err := r.db.QueryRow(ctx, query, url.ID, url.ShortCode, url.OriginalURL, url.CreatedAt).Scan(&returnedShortCode)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("url with original URL already exists")
		}
		return fmt.Errorf("failed to create URL: %w", err)
	}

	return nil
}

func (r *PostgresURLRepository) FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error) {
	query := `
		SELECT id, short_code, original_url, created_at
		FROM urls
		WHERE short_code = $1
	`

	var url model.URL
	err := r.db.QueryRow(ctx, query, shortCode).Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("url not found")
		}
		return nil, fmt.Errorf("failed to find URL by short code: %w", err)
	}

	return &url, nil
}

func (r *PostgresURLRepository) FindByOriginalURL(ctx context.Context, originalURL string) (*model.URL, error) {
	query := `
		SELECT id, short_code, original_url, created_at
		FROM urls
		WHERE original_url = $1
		LIMIT 1
	`

	var url model.URL
	err := r.db.QueryRow(ctx, query, originalURL).Scan(&url.ID, &url.ShortCode, &url.OriginalURL, &url.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("url not found")
		}
		return nil, fmt.Errorf("failed to find URL by original URL: %w", err)
	}

	return &url, nil
}
