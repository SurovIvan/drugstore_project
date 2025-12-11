package models

import "time"

type OrderStatus string

const (
	OrderStatusCreated   OrderStatus = "created"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusCompleted OrderStatus = "completed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID          uint        `gorm:"primaryKey" json:"id"`
	UserID      uint        `gorm:"not null" json:"user_id"`
	PharmacyID  uint        `gorm:"not null" json:"pharmacy_id"`
	Status      OrderStatus `gorm:"type:VARCHAR(20);not null" json:"status"`
	TotalAmount float64     `gorm:"type:decimal(12,2);not null" json:"total_amount"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Items       []OrderItem `gorm:"foreignKey:OrderID" json:"items"` //один заказ - много позиций
}

type OrderItem struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	OrderID      uint    `gorm:"not null" json:"order_id"`
	StockID      uint    `gorm:"not null" json:"stock_id"`
	Quantity     int     `gorm:"not null" json:"quantity"`
	PriceAtOrder float64 `gorm:"type:decimal(10,2);not null" json:"price_at_order"`
}
