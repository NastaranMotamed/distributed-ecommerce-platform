package handler

import (
	"context"
	"database/sql"
	"fmt"
	sqlc "github.com/NastaranMotamed/order-service/internal/database/sqlc"
	"github.com/NastaranMotamed/order-service/internal/service"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

type orderRepo struct {
	service.OrderRepository
	err error
}

func (r orderRepo) GetOrderByID(context.Context, int64) (sqlc.Order, error) {
	return sqlc.Order{ID: 1, UserID: 7, TotalMinor: 1250, Currency: "usd", Status: "pending_payment"}, r.err
}
func (r orderRepo) ListOrderItemsByOrderID(context.Context, int64) ([]sqlc.OrderItem, error) {
	return nil, nil
}
func TestOrderOwnership(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name   string
		id     int64
		role   string
		err    error
		status int
	}{{"owner", 7, "user", nil, 200}, {"other", 8, "user", nil, 403}, {"admin", 8, "admin", nil, 200}, {"anonymous", 0, "", nil, 401}, {"missing", 7, "user", fmt.Errorf("wrapped: %w", sql.ErrNoRows), 404}, {"database failure", 7, "user", fmt.Errorf("private database error"), 503}} {
		t.Run(tc.name, func(t *testing.T) {
			h := NewOrderHandler(service.NewOrderService(orderRepo{err: tc.err}, nil, nil))
			r := gin.New()
			r.Use(func(c *gin.Context) { c.Set("user_id", tc.id); c.Set("role", tc.role) })
			r.GET("/orders/:id", h.GetOrder)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", "/orders/1", nil))
			if w.Code != tc.status {
				t.Fatalf("%d: %s", w.Code, w.Body)
			}
		})
	}
}
