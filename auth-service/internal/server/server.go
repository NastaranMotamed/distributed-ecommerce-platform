package server

import (
	"time"

	"github.com/NastaranMotamed/auth-service/internal/config"
	"github.com/NastaranMotamed/auth-service/internal/db"
	"github.com/NastaranMotamed/auth-service/internal/handler"
	"github.com/NastaranMotamed/auth-service/internal/repository"
	"github.com/NastaranMotamed/auth-service/internal/routes"
	"github.com/NastaranMotamed/auth-service/internal/service"
	"github.com/NastaranMotamed/auth-service/internal/token"
	"github.com/gin-gonic/gin"
)

type Server struct {
	router *gin.Engine
	cfg    config.Config
}

func NewServer(cfg config.Config) *Server {
	if !cfg.AppDebug {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	r.SetTrustedProxies(nil)

	// DB
	dbConn := db.NewDB(cfg.DBURL)

	// Layers
	repo := repository.NewUserRepository(dbConn)
	tokenExpiry := 24 * time.Hour
	jwtMaker := token.NewJWTMakerWithExpiry(cfg.JWTSecret, tokenExpiry)
	svc := service.NewAuthService(repo, jwtMaker, tokenExpiry)
	h := handler.NewHandler(svc)

	// Routes
	routes.RegisterAuthRoutes(r, h, jwtMaker, gin.WrapF(healthHandler(dbConn.PingContext)))

	return &Server{
		router: r,
		cfg:    cfg,
	}
}

func (s *Server) Start() error {
	return s.router.Run(":" + s.cfg.AppPort)
}
