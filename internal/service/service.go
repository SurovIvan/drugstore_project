package service

import "github.com/SurovIvan/drustore_project/internal/repository"

type Service struct {
	AuthService           *AuthService
	ProductService        *ProductService
	OrderService          *OrderService
	PharmacyReviewService *PharmacyReviewService
	StockService          *StockService
	PrescriptionService   *PrescriptionService
	ImportService         *ImportService
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		AuthService:           NewAuthService(repos.User),
		ProductService:        NewProductService(repos.Product),
		OrderService:          NewOrderService(repos.Order, repos.Stock, repos.Prescription),
		PharmacyReviewService: NewPharmacyReviewService(repos.PharmacyReview),
		StockService:          NewStockService(repos.Stock),
		PrescriptionService:   NewPrescriptionService(repos.Prescription),
		ImportService:         NewImportService(repos.Product),
	}
}
