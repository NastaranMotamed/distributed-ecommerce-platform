package server

import (
	"notification-service/config"
	"notification-service/internal/handler"
	"notification-service/internal/middleware"
	"notification-service/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func NewServer(
	cfg config.Config,
	notificationHandler *handler.NotificationHandler,
	logger *logrus.Logger,
) *gin.Engine {
	if !cfg.AppDebug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.SetTrustedProxies(nil)
	router.Use(middleware.RequestLogger(logger))
	router.Use(middleware.RecoveryMiddleware(logger))

	authMiddleware := middleware.JWTAuthMiddleware(cfg.JWTSecret, logger)
	routes.RegisterRoutes(router, notificationHandler, authMiddleware)

	return router
}
