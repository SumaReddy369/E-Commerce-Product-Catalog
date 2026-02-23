package services

import (
	"context"
	"fmt"

	"ebay-product-catalog-api/internal/models"
	"ebay-product-catalog-api/internal/repository/postgres"

	"github.com/google/uuid"
)

type ProductService struct {
	repo  *postgres.ProductRepository
	cache CacheService
}

type CacheService interface {
	Get(ctx context.Context, key string, dest interface{}) error
	Set(ctx context.Context, key string, value interface{}, ttl interface{}) error
	Delete(ctx context.Context, keys ...string) error
}

func NewProductService(repo *postgres.ProductRepository, cache CacheService) *ProductService {
	return &ProductService{repo: repo, cache: cache}
}

func (s *ProductService) Create(ctx context.Context, userID uuid.UUID, req models.CreateProductRequest) (*models.Product, error) {
	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}
	quantity := req.Quantity
	if quantity < 1 {
		quantity = 1
	}
	product := &models.Product{
		UserID:      userID,
		CategoryID:  req.CategoryID,
		Title:       req.Title,
		Description: req.Description,
		Price:       req.Price,
		Currency:    currency,
		Condition:   req.Condition,
		Quantity:    quantity,
		ImageURL:    req.ImageURL,
		Status:      "active",
	}
	if err := s.repo.Create(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) GetByID(ctx context.Context, id uuid.UUID, incrementViews bool) (*models.Product, error) {
	cacheKey := "product:" + id.String()
	if !incrementViews {
		var product models.Product
		if err := s.cache.Get(ctx, cacheKey, &product); err == nil {
			return &product, nil
		}
	}

	productPtr, err := s.repo.GetByID(ctx, id)
	if err != nil || productPtr == nil {
		return nil, err
	}
	if incrementViews {
		_ = s.repo.IncrementViews(ctx, id)
		productPtr.Views++
		s.cache.Delete(ctx, cacheKey)
	} else {
		_ = s.cache.Set(ctx, cacheKey, productPtr, nil)
	}
	return productPtr, nil
}

func (s *ProductService) List(ctx context.Context, params models.ProductListParams) ([]*models.Product, int, error) {
	cacheKey := fmt.Sprintf("products:list:%d:%d:%s:%s:%s:%s", params.Page, params.Limit, params.Sort, params.Order, params.Category, params.Status)
	var cached struct {
		Products []*models.Product
		Total    int
	}
	if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
		return cached.Products, cached.Total, nil
	}

	products, total, err := s.repo.List(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	_ = s.cache.Set(ctx, cacheKey, struct {
		Products []*models.Product
		Total    int
	}{products, total}, nil)
	return products, total, nil
}

func (s *ProductService) Update(ctx context.Context, id uuid.UUID, userID uuid.UUID, req models.UpdateProductRequest) (*models.Product, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil || product == nil {
		return nil, err
	}
	if product.UserID != userID {
		return nil, fmt.Errorf("unauthorized: not product owner")
	}

	if req.Title != nil {
		product.Title = *req.Title
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.Currency != nil {
		product.Currency = *req.Currency
	}
	if req.Condition != nil {
		product.Condition = *req.Condition
	}
	if req.Quantity != nil {
		product.Quantity = *req.Quantity
	}
	if req.ImageURL != nil {
		product.ImageURL = *req.ImageURL
	}
	if req.Status != nil {
		product.Status = *req.Status
	}
	if req.CategoryID != nil {
		product.CategoryID = req.CategoryID
	}

	if err := s.repo.Update(ctx, product); err != nil {
		return nil, err
	}
	s.cache.Delete(ctx, "product:"+id.String())
	return product, nil
}

func (s *ProductService) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil || product == nil {
		return err
	}
	if product.UserID != userID {
		return fmt.Errorf("unauthorized: not product owner")
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.cache.Delete(ctx, "product:"+id.String())
	return nil
}
