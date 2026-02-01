package service

import (
	"context"
	"fmt"
	"testing"

	"url_shortener/internal/model"

	"github.com/google/uuid"
)

type mockURLRepository struct {
	urls map[string]*model.URL
}

func newMockURLRepository() *mockURLRepository {
	return &mockURLRepository{
		urls: make(map[string]*model.URL),
	}
}

func (m *mockURLRepository) Create(ctx context.Context, url *model.URL) error {
	m.urls[url.ShortCode] = url
	return nil
}

func (m *mockURLRepository) FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error) {
	return m.urls[shortCode], nil
}

func (m *mockURLRepository) FindByOriginalURL(ctx context.Context, originalURL string) (*model.URL, error) {
	for _, url := range m.urls {
		if url.OriginalURL == originalURL {
			return url, nil
		}
	}
	return nil, fmt.Errorf("not found")
}

func TestURLService_Shorten(t *testing.T) {
	mockRepo := newMockURLRepository()
	service := NewURLServiceImpl(mockRepo, "http://localhost:8080")

	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{
			name:    "valid URL",
			url:     "https://example.com",
			wantErr: false,
		},
		{
			name:    "another valid URL",
			url:     "https://github.com",
			wantErr: false,
		},
		{
			name:    "invalid URL - no scheme",
			url:     "example.com",
			wantErr: true,
		},
		{
			name:    "invalid URL - no host",
			url:     "https://",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			result, err := service.Shorten(ctx, tt.url)

			if (err != nil) != tt.wantErr {
				t.Errorf("Shorten() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if result == nil {
					t.Error("Shorten() returned nil result")
				}
				if result.OriginalURL != tt.url {
					t.Errorf("Shorten() originalURL = %v, want %v", result.OriginalURL, tt.url)
				}
				if result.ID == "" {
					t.Error("Shorten() returned empty ID")
				}
				if len(result.ShortCode) != 6 {
					t.Errorf("Shorten() shortCode length = %v, want 6", len(result.ShortCode))
				}
			}
		})
	}
}

func TestURLService_Shorten_Duplicate(t *testing.T) {
	mockRepo := newMockURLRepository()
	service := NewURLServiceImpl(mockRepo, "http://localhost:8080")

	ctx := context.Background()
	originalURL := "https://example.com"

	result1, err := service.Shorten(ctx, originalURL)
	if err != nil {
		t.Fatalf("First Shorten() error = %v", err)
	}

	result2, err := service.Shorten(ctx, originalURL)
	if err != nil {
		t.Fatalf("Second Shorten() error = %v", err)
	}

	if result1.ShortCode != result2.ShortCode {
		t.Errorf("Duplicate URL should return same short code: got %v and %v", result1.ShortCode, result2.ShortCode)
	}
}

func TestURLService_GetOriginalURL(t *testing.T) {
	mockRepo := newMockURLRepository()
	service := NewURLServiceImpl(mockRepo, "http://localhost:8080")

	ctx := context.Background()
	originalURL := "https://example.com"

	created, err := service.Shorten(ctx, originalURL)
	if err != nil {
		t.Fatalf("Shorten() error = %v", err)
	}

	retrieved, err := service.GetOriginalURL(ctx, created.ShortCode)
	if err != nil {
		t.Fatalf("GetOriginalURL() error = %v", err)
	}

	if retrieved.OriginalURL != originalURL {
		t.Errorf("GetOriginalURL() originalURL = %v, want %v", retrieved.OriginalURL, originalURL)
	}

	if retrieved.ShortCode != created.ShortCode {
		t.Errorf("GetOriginalURL() shortCode = %v, want %v", retrieved.ShortCode, created.ShortCode)
	}
}

func TestGenerateShortCode(t *testing.T) {
	id := uuid.New().String()
	code := generateShortCode(id)

	if len(code) != 6 {
		t.Errorf("generateShortCode() length = %v, want 6", len(code))
	}

	code2 := generateShortCode(id)
	if code != code2 {
		t.Error("generateShortCode() should be deterministic for same ID")
	}

	id2 := uuid.New().String()
	code3 := generateShortCode(id2)
	if code == code3 {
		t.Error("generateShortCode() should produce different codes for different IDs")
	}
}
