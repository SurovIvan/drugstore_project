package models

import "time"

type Prescription struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null" json:"user_id"`
	ProductID  uint      `gorm:"not null" json:"product_id"`
	DoctorName string    `gorm:"not null" json:"doctor_name"`
	IssueDate  time.Time `gorm:"type:date;not null" json:"issue_date"`
	ExpiryDate time.Time `gorm:"type:date;not null" json:"expiry_date"`
	IsUsed     bool      `gorm:"not null;default:false" json:"is_used"`
}
