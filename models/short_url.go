package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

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
	URL        string `json:"url" binding:"required,url"`
	CustomCode string `json:"customCode"`
	ExpiresAt  string `json:"expiresAt"  binding:"omitempty"`
	Title      string `json:"title" binding:"omitempty,max=255"`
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

type JWTdata struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}
type User struct {
	ID           int64  `db:"id"`
	Email        string `db:"email"`
	PasswordHash string `db:"password_hash"`
	Role         string `db:"role"`
}
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
type RateInfo struct {
	Count     int
	LastReset time.Time
}
