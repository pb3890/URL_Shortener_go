<<<<<<< HEAD
package handlers

import (
	"net/http"
	"strconv"
	"url-shortener/models"
	"url-shortener/services"

	"github.com/gin-gonic/gin"
)

func CreateURL(c *gin.Context) {
	var req models.CreateURLRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	baseURL := "http://" + c.Request.Host

	response, err := services.CreateShortURL(req, baseURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

func ListURLs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	search := c.Query("search")

	urls, total, err := services.GetAllURLs(page, size, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch urls"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"size":  size,
		"total": total,
		"data":  urls,
	})
}

func GetURL(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	url, err := services.GetURLByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
		return
	}

	c.JSON(http.StatusOK, url)
}

func GetURLByShortCode(c *gin.Context) {
	shortCode := c.Param("shortCode")
	url, err := services.ResolveShortCode(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
		return
	}

	c.JSON(http.StatusOK, url)
}

func DeleteURL(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := services.DeleteURL(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete url"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "url deleted successfully"})
}

func RedirectURL(c *gin.Context) {
	shortCode := c.Param("shortCode")

	url, err := services.ResolveShortCode(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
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
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to track hits"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "success"})
}

func UpdateURL(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req models.UpdateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := services.UpdateURL(id, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "url updated successfully"})
}
=======
package handlers

import (
	"net/http"
	"strconv"
	"url-shortener/models"
	"url-shortener/services"

	"github.com/gin-gonic/gin"
)
func CreateURL(c *gin.Context) {
	var req models.CreateURLRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	baseURL := "http://" + c.Request.Host

	response, err := services.CreateShortURL(req, baseURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}
func ListURLs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	search := c.Query("search")

	urls, total, err := services.GetAllURLs(page, size, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch urls"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"size":  size,
		"total": total,
		"data":  urls,
	})
}
func GetURL(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	url, err := services.GetURLByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
		return
	}

	c.JSON(http.StatusOK, url)
}
>>>>>>> 1b332a72eb30ddb82fd9e843c0fe7108981ab33e
