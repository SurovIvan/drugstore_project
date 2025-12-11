package repository

import (
	"time"

	"github.com/SurovIvan/drustore_project/internal/models"
	"gorm.io/gorm"
)

type PrescriptionRepository struct {
	db *gorm.DB
}

func NewPrescriptionRepository(db *gorm.DB) *PrescriptionRepository {
	return &PrescriptionRepository{db: db}
}

// проверяем есть ли у пользователя действующий рецепт на продукт
func (r *PrescriptionRepository) HasValidPrescription(userID, productID uint) (bool, error) {
	var count int64
	err := r.db.
		Model(&models.Prescription{}).
		Where("user_id = ? AND product_id = ? AND is_used = false AND expiry_date >= ?", userID, productID, time.Now()).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *PrescriptionRepository) Create(p *models.Prescription) error {
	return r.db.Create(p).Error
}

func (r *PrescriptionRepository) GetByUser(userID uint) ([]models.Prescription, error) {
	var list []models.Prescription
	err := r.db.
		Where("user_id = ?", userID).
		Order("issue_date DESC").
		Find(&list).Error
	return list, err
}
