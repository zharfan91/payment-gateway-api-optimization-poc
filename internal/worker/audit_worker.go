package worker

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"payment-gateway-api-optimization-poc/internal/domain"

	"github.com/redis/go-redis/v9"
)

type AuditLogWriter interface {
	Create(ctx context.Context, log *domain.AuditLog) error
}

type AuditWorker struct {
	redis    *redis.Client
	repo     AuditLogWriter
	stream   string
	group    string
	consumer string
	log      *slog.Logger
}

func NewAuditWorker(redis *redis.Client, repo AuditLogWriter, stream, group, consumer string, log *slog.Logger) *AuditWorker {
	return &AuditWorker{redis: redis, repo: repo, stream: stream, group: group, consumer: consumer, log: log}
}

func (w *AuditWorker) Run(ctx context.Context) error {
	if err := w.ensureGroup(ctx); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		streams, err := w.redis.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    w.group,
			Consumer: w.consumer,
			Streams:  []string{w.stream, ">"},
			Count:    10,
			Block:    5 * time.Second,
		}).Result()
		if err == redis.Nil {
			continue
		}
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			w.log.Error("failed to read audit stream", "error", err)
			continue
		}
		for _, stream := range streams {
			for _, message := range stream.Messages {
				if err := w.handleMessage(ctx, message); err != nil {
					w.log.Error("failed to handle audit message", "message_id", message.ID, "error", err)
					continue
				}
				if err := w.redis.XAck(ctx, w.stream, w.group, message.ID).Err(); err != nil {
					w.log.Error("failed to ack audit message", "message_id", message.ID, "error", err)
				}
			}
		}
	}
}

func (w *AuditWorker) ensureGroup(ctx context.Context) error {
	err := w.redis.XGroupCreateMkStream(ctx, w.stream, w.group, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}
	return nil
}

func (w *AuditWorker) handleMessage(ctx context.Context, message redis.XMessage) error {
	log := &domain.AuditLog{
		EventType:   fmt.Sprint(message.Values["event_type"]),
		ReferenceID: fmt.Sprint(message.Values["reference_id"]),
		Payload:     fmt.Sprint(message.Values["payload"]),
	}
	return w.repo.Create(ctx, log)
}
