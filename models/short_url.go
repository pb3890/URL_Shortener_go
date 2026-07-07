package models

import "time"

type ShortURL struct {
	ID          int64      `json:"id"`
	OriginalURL string     `json:"url"`
	ShortCode   string     `json:"shortCode"`
	Title       string     `json:"title"`
	CreatedAt   time.Time  `json:"createdAt"`
	ExpiresAt   *time.Time `json:"expiresAt"`
	Active      bool       `json:"active"`
}

type CreateURLRequest struct {
	URL        string `json:"url"`
	CustomCode string `json:"customCode"`
	ExpiresAt  string `json:"expiresAt"`
	Title      string `json:"title"`
}

type CreateURLResponse struct {
	ID        int64  `json:"id"`
	ShortCode string `json:"shortCode"`
	ShortURL  string `json:"shortUrl"`
}

type UpdateURLRequest struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	ExpiresAt string `json:"expiresAt"`
}
