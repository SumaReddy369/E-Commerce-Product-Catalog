package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateProductRequest_Validation(t *testing.T) {
	req := CreateProductRequest{
		Title:  "Test Product",
		Price:  99.99,
		Currency: "USD",
	}
	assert.NotEmpty(t, req.Title)
	assert.Greater(t, req.Price, 0.0)
}

func TestProductListParams_Defaults(t *testing.T) {
	params := ProductListParams{}
	assert.Equal(t, 0, params.Page)
	assert.Equal(t, 0, params.Limit)
}

func TestSearchParams(t *testing.T) {
	catID := uuid.New().String()
	params := SearchParams{
		Query:    "iphone",
		Category: catID,
		Page:     1,
		Limit:    20,
	}
	assert.Equal(t, "iphone", params.Query)
	assert.Equal(t, 1, params.Page)
}
