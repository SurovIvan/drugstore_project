package models

import "time"

type Stock struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	PharmacyID uint      `gorm:"not null" json:"pharmacy_id"`
	ProductID  uint      `gorm:"not null" json:"product_id"`
	Price      float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Quantity   int       `gorm:"not null" json:"quantity"`
	LastUpdate time.Time `json:"last_update"`
}

type StockWithProduct struct {
	StockID              uint    `gorm:"column:stock_id"`
	PharmacyID           uint    `gorm:"column:pharmacy_id"`
	ProductID            uint    `gorm:"column:product_id"`
	Price                float64 `gorm:"column:price"`
	Quantity             int     `gorm:"column:quantity"`
	PrescriptionRequired bool    `gorm:"column:prescription_required"`
}

func (Stock) TableName() string {
	return "stock"
}
