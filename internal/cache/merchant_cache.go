package cache

import (
	"context"
	"encoding/json"
	"time"

	"payment-gateway-api-optimization-poc/internal/domain"

	"github.com/redis/go-redis/v9"
)

type MerchantCache struct {
	redis *redis.Client
	ttl   time.Duration
}

func NewMerchantCache(redis *redis.Client, ttl time.Duration) *MerchantCache {
	return &MerchantCache{redis: redis, ttl: ttl}
}

func (c *MerchantCache) GetByClientID(ctx context.Context, clientID string) (*domain.Merchant, bool, error) {
	value, err := c.redis.Get(ctx, merchantKey(clientID)).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	merchant := &domain.Merchant{}
	if err := json.Unmarshal([]byte(value), merchant); err != nil {
		return nil, false, err
	}
	return merchant, true, nil
}

func (c *MerchantCache) SetByClientID(ctx context.Context, merchant domain.Merchant) error {
	payload, err := json.Marshal(merchant)
	if err != nil {
		return err
	}
	return c.redis.Set(ctx, merchantKey(merchant.ClientID), payload, c.ttl).Err()
}

func (c *MerchantCache) IsClientNotFound(ctx context.Context, clientID string) (bool, error) {
	exists, err := c.redis.Exists(ctx, merchantNotFoundKey(clientID)).Result()
	return exists > 0, err
}

func (c *MerchantCache) SetClientNotFound(ctx context.Context, clientID string) error {
	return c.redis.Set(ctx, merchantNotFoundKey(clientID), "1", time.Minute).Err()
}

func merchantKey(clientID string) string {
	return "merchant:client:" + clientID
}

func merchantNotFoundKey(clientID string) string {
	return "merchant:client:notfound:" + clientID
}
