package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"shared/health"
	"syscall"
	"time"

	"payment-service/internal/config"
	"payment-service/internal/database"
	db "payment-service/internal/database/sqlc"
	"payment-service/internal/handler"
	"payment-service/internal/orderclient"
	"payment-service/internal/rabbitmq"
	"payment-service/internal/repository"
	"payment-service/internal/server"
	"payment-service/internal/service"
	"payment-service/internal/stripe"

	"shared/events"

	"github.com/sirupsen/logrus"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	logger := newLogger(cfg)
	logger.Info("starting payment-service")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbConn, err := database.NewDB(ctx, cfg)
	if err != nil {
		logger.Fatalf("failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	queries := db.New(dbConn)
	repo := repository.NewPaymentRepository(queries, dbConn)
	stripeClient, err := stripe.NewClientWithBaseURL(cfg.StripeSecretKey, cfg.StripeWebhookSecret, cfg.StripeAPIBaseURL)
	if err != nil {
		log.Fatal("invalid fake Stripe configuration")
	}
	rabbitClient, err := rabbitmq.NewClient(cfg.RabbitMQURL, cfg.RabbitMQExchange)
	if err != nil {
		logger.Fatalf("failed to connect to rabbitmq: %v", err)
	}
	defer rabbitClient.Close()

	if err := prepareRabbitMQ(ctx, rabbitClient, cfg); err != nil {
		logger.Fatalf("failed to setup rabbitmq queues: %v", err)
	}

	paymentService := service.NewPaymentService(repo, stripeClient, rabbitClient, logger, cfg.StripeCurrency, orderclient.New(cfg.OrderServiceURL))
	paymentHandler := handler.NewPaymentHandler(paymentService, logger)
	paymentHandler.HealthChecks = []health.Check{dbConn.PingContext, func(context.Context) error {
		if rabbitClient.Connection.Conn.IsClosed() || rabbitClient.Connection.Channel.IsClosed() {
			return errors.New("broker unavailable")
		}
		return nil
	}}
	router := server.NewServer(cfg, paymentHandler, logger)

	go func() {
		logger.Infof("server listening on port %s", cfg.AppPort)
		if err := router.Run(":" + cfg.AppPort); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("server failed: %v", err)
		}
	}()

	go func() {
		if err := consumeOrderCreated(ctx, rabbitClient, paymentService, logger, cfg.OrderCreatedQueue); err != nil {
			logger.Errorf("order created consumer failed: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down payment-service")
}

func newLogger(cfg config.Config) *logrus.Logger {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{TimestampFormat: time.RFC3339})
	if cfg.AppDebug {
		logger.SetLevel(logrus.DebugLevel)
	} else {
		logger.SetLevel(logrus.InfoLevel)
	}
	return logger
}

func prepareRabbitMQ(ctx context.Context, client *rabbitmq.Client, cfg config.Config) error {
	queue, err := client.DeclareQueue(cfg.OrderCreatedQueue)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	if err := client.BindQueue(queue.Name, cfg.OrderCreatedRoutingKey); err != nil {
		return fmt.Errorf("failed to bind order created queue: %w", err)
	}

	return nil
}

func consumeOrderCreated(ctx context.Context, client *rabbitmq.Client, paymentService *service.PaymentService, logger *logrus.Logger, queueName string) error {
	deliveries, err := client.Consume(queueName)
	if err != nil {
		return fmt.Errorf("failed to start consuming order created queue: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}

			var event events.OrderCreatedEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				logger.WithError(err).Warn("invalid order.created event")
				_ = rabbitmq.AckMessage(d)
				continue
			}

			if err := paymentService.HandleOrderCreated(ctx, event); err != nil {
				logger.WithError(err).Error("failed to process order.created event")
				_ = rabbitmq.NackMessage(d)
				continue
			}

			if err := rabbitmq.AckMessage(d); err != nil {
				logger.WithError(err).Warn("failed to ack message")
			}
		}
	}
}
