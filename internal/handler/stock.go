package handler

import (
	"net/http"
	"strconv"

	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/service"
	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	stockService *service.StockService
}

func NewStockHandler(s *service.StockService) *StockHandler {
	return &StockHandler{stockService: s}
}

// GetOperatorStock godoc
// @Summary Остатки товаров в аптеке оператора
// @Tags operator
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.StockResponse
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /operator/stock [get]
func (h *StockHandler) GetOperatorStock(c *gin.Context) {
	roleIDAny, _ := c.Get("role_id")
	roleID, _ := roleIDAny.(uint)
	if roleID != 2 {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	pharmacyIDAny, exists := c.Get("pharmacy_id")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "no pharmacy assigned"})
		return
	}
	pharmacyID, _ := pharmacyIDAny.(uint)

	stocks, err := h.stockService.GetByPharmacy(pharmacyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stocks)
}

// UpdateOperatorStock godoc
// @Summary Изменить цену/количество товара в аптеке оператора
// @Tags operator
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID записи склада"
// @Param input body dto.UpdateStockRequest true "Новые значения"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /operator/stock/{id} [patch]
func (h *StockHandler) UpdateOperatorStock(c *gin.Context) {
	roleIDAny, _ := c.Get("role_id")
	roleID, _ := roleIDAny.(uint)
	if roleID != 2 {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	pharmacyIDAny, exists := c.Get("pharmacy_id")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "no pharmacy assigned"})
		return
	}
	pharmacyID, _ := pharmacyIDAny.(uint)

	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid stock id"})
		return
	}
	stockID := uint(id64)

	var req dto.UpdateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.stockService.Update(pharmacyID, stockID, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// CreateOperatorStock godoc
// @Summary Добавить товар в аптеку оператора
// @Tags operator
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body dto.CreateStockRequest true "Новая запись склада"
// @Success 201 {object} dto.StockResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /operator/stock [post]
func (h *StockHandler) CreateOperatorStock(c *gin.Context) {
	roleIDAny, _ := c.Get("role_id")
	roleID, _ := roleIDAny.(uint)
	if roleID != 2 {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	pharmacyIDAny, exists := c.Get("pharmacy_id")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "no pharmacy assigned"})
		return
	}
	pharmacyID, _ := pharmacyIDAny.(uint)

	var req dto.CreateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.stockService.Create(pharmacyID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}
