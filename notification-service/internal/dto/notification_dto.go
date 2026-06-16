package dto

type CreateNotificationRequest struct {
	UserID  int64  `json:"user_id,omitempty"`
	OrderID int64  `json:"order_id" binding:"required"`
	Type    string `json:"type" binding:"required"`
	Title   string `json:"title" binding:"required"`
	Message string `json:"message" binding:"required"`
	Status  string `json:"status,omitempty"`
}

type NotificationResponse struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	OrderID   int64  `json:"order_id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
