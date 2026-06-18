package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type BruteForceProtector struct {
	redis           *redis.Client
	maxFailures     int
	lockoutDuration time.Duration
}

func NewBruteForceProtector(redis *redis.Client, maxFailures int, lockoutDuration time.Duration) *BruteForceProtector {
	return &BruteForceProtector{redis: redis, maxFailures: maxFailures, lockoutDuration: lockoutDuration}
}

func (p *BruteForceProtector) IsLocked(ctx context.Context, clientID string) (bool, error) {
	exists, err := p.redis.Exists(ctx, bruteLockKey(clientID)).Result()
	return exists > 0, err
}

func (p *BruteForceProtector) RegisterFailure(ctx context.Context, clientID string) error {
	key := bruteFailKey(clientID)
	count, err := p.redis.Incr(ctx, key).Result()
	if err != nil {
		return err
	}
	if count == 1 {
		if err := p.redis.Expire(ctx, key, p.lockoutDuration).Err(); err != nil {
			return err
		}
	}
	if int(count) >= p.maxFailures {
		if err := p.redis.Set(ctx, bruteLockKey(clientID), "1", p.lockoutDuration).Err(); err != nil {
			return err
		}
		return p.redis.Del(ctx, key).Err()
	}
	return nil
}

func (p *BruteForceProtector) Reset(ctx context.Context, clientID string) error {
	return p.redis.Del(ctx, bruteFailKey(clientID), bruteLockKey(clientID)).Err()
}

func bruteFailKey(clientID string) string {
	return "auth:failed:" + clientID
}

func bruteLockKey(clientID string) string {
	return "auth:lock:" + clientID
}
