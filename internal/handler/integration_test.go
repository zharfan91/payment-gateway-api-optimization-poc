package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/config"
	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/handler"
	"payment-gateway-api-optimization-poc/internal/queue"
	"payment-gateway-api-optimization-poc/internal/repository"
	"payment-gateway-api-optimization-poc/internal/security"
	"payment-gateway-api-optimization-poc/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

const hmacSecret = "speskilltest"

type integrationEnv struct {
	router http.Handler
	db     *pgxpool.Pool
	redis  *redis.Client
	cfg    config.Config
	clean  func()
}

func TestIntegrationAPI(t *testing.T) {
	requireDocker(t)

	env := newIntegrationEnv(t, nil)
	defer env.clean()

	t.Run("auth token generation", func(t *testing.T) {
		token := env.authToken(t)
		if token == "" {
			t.Fatal("expected token")
		}
	})

	t.Run("transaction notification success and check status success", func(t *testing.T) {
		token := env.authToken(t)
		req := sampleNotification("success")
		postNotification(t, env, token, req, http.StatusOK)

		statusReq := dto.CheckStatusRequest{RequestID: "status-success", BillNumber: req.BillNumber}
		rec := postStatus(t, env, token, statusReq, http.StatusOK)
		var response dto.CheckStatusResponse
		decode(t, rec, &response)
		if response.Code != "00" || response.BillNumber != req.BillNumber {
			t.Fatalf("unexpected status response: %#v", response)
		}
	})

	t.Run("duplicate transaction notification", func(t *testing.T) {
		token := env.authToken(t)
		req := sampleNotification("duplicate")
		postNotification(t, env, token, req, http.StatusOK)
		postNotification(t, env, token, req, http.StatusOK)

		var count int
		err := env.db.QueryRow(context.Background(), "SELECT COUNT(*) FROM transactions WHERE request_id=$1", req.RequestID).Scan(&count)
		if err != nil {
			t.Fatalf("count transactions: %v", err)
		}
		if count != 1 {
			t.Fatalf("expected one transaction row, got %d", count)
		}
	})

	t.Run("check status not found", func(t *testing.T) {
		token := env.authToken(t)
		postStatus(t, env, token, dto.CheckStatusRequest{RequestID: "status-not-found", BillNumber: "missing-bill"}, http.StatusNotFound)
	})

	t.Run("check status previous-day rejection", func(t *testing.T) {
		token := env.authToken(t)
		req := sampleNotification("previous-day")
		loc := mustLocation(t)
		req.TransactionDatetime = time.Now().In(loc).AddDate(0, 0, -1).Format("2006-01-02T15:04:05")
		postNotification(t, env, token, req, http.StatusOK)
		postStatus(t, env, token, dto.CheckStatusRequest{RequestID: "status-previous", BillNumber: req.BillNumber}, http.StatusUnprocessableEntity)
	})

	t.Run("invalid signature", func(t *testing.T) {
		token := env.authToken(t)
		req := sampleNotification("invalid-signature")
		postJSON(t, env.router, http.MethodPost, "/transaction-notification", req, map[string]string{
			"Authorization": "Bearer " + token,
			"X-Signature":   "invalid",
		}, http.StatusUnauthorized)
	})

	t.Run("missing bearer token", func(t *testing.T) {
		req := sampleNotification("missing-bearer")
		signature := security.GenerateHMACSHA512Base64(req.RequestID+":"+req.RRN+":"+req.MerchantID, hmacSecret)
		postJSON(t, env.router, http.MethodPost, "/transaction-notification", req, map[string]string{
			"X-Signature": signature,
		}, http.StatusUnauthorized)
	})
}

func TestIntegrationRateLimitExceeded(t *testing.T) {
	requireDocker(t)

	env := newIntegrationEnv(t, func(cfg *config.Config) {
		cfg.AuthIPRateLimit = 1
		cfg.AuthClientRateLimit = 100
	})
	defer env.clean()

	env.authToken(t)
	postJSON(t, env.router, http.MethodPost, "/auth/token", dto.AuthTokenRequest{
		ClientID:     "merchant-client-id",
		ClientSecret: "merchant-client-secret",
	}, nil, http.StatusTooManyRequests)
}

