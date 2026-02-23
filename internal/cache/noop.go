package cache

import "context"

// NoopCache implements CacheService but does nothing - for when Redis is unavailable
type NoopCache struct{}

func (n *NoopCache) Get(ctx context.Context, key string, dest interface{}) error {
	return ErrCacheMiss
}

func (n *NoopCache) Set(ctx context.Context, key string, value interface{}, ttl interface{}) error {
	return nil
}

func (n *NoopCache) Delete(ctx context.Context, keys ...string) error {
	return nil
}
