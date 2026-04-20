package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// ChannelRepository is a PostgreSQL adapter.
type ChannelRepository struct {
	db *sql.DB
}

// NewChannelRepository creates a new repository.
func NewChannelRepository(db *sql.DB) *ChannelRepository {
	return &ChannelRepository{db: db}
}

// Save stores a channel.
func (r *ChannelRepository) Save(ctx context.Context, ch *domain.Channel) error {
	query := `
		INSERT INTO channels (id, channel_id, consortium_name, member_msp_ids, endorsement_policy, peer_count, required_locations, capabilities, status, genesis_block_hash, created_at, updated_at, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13)
		ON CONFLICT (id) DO UPDATE SET
			channel_id = EXCLUDED.channel_id,
			consortium_name = EXCLUDED.consortium_name,
			member_msp_ids = EXCLUDED.member_msp_ids,
			endorsement_policy = EXCLUDED.endorsement_policy,
			peer_count = EXCLUDED.peer_count,
			required_locations = EXCLUDED.required_locations,
			capabilities = EXCLUDED.capabilities,
			status = EXCLUDED.status,
			genesis_block_hash = EXCLUDED.genesis_block_hash,
			updated_at = EXCLUDED.updated_at,
			updated_by = EXCLUDED.updated_by
	`
	_, err := r.db.ExecContext(ctx, query,
		ch.ID(), ch.ChannelID(), ch.ConsortiumName(), pq.Array(ch.MemberMSPIDs()),
		ch.EndorsementPolicy(), ch.PeerCount(), pq.Array(ch.RequiredLocations()),
		pq.Array(ch.Capabilities()), ch.Status(), ch.GenesisBlockHash(),
		ch.CreatedAt(), ch.UpdatedAt(), ch.CreatedBy(), ch.UpdatedBy(),
	)
	return err
}

// FindByID finds by internal ID.
func (r *ChannelRepository) FindByID(ctx context.Context, id string) (*domain.Channel, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, channel_id, consortium_name, member_msp_ids, endorsement_policy, peer_count, required_locations, capabilities, status, genesis_block_hash, created_at, updated_at, created_by, updated_by FROM channels WHERE id = $1`, id)
	return r.scanChannel(row)
}

// FindByChannelID finds by channel ID.
func (r *ChannelRepository) FindByChannelID(ctx context.Context, channelID string) (*domain.Channel, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, channel_id, consortium_name, member_msp_ids, endorsement_policy, peer_count, required_locations, capabilities, status, genesis_block_hash, created_at, updated_at, created_by, updated_by FROM channels WHERE channel_id = $1`, channelID)
	return r.scanChannel(row)
}

// ListByTenant lists channels (mock returns all).
func (r *ChannelRepository) ListByTenant(ctx context.Context, tenantID string, status *domain.ChannelStatus, limit, offset int) ([]*domain.Channel, error) {
	query := `SELECT id, channel_id, consortium_name, member_msp_ids, endorsement_policy, peer_count, required_locations, capabilities, status, genesis_block_hash, created_at, updated_at, created_by, updated_by FROM channels`
	args := []interface{}{}
	if status != nil {
		query += ` WHERE status = $1`
		args = append(args, string(*status))
	}
	query += ` LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)
	args = append(args, limit, offset)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*domain.Channel
	for rows.Next() {
		ch, err := r.scanChannel(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, ch)
	}
	return result, rows.Err()
}

// UpdateStatus updates status.
func (r *ChannelRepository) UpdateStatus(ctx context.Context, id string, status domain.ChannelStatus, reason string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE channels SET status = $1, updated_at = NOW() WHERE id = $2`, string(status), id)
	return err
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func (r *ChannelRepository) scanChannel(row scanner) (*domain.Channel, error) {
	var id, channelID, consortiumName, endorsementPolicy, status, createdBy, updatedBy string
	var memberMSPIDs []string
	var requiredLocations []domain.FactorySiteLocation
	var capabilities []domain.ChannelCapability
	var genesisBlockHash []byte
	var peerCount int
	var createdAt, updatedAt time.Time

	err := row.Scan(&id, &channelID, &consortiumName, pq.Array(&memberMSPIDs), &endorsementPolicy, &peerCount, pq.Array(&requiredLocations), pq.Array(&capabilities), &status, &genesisBlockHash, &createdAt, &updatedAt, &createdBy, &updatedBy)
	if err != nil {
		return nil, err
	}

	ch := domain.ReconstructChannel(id, channelID, consortiumName, memberMSPIDs, endorsementPolicy, peerCount, requiredLocations, capabilities, domain.ChannelStatus(status), genesisBlockHash, createdAt, updatedAt, createdBy, updatedBy, nil, nil)
	return ch, nil
}
