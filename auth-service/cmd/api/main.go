package main

import (
	"log"

	"github.com/NastaranMotamed/auth-service/internal/config"
	"github.com/NastaranMotamed/auth-service/internal/server"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	srv := server.NewServer(cfg)

	log.Println("Auth service running on port:", cfg.AppPort)
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
