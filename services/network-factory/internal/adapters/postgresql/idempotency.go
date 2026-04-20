package postgresql

import (
	"context"
	"database/sql"
	"fmt"
)

// IdempotencyStore implements domain.IdempotencyStore using PostgreSQL.
type IdempotencyStore struct {
	db *sql.DB
}

// NewIdempotencyStore creates a new PostgreSQL-backed idempotency store.
func NewIdempotencyStore(db *sql.DB) *IdempotencyStore {
	return &IdempotencyStore{db: db}
}

// GetChannelID retrieves a channel ID by correlation ID.
func (s *IdempotencyStore) GetChannelID(ctx context.Context, correlationID string) (string, error) {
	var channelID string
	err := s.db.QueryRowContext(ctx, "SELECT channel_id FROM factory.idempotency_keys WHERE correlation_id = $1", correlationID).Scan(&channelID)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get idempotency key: %w", err)
	}
	return channelID, nil
}

// SetChannelID stores a channel ID for a correlation ID.
func (s *IdempotencyStore) SetChannelID(ctx context.Context, correlationID, channelID string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO factory.idempotency_keys (correlation_id, channel_id) VALUES ($1, $2) ON CONFLICT (correlation_id) DO NOTHING",
		correlationID, channelID)
	if err != nil {
		return fmt.Errorf("set idempotency key: %w", err)
	}
	return nil
}
