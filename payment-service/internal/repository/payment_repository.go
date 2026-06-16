package repository

import (
	"context"
	"database/sql"

	db "payment-service/internal/database/sqlc"
)

type PaymentRepository interface {
	CreatePayment(ctx context.Context, params db.CreatePaymentParams) (db.Payment, error)
	GetPaymentByID(ctx context.Context, id int64) (db.Payment, error)
	GetPaymentByOrderID(ctx context.Context, orderID int64) (db.Payment, error)
	GetPaymentByIntentID(ctx context.Context, intentID string) (db.Payment, error)
	UpdatePaymentStatus(ctx context.Context, id int64, status string, failureReason string) (db.Payment, error)
	ListPayments(ctx context.Context, limit int32, offset int32) ([]db.Payment, error)
}

type paymentRepository struct {
	queries *db.Queries
}

func NewPaymentRepository(queries *db.Queries) PaymentRepository {
	return &paymentRepository{queries: queries}
}

func (r *paymentRepository) CreatePayment(ctx context.Context, params db.CreatePaymentParams) (db.Payment, error) {
	return r.queries.CreatePayment(ctx, params)
}

func (r *paymentRepository) GetPaymentByID(ctx context.Context, id int64) (db.Payment, error) {
	return r.queries.GetPaymentByID(ctx, id)
}

func (r *paymentRepository) GetPaymentByOrderID(ctx context.Context, orderID int64) (db.Payment, error) {
	return r.queries.GetPaymentByOrderID(ctx, orderID)
}

func (r *paymentRepository) GetPaymentByIntentID(ctx context.Context, intentID string) (db.Payment, error) {
	return r.queries.GetPaymentByPaymentIntentID(ctx, intentID)
}

func (r *paymentRepository) UpdatePaymentStatus(ctx context.Context, id int64, status string, failureReason string) (db.Payment, error) {
	return r.queries.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
		ID:            id,
		Status:        status,
		FailureReason: sql.NullString{String: failureReason, Valid: failureReason != ""},
	})
}

func (r *paymentRepository) ListPayments(ctx context.Context, limit int32, offset int32) ([]db.Payment, error) {
	return r.queries.ListPayments(ctx, db.ListPaymentsParams{
		Limit:  limit,
		Offset: offset,
	})
}
