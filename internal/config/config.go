package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppEnv  string
	AppPort string

	DatabaseURL         string
	DatabaseMaxAttempts int

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	JWTSecret string
	JWTTTL    time.Duration

	HMACSecret string
	Timezone   string

	OperationTimeout time.Duration

	MerchantCacheTTL time.Duration
	StatusCacheTTL   time.Duration
	IdempotencyTTL   time.Duration

	AuthIPRateLimit       int
	AuthClientRateLimit   int
	AuthRateWindow        time.Duration
	AuthMaxFailedAttempts int
	AuthLockoutDuration   time.Duration

	StatusIPRateLimit           int
	StatusMerchantBillRateLimit int
	StatusRateWindow            time.Duration

	AuditStream   string
	AuditGroup    string
	AuditConsumer string
}

func Load() Config {
	return Config{
		AppEnv:  getEnv("APP_ENV", "development"),
		AppPort: getEnv("APP_PORT", "8080"),

		DatabaseURL:         getEnv("DATABASE_URL", "postgres://payment:payment@localhost:5432/payment_gateway?sslmode=disable"),
		DatabaseMaxAttempts: getEnvInt("DATABASE_MAX_ATTEMPTS", 30),

		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),

		JWTSecret: getEnv("JWT_SECRET", "change-this-local-development-secret"),
		JWTTTL:    getEnvDuration("JWT_TTL", time.Hour),

		HMACSecret: getEnv("HMAC_SECRET", "speskilltest"),
		Timezone:   getEnv("APP_TIMEZONE", "Asia/Jakarta"),

		OperationTimeout: getEnvDuration("OPERATION_TIMEOUT", 3*time.Second),

		MerchantCacheTTL: getEnvDuration("MERCHANT_CACHE_TTL", 10*time.Minute),
		StatusCacheTTL:   getEnvDuration("STATUS_CACHE_TTL", 30*time.Second),
		IdempotencyTTL:   getEnvDuration("IDEMPOTENCY_TTL", 24*time.Hour),

		AuthIPRateLimit:       getEnvInt("AUTH_IP_RATE_LIMIT", 10),
		AuthClientRateLimit:   getEnvInt("AUTH_CLIENT_RATE_LIMIT", 10),
		AuthRateWindow:        getEnvDuration("AUTH_RATE_WINDOW", time.Minute),
		AuthMaxFailedAttempts: getEnvInt("AUTH_MAX_FAILED_ATTEMPTS", 5),
		AuthLockoutDuration:   getEnvDuration("AUTH_LOCKOUT_DURATION", 15*time.Minute),

		StatusIPRateLimit:           getEnvInt("STATUS_IP_RATE_LIMIT", 60),
		StatusMerchantBillRateLimit: getEnvInt("STATUS_MERCHANT_BILL_RATE_LIMIT", 30),
		StatusRateWindow:            getEnvDuration("STATUS_RATE_WINDOW", time.Minute),

		AuditStream:   getEnv("AUDIT_STREAM", "audit_logs"),
		AuditGroup:    getEnv("AUDIT_GROUP", "audit-log-workers"),
		AuditConsumer: getEnv("AUDIT_CONSUMER", "worker-1"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err == nil {
		return parsed
	}
	seconds, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}
