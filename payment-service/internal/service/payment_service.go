package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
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
	CreatePaymentIntent(ctx context.Context, amount string, currency string, orderID int64, userID int64, paymentMethodID string) (*stripe.PaymentIntent, error)
	VerifyWebhookSignature(payload []byte, signatureHeader string) (stripe.Event, error)
}

type PaymentService struct {
	repo            repository.PaymentRepository
	stripeClient    StripeClient
	publisher       sharedMessaging.Publisher
	logger          *logrus.Entry
	defaultCurrency string
}

func NewPaymentService(repo repository.PaymentRepository, stripeClient StripeClient, publisher sharedMessaging.Publisher, logger *logrus.Logger, defaultCurrency string) *PaymentService {
	return &PaymentService{
		repo:            repo,
		stripeClient:    stripeClient,
		publisher:       publisher,
		logger:          logger.WithField("component", "payment_service"),
		defaultCurrency: defaultCurrency,
	}
}

func (s *PaymentService) CreatePayment(ctx context.Context, req dto.CreatePaymentRequest) (*dto.PaymentResponse, error) {
	if req.Currency == "" {
		req.Currency = s.defaultCurrency
	}

	paymentIntent, err := s.stripeClient.CreatePaymentIntent(ctx, req.Amount, req.Currency, req.OrderID, req.UserID, req.PaymentMethodID)
	if err != nil {
		s.logger.WithError(err).Error("stripe create payment intent failed")
		return nil, fmt.Errorf("failed to create payment intent: %w", err)
	}

	payment, err := s.repo.CreatePayment(ctx, db.CreatePaymentParams{
		OrderID:               req.OrderID,
		UserID:                req.UserID,
		Amount:                req.Amount,
		Currency:              req.Currency,
		StripePaymentIntentID: paymentIntent.ID,
		Status:                statusPending,
		FailureReason:         sql.NullString{String: "", Valid: false},
	})
	if err != nil {
		s.logger.WithError(err).Error("create payment record failed")
		return nil, fmt.Errorf("failed to save payment record: %w", err)
	}

	return &dto.PaymentResponse{
		ID:                    payment.ID,
		OrderID:               payment.OrderID,
		UserID:                payment.UserID,
		Amount:                payment.Amount,
		Currency:              payment.Currency,
		StripePaymentIntentID: payment.StripePaymentIntentID,
		Status:                payment.Status,
		ClientSecret:          paymentIntent.ClientSecret,
		CreatedAt:             payment.CreatedAt.Format(time.RFC3339),
		UpdatedAt:             payment.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *PaymentService) HandleOrderCreated(ctx context.Context, event events.OrderCreatedEvent) error {
	s.logger.WithFields(logrus.Fields{
		"order_id": event.OrderID,
		"user_id":  event.UserID,
		"amount":   event.Amount,
	}).Info("handling order.created event")

	currency := s.defaultCurrency
	if currency == "" {
		currency = "usd"
	}

	paymentIntent, err := s.stripeClient.CreatePaymentIntent(ctx, event.Amount, currency, event.OrderID, event.UserID, "")
	if err != nil {
		s.logger.WithError(err).Error("failed to create stripe payment intent for order.created")
		return fmt.Errorf("stripe payment intent creation failed: %w", err)
	}

	_, err = s.repo.CreatePayment(ctx, db.CreatePaymentParams{
		OrderID:               event.OrderID,
		UserID:                event.UserID,
		Amount:                event.Amount,
		Currency:              currency,
		StripePaymentIntentID: paymentIntent.ID,
		Status:                statusPending,
		FailureReason:         sql.NullString{String: "", Valid: false},
	})
	if err != nil {
		s.logger.WithError(err).Error("failed to persist payment record for order.created")
		return fmt.Errorf("payment persistence failed: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"order_id":              event.OrderID,
		"stripe_payment_intent": paymentIntent.ID,
	}).Info("created pending payment record for order.created event")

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
