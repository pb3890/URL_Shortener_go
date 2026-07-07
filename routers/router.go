package router

import (
	"url-shortener/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/:shortCode", handlers.RedirectURL)

	api := r.Group("/api/v1")
	{
		urls := api.Group("short-code/urls")
		{
			urls.POST("", handlers.CreateURL)
			urls.GET("", handlers.ListURLs)
			urls.GET("/:id", handlers.GetURL)
			urls.GET("/code/:shortCode", handlers.GetURLByShortCode)
			urls.DELETE("/:id", handlers.DeleteURL)
			urls.PATCH("/:id", handlers.UpdateURL)
			urls.POST("/trackhits/:shortCode", handlers.TrackHits)
		}

		analytics := api.Group("short-code/analytics")
		{
			analytics.GET("/:shortCode/monthly/:month", handlers.GetClicksByMonth)
			analytics.GET("/:shortCode/monthly", handlers.GetMonthlyClicks)
			analytics.GET("/:shortCode/recent", handlers.GetRecentClicks)
			analytics.GET("/:shortCode", handlers.GetAnalytics)

		}

	}
}
