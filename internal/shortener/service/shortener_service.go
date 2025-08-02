package service

import (
	"errors"
	"urlshortener/internal/shortener/pg"
	"urlshortener/util"
)

type ShortenerService interface {
	ShortenURL(originalURL string) (string, error)
	ResolveURL(shortCode string) (string, error)
}

type shortenerService struct {
	pgRepo pg.ShortenerRepository // use pg layer
}

func NewShortenerService(pgRepo pg.ShortenerRepository) ShortenerService {
	return &shortenerService{pgRepo: pgRepo}
}

func (s *shortenerService) ShortenURL(originalURL string) (string, error) {
	// Business logic: generate short code
	shortCode := util.GenerateShortCode()

	// Save mapping to DB
	err := s.pgRepo.SaveURLMapping(shortCode, originalURL)
	if err != nil {
		return "", err
	}

	return shortCode, nil
}

func (s *shortenerService) ResolveURL(shortCode string) (string, error) {
	originalURL, err := s.pgRepo.GetOriginalURL(shortCode)
	if err != nil {
		return "", errors.New("URL not found")
	}

	return originalURL, nil
}
