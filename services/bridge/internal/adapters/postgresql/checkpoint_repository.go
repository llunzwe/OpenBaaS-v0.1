// Package postgresql provides PostgreSQL persistence for Bridge domain aggregates.
package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/bridge/internal/domain"
)

// CheckpointRepository persists and retrieves checkpoints.
type CheckpointRepository struct {
	db *sql.DB
}

// NewCheckpointRepository creates a new repository.
func NewCheckpointRepository(db *sql.DB) *CheckpointRepository {
	return &CheckpointRepository{db: db}
}

// Save persists a checkpoint and reports whether a new row was inserted.
func (r *CheckpointRepository) Save(ctx context.Context, cp *domain.Checkpoint) (bool, error) {
	query := `
		INSERT INTO orderer.checkpoints (
			checkpoint_id, channel_id, start_block, end_block,
			merkle_root, previous_hash, orderer_signature, orderer_msp_id,
			created_at, row_hash
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (checkpoint_id) DO NOTHING
	`
	res, err := r.db.ExecContext(ctx, query,
		cp.ID, cp.ChannelID, cp.StartBlock, cp.EndBlock,
		cp.MerkleRoot, cp.PreviousCheckpointHash, cp.OrdererSignature, cp.OrdererMSPID,
		cp.CreatedAt, cp.RowHash,
	)
	if err != nil {
		return false, fmt.Errorf("save checkpoint: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check rows affected: %w", err)
	}
	return rows > 0, nil
}

// GetLatest returns the most recent checkpoint for a channel.
func (r *CheckpointRepository) GetLatest(ctx context.Context, channelID string) (*domain.Checkpoint, error) {
	query := `
		SELECT checkpoint_id, channel_id, start_block, end_block,
			merkle_root, previous_hash, orderer_signature, orderer_msp_id,
			created_at, row_hash
		FROM orderer.checkpoints
		WHERE channel_id = $1
		ORDER BY end_block DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, channelID)

	cp := &domain.Checkpoint{}
	var createdAt time.Time
	err := row.Scan(
		&cp.ID, &cp.ChannelID, &cp.StartBlock, &cp.EndBlock,
		&cp.MerkleRoot, &cp.PreviousCheckpointHash, &cp.OrdererSignature, &cp.OrdererMSPID,
		&createdAt, &cp.RowHash,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no checkpoints found for channel %s", channelID)
	}
	if err != nil {
		return nil, fmt.Errorf("query latest checkpoint: %w", err)
	}
	cp.CreatedAt = createdAt
	return cp, nil
}

// GetRange returns checkpoints within a block range.
func (r *CheckpointRepository) GetRange(ctx context.Context, channelID string, startBlock, endBlock uint64) ([]*domain.Checkpoint, error) {
	query := `
		SELECT checkpoint_id, channel_id, start_block, end_block,
			merkle_root, previous_hash, orderer_signature, orderer_msp_id,
			created_at, row_hash
		FROM orderer.checkpoints
		WHERE channel_id = $1 AND start_block >= $2 AND end_block <= $3
		ORDER BY start_block ASC
	`
	rows, err := r.db.QueryContext(ctx, query, channelID, startBlock, endBlock)
	if err != nil {
		return nil, fmt.Errorf("query checkpoint range: %w", err)
	}
	defer rows.Close()

	var checkpoints []*domain.Checkpoint
	for rows.Next() {
		cp := &domain.Checkpoint{}
		var createdAt time.Time
		if err := rows.Scan(
			&cp.ID, &cp.ChannelID, &cp.StartBlock, &cp.EndBlock,
			&cp.MerkleRoot, &cp.PreviousCheckpointHash, &cp.OrdererSignature, &cp.OrdererMSPID,
			&createdAt, &cp.RowHash,
		); err != nil {
			return nil, fmt.Errorf("scan checkpoint: %w", err)
		}
		cp.CreatedAt = createdAt
		checkpoints = append(checkpoints, cp)
	}
	return checkpoints, rows.Err()
}
