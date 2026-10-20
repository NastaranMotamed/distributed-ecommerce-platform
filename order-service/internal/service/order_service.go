package service

import (
	"context"
	"encoding/json"
	"fmt"
	pb "github.com/NastaranMotamed/distributed-ecommerce-platform/proto"

	sharedMessaging "github.com/NastaranMotamed/distributed-ecommerce-platform/shared/messaging"

	sharedEvents "github.com/NastaranMotamed/distributed-ecommerce-platform/shared/events"
	sqlc "github.com/NastaranMotamed/order-service/internal/database/sqlc"
	"github.com/NastaranMotamed/order-service/internal/dto"
	"github.com/NastaranMotamed/order-service/internal/events"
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

type OrderRepository interface {
	CreateOrderTx(context.Context, sqlc.CreateOrderParams, []sqlc.CreateOrderItemParams) (sqlc.Order, []sqlc.OrderItem, error)
	GetOrderByID(context.Context, int64) (sqlc.Order, error)
	ListOrderItemsByOrderID(context.Context, int64) ([]sqlc.OrderItem, error)
	ListOrdersByUser(context.Context, int64) ([]sqlc.Order, error)
	UpdateOrderStatus(context.Context, sqlc.UpdateOrderStatusParams) (sqlc.Order, error)
}
type AuthClient interface {
	ValidateUser(context.Context, int64) (*pb.ValidateUserResponse, error)
}
type CatalogClient interface {
	BatchGetProducts(context.Context, []int64) ([]*pb.CatalogProduct, error)
}
type OrderService struct {
	catalog    CatalogClient
	repo       OrderRepository
	publisher  events.Publisher
	authClient AuthClient
}

func NewOrderService(
	repo OrderRepository,
	publisher events.Publisher,
	authClient AuthClient,
	catalog ...CatalogClient,
) *OrderService {
	var prices CatalogClient
	if len(catalog) > 0 {
		prices = catalog[0]
	}
	return &OrderService{
		catalog:    prices,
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

	if len(req.Items) > 100 || s.catalog == nil {
		return sqlc.Order{}, nil, fmt.Errorf("catalog unavailable or too many items")
	}
	ids := make([]int64, 0, len(req.Items))
	seen := map[int64]bool{}
	for _, item := range req.Items {
		if item.ProductID <= 0 || item.Quantity <= 0 || item.Quantity > 100000 || seen[item.ProductID] {
			return sqlc.Order{}, nil, fmt.Errorf("items require unique product IDs and quantity between 1 and 100000")
		}
		seen[item.ProductID] = true
		ids = append(ids, item.ProductID)
	}
	products, err := s.catalog.BatchGetProducts(ctx, ids)
	if err != nil {
		return sqlc.Order{}, nil, fmt.Errorf("catalog lookup failed")
	}
	byID := map[int64]*pb.CatalogProduct{}
	for _, p := range products {
		if p == nil || !seen[p.Id] || byID[p.Id] != nil {
			return sqlc.Order{}, nil, fmt.Errorf("invalid catalog response")
		}
		byID[p.Id] = p
	}
	var total int64
	currency := ""
	items := make([]sqlc.CreateOrderItemParams, 0, len(req.Items))
	for _, item := range req.Items {
		p := byID[item.ProductID]
		if p == nil || !p.Active || p.Name == "" || p.PriceMinor <= 0 || p.PriceMinor > 99999999 {
			return sqlc.Order{}, nil, fmt.Errorf("product unavailable")
		}
		switch p.Currency {
		case "usd", "cad", "eur", "gbp":
		default:
			return sqlc.Order{}, nil, fmt.Errorf("unsupported product currency")
		}
		if currency == "" {
			currency = p.Currency
		}
		if currency != p.Currency {
			return sqlc.Order{}, nil, fmt.Errorf("mixed currencies are not supported")
		}
		// Bound before multiplication and addition: no overflow and no unpayable Stripe-sized order.
		if p.PriceMinor > 99999999/int64(item.Quantity) {
			return sqlc.Order{}, nil, fmt.Errorf("order total exceeds limit")
		}
		line := p.PriceMinor * int64(item.Quantity)
		if total > 99999999-line {
			return sqlc.Order{}, nil, fmt.Errorf("order total exceeds limit")
		}
		total += line
		items = append(items, sqlc.CreateOrderItemParams{ProductID: p.Id, ProductName: p.Name, PriceMinor: p.PriceMinor, Currency: p.Currency, Quantity: item.Quantity, LineTotalMinor: line})
	}
	if total < 100 {
		return sqlc.Order{}, nil, fmt.Errorf("order total must be at least 100 minor units")
	}
	orderArg := sqlc.CreateOrderParams{UserID: req.UserID, Status: string(OrderStatusPendingPayment), TotalMinor: total, Currency: currency}

	order, createdItems, err := s.repo.CreateOrderTx(ctx, orderArg, items)
	if err != nil {
		return sqlc.Order{}, nil, err
	}

	event := sharedEvents.OrderCreatedEvent{
		OrderID:    order.ID,
		UserID:     order.UserID,
		Amount:     fmt.Sprintf("%d.%02d", order.TotalMinor/100, order.TotalMinor%100),
		TotalMinor: order.TotalMinor, Currency: order.Currency,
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
