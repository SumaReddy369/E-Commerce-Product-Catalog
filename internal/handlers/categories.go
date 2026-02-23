package handlers

import (
	"net/http"
	"strconv"

	"ebay-product-catalog-api/internal/repository/postgres"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CategoryHandler struct {
	categoryRepo *postgres.CategoryRepository
}

func NewCategoryHandler(categoryRepo *postgres.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{categoryRepo: categoryRepo}
}

func (h *CategoryHandler) List(c *gin.Context) {
	categories, err := h.categoryRepo.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, categories)
}

func (h *CategoryHandler) GetProductsByCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
		return
	}

	page := 1
	limit := 20
	if p := c.Query("page"); p != "" {
		if pi, err := parseInt(p); err == nil && pi > 0 {
			page = pi
		}
	}
	if l := c.Query("limit"); l != "" {
		if li, err := parseInt(l); err == nil && li > 0 && li <= 100 {
			limit = li
		}
	}

	products, total, err := h.categoryRepo.GetProductsByCategory(c.Request.Context(), id, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"total":    total,
		"page":     page,
		"limit":    limit,
	})
}

func parseInt(s string) (int, error) {
	return strconv.Atoi(s)
}
