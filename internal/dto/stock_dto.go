package dto

type StockResponse struct {
	ID         uint    `json:"id"`
	PharmacyID uint    `json:"pharmacy_id"`
	ProductID  uint    `json:"product_id"`
	Price      float64 `json:"price"`
	Quantity   int     `json:"quantity"`
}

type UpdateStockRequest struct {
	Price    *float64 `json:"price,omitempty"`
	Quantity *int     `json:"quantity,omitempty"`
}

type CreateStockRequest struct {
	ProductID uint    `json:"product_id" binding:"required"`
	Price     float64 `json:"price" binding:"required,gt=0"`
	Quantity  int     `json:"quantity" binding:"required,min=0"`
}
