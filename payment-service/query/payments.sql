-- name: CreatePayment :one
INSERT INTO payments (
    order_id,
    user_id,
    amount,
    currency,
    stripe_payment_intent_id,
    status,
    failure_reason,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, now(), now()
) RETURNING *;

-- name: GetPaymentByID :one
SELECT * FROM payments WHERE id = $1;

-- name: GetPaymentByOrderID :one
SELECT * FROM payments WHERE order_id = $1 LIMIT 1;

-- name: GetPaymentByPaymentIntentID :one
SELECT * FROM payments WHERE stripe_payment_intent_id = $1 LIMIT 1;

-- name: UpdatePaymentStatus :one
UPDATE payments
SET status = $2,
    failure_reason = $3,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListPayments :many
SELECT * FROM payments
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;
