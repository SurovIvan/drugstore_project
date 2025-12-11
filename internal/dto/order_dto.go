package dto

type OrderItemRequest struct {
	StockID  uint `json:"stock_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"required,min=1"`
}

type CreateOrderRequest struct {
	PharmacyID uint               `json:"pharmacy_id" binding:"required"`
	Items      []OrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

type OrderItemResponse struct {
	ID           uint    `json:"id"`
	StockID      uint    `json:"stock_id"`
	Quantity     int     `json:"quantity"`
	PriceAtOrder float64 `json:"price_at_order"`
}

type OrderResponse struct {
	ID          uint                `json:"id"`
	UserID      uint                `json:"user_id"`
	PharmacyID  uint                `json:"pharmacy_id"`
	Status      string              `json:"status"`
	TotalAmount float64             `json:"total_amount"`
	CreatedAt   string              `json:"created_at"`
	Items       []OrderItemResponse `json:"items"`
}

type ChangeStatusRequest struct {
	OrderID uint `json:"order_id" binding:"required"`
}
