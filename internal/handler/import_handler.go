package handler

import (
	"net/http"

	"github.com/SurovIvan/drustore_project/internal/service"
	"github.com/gin-gonic/gin"
)

type ImportHandler struct {
	importService *service.ImportService
}

func NewImportHandler(importService *service.ImportService) *ImportHandler {
	return &ImportHandler{importService: importService}
}

// ImportProducts godoc
// @Summary Импорт товаров из CSV
// @Tags operator
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "CSV файл с товарами (разделитель ';')"
// @Success 200 {object} dto.ImportResponse
// @Failure 400 {object} map[string]string
// @Security BearerAuth
// @Router /operator/import/products [post]
func (h *ImportHandler) ImportProducts(c *gin.Context) {
	roleIDAny, _ := c.Get("role_id")
	if roleIDAny.(uint) != 2 {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer file.Close()

	resp, err := h.importService.ImportProductsFromCSV(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
