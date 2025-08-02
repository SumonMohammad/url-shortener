package pg

import (
	"errors"
	"sync"
)

type ShortenerRepository interface {
	SaveURLMapping(shortCode, originalURL string) error
	GetOriginalURL(shortCode string) (string, error)
}

// Dummy in-memory DB for now (later use Postgres)
type shortenerRepository struct {
	data map[string]string
	mu   sync.RWMutex
}

func NewShortenerRepository() ShortenerRepository {
	return &shortenerRepository{
		data: make(map[string]string),
	}
}

func (r *shortenerRepository) SaveURLMapping(shortCode, originalURL string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[shortCode] = originalURL
	return nil
}

func (r *shortenerRepository) GetOriginalURL(shortCode string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	originalURL, ok := r.data[shortCode]
	if !ok {
		return "", errors.New("URL not found")
	}

	return originalURL, nil
}
