package events

type OrderCreatedEvent struct {
	OrderID int64  `json:"order_id"`
	UserID  int64  `json:"user_id"`
	Amount  string `json:"amount"`
}

type PaymentCompletedEvent struct {
	OrderID int64 `json:"order_id"`
	UserID  int64 `json:"user_id,omitempty"`
}

type PaymentFailedEvent struct {
	OrderID int64  `json:"order_id"`
	UserID  int64  `json:"user_id,omitempty"`
	Reason  string `json:"reason"`
}