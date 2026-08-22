package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"
	"url-shortener/config"
	"url-shortener/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIError{
				Code:    http.StatusUnauthorized,
				Message: "missing or invalid token",
			})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.ParseWithClaims(tokenStr, &models.JWTdata{}, func(t *jwt.Token) (interface{}, error) {
			return config.JWTSecret, nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		claims, ok := token.Claims.(*models.JWTdata)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)

		c.Next()
	}
}
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, ok := c.Get("role")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIError{
				Code:    http.StatusUnauthorized,
				Message: "unauthorized",
			})
			return
		}

		role, _ := roleVal.(string)
		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, models.APIError{
				Code:    http.StatusForbidden,
				Message: "forbidden: admin only",
			})
			return
		}

		c.Next()
	}
}

var (
	loginLimits   = make(map[string]*models.RateInfo)
	refreshLimits = make(map[string]*models.RateInfo)
	mu            sync.Mutex
)

func rateLimit(limit int, window time.Duration, store map[string]*models.RateInfo) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		info, exists := store[ip]
		if !exists {
			info = &models.RateInfo{Count: 0, LastReset: time.Now()}
			store[ip] = info
		}

		now := time.Now()
		if now.Sub(info.LastReset) > window {
			info.Count = 0
			info.LastReset = now
		}

		info.Count++
		currentCount := info.Count
		mu.Unlock()

		if currentCount > limit {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, models.APIError{
				Code:    http.StatusTooManyRequests,
				Message: "too many requests, please try again later",
			})
			return
		}

		c.Next()
	}
}
func LoginRateLimit() gin.HandlerFunc {
	return rateLimit(5, time.Minute, loginLimits)
}

func RefreshRateLimit() gin.HandlerFunc {
	return rateLimit(10, time.Minute, refreshLimits)
}