func newIntegrationEnv(t *testing.T, override func(*config.Config)) *integrationEnv {
	t.Helper()
	ctx := context.Background()

	postgresContainer, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("payment_gateway"),
		tcpostgres.WithUsername("payment"),
		tcpostgres.WithPassword("payment"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp").WithStartupTimeout(90*time.Second)),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}

	redisContainer, err := tcredis.Run(ctx,
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(wait.ForListeningPort("6379/tcp").WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		_ = postgresContainer.Terminate(ctx)
		t.Fatalf("start redis container: %v", err)
	}

	databaseURL, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres connection string: %v", err)
	}
	redisHost, err := redisContainer.Host(ctx)
	if err != nil {
		t.Fatalf("redis host: %v", err)
	}
	redisPort, err := redisContainer.MappedPort(ctx, "6379/tcp")
	if err != nil {
		t.Fatalf("redis port: %v", err)
	}

	cfg := config.Load()
	cfg.AppEnv = "test"
	cfg.DatabaseURL = databaseURL
	cfg.RedisAddr = net.JoinHostPort(redisHost, redisPort.Port())
	cfg.JWTSecret = "integration-test-jwt-secret"
	cfg.HMACSecret = hmacSecret
	cfg.AuthIPRateLimit = 100
	cfg.AuthClientRateLimit = 100
	cfg.StatusIPRateLimit = 100
	cfg.StatusMerchantBillRateLimit = 100
	cfg.OperationTimeout = 5 * time.Second
	cfg.DatabaseMaxAttempts = 10
	if override != nil {
		override(&cfg)
	}

	db, err := repository.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	projectRoot := projectRoot(t)
	if err := repository.RunMigrations(ctx, db, filepath.Join(projectRoot, "migrations"), slog.Default()); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	redisClient := cache.NewRedisClient(cfg)
	if err := redisClient.Ping(ctx).Err(); err != nil {
		t.Fatalf("connect redis: %v", err)
	}

	loc := mustLocation(t)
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
		loc,
	)
	statusService := service.NewStatusService(
		transactionRepo,
		cache.NewStatusCache(redisClient, cfg.StatusCacheTTL),
		loc,
	)

	router := handler.NewRouter(cfg, handler.RouterDependencies{
		AuthService:        authService,
		TransactionService: transactionService,
		StatusService:      statusService,
		RateLimiter:        rateLimiter,
		JWTManager:         jwtManager,
		Logger:             slog.Default(),
	})

	return &integrationEnv{
		router: router,
		db:     db,
		redis:  redisClient,
		cfg:    cfg,
		clean: func() {
			redisClient.Close()
			db.Close()
			_ = redisContainer.Terminate(context.Background())
			_ = postgresContainer.Terminate(context.Background())
		},
	}
}

func requireDocker(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("Docker CLI is not available; skipping Docker-backed integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "docker", "version").Run(); err != nil {
		t.Skipf("Docker daemon is not available; skipping Docker-backed integration test: %v", err)
	}
}

func (env *integrationEnv) authToken(t *testing.T) string {
	t.Helper()
	rec := postJSON(t, env.router, http.MethodPost, "/auth/token", dto.AuthTokenRequest{
		ClientID:     "merchant-client-id",
		ClientSecret: "merchant-client-secret",
	}, nil, http.StatusOK)
	var response dto.AuthTokenResponse
	decode(t, rec, &response)
	return response.AccessToken
}

func postNotification(t *testing.T, env *integrationEnv, token string, req dto.TransactionNotificationRequest, expectedStatus int) *httptest.ResponseRecorder {
	t.Helper()
	signature := security.GenerateHMACSHA512Base64(req.RequestID+":"+req.RRN+":"+req.MerchantID, hmacSecret)
	return postJSON(t, env.router, http.MethodPost, "/transaction-notification", req, map[string]string{
		"Authorization": "Bearer " + token,
		"X-Signature":   signature,
	}, expectedStatus)
}

func postStatus(t *testing.T, env *integrationEnv, token string, req dto.CheckStatusRequest, expectedStatus int) *httptest.ResponseRecorder {
	t.Helper()
	signature := security.GenerateHMACSHA512Base64(req.BillNumber, hmacSecret)
	return postJSON(t, env.router, http.MethodPost, "/check-status", req, map[string]string{
		"Authorization": "Bearer " + token,
		"X-Signature":   signature,
	}, expectedStatus)
}

func postJSON(t *testing.T, router http.Handler, method, path string, body any, headers map[string]string, expectedStatus int) *httptest.ResponseRecorder {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != expectedStatus {
		t.Fatalf("%s %s expected status %d, got %d body=%s", method, path, expectedStatus, rec.Code, rec.Body.String())
	}
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
		t.Fatalf("decode response: %v body=%s", err, rec.Body.String())
	}
}

func sampleNotification(suffix string) dto.TransactionNotificationRequest {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(loc).Format("2006-01-02T15:04:05")
	compact := fmt.Sprintf("%d", time.Now().UnixNano())
	rrn := fmt.Sprintf("%012d", time.Now().UnixNano()%1000000000000)
	return dto.TransactionNotificationRequest{
		RequestID:           "req-" + suffix + "-" + compact,
		CustomerPAN:         "936000111000000019",
		Amount:              "10000.00",
		TransactionDatetime: now,
		RRN:                 rrn,
		BillNumber:          "bill-" + suffix + "-" + compact,
		CustomerName:        "John Doe",
		MerchantID:          "008800223497",
		MerchantName:        "Sukses Makmur Bendungan Hilir",
		MerchantCity:        "Jakarta Pusat",
		CurrencyCode:        "360",
		PaymentStatus:       "00",
		PaymentDescription:  "Payment Success",
	}
}

func projectRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve project root")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func mustLocation(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	return loc
}
