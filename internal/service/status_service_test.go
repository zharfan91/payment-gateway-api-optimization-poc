package service

import (
	"context"
	"testing"
	"time"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/domain"
	"payment-gateway-api-optimization-poc/internal/repository"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

type fakeTransactionReader struct {
	tx *domain.Transaction
}

func (f fakeTransactionReader) GetByBillNumber(_ context.Context, _ string) (*domain.Transaction, error) {
	if f.tx == nil {
		return nil, repository.ErrNotFound
	}
	return f.tx, nil
}

func TestStatusServiceRejectsPreviousDay(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	defer client.Close()

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	tx := &domain.Transaction{
		RequestID:           "req-previous",
		CustomerPAN:         "936000111000000019",
		Amount:              decimal.RequireFromString("10000.00"),
		TransactionDatetime: time.Date(2026, 6, 17, 13, 36, 13, 0, loc),
		RRN:                 "rrn-previous",
		BillNumber:          "bill-previous",
		CustomerName:        "John Doe",
		MerchantID:          "008800223497",
		MerchantName:        "Sukses Makmur Bendungan Hilir",
		MerchantCity:        "Jakarta Pusat",
		CurrencyCode:        "360",
		PaymentStatus:       "00",
		PaymentDescription:  "Payment Success",
	}
	svc := NewStatusService(fakeTransactionReader{tx: tx}, cache.NewStatusCache(client, time.Minute), loc)
	svc.SetNowFunc(func() time.Time {
		return time.Date(2026, 6, 18, 10, 0, 0, 0, loc)
	})

	if _, err := svc.Check(context.Background(), "008800223497", "bill-previous"); err != ErrPreviousDay {
		t.Fatalf("expected ErrPreviousDay, got %v", err)
	}
}
