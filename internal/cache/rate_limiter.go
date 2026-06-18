package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	redis *redis.Client
}

func NewRateLimiter(redis *redis.Client) *RateLimiter {
	return &RateLimiter{redis: redis}
}

type RateLimitResult struct {
	Allowed    bool
	Count      int64
	RetryAfter time.Duration
}

var rateLimitScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
	redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
local ttl = redis.call("PTTL", KEYS[1])
return {current, ttl}
`)

func (l *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (RateLimitResult, error) {
	values, err := rateLimitScript.Run(ctx, l.redis, []string{"rate:" + key}, window.Milliseconds()).Result()
	if err != nil {
		return RateLimitResult{}, err
	}
	result, ok := values.([]interface{})
	if !ok || len(result) != 2 {
		return RateLimitResult{}, fmt.Errorf("unexpected rate limiter response")
	}
	count, ok := result[0].(int64)
	if !ok {
		return RateLimitResult{}, fmt.Errorf("unexpected rate limiter count")
	}
	ttlMillis, ok := result[1].(int64)
	if !ok {
		return RateLimitResult{}, fmt.Errorf("unexpected rate limiter ttl")
	}
	return RateLimitResult{
		Allowed:    count <= int64(limit),
		Count:      count,
		RetryAfter: time.Duration(ttlMillis) * time.Millisecond,
	}, nil
}
