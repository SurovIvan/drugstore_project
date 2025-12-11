package repository

import "gorm.io/gorm"

type Repository struct {
	User           *UserRepository
	Product        *ProductRepository
	Order          *OrderRepository
	Stock          *StockRepository
	Prescription   *PrescriptionRepository
	PharmacyReview *PharmacyReviewRepository
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		User:           NewUserRepository(db),
		Product:        NewProductRepository(db),
		Order:          NewOrderRepository(db),
		Stock:          NewStockRepository(db),
		Prescription:   NewPrescriptionRepository(db),
		PharmacyReview: NewPharmacyReviewRepository(db),
	}
}
