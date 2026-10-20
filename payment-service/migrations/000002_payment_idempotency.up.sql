-- Fails safely if legacy duplicate payments exist; never deletes existing work.
CREATE UNIQUE INDEX payments_order_id_unique ON payments(order_id);
CREATE UNIQUE INDEX payments_intent_id_unique ON payments(stripe_payment_intent_id);
CREATE TABLE payment_attempts (
 order_id BIGINT PRIMARY KEY,
 user_id BIGINT NOT NULL,
 amount_minor BIGINT NOT NULL CHECK (amount_minor > 0 AND amount_minor <= 99999999),
 currency TEXT NOT NULL,
 idempotency_key TEXT NOT NULL UNIQUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
