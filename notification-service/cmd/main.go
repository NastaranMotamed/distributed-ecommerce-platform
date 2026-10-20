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

	"notification-service/config"
	"notification-service/internal/database"
	db "notification-service/internal/database/sqlc"
	"notification-service/internal/handler"
	"notification-service/internal/rabbitmq"
	"notification-service/internal/repository"
	"notification-service/internal/server"
	"notification-service/internal/service"
	"shared/events"

	"github.com/sirupsen/logrus"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	logger := newLogger(cfg)
	logger.Info("starting notification-service")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbConn, err := database.NewDB(ctx, cfg)
	if err != nil {
		logger.Fatalf("failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	queries := db.New(dbConn)
	repo := repository.NewNotificationRepository(queries)

	rabbitClient, err := rabbitmq.NewClient(cfg.RabbitMQURL, cfg.RabbitMQExchange)
	if err != nil {
		logger.Fatalf("failed to connect to rabbitmq: %v", err)
	}
	defer rabbitClient.Close()

	if err := prepareRabbitMQ(ctx, rabbitClient, cfg); err != nil {
		logger.Fatalf("failed to setup rabbitmq queues: %v", err)
	}

	notificationService := service.NewNotificationService(repo, logger)
	notificationHandler := handler.NewNotificationHandler(notificationService, logger)
	notificationHandler.HealthChecks = []health.Check{dbConn.PingContext, func(context.Context) error {
		if rabbitClient.Connection.Conn.IsClosed() || rabbitClient.Connection.Channel.IsClosed() {
			return errors.New("broker unavailable")
		}
		return nil
	}}
	router := server.NewServer(cfg, notificationHandler, logger)

	go func() {
		logger.Infof("server listening on port %s", cfg.AppPort)
		if err := router.Run(":" + cfg.AppPort); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("server failed: %v", err)
		}
	}()

	go func() {
		if err := consumeOrderCreated(ctx, rabbitClient, notificationService, logger, cfg.OrderCreatedQueue); err != nil {
			logger.Errorf("order created consumer failed: %v", err)
			stop()
		}
	}()

	go func() {
		if err := consumePaymentCompleted(ctx, rabbitClient, notificationService, logger, cfg.PaymentCompletedQueue); err != nil {
			logger.Errorf("payment completed consumer failed: %v", err)
			stop()
		}
	}()

	go func() {
		if err := consumePaymentFailed(ctx, rabbitClient, notificationService, logger, cfg.PaymentFailedQueue); err != nil {
			logger.Errorf("payment failed consumer failed: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down notification-service")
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

	queue, err = client.DeclareQueue(cfg.PaymentCompletedQueue)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	if err := client.BindQueue(queue.Name, cfg.PaymentCompletedRoutingKey); err != nil {
		return fmt.Errorf("failed to bind payment completed queue: %w", err)
	}

	queue, err = client.DeclareQueue(cfg.PaymentFailedQueue)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	if err := client.BindQueue(queue.Name, cfg.PaymentFailedRoutingKey); err != nil {
		return fmt.Errorf("failed to bind payment failed queue: %w", err)
	}

	return nil
}

func consumeOrderCreated(ctx context.Context, client *rabbitmq.Client, notificationService *service.NotificationService, logger *logrus.Logger, queueName string) error {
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

			if err := notificationService.HandleOrderCreated(ctx, event); err != nil {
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

func consumePaymentCompleted(ctx context.Context, client *rabbitmq.Client, notificationService *service.NotificationService, logger *logrus.Logger, queueName string) error {
	deliveries, err := client.Consume(queueName)
	if err != nil {
		return fmt.Errorf("failed to start consuming payment completed queue: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}

			var event events.PaymentCompletedEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				logger.WithError(err).Warn("invalid payment.completed event")
				_ = rabbitmq.AckMessage(d)
				continue
			}

			if err := notificationService.HandlePaymentCompleted(ctx, event); err != nil {
				logger.WithError(err).Error("failed to process payment.completed event")
				_ = rabbitmq.NackMessage(d)
				continue
			}

			if err := rabbitmq.AckMessage(d); err != nil {
				logger.WithError(err).Warn("failed to ack message")
			}
		}
	}
}

func consumePaymentFailed(ctx context.Context, client *rabbitmq.Client, notificationService *service.NotificationService, logger *logrus.Logger, queueName string) error {
	deliveries, err := client.Consume(queueName)
	if err != nil {
		return fmt.Errorf("failed to start consuming payment failed queue: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}

			var event events.PaymentFailedEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				logger.WithError(err).Warn("invalid payment.failed event")
				_ = rabbitmq.AckMessage(d)
				continue
			}

			if err := notificationService.HandlePaymentFailed(ctx, event); err != nil {
				logger.WithError(err).Error("failed to process payment.failed event")
				_ = rabbitmq.NackMessage(d)
				continue
			}

			if err := rabbitmq.AckMessage(d); err != nil {
				logger.WithError(err).Warn("failed to ack message")
			}
		}
	}
}
