package routes

import (
	"notification-service/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	handler *handler.NotificationHandler,
	authMiddleware gin.HandlerFunc,
) {
	router.GET("/health", handler.Health)

	secure := router.Group("/")
	secure.Use(authMiddleware)
	{
		secure.POST("/notifications", handler.CreateNotification)
		secure.GET("/notifications/:id", handler.GetNotificationByID)
		secure.GET("/notifications/user/:userId", handler.ListNotificationsByUserID)
	}
}
