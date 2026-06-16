package service

import (
	"context"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"

	db "notification-service/internal/database/sqlc"
	"notification-service/internal/dto"
	"notification-service/internal/repository"
	"shared/events"
)

const (
	statusPending = "pending"
	statusSent    = "sent"
	statusFailed  = "failed"
)

type NotificationService struct {
	repo   repository.NotificationRepository
	logger *logrus.Entry
}

func NewNotificationService(repo repository.NotificationRepository, logger *logrus.Logger) *NotificationService {
	return &NotificationService{
		repo:   repo,
		logger: logger.WithField("component", "notification_service"),
	}
}

func (s *NotificationService) CreateNotification(ctx context.Context, req dto.CreateNotificationRequest) (*dto.NotificationResponse, error) {
	if req.UserID == 0 {
		return nil, fmt.Errorf("user id is required")
	}

	if req.OrderID == 0 {
		return nil, fmt.Errorf("order id is required")
	}

	status := req.Status
	if status == "" {
		status = statusPending
	}

	notification, err := s.repo.CreateNotification(ctx, db.CreateNotificationParams{
		UserID:  req.UserID,
		OrderID: req.OrderID,
		Type:    req.Type,
		Title:   req.Title,
		Message: req.Message,
		Status:  status,
	})
	if err != nil {
		s.logger.WithError(err).Error("create notification failed")
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	return mapNotificationResponse(notification), nil
}

func (s *NotificationService) HandleOrderCreated(ctx context.Context, event events.OrderCreatedEvent) error {
	s.logger.WithFields(logrus.Fields{
		"order_id": event.OrderID,
		"user_id":  event.UserID,
		"amount":   event.Amount,
	}).Info("handling order.created event")

	notification, err := s.repo.CreateNotification(ctx, db.CreateNotificationParams{
		UserID:  event.UserID,
		OrderID: event.OrderID,
		Type:    "order.created",
		Title:   "Order Created",
		Message: fmt.Sprintf("Your order %d has been created successfully.", event.OrderID),
		Status:  statusPending,
	})
	if err != nil {
		s.logger.WithError(err).Error("failed to persist order.created notification")
		return fmt.Errorf("order created notification persistence failed: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"notification_id": notification.ID,
		"order_id":        event.OrderID,
	}).Info("saved order.created notification")

	return nil
}

func (s *NotificationService) HandlePaymentCompleted(ctx context.Context, event events.PaymentCompletedEvent) error {
	s.logger.WithFields(logrus.Fields{
		"order_id": event.OrderID,
		"user_id":  event.UserID,
	}).Info("handling payment.completed event")

	notification, err := s.repo.CreateNotification(ctx, db.CreateNotificationParams{
		UserID:  event.UserID,
		OrderID: event.OrderID,
		Type:    "payment.completed",
		Title:   "Payment Successful",
		Message: fmt.Sprintf("Payment for order %d was completed successfully.", event.OrderID),
		Status:  statusPending,
	})
	if err != nil {
		s.logger.WithError(err).Error("failed to persist payment.completed notification")
		return fmt.Errorf("payment completed notification persistence failed: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"notification_id": notification.ID,
		"order_id":        event.OrderID,
	}).Info("saved payment.completed notification")

	return nil
}

func (s *NotificationService) HandlePaymentFailed(ctx context.Context, event events.PaymentFailedEvent) error {
	s.logger.WithFields(logrus.Fields{
		"order_id": event.OrderID,
		"user_id":  event.UserID,
		"reason":   event.Reason,
	}).Info("handling payment.failed event")

	notification, err := s.repo.CreateNotification(ctx, db.CreateNotificationParams{
		UserID:  event.UserID,
		OrderID: event.OrderID,
		Type:    "payment.failed",
		Title:   "Payment Failed",
		Message: fmt.Sprintf("Payment for order %d failed: %s", event.OrderID, event.Reason),
		Status:  statusPending,
	})
	if err != nil {
		s.logger.WithError(err).Error("failed to persist payment.failed notification")
		return fmt.Errorf("payment failed notification persistence failed: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"notification_id": notification.ID,
		"order_id":        event.OrderID,
	}).Info("saved payment.failed notification")

	return nil
}

func (s *NotificationService) GetNotificationByID(ctx context.Context, id int64) (*dto.NotificationResponse, error) {
	notification, err := s.repo.GetNotificationByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapNotificationResponse(notification), nil
}

func (s *NotificationService) ListNotificationsByUserID(ctx context.Context, userID int64) ([]dto.NotificationResponse, error) {
	notifications, err := s.repo.ListNotificationsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	response := make([]dto.NotificationResponse, 0, len(notifications))
	for _, notification := range notifications {
		response = append(response, *mapNotificationResponse(notification))
	}

	return response, nil
}

func mapNotificationResponse(notification db.Notification) *dto.NotificationResponse {
	return &dto.NotificationResponse{
		ID:        notification.ID,
		UserID:    notification.UserID,
		OrderID:   notification.OrderID,
		Type:      notification.Type,
		Title:     notification.Title,
		Message:   notification.Message,
		Status:    notification.Status,
		CreatedAt: notification.CreatedAt.Format(time.RFC3339),
		UpdatedAt: notification.UpdatedAt.Format(time.RFC3339),
	}
}
