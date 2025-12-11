package handler

import (
	"net/http"

	"github.com/SurovIvan/drustore_project/internal/dto"
	"github.com/SurovIvan/drustore_project/internal/service"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// CreateOrder godoc
// @Summary Оформление заказа (бронирование лекарств)
// @Tags customer
// @Accept json
// @Produce json
// @Param input body dto.CreateOrderRequest true "Данные заказа"
// @Success 201 {object} dto.OrderResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /customer/orders [post]
func (h *OrderHandler) CreateOrder(c *gin.Context) {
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

	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.orderService.CreateOrder(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

// GetPharmacyOrders godoc
// @Summary Список заказов аптеки оператора
// @Tags operator
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.OrderResponse
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /operator/orders [get]
func (h *OrderHandler) GetPharmacyOrders(c *gin.Context) {
	roleIDAny, _ := c.Get("role_id")
	roleID, _ := roleIDAny.(uint)
	if roleID != 2 { // operator
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	pharmacyIDAny, exists := c.Get("pharmacy_id")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "no pharmacy assigned"})
		return
	}
	pharmacyID := pharmacyIDAny.(uint)

	orders, err := h.orderService.GetPharmacyOrders(pharmacyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// ConfirmOrder godoc
// @Summary Подтверждение заказа (списание товара со склада)
// @Tags operator
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body dto.ChangeStatusRequest true "ID заказа"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /operator/orders/confirm [post]
func (h *OrderHandler) ConfirmOrder(c *gin.Context) {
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

	var req dto.ChangeStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.orderService.ConfirmOrder(req.OrderID, pharmacyID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// CompleteOrder godoc
// @Summary Завершение заказа (выдача клиенту)
// @Tags operator
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body dto.ChangeStatusRequest true "ID заказа"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /operator/orders/complete [post]
func (h *OrderHandler) CompleteOrder(c *gin.Context) {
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

	var req dto.ChangeStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.orderService.CompleteOrder(req.OrderID, pharmacyID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
