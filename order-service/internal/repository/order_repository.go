package repository

import (
	"context"
	"database/sql"
	"fmt"

	sqlc "github.com/NastaranMotamed/order-service/internal/database/sqlc"
)

type OrderRepository struct {
	db *sql.DB
	q  *sqlc.Queries
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
		q:  sqlc.New(db),
	}
}

func (r *OrderRepository) CreateOrderTx(
	ctx context.Context,
	orderArg sqlc.CreateOrderParams,
	items []sqlc.CreateOrderItemParams,
) (sqlc.Order, []sqlc.OrderItem, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return sqlc.Order{}, nil, fmt.Errorf("begin tx: %w", err)
	}

	qtx := r.q.WithTx(tx)

	order, err := qtx.CreateOrder(ctx, orderArg)
	if err != nil {
		_ = tx.Rollback()
		return sqlc.Order{}, nil, fmt.Errorf("create order: %w", err)
	}

	createdItems := make([]sqlc.OrderItem, 0, len(items))

	for _, item := range items {
		item.OrderID = order.ID

		createdItem, err := qtx.CreateOrderItem(ctx, item)
		if err != nil {
			_ = tx.Rollback()
			return sqlc.Order{}, nil, fmt.Errorf("create order item: %w", err)
		}

		createdItems = append(createdItems, createdItem)
	}

	if err := tx.Commit(); err != nil {
		return sqlc.Order{}, nil, fmt.Errorf("commit tx: %w", err)
	}

	return order, createdItems, nil
}

func (r *OrderRepository) GetOrderByID(ctx context.Context, id int64) (sqlc.Order, error) {
	order, err := r.q.GetOrderByID(ctx, id)
	if err != nil {
		return sqlc.Order{}, fmt.Errorf("get order by id: %w", err)
	}
	return order, nil
}

func (r *OrderRepository) ListOrdersByUser(ctx context.Context, userID int64) ([]sqlc.Order, error) {
	orders, err := r.q.ListOrdersByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list orders by user: %w", err)
	}
	return orders, nil
}

func (r *OrderRepository) ListOrderItemsByOrderID(ctx context.Context, orderID int64) ([]sqlc.OrderItem, error) {
	items, err := r.q.ListOrderItemsByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("list order items by order id: %w", err)
	}
	return items, nil
}

func (r *OrderRepository) UpdateOrderStatus(
	ctx context.Context,
	arg sqlc.UpdateOrderStatusParams,
) (sqlc.Order, error) {
	order, err := r.q.UpdateOrderStatus(ctx, arg)
	if err != nil {
		return sqlc.Order{}, fmt.Errorf("update order status: %w", err)
	}
	return order, nil
}
