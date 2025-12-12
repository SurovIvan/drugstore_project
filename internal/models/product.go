package models

type Product struct {
	ID                   uint     `gorm:"primaryKey" json:"id"`
	Name                 string   `gorm:"not null" json:"name"`
	Inn                  string   `json:"inn"`
	Manufacturer         string   `json:"manufacturer"`
	CategoryID           uint     `gorm:"not null" json:"category_id"`
	Category             Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"` // Связь
	Form                 string   `json:"form"`
	Dosage               string   `json:"dosage"`
	PrescriptionRequired bool     `gorm:"default:false" json:"prescription_required"`
}

type Category struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"unique;not null" json:"name"`
	Description string `json:"description"`
}
