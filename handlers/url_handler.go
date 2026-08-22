package handlers

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"url-shortener/config"
	"url-shortener/models"
	"url-shortener/repository"
	"url-shortener/services"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func CreateURL(c *gin.Context) {
	// Log raw body for debugging
	bodyBytes, _ := c.GetRawData()
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	fmt.Println("Raw request body:", string(bodyBytes))

	var req models.CreateURLRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Println("Bind error:", err)
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid request",
		})
		return
	}

	baseURL := "http://" + c.Request.Host

	response, err := services.CreateShortURL(req, baseURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "could not create short url",
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}

func ListURLs(c *gin.Context) {
	search := c.Query("search")

	page := 1
	size := 100000

	urls, total, err := services.GetAllURLs(page, size, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not fetch urls",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page":  1,
		"size":  total,
		"total": total,
		"data":  urls,
	})
}

func GetURL(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid id",
		})
		return
	}

	url, err := services.GetURLByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIError{
			Code:    http.StatusNotFound,
			Message: "url not found",
		})
		return
	}

	c.JSON(http.StatusOK, url)
}

func GetURLByShortCode(c *gin.Context) {
	shortCode := c.Param("shortCode")

	url, err := services.ResolveShortCode(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIError{
			Code:    http.StatusNotFound,
			Message: "url not found",
		})
		return
	}

	c.JSON(http.StatusOK, url)
}

func DeleteURL(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid id",
		})
		return
	}

	if err := services.DeleteURL(id); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not delete url",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "url deleted successfully"})
}

func RedirectURL(c *gin.Context) {
	shortCode := c.Param("shortCode")

	url, err := services.ResolveShortCode(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIError{
			Code:    http.StatusNotFound,
			Message: "url not found",
		})
		return
	}

	go services.TrackClick(
		url.ID,
		c.Request.UserAgent(),
		c.ClientIP(),
	)

	c.Redirect(http.StatusFound, url.OriginalURL)
}

func TrackHits(c *gin.Context) {
	code := c.Param("shortCode")

	userAgent := c.Request.UserAgent()
	ip := c.ClientIP()

	if err := services.TrackHits(code, userAgent, ip); err != nil {
		// Log the real error to the server console
		println("TrackHits error:", err.Error())

		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "failed to track hits: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success"})
}

func UpdateURL(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid id",
		})
		return
	}

	var req models.UpdateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid request body",
		})
		return
	}

	if err := services.UpdateURL(id, req); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not update url",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "url updated successfully"})
}

func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid request",
		})
		return
	}

	user, err := repository.GetByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "invalid credentials",
		})
		return
	}

	if !services.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "invalid credentials",
		})
		return
	}

	accessToken, err := services.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not create access token",
		})
		return
	}

	refreshToken, err := services.GenerateRefreshToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not create refresh token",
		})
		return
	}

	parsed, err := jwt.ParseWithClaims(accessToken, &models.JWTdata{}, func(t *jwt.Token) (interface{}, error) {
		return config.JWTSecret, nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not parse access token",
		})
		return
	}

	claims, ok := parsed.Claims.(*models.JWTdata)
	if !ok {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "invalid token claims",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user": gin.H{
			"id":    claims.UserID,
			"email": user.Email,
			"role":  claims.Role,
		},
	})
}

func Register(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid request",
		})
		return
	}

	hash, err := services.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not hash password",
		})
		return
	}

	user := &models.User{
		Email:        req.Email,
		PasswordHash: hash,
		Role:         "user",
	}

	if err := repository.CreateUser(user); err != nil {
		log.Println("CreateUser error:", err)
		c.JSON(http.StatusConflict, models.APIError{
			Code:    http.StatusConflict,
			Message: "user already exists",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "user registered"})
}

func RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := c.ShouldBindJSON(&req); err != nil || req.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, models.APIError{
			Code:    http.StatusBadRequest,
			Message: "invalid request",
		})
		return
	}

	token, err := jwt.ParseWithClaims(req.RefreshToken, &models.JWTdata{}, func(t *jwt.Token) (interface{}, error) {
		return config.RefreshSecret, nil
	})
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "invalid or expired refresh token",
		})
		return
	}

	claims, ok := token.Claims.(*models.JWTdata)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.APIError{
			Code:    http.StatusUnauthorized,
			Message: "invalid token claims",
		})
		return
	}

	userID := claims.UserID
	role := claims.Role

	newAccessToken, err := services.GenerateToken(userID, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not create access token",
		})
		return
	}

	newRefreshToken, err := services.GenerateRefreshToken(userID, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIError{
			Code:    http.StatusInternalServerError,
			Message: "could not create refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  newAccessToken,
		"refresh_token": newRefreshToken,
	})
}
