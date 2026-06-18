package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/config"
	applogger "payment-gateway-api-optimization-poc/internal/logger"
	"payment-gateway-api-optimization-poc/internal/repository"
	"payment-gateway-api-optimization-poc/internal/worker"
)

func main() {
	cfg := config.Load()
	appLogger := applogger.New(cfg.AppEnv)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	defer cancel()

	db, err := repository.NewPostgresPoolWithRetry(ctx, cfg.DatabaseURL, cfg.DatabaseMaxAttempts)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer db.Close()

	if err := repository.RunMigrations(ctx, db, "migrations", appLogger); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	redisClient := cache.NewRedisClient(cfg)
	defer redisClient.Close()
	if err := cache.PingWithRetry(ctx, redisClient, cfg.DatabaseMaxAttempts); err != nil {
		log.Fatalf("connect redis: %v", err)
	}

	auditWorker := worker.NewAuditWorker(
		redisClient,
		repository.NewAuditLogRepository(db),
		cfg.AuditStream,
		cfg.AuditGroup,
		cfg.AuditConsumer,
		appLogger,
	)
	appLogger.Info("audit worker starting", "stream", cfg.AuditStream, "group", cfg.AuditGroup, "consumer", cfg.AuditConsumer)
	if err := auditWorker.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("audit worker failed: %v", err)
	}
	appLogger.Info("audit worker stopped")
}
