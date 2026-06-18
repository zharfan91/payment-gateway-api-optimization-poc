package service

import (
	"context"
	"errors"
	"time"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/domain"
	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/repository"
	"payment-gateway-api-optimization-poc/internal/security"
)

type TransactionReader interface {
	GetByBillNumber(ctx context.Context, billNumber string) (*domain.Transaction, error)
}

type StatusService struct {
	repo     TransactionReader
	cache    *cache.StatusCache
	location *time.Location
	now      func() time.Time
}

func NewStatusService(repo TransactionReader, cache *cache.StatusCache, location *time.Location) *StatusService {
	return &StatusService{
		repo:     repo,
		cache:    cache,
		location: location,
		now:      time.Now,
	}
}

func (s *StatusService) Check(ctx context.Context, merchantID, billNumber string) (*dto.CheckStatusResponse, error) {
	if response, found, err := s.cache.Get(ctx, merchantID, billNumber); err != nil {
		return nil, err
	} else if found {
		return response, nil
	}

	txData, err := s.repo.GetByBillNumber(ctx, billNumber)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if txData.MerchantID != merchantID {
		return nil, ErrNotFound
	}
	if !security.SameBusinessDay(txData.TransactionDatetime, s.now(), s.location) {
		return nil, ErrPreviousDay
	}

	response := s.transactionToStatusResponse(*txData)
	if err := s.cache.Set(ctx, merchantID, billNumber, response); err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *StatusService) SetNowFunc(now func() time.Time) {
	s.now = now
}

func (s *StatusService) transactionToStatusResponse(txData domain.Transaction) dto.CheckStatusResponse {
	amount, _ := txData.Amount.Float64()
	return dto.CheckStatusResponse{
		Code:                "00",
		Message:             "success",
		RequestID:           txData.RequestID,
		CustomerPAN:         txData.CustomerPAN,
		Amount:              amount,
		TransactionDatetime: txData.TransactionDatetime.In(s.location).Format("2006-01-02T15:04:05"),
		RRN:                 txData.RRN,
		BillNumber:          txData.BillNumber,
		CustomerName:        txData.CustomerName,
		MerchantID:          txData.MerchantID,
		MerchantName:        txData.MerchantName,
		MerchantCity:        txData.MerchantCity,
		CurrencyCode:        txData.CurrencyCode,
		PaymentStatus:       txData.PaymentStatus,
		PaymentDescription:  txData.PaymentDescription,
	}
}
