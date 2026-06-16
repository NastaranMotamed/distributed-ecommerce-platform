package routes

import (
	"payment-service/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *handler.PaymentHandler, authMiddleware gin.HandlerFunc) {
	router.GET("/health", handler.Health)
	router.POST("/payments/webhook", handler.Webhook)

	secure := router.Group("/")
	secure.Use(authMiddleware)
	{
		secure.POST("/payments/create", handler.CreatePayment)
		secure.GET("/payments/:id", handler.GetPaymentByID)
		secure.GET("/payments/order/:orderId", handler.GetPaymentByOrderID)
	}
}
