package handler

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v78"
	"net/http/httptest"
	db "payment-service/internal/database/sqlc"
	"payment-service/internal/orderclient"
	"payment-service/internal/repository"
	"payment-service/internal/service"
	"strings"
	"testing"
)

type readRepo struct{ repository.PaymentRepository }

func (readRepo) GetPaymentByID(context.Context, int64) (db.Payment, error) {
	return db.Payment{ID: 1, OrderID: 1, UserID: 7, Amount: "12.50", Currency: "usd"}, nil
}
func (readRepo) GetPaymentByOrderID(context.Context, int64) (db.Payment, error) {
	return db.Payment{ID: 1, OrderID: 1, UserID: 7, Amount: "12.50", Currency: "usd"}, nil
}
func TestPaymentOwnership(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, path := range []string{"/payments/1", "/orders/1/payment"} {
		for _, tc := range []struct {
			id   int64
			role string
			want int
		}{{7, "user", 200}, {8, "user", 403}, {8, "admin", 403}, {0, "", 401}} {
			h := NewPaymentHandler(service.NewPaymentService(readRepo{}, nil, nil, logrus.New(), "usd", nil), logrus.New())
			r := gin.New()
			r.Use(func(c *gin.Context) { c.Set("userID", tc.id); c.Set("role", tc.role) })
			r.GET("/payments/:id", h.GetPaymentByID)
			r.GET("/orders/:orderId/payment", h.GetPaymentByOrderID)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if w.Code != tc.want {
				t.Fatalf("%s user %d got %d", path, tc.id, w.Code)
			}
		}
	}
}
func TestInvalidPaymentDoesNotPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewPaymentHandler(service.NewPaymentService(nil, nil, nil, logrus.New(), "usd", nil), logrus.New())
	for _, body := range []string{`{"order_id":1,"amount":"0"}`, `{"order_id":1,"amount":"-1"}`, `{"order_id":1,"amount":"NaN"}`, `{"order_id":1,"amount":12}`, `{"order_id":1,"amount":"1.001"}`, `{"order_id":1,"amount":"1000000"}`, `{"order_id":0}`, `{`} {
		r := gin.New()
		r.Use(func(c *gin.Context) { c.Set("userID", int64(7)) })
		r.POST("/payments", h.CreatePayment)
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/payments", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer fake-test-token")
		r.ServeHTTP(w, req)
		if w.Code != 400 {
			t.Fatalf("body %s got %d: %s", body, w.Code, w.Body)
		}
	}
}

type identityOrder struct{ t *testing.T }

func (o identityOrder) GetOrder(_ context.Context, bearer string, id int64) (orderclient.Order, error) {
	if bearer != "Bearer fake-test-token" {
		o.t.Fatal("bearer not forwarded")
	}
	return orderclient.Order{ID: id, UserID: 7, Status: "pending_payment", TotalMinor: 1250, Currency: "usd"}, nil
}

type noWriteStripe struct{}

func (noWriteStripe) CreatePaymentIntent(context.Context, int64, string, int64, int64, string) (*stripe.PaymentIntent, error) {
	panic("must reuse existing payment")
}
func (noWriteStripe) RetrievePaymentIntent(context.Context, string) (*stripe.PaymentIntent, error) {
	return &stripe.PaymentIntent{}, nil
}
func (noWriteStripe) VerifyWebhookSignature([]byte, string) (stripe.Event, error) { panic("not used") }
func TestClientIdentityIgnored(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewPaymentHandler(service.NewPaymentService(readRepo{}, noWriteStripe{}, nil, logrus.New(), "usd", identityOrder{t}), logrus.New())
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("userID", int64(7)) })
	r.POST("/payments", h.CreatePayment)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/payments", strings.NewReader(`{"order_id":1,"user_id":999}`))
	req.Header.Set("Authorization", "Bearer fake-test-token")
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != 201 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
