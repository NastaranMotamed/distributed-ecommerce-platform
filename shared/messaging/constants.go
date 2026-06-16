package messaging

// Exchange defines the RabbitMQ topic exchange name for all services.
const Exchange = "ecommerce"

// Routing keys for domain events.
const (
	OrderCreatedRoutingKey     = "order.created"
	PaymentCompletedRoutingKey = "payment.completed"
	PaymentFailedRoutingKey    = "payment.failed"
)

// Queue names for each service.
const (
	// Payment service queues.
	PaymentOrderCreatedQueue = "payment_order_created"

	// Order service queues.
	OrderPaymentCompletedQueue = "order_payment_completed"
	OrderPaymentFailedQueue    = "order_payment_failed"

	// Notification service queues.
	NotificationOrderCreatedQueue     = "notification_order_created"
	NotificationPaymentCompletedQueue = "notification_payment_completed"
	NotificationPaymentFailedQueue    = "notification_payment_failed"
)
