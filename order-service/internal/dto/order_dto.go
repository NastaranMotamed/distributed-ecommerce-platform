package dto

type CreateOrderItemRequest struct {
	ProductName string `json:"product_name" binding:"required"`
	Quantity    int32  `json:"quantity" binding:"required,min=1"`
	Price       string `json:"price" binding:"required"`
}

type CreateOrderRequest struct {
	UserID int64                    `json:"user_id"`
	Items  []CreateOrderItemRequest `json:"items" binding:"required,min=1"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
