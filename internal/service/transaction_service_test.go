package service

import (
	"context"
	"testing"
	"time"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/domain"
	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/queue"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

type fakeTransactionWriter struct {
	creates int
}

func (f *fakeTransactionWriter) Create(_ context.Context, _ *domain.Transaction) (bool, error) {
	f.creates++
	return true, nil
}

type fakeAuditPublisher struct {
	publishes int
}

func (f *fakeAuditPublisher) Publish(_ context.Context, _ queue.AuditEvent) error {
	f.publishes++
	return nil
}

func TestTransactionServiceIdempotency(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	defer client.Close()

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}
	writer := &fakeTransactionWriter{}
	publisher := &fakeAuditPublisher{}
	svc := NewTransactionService(writer, cache.NewIdempotencyStore(client, time.Minute), publisher, loc)
	req := dto.TransactionNotificationRequest{
		RequestID:           "req-1",
		CustomerPAN:         "936000111000000019",
		Amount:              "10000.00",
		TransactionDatetime: "2026-06-18T13:36:13",
		RRN:                 "123456789012",
		BillNumber:          "bill-1",
		CustomerName:        "John Doe",
		MerchantID:          "008800223497",
		MerchantName:        "Sukses Makmur Bendungan Hilir",
		MerchantCity:        "Jakarta Pusat",
		CurrencyCode:        "360",
		PaymentStatus:       "00",
		PaymentDescription:  "Payment Success",
	}

	created, err := svc.ProcessNotification(context.Background(), req)
	if err != nil {
		t.Fatalf("process notification: %v", err)
	}
	if !created {
		t.Fatal("expected first notification to create")
	}
	created, err = svc.ProcessNotification(context.Background(), req)
	if err != nil {
		t.Fatalf("process duplicate: %v", err)
	}
	if created {
		t.Fatal("expected duplicate notification to be ignored")
	}
	if writer.creates != 1 || publisher.publishes != 1 {
		t.Fatalf("expected one create/publish, got creates=%d publishes=%d", writer.creates, publisher.publishes)
	}
}
