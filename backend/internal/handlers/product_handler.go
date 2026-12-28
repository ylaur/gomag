package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ylaur/goMAG/backend/internal/repositories"
)

type ProductHandler struct {
	products *repositories.ProductRepository
}

func NewProductHandler(products *repositories.ProductRepository) *ProductHandler {
	return &ProductHandler{products: products}
}

// GET /api/products/latest
func (h *ProductHandler) Latest(c *gin.Context) {
	products, err := h.products.Latest(8)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": products})
}
