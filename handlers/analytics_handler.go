package handlers

import (
	"net/http"
	"strings"
	"url-shortener/models"
	"url-shortener/services"

	"github.com/gin-gonic/gin"
)

func GetTrackHits(c *gin.Context) {
	code := c.Param("shortCode")

	stats, err := services.GetAnalyticsByTrackHits(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "analytics not found"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func GetAnalytics(c *gin.Context) {
	shortCode := c.Param("shortCode")

	summary, err := services.GetAnalyticsSummary(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "short code not found"})
		return
	}

	c.JSON(http.StatusOK, summary)
}

func GetMonthlyClicks(c *gin.Context) {
	shortCode := c.Param("shortCode")

	monthly, err := services.GetMonthlyClicks(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.MonthlyResponse{
		ShortCode:   shortCode,
		MonthlyData: monthly,
	})
}

func GetClicksByMonth(c *gin.Context) {
	shortCode := c.Param("shortCode")
	monthName := c.Param("month")

	if len(monthName) > 0 {
		monthName = strings.ToUpper(monthName[:1]) + strings.ToLower(monthName[1:])
	}

	daily, err := services.GetClicksByMonth(shortCode, monthName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.DailyResponse{
		ShortCode: shortCode,
		Month:     monthName,
		DailyData: daily,
	})
}

func GetRecentClicks(c *gin.Context) {
	shortCode := c.Param("shortCode")

	clicks, err := services.GetRecentClicks(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "short code not found"})
		return
	}

	c.JSON(http.StatusOK, clicks)
}


