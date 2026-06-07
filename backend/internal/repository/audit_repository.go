package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepository interface {
	Log(ctx context.Context, entry AuditEntry) error
}

type AuditEntry struct {
	EventType  string
	ActorID    *string
	EntityType *string
	EntityID   *string
	Payload    any
}

type auditRepository struct {
	pool *pgxpool.Pool
}

func NewAuditRepository(pool *pgxpool.Pool) AuditRepository {
	return &auditRepository{pool: pool}
}

func (r *auditRepository) Log(ctx context.Context, entry AuditEntry) error {
	var payloadJSON []byte
	if entry.Payload != nil {
		var err error
		payloadJSON, err = json.Marshal(entry.Payload)
		if err != nil {
			return fmt.Errorf("marshal audit payload: %w", err)
		}
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO audit_logs (event_type, actor_id, entity_type, entity_id, payload)
		VALUES ($1, $2::uuid, $3, $4::uuid, $5)
	`, entry.EventType, entry.ActorID, entry.EntityType, entry.EntityID, payloadJSON)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}
