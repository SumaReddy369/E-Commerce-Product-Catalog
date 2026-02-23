package cache

import (
	"context"
	"time"
)

// CacheAdapter adapts RedisCache to the CacheService interface used by services
type CacheAdapter struct {
	*RedisCache
}

func (a *CacheAdapter) Set(ctx context.Context, key string, value interface{}, ttl interface{}) error {
	d := a.ttl
	if ttl != nil {
		if td, ok := ttl.(time.Duration); ok {
			d = td
		}
	}
	return a.RedisCache.Set(ctx, key, value, d)
}
