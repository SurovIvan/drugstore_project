package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	FullName     string    `gorm:"not null" json:"full_name"`
	Phone        string    `json:"phone"`
	RoleID       uint      `gorm:"not null" json:"role_id"`
	PharmacyID   *uint     `json:"pharmacy_id"`
	CreatedAt    time.Time `json:"created_at"`
}
