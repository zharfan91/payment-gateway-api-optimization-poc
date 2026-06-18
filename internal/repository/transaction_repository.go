package repository

import (
	"context"
	"errors"

	"payment-gateway-api-optimization-poc/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository struct {
	db *pgxpool.Pool
}

func NewTransactionRepository(db *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(ctx context.Context, txData *domain.Transaction) (bool, error) {
	const query = `
		INSERT INTO transactions (
			request_id, customer_pan, amount, transaction_datetime, rrn, bill_number,
			customer_name, merchant_id, merchant_name, merchant_city, currency_code,
			payment_status, payment_description
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT DO NOTHING
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		txData.RequestID,
		txData.CustomerPAN,
		txData.Amount,
		txData.TransactionDatetime,
		txData.RRN,
		txData.BillNumber,
		txData.CustomerName,
		txData.MerchantID,
		txData.MerchantName,
		txData.MerchantCity,
		txData.CurrencyCode,
		txData.PaymentStatus,
		txData.PaymentDescription,
	).Scan(&txData.ID, &txData.CreatedAt, &txData.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *TransactionRepository) GetByBillNumber(ctx context.Context, billNumber string) (*domain.Transaction, error) {
	const query = `
		SELECT id, request_id, customer_pan, amount, transaction_datetime, rrn, bill_number,
			customer_name, merchant_id, merchant_name, merchant_city, currency_code,
			payment_status, payment_description, created_at, updated_at
		FROM transactions
		WHERE bill_number=$1
	`
	return r.scanTransaction(ctx, query, billNumber)
}

func (r *TransactionRepository) scanTransaction(ctx context.Context, query string, args ...any) (*domain.Transaction, error) {
	txData := &domain.Transaction{}
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&txData.ID,
		&txData.RequestID,
		&txData.CustomerPAN,
		&txData.Amount,
		&txData.TransactionDatetime,
		&txData.RRN,
		&txData.BillNumber,
		&txData.CustomerName,
		&txData.MerchantID,
		&txData.MerchantName,
		&txData.MerchantCity,
		&txData.CurrencyCode,
		&txData.PaymentStatus,
		&txData.PaymentDescription,
		&txData.CreatedAt,
		&txData.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return txData, nil
}
