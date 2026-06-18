package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/config"
	"payment-gateway-api-optimization-poc/internal/handler"
	applogger "payment-gateway-api-optimization-poc/internal/logger"
	"payment-gateway-api-optimization-poc/internal/queue"
	"payment-gateway-api-optimization-poc/internal/repository"
	"payment-gateway-api-optimization-poc/internal/security"
	"payment-gateway-api-optimization-poc/internal/service"
)

func main() {
	cfg := config.Load()
	appLogger := applogger.New(cfg.AppEnv)

	ctx := context.Background()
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

	location, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Fatalf("load timezone: %v", err)
	}

	merchantRepo := repository.NewMerchantRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	jwtManager := security.NewJWTManager(cfg.JWTSecret, "payment-gateway-api")
	rateLimiter := cache.NewRateLimiter(redisClient)

	authService := service.NewAuthService(
		merchantRepo,
		cache.NewMerchantCache(redisClient, cfg.MerchantCacheTTL),
		cache.NewBruteForceProtector(redisClient, cfg.AuthMaxFailedAttempts, cfg.AuthLockoutDuration),
		jwtManager,
		cfg.JWTTTL,
	)
	transactionService := service.NewTransactionService(
		transactionRepo,
		cache.NewIdempotencyStore(redisClient, cfg.IdempotencyTTL),
		queue.NewAuditPublisher(redisClient, cfg.AuditStream),
		location,
	)
	statusService := service.NewStatusService(
		transactionRepo,
		cache.NewStatusCache(redisClient, cfg.StatusCacheTTL),
		location,
	)

	router := handler.NewRouter(cfg, handler.RouterDependencies{
		AuthService:        authService,
		TransactionService: transactionService,
		StatusService:      statusService,
		RateLimiter:        rateLimiter,
		JWTManager:         jwtManager,
		Logger:             appLogger,
	})

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		appLogger.Info("api server starting", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("api server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("api server shutdown failed: %v", err)
	}
	appLogger.Info("api server stopped")
}
