package dto

type CreateOrderItemRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int32 `json:"quantity"`
}
type CreateOrderRequest struct {
	UserID int64                    `json:"-"`
	Items  []CreateOrderItemRequest `json:"items"`
}
type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
