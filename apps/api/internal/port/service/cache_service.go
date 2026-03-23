package service

import (
	"context"
	"time"
)

// CacheService defines the contract for key-value caching.
type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}
