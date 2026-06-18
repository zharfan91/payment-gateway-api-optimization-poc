package service

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/domain"
	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/logger"
	"payment-gateway-api-optimization-poc/internal/queue"

	"github.com/shopspring/decimal"
)

type TransactionWriter interface {
	Create(ctx context.Context, txData *domain.Transaction) (bool, error)
}

type AuditEventPublisher interface {
	Publish(ctx context.Context, event queue.AuditEvent) error
}

type TransactionService struct {
	repo        TransactionWriter
	idempotency *cache.IdempotencyStore
	audit       AuditEventPublisher
	location    *time.Location
}

func NewTransactionService(repo TransactionWriter, idempotency *cache.IdempotencyStore, audit AuditEventPublisher, location *time.Location) *TransactionService {
	return &TransactionService{repo: repo, idempotency: idempotency, audit: audit, location: location}
}

func (s *TransactionService) ProcessNotification(ctx context.Context, req dto.TransactionNotificationRequest) (bool, error) {
	txData, err := s.buildTransaction(req)
	if err != nil {
		return false, err
	}
	idempotencyKey := notificationIdempotencyKey(req)
	acquired, err := s.idempotency.Acquire(ctx, idempotencyKey)
	if err != nil {
		return false, err
	}
	if !acquired {
		return false, nil
	}

	created, err := s.repo.Create(ctx, txData)
	if err != nil {
		_ = s.idempotency.Release(ctx, idempotencyKey)
		return false, err
	}
	if !created {
		return false, nil
	}

	payload, err := auditPayload(*txData)
	if err != nil {
		return false, err
	}
	if err := s.audit.Publish(ctx, queue.AuditEvent{
		EventType:   "transaction_notification_received",
		ReferenceID: txData.RequestID,
		Payload:     payload,
	}); err != nil {
		return false, err
	}
	return true, nil
}

func (s *TransactionService) buildTransaction(req dto.TransactionNotificationRequest) (*domain.Transaction, error) {
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, ErrInvalidInput
	}
	txTime, err := time.ParseInLocation("2006-01-02T15:04:05", req.TransactionDatetime, s.location)
	if err != nil {
		return nil, ErrInvalidInput
	}
	return &domain.Transaction{
		RequestID:           strings.TrimSpace(req.RequestID),
		CustomerPAN:         strings.TrimSpace(req.CustomerPAN),
		Amount:              amount,
		TransactionDatetime: txTime,
		RRN:                 strings.TrimSpace(req.RRN),
		BillNumber:          strings.TrimSpace(req.BillNumber),
		CustomerName:        strings.TrimSpace(req.CustomerName),
		MerchantID:          strings.TrimSpace(req.MerchantID),
		MerchantName:        strings.TrimSpace(req.MerchantName),
		MerchantCity:        strings.TrimSpace(req.MerchantCity),
		CurrencyCode:        strings.TrimSpace(req.CurrencyCode),
		PaymentStatus:       strings.TrimSpace(req.PaymentStatus),
		PaymentDescription:  strings.TrimSpace(req.PaymentDescription),
	}, nil
}

func notificationIdempotencyKey(req dto.TransactionNotificationRequest) string {
	return strings.Join([]string{req.RequestID, req.RRN, req.BillNumber}, ":")
}

func auditPayload(txData domain.Transaction) (string, error) {
	txData.CustomerPAN = logger.MaskPAN(txData.CustomerPAN)
	payload, err := json.Marshal(txData)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}
