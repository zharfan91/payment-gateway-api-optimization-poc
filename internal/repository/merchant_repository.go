package repository

import (
	"context"
	"errors"

	"payment-gateway-api-optimization-poc/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MerchantRepository struct {
	db *pgxpool.Pool
}

func NewMerchantRepository(db *pgxpool.Pool) *MerchantRepository {
	return &MerchantRepository{db: db}
}

func (r *MerchantRepository) GetByClientID(ctx context.Context, clientID string) (*domain.Merchant, error) {
	const query = `
		SELECT id, merchant_id, client_id, client_secret_hash, name, status, created_at, updated_at
		FROM merchants
		WHERE client_id=$1
	`
	merchant := &domain.Merchant{}
	err := r.db.QueryRow(ctx, query, clientID).Scan(
		&merchant.ID,
		&merchant.MerchantID,
		&merchant.ClientID,
		&merchant.ClientSecretHash,
		&merchant.Name,
		&merchant.Status,
		&merchant.CreatedAt,
		&merchant.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return merchant, nil
}

func (r *MerchantRepository) GetByMerchantID(ctx context.Context, merchantID string) (*domain.Merchant, error) {
	const query = `
		SELECT id, merchant_id, client_id, client_secret_hash, name, status, created_at, updated_at
		FROM merchants
		WHERE merchant_id=$1
	`
	merchant := &domain.Merchant{}
	err := r.db.QueryRow(ctx, query, merchantID).Scan(
		&merchant.ID,
		&merchant.MerchantID,
		&merchant.ClientID,
		&merchant.ClientSecretHash,
		&merchant.Name,
		&merchant.Status,
		&merchant.CreatedAt,
		&merchant.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return merchant, nil
}
