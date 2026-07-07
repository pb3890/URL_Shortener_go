package services

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
	"url-shortener/models"
	"url-shortener/repository"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateShortCode() string {
	rand.Seed(time.Now().UnixNano())
	code := make([]byte, 6)
	for i := range code {
		code[i] = charset[rand.Intn(len(charset))]
	}
	return string(code)
}
func CreateShortURL(req models.CreateURLRequest, baseURL string) (*models.CreateURLResponse, error) {
	if req.URL == "" {
		return nil, errors.New("url cannot be empty")
	}

	shortCode := req.CustomCode
	if shortCode == "" {
		shortCode = generateShortCode()
	}

	url := models.ShortURL{
		OriginalURL: req.URL,
		ShortCode:   shortCode,
		Title:       req.Title,
		Active:      true,
	}

	if req.ExpiresAt != "" {
		t, err := time.Parse("2006-01-02", req.ExpiresAt)
		if err != nil {
			return nil, errors.New("invalid date format, use YYYY-MM-DD")
		}
		url.ExpiresAt = &t
	}

	id, err := repository.SaveURL(url)
	if err != nil {
		return nil, fmt.Errorf("could not save url: %v", err)
	}

	return &models.CreateURLResponse{
		ID:        id,
		ShortCode: shortCode,
		ShortURL:  baseURL + "/" + shortCode,
	}, nil
}

func GetAllURLs(page, size int, search string) ([]models.ShortURL, int, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	return repository.GetAllURLs(page, size, search)
}

func TrackHits(code, userAgent, ip string) error {
	return repository.TrackHits(code, userAgent, ip)
}

func GetURLByID(id int64) (*models.ShortURL, error) {
	return repository.GetByID(id)
}

func DeleteURL(id int64) error {
	return repository.DeleteURL(id, false)
}

func UpdateURL(id int64, req models.UpdateURLRequest) error {
	if req.URL == "" && req.Title == "" && req.ExpiresAt == "" {
		return errors.New("please send at least one field to update")
	}
	return repository.UpdateURL(id, req)
}

func ResolveShortCode(code string) (*models.ShortURL, error) {
	url, err := repository.GetByShortCode(code)
	if err != nil {
		return nil, errors.New("short url not found")
	}

	if !url.Active {
		return nil, errors.New("this link has been disabled")
	}

	if url.ExpiresAt != nil && time.Now().After(*url.ExpiresAt) {
		return nil, errors.New("link expired")
	}

	return url, nil
}
