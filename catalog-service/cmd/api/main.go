package main

import (
	"context"
	"database/sql"
	"github.com/NastaranMotamed/catalog-service/internal/catalog"
	"github.com/NastaranMotamed/catalog-service/internal/config"
	"github.com/NastaranMotamed/catalog-service/internal/transport"
	pb "github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
	"github.com/NastaranMotamed/distributed-ecommerce-platform/shared/health"
	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("pgx", cfg.DBURL)
	if err != nil {
		log.Fatal("invalid database configuration")
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = db.PingContext(ctx)
	cancel()
	if err != nil {
		log.Fatal("database unavailable")
	}
	srv := &transport.Server{Repo: catalog.Postgres{DB: db}, Secret: cfg.JWTSecret}
	listener, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatal("gRPC listener unavailable")
	}
	g := grpc.NewServer(grpc.MaxRecvMsgSize(64 << 10))
	pb.RegisterCatalogServiceServer(g, srv)
	h := &http.Server{Addr: ":" + cfg.AppPort, Handler: srv.Handler(health.Handler(db.PingContext)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if err := g.Serve(listener); err != nil {
			log.Fatal("gRPC server stopped")
		}
	}()
	go func() {
		if err := h.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("HTTP server stopped")
		}
	}()
	stop, done := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer done()
	<-stop.Done()
	shutdown, finish := context.WithTimeout(context.Background(), 5*time.Second)
	defer finish()
	_ = h.Shutdown(shutdown)
	drained := make(chan struct{})
	go func() { g.GracefulStop(); close(drained) }()
	select {
	case <-drained:
	case <-shutdown.Done():
		g.Stop()
	}
}
