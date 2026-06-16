package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/NastaranMotamed/auth-service/internal/handler"
	"github.com/NastaranMotamed/auth-service/internal/middleware"
	"github.com/NastaranMotamed/auth-service/internal/token"
)

func RegisterAuthRoutes(
	r *gin.Engine,
	h *handler.Handler,
	jwtMaker *token.JWTMaker,
) {
	
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "auth-service",
		})
	})

	// public routes
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)

	// protected routes
	auth := r.Group("/auth")
	auth.Use(middleware.AuthMiddleware(jwtMaker))

	auth.GET("/me", h.Me)
}