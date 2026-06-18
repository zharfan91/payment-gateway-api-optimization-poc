package domain

import "time"

type AuditLog struct {
	ID          int64     `json:"id"`
	EventType   string    `json:"event_type"`
	ReferenceID string    `json:"reference_id"`
	Payload     string    `json:"payload"`
	CreatedAt   time.Time `json:"created_at"`
}
