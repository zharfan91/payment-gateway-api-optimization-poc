package handler

import (
	"context"
	"net/http"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/config"
	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/middleware"
	"payment-gateway-api-optimization-poc/internal/security"
	"payment-gateway-api-optimization-poc/internal/service"

	"github.com/gin-gonic/gin"
)

type StatusHandler struct {
	cfg         config.Config
	service     *service.StatusService
	rateLimiter *cache.RateLimiter
}

func NewStatusHandler(cfg config.Config, service *service.StatusService, rateLimiter *cache.RateLimiter) *StatusHandler {
	return &StatusHandler{cfg: cfg, service: service, rateLimiter: rateLimiter}
}

func (h *StatusHandler) Check(c *gin.Context) {
	claims, ok := middleware.Claims(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid bearer token")
		return
	}

	var req dto.CheckStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if !security.VerifyHMACSHA512Base64(c.GetHeader("X-Signature"), req.BillNumber, h.cfg.HMACSecret) {
		writeError(c, http.StatusUnauthorized, "INVALID_SIGNATURE", "invalid signature")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.OperationTimeout)
	defer cancel()

	if !h.allow(c, ctx, "status:ip:"+c.ClientIP(), h.cfg.StatusIPRateLimit) {
		return
	}
	if !h.allow(c, ctx, "status:merchant_bill:"+claims.MerchantID+":"+req.BillNumber, h.cfg.StatusMerchantBillRateLimit) {
		return
	}

	response, err := h.service.Check(ctx, claims.MerchantID, req.BillNumber)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *StatusHandler) allow(c *gin.Context, ctx context.Context, key string, limit int) bool {
	result, err := h.rateLimiter.Allow(ctx, key, limit, h.cfg.StatusRateWindow)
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
