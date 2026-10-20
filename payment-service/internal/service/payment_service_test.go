package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v78"
	db "payment-service/internal/database/sqlc"
	"payment-service/internal/dto"
	"payment-service/internal/orderclient"
	"payment-service/internal/repository"
	"shared/events"
	"testing"
)

type fakeRepo struct {
	repository.PaymentRepository
	payment              *db.Payment
	writes, reservations int
}

func (r *fakeRepo) GetPaymentByOrderID(context.Context, int64) (db.Payment, error) {
	if r.payment != nil {
		return *r.payment, nil
	}
	return db.Payment{}, fmt.Errorf("wrapped: %w", sql.ErrNoRows)
}
func (r *fakeRepo) ReserveAttempt(context.Context, int64, int64, int64, string) (string, error) {
	r.reservations++
	return "order-1-payment-v1", nil
}
func (r *fakeRepo) CreatePayment(_ context.Context, p db.CreatePaymentParams) (db.Payment, error) {
	r.writes++
	r.payment = &db.Payment{ID: 1, OrderID: p.OrderID, UserID: p.UserID, Amount: p.Amount, Currency: p.Currency, StripePaymentIntentID: p.StripePaymentIntentID, Status: p.Status}
	return *r.payment, nil
}

type fakeOrder struct {
	o      orderclient.Order
	err    error
	bearer string
}

func (o *fakeOrder) GetOrder(_ context.Context, b string, _ int64) (orderclient.Order, error) {
	o.bearer = b
	return o.o, o.err
}

type fakeStripe struct {
	currency string
	calls    int
	amount   int64
	key      string
	err      error
}

func (s *fakeStripe) CreatePaymentIntent(_ context.Context, a int64, currency string, _ int64, _ int64, k string) (*stripe.PaymentIntent, error) {
	s.calls++
	s.amount = a
	s.currency = currency
	s.key = k
	return &stripe.PaymentIntent{ID: "pi_fake", ClientSecret: "fake-client-secret"}, s.err
}
func (s *fakeStripe) VerifyWebhookSignature([]byte, string) (stripe.Event, error) {
	return stripe.Event{}, errors.New("not used")
}
func TestAuthoritativePayment(t *testing.T) {
	for _, name := range []string{"success", "ownership", "invalid token", "missing", "status", "mismatch", "zero", "negative", "malformed", "overflow", "timeout", "unavailable", "stripe failure", "duplicate", "legacy mismatch", "currency", "anonymous"} {
		t.Run(name, func(t *testing.T) {
			r := &fakeRepo{}
			o := &fakeOrder{o: orderclient.Order{ID: 1, UserID: 7, Status: "pending_payment", TotalMinor: 1250, Currency: "usd"}}
			stripeClient := &fakeStripe{}
			s := NewPaymentService(r, stripeClient, nil, logrus.New(), "usd", o)
			req := dto.CreatePaymentRequest{OrderID: 1, UserID: 7}
			want := 0
			switch name {
			case "legacy mismatch":
				r.payment = &db.Payment{ID: 1, OrderID: 1, UserID: 7, Amount: "1.00", Currency: "usd", Status: "pending"}
				want = 409
			case "ownership":
				o.o.UserID = 8
				want = 403
			case "invalid token":
				o.err = orderclient.Failure(401, "authentication required")
				want = 401
			case "missing":
				o.err = orderclient.Failure(404, "order not found")
				want = 404
			case "status":
				o.o.Status = "paid"
				want = 409
			case "mismatch":
				req.Amount = "1.00"
				want = 400
			case "zero":
				req.Amount = "0"
				want = 400
			case "negative":
				req.Amount = "-1"
				want = 400
			case "malformed":
				req.Amount = "NaN"
				want = 400
			case "overflow":
				req.Amount = "1000000"
				want = 400
			case "timeout":
				o.err = orderclient.Failure(504, "order service timeout")
				want = 504
			case "unavailable":
				o.err = orderclient.Failure(503, "order service unavailable")
				want = 503
			case "stripe failure":
				stripeClient.err = errors.New("private stripe detail")
				want = 502
			case "currency":
				req.Currency = "jpy"
				want = 400
			case "anonymous":
				req.UserID = 0
				want = 401
			}
			response, err := s.CreatePayment(context.Background(), req, "Bearer fake-test-token")
			if want != 0 {
				var controlled *orderclient.Error
				if !errors.As(err, &controlled) || controlled.Status != want {
					t.Fatalf("error %v want %d", err, want)
				}
				if r.writes != 0 {
					t.Fatal("wrote rejected payment")
				}
				if name != "stripe failure" && stripeClient.calls != 0 {
					t.Fatal("called Stripe before checks")
				}
				return
			}
			if err != nil || response.Amount != "12.50" || stripeClient.amount != 1250 || stripeClient.key != "order-1-payment-v1" || o.bearer != "Bearer fake-test-token" {
				t.Fatalf("unexpected success: %v", err)
			}
			if name == "duplicate" {
				again, err := s.CreatePayment(context.Background(), req, "Bearer fake-test-token")
				if err != nil || again.ID != response.ID || stripeClient.calls != 1 || r.writes != 1 {
					t.Fatal("retry created duplicate")
				}
			}
		})
	}
}
func TestEventCannotCreatePayment(t *testing.T) {
	r := &fakeRepo{}
	stripeClient := &fakeStripe{}
	publisher := &fakePublisher{}
	s := NewPaymentService(r, stripeClient, publisher, logrus.New(), "usd", &fakeOrder{})
	if err := s.HandleOrderCreated(context.Background(), events.OrderCreatedEvent{OrderID: 1, UserID: 7, Amount: "12.50"}); err != nil {
		t.Fatal(err)
	}
	if stripeClient.calls != 0 || r.writes != 0 || r.reservations != 0 || publisher.calls != 0 {
		t.Fatal("unauthenticated event caused payment side effects")
	}
}

type fakePublisher struct{ calls int }

func (p *fakePublisher) Publish(context.Context, string, []byte) error {
	p.calls++
	return nil
}

func TestInvalidWebhookHasNoSideEffects(t *testing.T) {
	publisher := &fakePublisher{}
	s := NewPaymentService(&fakeRepo{}, &fakeStripe{}, publisher, logrus.New(), "usd", &fakeOrder{})
	if err := s.HandleStripeWebhook(context.Background(), []byte(`{}`), "invalid-test-signature"); err == nil {
		t.Fatal("accepted invalid webhook signature")
	}
	if publisher.calls != 0 {
		t.Fatal("invalid webhook published an event")
	}
}

func (s *fakeStripe) RetrievePaymentIntent(context.Context, string) (*stripe.PaymentIntent, error) {
	return &stripe.PaymentIntent{ID: "pi_fake", ClientSecret: "fake-client-secret"}, s.err
}

func TestStoredCurrencyOverridesConfiguration(t *testing.T) {
	repo := &fakeRepo{}
	provider := &fakeStripe{}
	orders := &fakeOrder{o: orderclient.Order{ID: 1, UserID: 7, Status: "pending_payment", TotalMinor: 1250, Currency: "cad"}}
	s := NewPaymentService(repo, provider, nil, logrus.New(), "usd", orders)
	response, err := s.CreatePayment(context.Background(), dto.CreatePaymentRequest{OrderID: 1, UserID: 7}, "Bearer test")
	if err != nil || response.Currency != "cad" || provider.currency != "cad" || provider.amount != 1250 {
		t.Fatalf("did not use stored price and currency: %v", err)
	}
}
