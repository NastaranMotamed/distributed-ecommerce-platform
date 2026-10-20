package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"payment-service/internal/money"
	"payment-service/internal/orderclient"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v78"

	db "payment-service/internal/database/sqlc"
	"payment-service/internal/dto"
	"payment-service/internal/repository"
	"shared/events"
	sharedMessaging "shared/messaging"
)

const (
	statusPending   = "pending"
	statusCompleted = "completed"
	statusFailed    = "failed"
)

type StripeClient interface {
	CreatePaymentIntent(ctx context.Context, amount int64, currency string, orderID int64, userID int64, idempotencyKey string) (*stripe.PaymentIntent, error)
	RetrievePaymentIntent(context.Context, string) (*stripe.PaymentIntent, error)
	VerifyWebhookSignature(payload []byte, signatureHeader string) (stripe.Event, error)
}

type PaymentService struct {
	repo            repository.PaymentRepository
	stripeClient    StripeClient
	publisher       sharedMessaging.Publisher
	logger          *logrus.Entry
	defaultCurrency string
	orders          orderclient.Client
}

func NewPaymentService(repo repository.PaymentRepository, stripeClient StripeClient, publisher sharedMessaging.Publisher, logger *logrus.Logger, defaultCurrency string, orders orderclient.Client) *PaymentService {
	return &PaymentService{
		repo:            repo,
		stripeClient:    stripeClient,
		publisher:       publisher,
		logger:          logger.WithField("component", "payment_service"),
		defaultCurrency: defaultCurrency,
		orders:          orders,
	}
}

