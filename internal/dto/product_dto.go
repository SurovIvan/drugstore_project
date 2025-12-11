package dto

type ProductSearchRequest struct {
	Name     string `form:"name"`
	Category string `form:"category"`
}

type ProductResponse struct {
	ID          uint                `json:"id"`
	Name        string              `json:"name"`
	INN         string              `json:"inn"`
	CategoryID  uint                `json:"category_id"`
	AvailableIn []PharmacyStockInfo `json:"available_in"`
}

type PharmacyStockInfo struct {
	StockID      uint     `json:"stock_id"`
	PharmacyID   uint     `json:"pharmacy_id"`
	PharmacyName string   `json:"pharmacy_name"`
	Address      string   `json:"address"`
	Price        float64  `json:"price"`
	Quantity     int      `json:"quantity"`
	AvgRating    *float64 `json:"avg_rating,omitempty"`
	ReviewsCount int      `json:"reviews_count"`
}
