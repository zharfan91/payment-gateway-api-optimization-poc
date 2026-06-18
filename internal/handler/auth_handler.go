package handler

import (
	"context"
	"net/http"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/config"
	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	cfg         config.Config
	auth        *service.AuthService
	rateLimiter *cache.RateLimiter
}

func NewAuthHandler(cfg config.Config, auth *service.AuthService, rateLimiter *cache.RateLimiter) *AuthHandler {
	return &AuthHandler{cfg: cfg, auth: auth, rateLimiter: rateLimiter}
}

func (h *AuthHandler) Token(c *gin.Context) {
	var req dto.AuthTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.OperationTimeout)
	defer cancel()

	if !h.allow(c, ctx, "auth:ip:"+c.ClientIP(), h.cfg.AuthIPRateLimit) {
		return
	}
	if !h.allow(c, ctx, "auth:client:"+req.ClientID, h.cfg.AuthClientRateLimit) {
		return
	}

	token, expiresIn, err := h.auth.Authenticate(ctx, req.ClientID, req.ClientSecret)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.AuthTokenResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
	})
}

func (h *AuthHandler) allow(c *gin.Context, ctx context.Context, key string, limit int) bool {
	result, err := h.rateLimiter.Allow(ctx, key, limit, h.cfg.AuthRateWindow)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return false
	}
	if !result.Allowed {
		c.Header("Retry-After", result.RetryAfter.String())
		writeError(c, http.StatusTooManyRequests, "RATE_LIMITED", "rate limit exceeded")
		return false
	}
	return true
}
