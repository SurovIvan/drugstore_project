// internal/handler/product.go
package handler

import (
	"github.com/SurovIvan/drustore_project/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

// SearchProducts godoc
// @Summary Поиск лекарств по названию и категории
// @Tags customer
// @Produce json
// @Param name query string false "Название препарата (частичное совпадение)"
// @Param category query string false "Название категории (частичное совпадение)"
// @Success 200 {array} dto.ProductResponse
// @Failure 500 {object} map[string]string
// @Router /customer/products [get]
func (h *ProductHandler) Search(c *gin.Context) {
	name := c.DefaultQuery("name", "")
	category := c.DefaultQuery("category", "")

	products, err := h.productService.Search(name, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, products)
}