func (s *PaymentService) CreatePayment(ctx context.Context, req dto.CreatePaymentRequest, bearer string) (*dto.PaymentResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if req.UserID <= 0 || bearer == "" {
		return nil, orderclient.Failure(401, "authentication required")
	}
	if req.PaymentMethodID != "" {
		return nil, orderclient.Failure(400, "confirm payment on the client using the returned client secret")
	}
	if req.OrderID <= 0 {
		return nil, orderclient.Failure(400, "invalid order id")
	}
	if req.Amount != "" || req.Currency != "" {
		return nil, orderclient.Failure(400, "payment pricing is determined by the order")
	}
	if s.orders == nil {
		return nil, orderclient.Failure(503, "order service unavailable")
	}
	order, err := s.orders.GetOrder(ctx, bearer, req.OrderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != req.UserID {
		return nil, orderclient.Failure(403, "order access denied")
	}
	if order.Status != "pending_payment" {
		return nil, orderclient.Failure(409, "order is not payable")
	}
	amount := order.TotalMinor
	if !money.Payable(amount, order.Currency) {
		return nil, orderclient.Failure(409, "order total is not payable")
	}
	existing, err := s.repo.GetPaymentByOrderID(ctx, req.OrderID)
	if err == nil {
		if existing.UserID != req.UserID {
			return nil, orderclient.Failure(403, "payment access denied")
		}
		existingAmount, parseErr := money.MinorUnits(existing.Amount)
		if parseErr != nil || existingAmount != amount || existing.Currency != order.Currency {
			return nil, orderclient.Failure(409, "existing payment requires reconciliation")
		}
		response := mapPaymentResponse(existing)
		if existing.Status == statusPending {
			intent, err := s.stripeClient.RetrievePaymentIntent(ctx, existing.StripePaymentIntentID)
			if err != nil {
				return nil, orderclient.Failure(502, "payment provider unavailable")
			}
			response.ClientSecret = intent.ClientSecret
		}
		return response, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, orderclient.Failure(503, "payment storage unavailable")
	}
	key, err := s.repo.ReserveAttempt(ctx, req.OrderID, req.UserID, amount, order.Currency)
	if err != nil {
		if errors.Is(err, repository.ErrAttemptConflict) {
			return nil, orderclient.Failure(409, "payment attempt requires reconciliation")
		}
		return nil, orderclient.Failure(503, "payment storage unavailable")
	}
	intent, err := s.stripeClient.CreatePaymentIntent(ctx, amount, order.Currency, req.OrderID, req.UserID, key)
	if err != nil {
		return nil, orderclient.Failure(502, "payment provider unavailable")
	}
	payment, err := s.repo.CreatePayment(ctx, db.CreatePaymentParams{OrderID: req.OrderID, UserID: req.UserID, Amount: fmt.Sprintf("%d.%02d", amount/100, amount%100), Currency: order.Currency, StripePaymentIntentID: intent.ID, Status: statusPending})
	if err != nil {
		return nil, orderclient.Failure(503, "payment storage unavailable")
	}
	response := mapPaymentResponse(payment)
	response.ClientSecret = intent.ClientSecret
	return response, nil
}

// Events have no authenticated owner token. Payment creation is exclusively an HTTP operation.
func (s *PaymentService) HandleOrderCreated(ctx context.Context, event events.OrderCreatedEvent) error {
	s.logger.WithField("order_id", event.OrderID).Info("order observed; awaiting authenticated payment request")
	return nil
}

func (s *PaymentService) HandleStripeWebhook(ctx context.Context, payload []byte, signature string) error {
	event, err := s.stripeClient.VerifyWebhookSignature(payload, signature)
	if err != nil {
		s.logger.WithError(err).Warn("stripe webhook signature verification failed")
		return fmt.Errorf("invalid webhook signature: %w", err)
	}

	if event.Type == stripe.EventTypePaymentIntentSucceeded {
		return s.processSucceededPayment(ctx, event)
	}

	if event.Type == stripe.EventTypePaymentIntentPaymentFailed {
		return s.processFailedPayment(ctx, event)
	}

	s.logger.WithField("event_type", event.Type).Info("stripe webhook event ignored")
	return nil
}

func (s *PaymentService) processSucceededPayment(ctx context.Context, event stripe.Event) error {
	var paymentIntent stripe.PaymentIntent
	if err := json.Unmarshal(event.Data.Raw, &paymentIntent); err != nil {
		s.logger.WithError(err).Error("failed to unmarshal payment intent event data")
		return err
	}

	payment, err := s.repo.GetPaymentByIntentID(ctx, paymentIntent.ID)
	if err != nil {
		s.logger.WithError(err).Error("payment record not found for succeeded intent")
		return err
	}

	updated, err := s.repo.UpdatePaymentStatus(ctx, payment.ID, statusCompleted, "")
	if err != nil {
		s.logger.WithError(err).Error("failed to update payment status to completed")
		return err
	}

	return s.publishPaymentCompleted(ctx, updated.OrderID)
}

func (s *PaymentService) processFailedPayment(ctx context.Context, event stripe.Event) error {
	var paymentIntent stripe.PaymentIntent
	if err := json.Unmarshal(event.Data.Raw, &paymentIntent); err != nil {
		s.logger.WithError(err).Error("failed to unmarshal payment intent failure event data")
		return err
	}

	failureReason := "payment failed"
	if paymentIntent.LastPaymentError != nil {
		failureReason = paymentIntent.LastPaymentError.Error()
	}

	payment, err := s.repo.GetPaymentByIntentID(ctx, paymentIntent.ID)
	if err != nil {
		s.logger.WithError(err).Error("payment record not found for failed intent")
		return err
	}

	updated, err := s.repo.UpdatePaymentStatus(ctx, payment.ID, statusFailed, failureReason)
	if err != nil {
		s.logger.WithError(err).Error("failed to update payment status to failed")
		return err
	}

	return s.publishPaymentFailed(ctx, updated.OrderID, failureReason)
}

func (s *PaymentService) publishPaymentCompleted(ctx context.Context, orderID int64) error {
	payment, err := s.repo.GetPaymentByOrderID(ctx, orderID)
	if err != nil {
		return err
	}

	body, err := json.Marshal(events.PaymentCompletedEvent{OrderID: orderID, UserID: payment.UserID})
	if err != nil {
		return err
	}

	return s.publisher.Publish(ctx, sharedMessaging.PaymentCompletedRoutingKey, body)
}

func (s *PaymentService) publishPaymentFailed(ctx context.Context, orderID int64, reason string) error {
	payment, err := s.repo.GetPaymentByOrderID(ctx, orderID)
	if err != nil {
		return err
	}

	body, err := json.Marshal(events.PaymentFailedEvent{OrderID: orderID, UserID: payment.UserID, Reason: reason})
	if err != nil {
		return err
	}

	return s.publisher.Publish(ctx, sharedMessaging.PaymentFailedRoutingKey, body)
}

func (s *PaymentService) GetPaymentByID(ctx context.Context, id int64) (*dto.PaymentResponse, error) {
	payment, err := s.repo.GetPaymentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapPaymentResponse(payment), nil
}

func (s *PaymentService) GetPaymentByOrderID(ctx context.Context, orderID int64) (*dto.PaymentResponse, error) {
	payment, err := s.repo.GetPaymentByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return mapPaymentResponse(payment), nil
}

func (s *PaymentService) ListPayments(ctx context.Context, limit int32, offset int32) ([]dto.PaymentResponse, error) {
	payments, err := s.repo.ListPayments(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	response := make([]dto.PaymentResponse, 0, len(payments))
	for _, payment := range payments {
		response = append(response, *mapPaymentResponse(payment))
	}
	return response, nil
}

func mapPaymentResponse(payment db.Payment) *dto.PaymentResponse {
	failureReason := ""
	if payment.FailureReason.Valid {
		failureReason = payment.FailureReason.String
	}

	return &dto.PaymentResponse{
		ID:                    payment.ID,
		OrderID:               payment.OrderID,
		UserID:                payment.UserID,
		Amount:                payment.Amount,
		Currency:              payment.Currency,
		StripePaymentIntentID: payment.StripePaymentIntentID,
		Status:                payment.Status,
		FailureReason:         failureReason,
		CreatedAt:             payment.CreatedAt.Format(time.RFC3339),
		UpdatedAt:             payment.UpdatedAt.Format(time.RFC3339),
	}
}
