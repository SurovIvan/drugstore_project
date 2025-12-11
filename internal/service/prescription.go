package service

import (
	"time"

	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/models"
	"github.com/SurovIvan/drustore_project/internal/repository"
)

type PrescriptionService struct {
	repo *repository.PrescriptionRepository
}

func NewPrescriptionService(repo *repository.PrescriptionRepository) *PrescriptionService {
	return &PrescriptionService{repo: repo}
}

func (s *PrescriptionService) Create(userID uint, req dto.CreatePrescriptionRequest) (*dto.PrescriptionResponse, error) {
	issue, err := time.Parse("2006-01-02", req.IssueDate)
	if err != nil {
		return nil, err
	}
	expiry, err := time.Parse("2006-01-02", req.ExpiryDate)
	if err != nil {
		return nil, err
	}

	p := &models.Prescription{
		UserID:     userID,
		ProductID:  req.ProductID,
		DoctorName: req.DoctorName,
		IssueDate:  issue,
		ExpiryDate: expiry,
		IsUsed:     false,
	}

	if err := s.repo.Create(p); err != nil {
		return nil, err
	}

	return &dto.PrescriptionResponse{
		ID:         p.ID,
		UserID:     p.UserID,
		ProductID:  p.ProductID,
		DoctorName: p.DoctorName,
		IssueDate:  p.IssueDate.Format("2006-01-02"),
		ExpiryDate: p.ExpiryDate.Format("2006-01-02"),
		IsUsed:     p.IsUsed,
	}, nil
}

func (s *PrescriptionService) GetUserPrescriptions(userID uint) ([]dto.PrescriptionResponse, error) {
	list, err := s.repo.GetByUser(userID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.PrescriptionResponse, 0, len(list))
	for _, p := range list {
		result = append(result, dto.PrescriptionResponse{
			ID:         p.ID,
			UserID:     p.UserID,
			ProductID:  p.ProductID,
			DoctorName: p.DoctorName,
			IssueDate:  p.IssueDate.Format("2006-01-02"),
			ExpiryDate: p.ExpiryDate.Format("2006-01-02"),
			IsUsed:     p.IsUsed,
		})
	}
	return result, nil
}
