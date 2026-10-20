package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	db "payment-service/internal/database/sqlc"
)

var ErrAttemptConflict = errors.New("payment attempt requires reconciliation")

type PaymentRepository interface {
	ReserveAttempt(context.Context, int64, int64, int64, string) (string, error)
	CreatePayment(ctx context.Context, params db.CreatePaymentParams) (db.Payment, error)
	GetPaymentByID(ctx context.Context, id int64) (db.Payment, error)
	GetPaymentByOrderID(ctx context.Context, orderID int64) (db.Payment, error)
	GetPaymentByIntentID(ctx context.Context, intentID string) (db.Payment, error)
	UpdatePaymentStatus(ctx context.Context, id int64, status string, failureReason string) (db.Payment, error)
	ListPayments(ctx context.Context, limit int32, offset int32) ([]db.Payment, error)
}

type paymentRepository struct {
	queries *db.Queries
	conn    *sql.DB
}

func NewPaymentRepository(queries *db.Queries, conn *sql.DB) PaymentRepository {
	return &paymentRepository{queries: queries, conn: conn}
}

func (r *paymentRepository) CreatePayment(ctx context.Context, params db.CreatePaymentParams) (db.Payment, error) {
	payment, err := r.queries.CreatePayment(ctx, params)
	if err != nil {
		existing, lookupErr := r.queries.GetPaymentByOrderID(ctx, params.OrderID)
		if lookupErr == nil && existing.StripePaymentIntentID == params.StripePaymentIntentID && existing.UserID == params.UserID {
			return existing, nil
		}
	}
	return payment, err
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

// A durable reservation prevents retries after Stripe's idempotency retention expires.
func (r *paymentRepository) ReserveAttempt(ctx context.Context, orderID, userID, amount int64, currency string) (string, error) {

	var storedUser, storedAmount int64
	var storedCurrency, storedKey string
	var created time.Time
	err := r.conn.QueryRowContext(ctx, `INSERT INTO payment_attempts(order_id,user_id,amount_minor,currency,idempotency_key) VALUES($1,$2,$3,$4,'payment-' || gen_random_uuid()::text) ON CONFLICT(order_id) DO UPDATE SET order_id=EXCLUDED.order_id RETURNING user_id,amount_minor,currency,idempotency_key,created_at`, orderID, userID, amount, currency).Scan(&storedUser, &storedAmount, &storedCurrency, &storedKey, &created)
	if err != nil {
		return "", err
	}
	if storedUser != userID || storedAmount != amount || storedCurrency != currency || time.Since(created) > 23*time.Hour {
		return "", ErrAttemptConflict
	}
	return storedKey, nil
}
