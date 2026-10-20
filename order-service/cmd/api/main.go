package main

import (
	"log"

	"github.com/NastaranMotamed/order-service/internal/config"
	"github.com/NastaranMotamed/order-service/internal/db"
	grpcclient "github.com/NastaranMotamed/order-service/internal/grpc"
	"github.com/NastaranMotamed/order-service/internal/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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

	authConn, err := grpc.Dial(cfg.AuthGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("failed to connect auth gRPC service: ", err)
	}
	defer authConn.Close()

	authClient := grpcclient.NewClient(authConn)

	router := server.NewServer(dbConn, cfg, authClient)

	log.Println("Order service running on port:", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
