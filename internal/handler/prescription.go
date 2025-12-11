package handler

import (
	"net/http"

	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/service"
	"github.com/gin-gonic/gin"
)

type PrescriptionHandler struct {
	service *service.PrescriptionService
}

func NewPrescriptionHandler(s *service.PrescriptionService) *PrescriptionHandler {
	return &PrescriptionHandler{service: s}
}

// CreatePrescription godoc
// @Summary Загрузить рецепт
// @Tags customer
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body dto.CreatePrescriptionRequest true "Рецепт"
// @Success 201 {object} dto.PrescriptionResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /customer/prescriptions [post]
func (h *PrescriptionHandler) CreatePrescription(c *gin.Context) {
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

	var req dto.CreatePrescriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Create(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// GetUserPrescriptions godoc
// @Summary Список рецептов текущего пользователя
// @Tags customer
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.PrescriptionResponse
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /customer/prescriptions [get]
func (h *PrescriptionHandler) GetUserPrescriptions(c *gin.Context) {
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

	list, err := h.service.GetUserPrescriptions(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, list)
}
