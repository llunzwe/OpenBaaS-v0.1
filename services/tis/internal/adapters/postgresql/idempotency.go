package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// IdempotencyStore implements domain.IdempotencyStore using PostgreSQL.
type IdempotencyStore struct {
	db *sql.DB
}

// NewIdempotencyStore creates a new PostgreSQL-backed idempotency store.
func NewIdempotencyStore(db *sql.DB) *IdempotencyStore {
	return &IdempotencyStore{db: db}
}

// GetTenantID checks if a tenant has been created for the given correlation ID in the last 24h.
func (s *IdempotencyStore) GetTenantID(ctx context.Context, correlationID string) (string, error) {
	var payload []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT response_payload FROM shared.idempotency_keys
		WHERE correlation_id = $1 AND service = 'tis' AND expires_at > now()
	`, correlationID).Scan(&payload)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("idempotency check failed: %w", err)
	}
	return string(payload), nil
}

// SetTenantID records a correlation ID -> tenant ID mapping.
func (s *IdempotencyStore) SetTenantID(ctx context.Context, correlationID, tenantID string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO shared.idempotency_keys (idempotency_key, service, request_hash, response_payload, status, expires_at, correlation_id)
		VALUES ($1, 'tis', '\x', $2, 'COMPLETED', now() + interval '24 hours', $3)
		ON CONFLICT (idempotency_key) DO NOTHING
	`, "tis:tenant:"+correlationID, []byte(tenantID), correlationID)
	if err != nil {
		return fmt.Errorf("idempotency store failed: %w", err)
	}
	return nil
}

// GetIdentityID checks if an identity has been enrolled for the given correlation ID in the last 24h.
func (s *IdempotencyStore) GetIdentityID(ctx context.Context, correlationID string) (string, error) {
	var payload []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT response_payload FROM shared.idempotency_keys
		WHERE correlation_id = $1 AND service = 'tis' AND expires_at > now()
	`, correlationID).Scan(&payload)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("idempotency check failed: %w", err)
	}
	return string(payload), nil
}

// SetIdentityID records a correlation ID -> identity ID mapping.
func (s *IdempotencyStore) SetIdentityID(ctx context.Context, correlationID, identityID, tenantID string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO shared.idempotency_keys (idempotency_key, service, request_hash, response_payload, status, expires_at, correlation_id, tenant_id)
		VALUES ($1, 'tis', '\x', $2, 'COMPLETED', now() + interval '24 hours', $3, $4)
		ON CONFLICT (idempotency_key) DO NOTHING
	`, "tis:identity:"+correlationID, []byte(identityID), correlationID, tenantID)
	if err != nil {
		return fmt.Errorf("idempotency store failed: %w", err)
	}
	return nil
}

// cleanupExpired removes idempotency records older than 24 hours.
func (s *IdempotencyStore) cleanupExpired(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM shared.idempotency_keys WHERE service = 'tis' AND expires_at < now()`)
	return err
}

// cleanupExpiredTicker runs a background ticker to purge old records.
func (s *IdempotencyStore) cleanupExpiredTicker(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			_ = s.cleanupExpired(ctx)
		case <-ctx.Done():
			return
		}
	}
}
