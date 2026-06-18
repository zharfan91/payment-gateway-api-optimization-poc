package handler

import (
	"context"
	"log/slog"
	"net/http"

	"payment-gateway-api-optimization-poc/internal/config"
	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/logger"
	"payment-gateway-api-optimization-poc/internal/middleware"
	"payment-gateway-api-optimization-poc/internal/security"
	"payment-gateway-api-optimization-poc/internal/service"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	cfg     config.Config
	service *service.TransactionService
	log     *slog.Logger
}

func NewTransactionHandler(cfg config.Config, service *service.TransactionService, log *slog.Logger) *TransactionHandler {
	return &TransactionHandler{cfg: cfg, service: service, log: log}
}

func (h *TransactionHandler) Notify(c *gin.Context) {
	claims, ok := middleware.Claims(c)
	if !ok {
		writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid bearer token")
		return
	}

	var req dto.TransactionNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	if claims.MerchantID != req.MerchantID {
		writeServiceError(c, service.ErrForbiddenMerchant)
		return
	}
	signaturePayload := req.RequestID + ":" + req.RRN + ":" + req.MerchantID
	if !security.VerifyHMACSHA512Base64(c.GetHeader("X-Signature"), signaturePayload, h.cfg.HMACSecret) {
		writeError(c, http.StatusUnauthorized, "INVALID_SIGNATURE", "invalid signature")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.cfg.OperationTimeout)
	defer cancel()

	created, err := h.service.ProcessNotification(ctx, req)
	if err != nil {
		h.log.Error("transaction notification failed", "request_id", req.RequestID, "customer_pan", logger.MaskPAN(req.CustomerPAN), "error", err)
		writeServiceError(c, err)
		return
	}
	if !created {
		h.log.Info("duplicate transaction notification ignored", "request_id", req.RequestID)
	}
	c.JSON(http.StatusOK, dto.BasicResponse{Code: "00", Message: "success"})
}
