package repository

import (
	"context"

	db "notification-service/internal/database/sqlc"
)

type NotificationRepository interface {
	CreateNotification(ctx context.Context, params db.CreateNotificationParams) (db.Notification, error)
	GetNotificationByID(ctx context.Context, id int64) (db.Notification, error)
	ListNotificationsByUserID(ctx context.Context, userID int64) ([]db.Notification, error)
}

type notificationRepository struct {
	queries *db.Queries
}

func NewNotificationRepository(queries *db.Queries) NotificationRepository {
	return &notificationRepository{queries: queries}
}

func (r *notificationRepository) CreateNotification(ctx context.Context, params db.CreateNotificationParams) (db.Notification, error) {
	return r.queries.CreateNotification(ctx, params)
}

func (r *notificationRepository) GetNotificationByID(ctx context.Context, id int64) (db.Notification, error) {
	return r.queries.GetNotificationByID(ctx, id)
}

func (r *notificationRepository) ListNotificationsByUserID(ctx context.Context, userID int64) ([]db.Notification, error) {
	return r.queries.ListNotificationsByUserID(ctx, userID)
}
