package routes

import (
	"github.com/NastaranMotamed/order-service/internal/handler"
	"github.com/NastaranMotamed/order-service/internal/middleware"
	"github.com/NastaranMotamed/order-service/internal/token"
	"github.com/gin-gonic/gin"
)

func RegisterOrderRoutes(
	router *gin.Engine,
	orderHandler *handler.OrderHandler,
	jwtManager *token.JWTManager,
) {
	api := router.Group("/api/v1")

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(jwtManager))

	protected.POST("/orders", orderHandler.CreateOrder)
	protected.GET("/orders/:id", orderHandler.GetOrder)
	protected.GET("/orders", orderHandler.ListMyOrders)
	protected.PATCH("/orders/:id/status", orderHandler.UpdateOrderStatus)
}
