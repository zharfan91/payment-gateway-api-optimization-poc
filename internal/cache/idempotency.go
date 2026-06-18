package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type IdempotencyStore struct {
	redis *redis.Client
	ttl   time.Duration
}

func NewIdempotencyStore(redis *redis.Client, ttl time.Duration) *IdempotencyStore {
	return &IdempotencyStore{redis: redis, ttl: ttl}
}

func (s *IdempotencyStore) Acquire(ctx context.Context, key string) (bool, error) {
	return s.redis.SetNX(ctx, "idempotency:"+key, "1", s.ttl).Result()
}

func (s *IdempotencyStore) Release(ctx context.Context, key string) error {
	return s.redis.Del(ctx, "idempotency:"+key).Err()
}
