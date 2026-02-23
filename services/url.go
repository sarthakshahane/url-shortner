package services

import (
	"math/rand"
	"time"
	"url-shortner/repository"
)

type URLService struct {
	Repo *repository.URLRepository
}

func NewURLService(repo *repository.URLRepository) *URLService {
	return &URLService{Repo: repo}
}

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func generateCode() string {
	rand.Seed(time.Now().UnixNano())
	code := make([]rune, 6)
	for i := range code {
		code[i] = letters[rand.Intn(len(letters))]
	}
	return string(code)
}

func (s *URLService) CreateShortURL(originalURL string) (string, error) {
	code := generateCode()
	err := s.Repo.Save(code, originalURL)
	if err != nil {
		return "", err
	}
	return code, nil
}

func (s *URLService) GetOriginalURL(code string) (string, error) {
	url, err := s.Repo.FindByCode(code)
	if err != nil {
		return "", err
	}
	return url.OriginalURL, nil
}
