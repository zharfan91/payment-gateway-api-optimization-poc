package repository

import (
	"context"

	"payment-gateway-api-optimization-poc/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditLogRepository struct {
	db *pgxpool.Pool
}

func NewAuditLogRepository(db *pgxpool.Pool) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(ctx context.Context, log *domain.AuditLog) error {
	const query = `
		INSERT INTO audit_logs (event_type, reference_id, payload)
		VALUES ($1, $2, $3::jsonb)
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query, log.EventType, log.ReferenceID, log.Payload).Scan(&log.ID, &log.CreatedAt)
}
