package main

import (
	"log"
	"net/http"

	"url-shortener/config"
	router "url-shortener/routers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to DB
	config.ConnectDB()

	// Create Gin engine
	r := gin.Default()

	// Limit request body size (1 MB)
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		c.Next()
	})

	router.SetupRoutes(r)

	log.Println("Server running at http://localhost:8080")
	r.Run(":8080")
}
