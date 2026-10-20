package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/NastaranMotamed/distributed-ecommerce-platform/shared/health"
	"github.com/NastaranMotamed/order-service/internal/catalogclient"
	"log"
	"time"

	sharedMessaging "github.com/NastaranMotamed/distributed-ecommerce-platform/shared/messaging"

	sharedEvents "github.com/NastaranMotamed/distributed-ecommerce-platform/shared/events"
	"github.com/NastaranMotamed/order-service/internal/config"
	grpcclient "github.com/NastaranMotamed/order-service/internal/grpc"
	"github.com/NastaranMotamed/order-service/internal/handler"
	"github.com/NastaranMotamed/order-service/internal/repository"
	"github.com/NastaranMotamed/order-service/internal/routes"
	"github.com/NastaranMotamed/order-service/internal/service"
	"github.com/NastaranMotamed/order-service/internal/token"
	"github.com/gin-gonic/gin"
)

func NewServer(dbConn *sql.DB, cfg config.Config, authClient *grpcclient.Client) *gin.Engine {
	if !cfg.AppDebug {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()
	router.SetTrustedProxies(nil)

	// repo
	orderRepo := repository.NewOrderRepository(dbConn)

	// rabbitmq
	rabbit, err := sharedMessaging.NewConnection(cfg.RabbitMQURL, cfg.RabbitMQExchange)
	if err != nil {
		log.Fatal("failed to connect rabbitmq:", err)
	}

	router.GET("/health", gin.WrapF(health.Handler(dbConn.PingContext, func(context.Context) error {
		if rabbit.Conn.IsClosed() || rabbit.Channel.IsClosed() {
			return errors.New("broker unavailable")
		}
		return nil
	})))
	// publisher
	publisher := sharedMessaging.NewPublisher(
		rabbit.Channel,
		cfg.RabbitMQExchange,
	)

	// service
	catalogClient, err := catalogclient.New(cfg.CatalogGRPCAddress)
	if err != nil {
		log.Fatal("catalog client initialization failed")
	}
	orderService := service.NewOrderService(orderRepo, publisher, authClient, catalogClient)

	// payment event listeners
	go startPaymentEventConsumers(context.Background(), rabbit, orderService)

	// handler
	orderHandler := handler.NewOrderHandler(orderService)

	// jwt
	jwtManager := token.NewJWTManager(cfg.JWTSecret, 24*time.Hour)

	// routes
	routes.RegisterOrderRoutes(router, orderHandler, jwtManager)

	return router
}

func startPaymentEventConsumers(ctx context.Context, rabbit *sharedMessaging.Connection, orderService *service.OrderService) {
	go consumePaymentCompletedEvents(ctx, rabbit, orderService)
	go consumePaymentFailedEvents(ctx, rabbit, orderService)
}

func consumePaymentCompletedEvents(ctx context.Context, rabbit *sharedMessaging.Connection, orderService *service.OrderService) {
	queue, err := rabbit.DeclareQueue(sharedMessaging.OrderPaymentCompletedQueue)
	if err != nil {
		log.Printf("declare payment completed queue: %v", err)
		return
	}

	if err := rabbit.BindQueue(queue.Name, sharedMessaging.PaymentCompletedRoutingKey); err != nil {
		log.Printf("bind payment completed queue: %v", err)
		return
	}

	deliveries, err := rabbit.Consume(queue.Name)
	if err != nil {
		log.Printf("consume payment completed queue: %v", err)
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-deliveries:
			if !ok {
				log.Printf("payment completed delivery channel closed")
				return
			}

			var event sharedEvents.PaymentCompletedEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("invalid payment completed event: %v", err)
				if ackErr := sharedMessaging.AckMessage(d); ackErr != nil {
					log.Printf("ack invalid payment completed message failed: %v", ackErr)
				}
				continue
			}

			if err := orderService.HandlePaymentCompleted(ctx, event); err != nil {
				log.Printf("handle payment completed failed: %v", err)
			}

			if err := sharedMessaging.AckMessage(d); err != nil {
				log.Printf("ack payment completed message failed: %v", err)
			}
		}
	}
}

func consumePaymentFailedEvents(ctx context.Context, rabbit *sharedMessaging.Connection, orderService *service.OrderService) {
	queue, err := rabbit.DeclareQueue(sharedMessaging.OrderPaymentFailedQueue)
	if err != nil {
		log.Printf("declare payment failed queue: %v", err)
		return
	}

	if err := rabbit.BindQueue(queue.Name, sharedMessaging.PaymentFailedRoutingKey); err != nil {
		log.Printf("bind payment failed queue: %v", err)
		return
	}

	deliveries, err := rabbit.Consume(queue.Name)
	if err != nil {
		log.Printf("consume payment failed queue: %v", err)
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-deliveries:
			if !ok {
				log.Printf("payment failed delivery channel closed")
				return
			}

			var event sharedEvents.PaymentFailedEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("invalid payment failed event: %v", err)
				if ackErr := sharedMessaging.AckMessage(d); ackErr != nil {
					log.Printf("ack invalid payment failed message failed: %v", ackErr)
				}
				continue
			}

			if err := orderService.HandlePaymentFailed(ctx, event); err != nil {
				log.Printf("handle payment failed failed: %v", err)
			}

			if err := sharedMessaging.AckMessage(d); err != nil {
				log.Printf("ack payment failed message failed: %v", err)
			}
		}
	}
}
