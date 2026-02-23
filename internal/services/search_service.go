package services

import (
	"context"
	"fmt"

	"ebay-product-catalog-api/internal/models"
	"ebay-product-catalog-api/internal/repository/postgres"
)

type SearchService struct {
	productRepo *postgres.ProductRepository
	cache       CacheService
}

func NewSearchService(productRepo *postgres.ProductRepository, cache CacheService) *SearchService {
	return &SearchService{productRepo: productRepo, cache: cache}
}

func (s *SearchService) Search(ctx context.Context, params models.SearchParams) ([]*models.Product, int, error) {
	cacheKey := fmt.Sprintf("search:%s:%s:%v:%v:%d:%d:%s:%s",
		params.Query, params.Category, params.PriceMin, params.PriceMax,
		params.Page, params.Limit, params.Sort, params.Order)
	var cached struct {
		Products []*models.Product
		Total    int
	}
	if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
		return cached.Products, cached.Total, nil
	}

	products, total, err := s.productRepo.Search(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	_ = s.cache.Set(ctx, cacheKey, struct {
		Products []*models.Product
		Total    int
	}{products, total}, nil)
	return products, total, nil
}
