package service

import (
	"errors"
	"time"

	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/models"
	"github.com/SurovIvan/drustore_project/internal/repository"
)

type PharmacyReviewService struct {
	reviews *repository.PharmacyReviewRepository
}

func NewPharmacyReviewService(reviews *repository.PharmacyReviewRepository) *PharmacyReviewService {
	return &PharmacyReviewService{reviews: reviews}
}

func (s *PharmacyReviewService) Create(userID, pharmacyID uint, req dto.CreatePharmacyReviewRequest) (*dto.PharmacyReviewResponse, error) {
	ok, err := s.reviews.HasCompletedOrderInPharmacy(userID, pharmacyID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("you can review only pharmacies where you completed an order")
	}

	review := &models.PharmacyReview{
		UserID:     userID,
		PharmacyID: pharmacyID,
		Rating:     req.Rating,
		Comment:    req.Comment,
		CreatedAt:  time.Now(),
	}

	if err := s.reviews.Create(review); err != nil {
		return nil, err
	}

	return &dto.PharmacyReviewResponse{
		ID:         review.ID,
		UserID:     review.UserID,
		PharmacyID: review.PharmacyID,
		Rating:     review.Rating,
		Comment:    review.Comment,
		CreatedAt:  review.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *PharmacyReviewService) GetByPharmacy(pharmacyID uint) ([]dto.PharmacyReviewResponse, error) {
	reviews, err := s.reviews.GetByPharmacy(pharmacyID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.PharmacyReviewResponse, 0, len(reviews))
	for _, r := range reviews {
		result = append(result, dto.PharmacyReviewResponse{
			ID:         r.ID,
			UserID:     r.UserID,
			PharmacyID: r.PharmacyID,
			Rating:     r.Rating,
			Comment:    r.Comment,
			CreatedAt:  r.CreatedAt.Format(time.RFC3339),
		})
	}
	return result, nil
}
