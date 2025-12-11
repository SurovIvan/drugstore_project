package repository

import (
	"github.com/SurovIvan/drustore_project/internal/models"
	"gorm.io/gorm"
)

type PharmacyReviewRepository struct {
	db *gorm.DB
}

func NewPharmacyReviewRepository(db *gorm.DB) *PharmacyReviewRepository {
	return &PharmacyReviewRepository{db: db}
}

func (r *PharmacyReviewRepository) Create(review *models.PharmacyReview) error {
	return r.db.Create(review).Error
}

func (r *PharmacyReviewRepository) HasCompletedOrderInPharmacy(userID, pharmacyID uint) (bool, error) {
	var count int64
	err := r.db.
		Table("orders").
		Where("user_id = ? AND pharmacy_id = ? AND status = ?", userID, pharmacyID, "completed").
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *PharmacyReviewRepository) GetByPharmacy(pharmacyID uint) ([]models.PharmacyReview, error) {
	var reviews []models.PharmacyReview
	err := r.db.
		Where("pharmacy_id = ?", pharmacyID).
		Order("created_at DESC").
		Find(&reviews).Error
	return reviews, err
}
