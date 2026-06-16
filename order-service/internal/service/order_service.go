package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	sharedMessaging "github.com/NastaranMotamed/distributed-ecommerce-platform/shared/messaging"

	sharedEvents "github.com/NastaranMotamed/distributed-ecommerce-platform/shared/events"
	sqlc "github.com/NastaranMotamed/order-service/internal/database/sqlc"
	"github.com/NastaranMotamed/order-service/internal/dto"
	"github.com/NastaranMotamed/order-service/internal/events"
	"github.com/NastaranMotamed/order-service/internal/grpcclient"
	"github.com/NastaranMotamed/order-service/internal/repository"
)

type OrderStatus string

const (
	OrderStatusPendingPayment OrderStatus = "pending_payment"
	OrderStatusPaid           OrderStatus = "paid"
	OrderStatusPaymentFailed  OrderStatus = "payment_failed"
	OrderStatusShipped        OrderStatus = "shipped"
	OrderStatusDelivered      OrderStatus = "delivered"
	OrderStatusCancelled      OrderStatus = "cancelled"
)

type OrderService struct {
	repo       *repository.OrderRepository
	publisher  events.Publisher
	authClient *grpcclient.Client
}

func NewOrderService(
	repo *repository.OrderRepository,
	publisher events.Publisher,
	authClient *grpcclient.Client,
) *OrderService {
	return &OrderService{
		repo:       repo,
		publisher:  publisher,
		authClient: authClient,
	}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	req dto.CreateOrderRequest,
) (sqlc.Order, []sqlc.OrderItem, error) {

	if s.authClient == nil {
		return sqlc.Order{}, nil, fmt.Errorf("auth gRPC client is not configured")
	}

	authResp, err := s.authClient.ValidateUser(ctx, req.UserID)
	if err != nil {
		return sqlc.Order{}, nil, fmt.Errorf("failed to validate user: %w", err)
	}
	if authResp == nil || !authResp.IsValid {
		return sqlc.Order{}, nil, fmt.Errorf("user validation failed")
	}
	if authResp.UserId != req.UserID {
		return sqlc.Order{}, nil, fmt.Errorf("user id mismatch during validation")
	}

	if req.UserID <= 0 {
		return sqlc.Order{}, nil, fmt.Errorf("invalid user id")
	}

	if len(req.Items) == 0 {
		return sqlc.Order{}, nil, fmt.Errorf("order must have at least one item")
	}

	var total float64
	items := make([]sqlc.CreateOrderItemParams, 0, len(req.Items))

	for _, item := range req.Items {
		if item.ProductName == "" {
			return sqlc.Order{}, nil, fmt.Errorf("product name is required")
		}

		if item.Quantity <= 0 {
			return sqlc.Order{}, nil, fmt.Errorf("quantity must be greater than zero")
		}

		price, err := strconv.ParseFloat(item.Price, 64)
		if err != nil {
			return sqlc.Order{}, nil, fmt.Errorf("invalid item price")
		}

		if price < 0 {
			return sqlc.Order{}, nil, fmt.Errorf("price cannot be negative")
		}

		total += float64(item.Quantity) * price

		items = append(items, sqlc.CreateOrderItemParams{
			ProductName: item.ProductName,
			Quantity:    item.Quantity,
			Price:       item.Price,
		})
	}

	orderArg := sqlc.CreateOrderParams{
		UserID:      req.UserID,
		Status:      string(OrderStatusPendingPayment),
		TotalAmount: fmt.Sprintf("%.2f", total),
	}

	order, createdItems, err := s.repo.CreateOrderTx(ctx, orderArg, items)
	if err != nil {
		return sqlc.Order{}, nil, err
	}

	event := sharedEvents.OrderCreatedEvent{
		OrderID: order.ID,
		UserID:  order.UserID,
		Amount:  order.TotalAmount,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return sqlc.Order{}, nil, fmt.Errorf("marshal order created event: %w", err)
	}

	if err := s.publisher.Publish(ctx, sharedMessaging.OrderCreatedRoutingKey, body); err != nil {
		return sqlc.Order{}, nil, fmt.Errorf("publish order created event: %w", err)
	}

	return order, createdItems, nil
}

func (s *OrderService) GetOrder(
	ctx context.Context,
	orderID int64,
) (sqlc.Order, []sqlc.OrderItem, error) {
	if orderID <= 0 {
		return sqlc.Order{}, nil, fmt.Errorf("invalid order id")
	}

	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return sqlc.Order{}, nil, fmt.Errorf("order not found: %w", err)
	}

	items, err := s.repo.ListOrderItemsByOrderID(ctx, orderID)
	if err != nil {
		return sqlc.Order{}, nil, fmt.Errorf("get order items: %w", err)
	}

	return order, items, nil
}

func (s *OrderService) ListOrdersByUser(
	ctx context.Context,
	userID int64,
) ([]sqlc.Order, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user id")
	}

	return s.repo.ListOrdersByUser(ctx, userID)
}

func (s *OrderService) UpdateOrderStatus(
	ctx context.Context,
	orderID int64,
	newStatus OrderStatus,
) (sqlc.Order, error) {
	if orderID <= 0 {
		return sqlc.Order{}, fmt.Errorf("invalid order id")
	}

	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return sqlc.Order{}, fmt.Errorf("order not found: %w", err)
	}

	currentStatus := OrderStatus(order.Status)

	if !isValidStatusTransition(currentStatus, newStatus) {
		return sqlc.Order{}, fmt.Errorf(
			"invalid status transition from %s to %s",
			currentStatus,
			newStatus,
		)
	}

	return s.repo.UpdateOrderStatus(
		ctx,
		sqlc.UpdateOrderStatusParams{
			ID:     orderID,
			Status: string(newStatus),
		},
	)
}

func (s *OrderService) MarkOrderPaid(
	ctx context.Context,
	orderID int64,
) error {
	_, err := s.UpdateOrderStatus(ctx, orderID, OrderStatusPaid)
	return err
}

func (s *OrderService) MarkPaymentFailed(
	ctx context.Context,
	orderID int64,
) error {
	_, err := s.UpdateOrderStatus(ctx, orderID, OrderStatusPaymentFailed)
	return err
}

func (s *OrderService) HandlePaymentCompleted(
	ctx context.Context,
	event sharedEvents.PaymentCompletedEvent,
) error {
	_, err := s.UpdateOrderStatus(ctx, event.OrderID, OrderStatusPaid)
	return err
}

func (s *OrderService) HandlePaymentFailed(
	ctx context.Context,
	event sharedEvents.PaymentFailedEvent,
) error {
	_, err := s.UpdateOrderStatus(ctx, event.OrderID, OrderStatusPaymentFailed)
	return err
}

func isValidStatusTransition(currentStatus OrderStatus, newStatus OrderStatus) bool {
	allowedTransitions := map[OrderStatus][]OrderStatus{
		OrderStatusPendingPayment: {
			OrderStatusPaid,
			OrderStatusPaymentFailed,
			OrderStatusCancelled,
		},
		OrderStatusPaid: {
			OrderStatusShipped,
			OrderStatusCancelled,
		},
		OrderStatusPaymentFailed: {
			OrderStatusPendingPayment,
			OrderStatusCancelled,
		},
		OrderStatusShipped: {
			OrderStatusDelivered,
		},
		OrderStatusDelivered: {},
		OrderStatusCancelled: {},
	}

	nextStatuses, ok := allowedTransitions[currentStatus]
	if !ok {
		return false
	}

	for _, status := range nextStatuses {
		if status == newStatus {
			return true
		}
	}

	return false
}
