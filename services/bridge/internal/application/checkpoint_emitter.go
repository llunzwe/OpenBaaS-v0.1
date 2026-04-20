// Package application provides use-case handlers for the Bridge service.
//
// CheckpointEmitter runs as a background goroutine and produces cryptographic
// checkpoint receipts every N blocks. Checkpoints are persisted to PostgreSQL
// and published as NATS events for downstream consumers (Compliance, Audit Portal).
//
// ISO/IEC 27001: Information security management — audit trail integrity
// Regulatory Directive on DLT Record Keeping: Verifiable block sequence attestations
package application

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/sovereign-baas-kernel/services/bridge/internal/domain"
)

// BlockFetcher abstracts retrieval of block hashes from the Orderer.
type BlockFetcher interface {
	FetchBlockHashes(ctx context.Context, channelID string, startBlock, endBlock uint64) ([][]byte, error)
	FetchLedgerHeight(ctx context.Context, channelID string) (uint64, error)
}

// CheckpointRepository persists checkpoints.
type CheckpointRepository interface {
	Save(ctx context.Context, cp *domain.Checkpoint) (bool, error)
	GetLatest(ctx context.Context, channelID string) (*domain.Checkpoint, error)
	GetRange(ctx context.Context, channelID string, startBlock, endBlock uint64) ([]*domain.Checkpoint, error)
}

// EventPublisher publishes checkpoint events.
type EventPublisher interface {
	PublishCheckpointEmitted(ctx context.Context, cp *domain.Checkpoint) error
}

// Signer signs checkpoint data with the orderer identity key.
type Signer interface {
	Sign(data []byte) ([]byte, error)
	MSPID() string
}

// CheckpointEmitter produces cryptographic checkpoints at regular intervals.
type CheckpointEmitter struct {
	fetcher    BlockFetcher
	repo       CheckpointRepository
	publisher  EventPublisher
	signer     Signer
	logger     *slog.Logger
	interval   uint64 // blocks between checkpoints
	channels   []string
}

// NewCheckpointEmitter creates a new emitter.
func NewCheckpointEmitter(
	fetcher BlockFetcher,
	repo CheckpointRepository,
	publisher EventPublisher,
	signer Signer,
	logger *slog.Logger,
	channels []string,
) *CheckpointEmitter {
	return &CheckpointEmitter{
		fetcher:   fetcher,
		repo:      repo,
		publisher: publisher,
		signer:    signer,
		logger:    logger,
		interval:  domain.CheckpointInterval,
		channels:  channels,
	}
}

// Start begins the checkpoint emission loop. It blocks until ctx is cancelled.
func (e *CheckpointEmitter) Start(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Emit immediately on start, then periodically
	e.emitAll(ctx)

	for {
		select {
		case <-ctx.Done():
			e.logger.Info("checkpoint emitter shutting down")
			return
		case <-ticker.C:
			e.emitAll(ctx)
		}
	}
}

func (e *CheckpointEmitter) emitAll(ctx context.Context) {
	for _, channelID := range e.channels {
		if err := e.emitForChannel(ctx, channelID); err != nil {
			e.logger.Error("checkpoint emission failed",
				"channel", channelID,
				"error", err,
			)
		}
	}
}

func (e *CheckpointEmitter) emitForChannel(ctx context.Context, channelID string) error {
	latest, err := e.repo.GetLatest(ctx, channelID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			latest = &domain.Checkpoint{EndBlock: 0, ChannelID: channelID}
		} else {
			return fmt.Errorf("failed to get latest checkpoint: %w", err)
		}
	}

	startBlock := latest.EndBlock + 1

	// Query actual ledger height to determine if enough blocks exist
	ledgerHeight, err := e.fetcher.FetchLedgerHeight(ctx, channelID)
	if err != nil {
		return fmt.Errorf("fetch ledger height: %w", err)
	}

	// If we don't have enough blocks for a full interval, wait
	if ledgerHeight < startBlock+e.interval {
		e.logger.Debug("not enough blocks for checkpoint",
			"channel", channelID,
			"start_block", startBlock,
			"ledger_height", ledgerHeight,
			"interval", e.interval,
		)
		return nil
	}

	var endBlock uint64
	if math.MaxUint64-startBlock < e.interval {
		endBlock = math.MaxUint64
	} else {
		endBlock = startBlock + e.interval - 1
	}
	if endBlock >= ledgerHeight {
		endBlock = ledgerHeight - 1
	}

	e.logger.Debug("checkpoint emission",
		"channel", channelID,
		"start_block", startBlock,
		"end_block", endBlock,
		"ledger_height", ledgerHeight,
	)

	// Fetch block hashes
	hashes, err := e.fetcher.FetchBlockHashes(ctx, channelID, startBlock, endBlock)
	if err != nil {
		return fmt.Errorf("fetch block hashes: %w", err)
	}
	if len(hashes) == 0 {
		return nil // Not enough blocks yet
	}

	// Build Merkle tree
	mt := domain.NewMerkleTree(hashes)

	// Compute previous checkpoint hash
	prevHash := latest.RowHash
	if len(prevHash) == 0 {
		prevHash = make([]byte, 32)
	}

	createdAt := time.Now().UTC()

	// Build checkpoint (unsigned first, so CreatedAt is included in signature)
	cp := &domain.Checkpoint{
		ID:                     fmt.Sprintf("cp-%s-%d-%d", channelID, startBlock, endBlock),
		ChannelID:              channelID,
		StartBlock:             startBlock,
		EndBlock:               startBlock + uint64(len(hashes)) - 1,
		MerkleRoot:             mt.Root,
		PreviousCheckpointHash: prevHash,
		OrdererMSPID:           e.signer.MSPID(),
		CreatedAt:              createdAt,
		BlockHashes:            hashes,
	}

	// Sign
	sigData := fmt.Sprintf("%s|%d|%d|%s|%s|%s",
		channelID, startBlock, endBlock,
		fmt.Sprintf("%x", mt.Root),
		fmt.Sprintf("%x", prevHash),
		createdAt.UTC().Format(time.RFC3339Nano),
	)
	signature, err := e.signer.Sign([]byte(sigData))
	if err != nil {
		return fmt.Errorf("sign checkpoint: %w", err)
	}
	cp.OrdererSignature = signature
	cp.RowHash = cp.ComputeRowHash()

	if err := cp.Validate(); err != nil {
		return fmt.Errorf("checkpoint validation: %w", err)
	}

	inserted, err := e.repo.Save(ctx, cp)
	if err != nil {
		return fmt.Errorf("persist checkpoint: %w", err)
	}

	if inserted {
		if err := e.publisher.PublishCheckpointEmitted(ctx, cp); err != nil {
			e.logger.Warn("failed to publish checkpoint event", "error", err)
			// Non-fatal: checkpoint is already persisted
		}
	}

	e.logger.Info("checkpoint emitted",
		"checkpoint_id", cp.ID,
		"channel", channelID,
		"start_block", cp.StartBlock,
		"end_block", cp.EndBlock,
		"merkle_root", fmt.Sprintf("%x", cp.MerkleRoot),
	)
	return nil
}
