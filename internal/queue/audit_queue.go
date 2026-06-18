package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type AuditEvent struct {
	EventType   string
	ReferenceID string
	Payload     string
}

type AuditPublisher struct {
	redis  *redis.Client
	stream string
}

func NewAuditPublisher(redis *redis.Client, stream string) *AuditPublisher {
	return &AuditPublisher{redis: redis, stream: stream}
}

func (p *AuditPublisher) Publish(ctx context.Context, event AuditEvent) error {
	return p.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: p.stream,
		Values: map[string]any{
			"event_type":   event.EventType,
			"reference_id": event.ReferenceID,
			"payload":      event.Payload,
		},
	}).Err()
}
