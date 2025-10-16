package http

import (
	"github.com/gin-gonic/gin"

	"NormalizeGlobalService/internal/handlers"
	"NormalizeGlobalService/internal/middleware"
	"NormalizeGlobalService/internal/services"
)

func SetupRouter(gigaChatService services.GigaChatServiceInterface) *gin.Engine {
	router := gin.New()

	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.CORS())

	chatHandler := handlers.NewChatHandler(gigaChatService)

	v1 := router.Group("/api/v1")
	{
		// Chat endpoints
		v1.POST("/chat", chatHandler.SendMessage)
		v1.GET("/health", chatHandler.HealthCheck)
	}

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "NormalizeGlobalService is running",
			"version": "1.0.0",
		})
	})

	return router
}
