package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestIdempotencyStoreAcquireOnce(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	defer client.Close()

	store := NewIdempotencyStore(client, time.Minute)
	ctx := context.Background()

	acquired, err := store.Acquire(ctx, "request:rrn:bill")
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if !acquired {
		t.Fatal("expected first acquire to succeed")
	}
	acquired, err = store.Acquire(ctx, "request:rrn:bill")
	if err != nil {
		t.Fatalf("second acquire: %v", err)
	}
	if acquired {
		t.Fatal("expected duplicate acquire to fail")
	}
	if err := store.Release(ctx, "request:rrn:bill"); err != nil {
		t.Fatalf("release: %v", err)
	}
	acquired, err = store.Acquire(ctx, "request:rrn:bill")
	if err != nil {
		t.Fatalf("third acquire: %v", err)
	}
	if !acquired {
		t.Fatal("expected acquire after release to succeed")
	}
}
