package handler

import (
	"net/http"
	"strconv"

	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/service"
	"github.com/gin-gonic/gin"
)

type PharmacyReviewHandler struct {
	reviewService *service.PharmacyReviewService
}

func NewPharmacyReviewHandler(s *service.PharmacyReviewService) *PharmacyReviewHandler {
	return &PharmacyReviewHandler{reviewService: s}
}

// CreatePharmacyReview godoc
// @Summary Оставить отзыв на аптеку
// @Tags customer
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param pharmacy_id path int true "ID аптеки"
// @Param input body dto.CreatePharmacyReviewRequest true "Отзыв"
// @Success 201 {object} dto.PharmacyReviewResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /customer/pharmacies/{pharmacy_id}/reviews [post]
func (h *PharmacyReviewHandler) CreatePharmacyReview(c *gin.Context) {
	userIDAny, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID, ok := userIDAny.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
		return
	}

	phIDStr := c.Param("pharmacy_id")
	phID64, err := strconv.ParseUint(phIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pharmacy id"})
		return
	}
	pharmacyID := uint(phID64)

	var req dto.CreatePharmacyReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.reviewService.Create(userID, pharmacyID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetPharmacyReviews godoc
// @Summary Список отзывов на аптеку
// @Tags customer
// @Produce json
// @Param pharmacy_id path int true "ID аптеки"
// @Success 200 {array} dto.PharmacyReviewResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /customer/pharmacies/{pharmacy_id}/reviews [get]
func (h *PharmacyReviewHandler) GetPharmacyReviews(c *gin.Context) {
	phIDStr := c.Param("pharmacy_id")
	phID64, err := strconv.ParseUint(phIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pharmacy id"})
		return
	}
	pharmacyID := uint(phID64)

	reviews, err := h.reviewService.GetByPharmacy(pharmacyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reviews)
}
