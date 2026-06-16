package server

import (
	"payment-service/internal/config"
	"payment-service/internal/handler"
	"payment-service/internal/middleware"
	"payment-service/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func NewServer(cfg config.Config, paymentHandler *handler.PaymentHandler, logger *logrus.Logger) *gin.Engine {
	if !cfg.AppDebug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.SetTrustedProxies(nil)
	router.Use(middleware.RequestLogger(logger))
	router.Use(middleware.RecoveryMiddleware(logger))

	authMiddleware := middleware.JWTAuthMiddleware(cfg.JWTSecret, logger)
	routes.RegisterRoutes(router, paymentHandler, authMiddleware)

	return router
}
