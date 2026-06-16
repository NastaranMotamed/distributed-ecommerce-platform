package main

import (
	"log"

	"github.com/NastaranMotamed/order-service/internal/config"
	"github.com/NastaranMotamed/order-service/internal/db"
	"github.com/NastaranMotamed/order-service/internal/server"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	dbConn, err := db.ConnectDB(cfg.DBURL)
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}
	defer dbConn.Close()

	router := server.NewServer(dbConn, cfg)

	log.Println("Order service running on port:", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
