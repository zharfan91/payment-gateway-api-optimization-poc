package cache

import (
	"context"
	"encoding/json"
	"time"

	"payment-gateway-api-optimization-poc/internal/dto"

	"github.com/redis/go-redis/v9"
)

type StatusCache struct {
	redis *redis.Client
	ttl   time.Duration
}

func NewStatusCache(redis *redis.Client, ttl time.Duration) *StatusCache {
	return &StatusCache{redis: redis, ttl: ttl}
}

func (c *StatusCache) Get(ctx context.Context, merchantID, billNumber string) (*dto.CheckStatusResponse, bool, error) {
	value, err := c.redis.Get(ctx, statusKey(merchantID, billNumber)).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	response := &dto.CheckStatusResponse{}
	if err := json.Unmarshal([]byte(value), response); err != nil {
		return nil, false, err
	}
	return response, true, nil
}

func (c *StatusCache) Set(ctx context.Context, merchantID, billNumber string, response dto.CheckStatusResponse) error {
	payload, err := json.Marshal(response)
	if err != nil {
		return err
	}
	return c.redis.Set(ctx, statusKey(merchantID, billNumber), payload, c.ttl).Err()
}

func statusKey(merchantID, billNumber string) string {
	return "status:" + merchantID + ":" + billNumber
}
