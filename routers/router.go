package router

import (
	"url-shortener/handlers"
	"url-shortener/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/:shortCode", handlers.RedirectURL)

	api := r.Group("/api/v1")

	api.POST("/auth/register", handlers.Register)
	api.POST("/auth/login", handlers.Login)
	api.POST("/auth/refresh", handlers.RefreshToken)

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		urls := protected.Group("/short-code/urls")
		{
			urls.POST("", handlers.CreateURL)
			urls.POST("/trackhits/:shortCode", handlers.TrackHits)

			adminurls := urls.Group("")
			adminurls.Use(middleware.AdminOnly())
			{
				adminurls.GET("", handlers.ListURLs)
				adminurls.GET("/:id", handlers.GetURL)
				adminurls.GET("/code/:shortCode", handlers.GetURLByShortCode)
				adminurls.DELETE("/:id", handlers.DeleteURL)
				adminurls.PATCH("/:id", handlers.UpdateURL)
			}
		}

		analytics := protected.Group("/short-code/analytics")
		analytics.Use(middleware.AdminOnly())
		{
			analytics.GET("/:shortCode/monthly/:month", handlers.GetClicksByMonth)
			analytics.GET("/:shortCode/monthly", handlers.GetMonthlyClicks)
			analytics.GET("/:shortCode/recent", handlers.GetRecentClicks)
			analytics.GET("/:shortCode", handlers.GetAnalytics)
		}
	}
}
