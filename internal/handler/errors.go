package handler

import (
	"errors"
	"net/http"

	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/service"

	"github.com/gin-gonic/gin"
)

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, dto.ErrorResponse{Code: code, Message: message})
}

func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		writeError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid client credentials")
	case errors.Is(err, service.ErrClientLocked):
		writeError(c, http.StatusTooManyRequests, "CLIENT_LOCKED", "client temporarily locked")
	case errors.Is(err, service.ErrInactiveMerchant):
		writeError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid client credentials")
	case errors.Is(err, service.ErrInvalidInput):
		writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	case errors.Is(err, service.ErrNotFound):
		writeError(c, http.StatusNotFound, "NOT_FOUND", "transaction not found")
	case errors.Is(err, service.ErrPreviousDay):
		writeError(c, http.StatusUnprocessableEntity, "PREVIOUS_DAY_TRANSACTION", "transaction is not from current business day")
	case errors.Is(err, service.ErrForbiddenMerchant):
		writeError(c, http.StatusForbidden, "FORBIDDEN", "merchant is not allowed to access this resource")
	default:
		writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}
