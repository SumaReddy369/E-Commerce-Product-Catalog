package models

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	CategoryID  *uuid.UUID `json:"category_id,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Price       float64    `json:"price"`
	Currency    string     `json:"currency"`
	Condition   string     `json:"condition"`
	Quantity    int        `json:"quantity"`
	ImageURL    string     `json:"image_url"`
	Status      string     `json:"status"`
	Views       int        `json:"views"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ProductImage struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
	ImageURL  string    `json:"image_url"`
	IsPrimary bool      `json:"is_primary"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateProductRequest struct {
	CategoryID *uuid.UUID `json:"category_id"`
	Title      string     `json:"title" binding:"required"`
	Description string    `json:"description"`
	Price      float64   `json:"price" binding:"required,gt=0"`
	Currency   string    `json:"currency"`
	Condition  string    `json:"condition"`
	Quantity   int       `json:"quantity"`
	ImageURL   string    `json:"image_url"`
}

type UpdateProductRequest struct {
	CategoryID  *uuid.UUID `json:"category_id"`
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Price       *float64   `json:"price"`
	Currency    *string    `json:"currency"`
	Condition   *string    `json:"condition"`
	Quantity    *int       `json:"quantity"`
	ImageURL    *string    `json:"image_url"`
	Status      *string    `json:"status"`
}

type ProductListParams struct {
	Page     int    `form:"page"`
	Limit    int    `form:"limit"`
	Sort     string `form:"sort"`
	Order    string `form:"order"`
	Category string `form:"category"`
	Status   string `form:"status"`
}

type SearchParams struct {
	Query     string  `form:"q"`
	Category  string  `form:"category"`
	PriceMin  *float64 `form:"price_min"`
	PriceMax  *float64 `form:"price_max"`
	Sort      string  `form:"sort"`
	Order     string  `form:"order"`
	Page      int     `form:"page"`
	Limit     int     `form:"limit"`
}
