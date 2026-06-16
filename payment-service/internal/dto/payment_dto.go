package dto

type CreatePaymentRequest struct {
	OrderID         int64  `json:"order_id" binding:"required,gt=0"`
	UserID          int64  `json:"user_id" binding:"required,gt=0"`
	Amount          string `json:"amount" binding:"required,regexp=^\\d+(\\.\\d{1,2})?$"`
	Currency        string `json:"currency" binding:"required"`
	PaymentMethodID string `json:"payment_method_id,omitempty"`
}

type PaymentResponse struct {
	ID                    int64  `json:"id"`
	OrderID               int64  `json:"order_id"`
	UserID                int64  `json:"user_id"`
	Amount                string `json:"amount"`
	Currency              string `json:"currency"`
	StripePaymentIntentID string `json:"stripe_payment_intent_id"`
	Status                string `json:"status"`
	FailureReason         string `json:"failure_reason,omitempty"`
	ClientSecret          string `json:"client_secret,omitempty"`
	CreatedAt             string `json:"created_at"`
	UpdatedAt             string `json:"updated_at"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
