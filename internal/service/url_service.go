package service

import (
	"url-shortener/internal/models"
	"url-shortener/internal/repository"
	"url-shortener/internal/utils"
)

type URLService interface {
	ShortenURL(longURL string) (string, error)
	ResolveURL(short string) (string, bool)
}

type urlService struct {
	repo repository.URLRepository
}

func NewURLService(repo repository.URLRepository) URLService {
	return &urlService{repo: repo}
}

func (s *urlService) ShortenURL(longURL string) (string, error) {
	short := utils.GenerateShortURL(longURL)
	mapping := models.URLMapping{ShortURL: short, LongURL: longURL}
	err := s.repo.Save(mapping)
	return short, err
}

func (s *urlService) ResolveURL(short string) (string, bool) {
	mapping, ok := s.repo.Get(short)
	return mapping.LongURL, ok
}
