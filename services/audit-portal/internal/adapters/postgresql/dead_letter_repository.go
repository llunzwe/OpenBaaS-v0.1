package postgresql

import (
	"context"
	"database/sql"
	"time"

	"github.com/sovereign-baas-kernel/services/audit-portal/internal/adapters/webhook"
)

// DeadLetterRepository persists dead-letter webhook notifications to PostgreSQL.
type DeadLetterRepository struct {
	db *sql.DB
}

// NewDeadLetterRepository creates a new repository backed by PostgreSQL.
func NewDeadLetterRepository(db *sql.DB) *DeadLetterRepository {
	return &DeadLetterRepository{db: db}
}

// Write inserts a dead letter and populates dl.EntryID with the generated UUID.
func (r *DeadLetterRepository) Write(ctx context.Context, dl *webhook.DeadLetter) error {
	const q = `
		INSERT INTO audit_portal.dead_letters (notification_id, url, event_type, payload, reason, status_code, created_at, retry_count, next_retry_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	nextRetry := time.Now().UTC().Add(5 * time.Minute)
	return r.db.QueryRowContext(ctx, q,
		dl.ID,
		dl.URL,
		dl.EventType,
		dl.Payload,
		dl.Reason,
		dl.StatusCode,
		dl.FailedAt,
		0,
		nextRetry,
	).Scan(&dl.EntryID)
}

// ListReadyForRetry returns dead letters that are due for retry.
func (r *DeadLetterRepository) ListReadyForRetry(ctx context.Context, limit int) ([]webhook.DeadLetter, error) {
	const q = `
		SELECT id, notification_id, url, event_type, payload, reason, status_code, created_at, retry_count
		FROM audit_portal.dead_letters
		WHERE next_retry_at <= now()
		ORDER BY next_retry_at ASC
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`
	rows, err := r.db.QueryContext(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []webhook.DeadLetter
	for rows.Next() {
		var dl webhook.DeadLetter
		if err := rows.Scan(
			&dl.EntryID,
			&dl.ID,
			&dl.URL,
			&dl.EventType,
			&dl.Payload,
			&dl.Reason,
			&dl.StatusCode,
			&dl.FailedAt,
			&dl.Retries,
		); err != nil {
			return nil, err
		}
		out = append(out, dl)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a dead letter by its entry ID.
func (r *DeadLetterRepository) Delete(ctx context.Context, entryID string) error {
	const q = `DELETE FROM audit_portal.dead_letters WHERE id = $1`
	_, err := r.db.ExecContext(ctx, q, entryID)
	return err
}
