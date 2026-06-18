package handler

import (
	"log/slog"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/config"
	"payment-gateway-api-optimization-poc/internal/middleware"
	"payment-gateway-api-optimization-poc/internal/security"
	"payment-gateway-api-optimization-poc/internal/service"

	"github.com/gin-gonic/gin"
)

type RouterDependencies struct {
	AuthService        *service.AuthService
	TransactionService *service.TransactionService
	StatusService      *service.StatusService
	RateLimiter        *cache.RateLimiter
	JWTManager         *security.JWTManager
	Logger             *slog.Logger
}

func NewRouter(cfg config.Config, deps RouterDependencies) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else if cfg.AppEnv == "test" {
		gin.SetMode(gin.TestMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.AccessLog(deps.Logger))

	authHandler := NewAuthHandler(cfg, deps.AuthService, deps.RateLimiter)
	transactionHandler := NewTransactionHandler(cfg, deps.TransactionService, deps.Logger)
	statusHandler := NewStatusHandler(cfg, deps.StatusService, deps.RateLimiter)

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	router.POST("/auth/token", authHandler.Token)

	protected := router.Group("/")
	protected.Use(middleware.Auth(deps.JWTManager))
	protected.POST("/transaction-notification", transactionHandler.Notify)
	protected.POST("/check-status", statusHandler.Check)

	return router
}
