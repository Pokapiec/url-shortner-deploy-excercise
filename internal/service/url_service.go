package service

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"url_shortener/internal/model"
	"url_shortener/internal/repository"

	"github.com/google/uuid"
)

type URLService interface {
	Shorten(ctx context.Context, originalURL string) (*model.URL, error)
	GetOriginalURL(ctx context.Context, shortCode string) (*model.URL, error)
}

type URLServiceImpl struct {
	repo     repository.URLRepository
	baseURL  string
	shortLen int
}

func NewURLServiceImpl(repo repository.URLRepository, baseURL string) *URLServiceImpl {
	return &URLServiceImpl{
		repo:     repo,
		baseURL:  baseURL,
		shortLen: 6,
	}
}

func (s *URLServiceImpl) Shorten(ctx context.Context, originalURL string) (*model.URL, error) {
	log.Printf("Service.Shorten: Processing URL - %s", originalURL)

	if err := validateURL(originalURL); err != nil {
		log.Printf("Service.Shorten: URL validation failed - %v", err)
		return nil, err
	}

	existing, err := s.repo.FindByOriginalURL(ctx, originalURL)
	if err == nil {
		log.Printf("Service.Shorten: Found existing URL for %s with code %s", originalURL, existing.ShortCode)
		return existing, nil
	}

	id := uuid.New().String()
	shortCode := generateShortCode(id)
	now := time.Now()

	url := &model.URL{
		ID:          id,
		ShortCode:   shortCode,
		OriginalURL: originalURL,
		CreatedAt:   now,
	}

	if err := s.repo.Create(ctx, url); err != nil {
		log.Printf("Service.Shorten: Database error creating URL - %v", err)
		return nil, fmt.Errorf("failed to create shortened URL: %w", err)
	}

	log.Printf("Service.Shorten: Created new URL - ID: %s, ShortCode: %s", id, shortCode)
	return url, nil
}

func (s *URLServiceImpl) GetOriginalURL(ctx context.Context, shortCode string) (*model.URL, error) {
	log.Printf("Service.GetOriginalURL: Looking up shortCode - %s", shortCode)
	return s.repo.FindByShortCode(ctx, shortCode)
}

func validateURL(input string) error {
	parsed, err := url.Parse(input)
	if err != nil {
		log.Printf("Service.validateURL: Parse error for %s - %v", input, err)
		return fmt.Errorf("invalid URL: %w", err)
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		log.Printf("Service.validateURL: Missing scheme or host for %s", input)
		return fmt.Errorf("invalid URL: missing scheme or host")
	}

	log.Printf("Service.validateURL: URL is valid - %s", input)
	return nil
}

func generateShortCode(id string) string {
	const charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	code := ""
	for i := 0; i < 6; i++ {
		charIndex := (int(id[i]) + i) % len(charset)
		code += string(charset[charIndex])
	}
	return code
}
