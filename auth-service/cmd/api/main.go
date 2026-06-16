package main

import (
	"log"

	"github.com/NastaranMotamed/auth-service/internal/config"
	"github.com/NastaranMotamed/auth-service/internal/db"
	"github.com/NastaranMotamed/auth-service/internal/grpcserver"
	"github.com/NastaranMotamed/auth-service/internal/repository"
	"github.com/NastaranMotamed/auth-service/internal/server"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	log.Println("Auth service starting")

	dbConn := db.NewDB(cfg.DBURL)
	defer func() {
		_ = dbConn.Close()
	}()

	repo := repository.NewUserRepository(dbConn)

	go func() {
		if err := grpcserver.StartGRPCServer(cfg, repo, log.Default()); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()

	srv := server.NewServer(cfg)

	log.Println("Auth service running on port:", cfg.AppPort)
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
