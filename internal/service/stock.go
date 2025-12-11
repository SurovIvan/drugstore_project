package service

import (
	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/models"
	"github.com/SurovIvan/drustore_project/internal/repository"
)

type StockService struct {
	stocks *repository.StockRepository
}

func NewStockService(stocks *repository.StockRepository) *StockService {
	return &StockService{stocks: stocks}
}

func (s *StockService) GetByPharmacy(pharmacyID uint) ([]dto.StockResponse, error) {
	rows, err := s.stocks.GetByPharmacy(pharmacyID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.StockResponse, 0, len(rows))
	for _, st := range rows {
		result = append(result, dto.StockResponse{
			ID:         st.ID,
			PharmacyID: st.PharmacyID,
			ProductID:  st.ProductID,
			Price:      st.Price,
			Quantity:   st.Quantity,
		})
	}
	return result, nil
}

func (s *StockService) Update(pharmacyID, stockID uint, req dto.UpdateStockRequest) error {
	return s.stocks.UpdateFields(stockID, pharmacyID, req.Price, req.Quantity)
}

func (s *StockService) Create(pharmacyID uint, req dto.CreateStockRequest) (*dto.StockResponse, error) {
	st := &models.Stock{
		ProductID: req.ProductID,
		Price:     req.Price,
		Quantity:  req.Quantity,
	}
	if err := s.stocks.CreateForPharmacy(pharmacyID, st); err != nil {
		return nil, err
	}

	return &dto.StockResponse{
		ID:         st.ID,
		PharmacyID: st.PharmacyID,
		ProductID:  st.ProductID,
		Price:      st.Price,
		Quantity:   st.Quantity,
	}, nil
}
