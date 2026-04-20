// Package orderer provides adapters to the Fabric ordering service.
package orderer

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sync"
)

// SimulatedBlockStore holds mock block hashes for channels in-memory.
// In production, this is replaced by a gRPC connection to the Orderer's Deliver service.
type SimulatedBlockStore struct {
	mu     sync.RWMutex
	blocks map[string][][]byte // channelID -> block hashes
	height map[string]uint64   // channelID -> current height
}

// BlockFetcher retrieves block hashes from the Orderer via the Fabric Deliver service.
type BlockFetcher struct {
	store *SimulatedBlockStore
}

// NewBlockFetcher creates a new block fetcher.
func NewBlockFetcher() *BlockFetcher {
	return &BlockFetcher{
		store: &SimulatedBlockStore{
			blocks: make(map[string][][]byte),
			height: make(map[string]uint64),
		},
	}
}

// FetchBlockHashes retrieves block hashes for the given range.
// In production, this uses the Fabric Deliver service gRPC API.
func (f *BlockFetcher) FetchBlockHashes(ctx context.Context, channelID string, startBlock, endBlock uint64) ([][]byte, error) {
	f.store.mu.RLock()
	defer f.store.mu.RUnlock()

	height, ok := f.store.height[channelID]
	if !ok {
		return nil, fmt.Errorf("channel not tracked: %s", channelID)
	}

	if startBlock >= height {
		return [][]byte{}, nil // No new blocks
	}

	blocks := f.store.blocks[channelID]
	if startBlock >= uint64(len(blocks)) {
		return nil, fmt.Errorf("start block %d exceeds available blocks %d for channel %s", startBlock, len(blocks), channelID)
	}

	actualEnd := endBlock
	if actualEnd >= height {
		actualEnd = height - 1
	}
	if actualEnd >= uint64(len(blocks)) {
		actualEnd = uint64(len(blocks)) - 1
	}

	var result [][]byte
	for i := startBlock; i <= actualEnd; i++ {
		result = append(result, blocks[i])
	}
	return result, nil
}

// FetchLedgerHeight returns the current block height for a channel.
func (f *BlockFetcher) FetchLedgerHeight(ctx context.Context, channelID string) (uint64, error) {
	f.store.mu.RLock()
	defer f.store.mu.RUnlock()

	height, ok := f.store.height[channelID]
	if !ok {
		return 0, nil
	}
	return height, nil
}

// AppendBlock simulates the orderer cutting a new block (used in tests/simulations).
func (f *BlockFetcher) AppendBlock(channelID string, data []byte) {
	f.store.mu.Lock()
	defer f.store.mu.Unlock()

	hash := sha256.Sum256(data)
	f.store.blocks[channelID] = append(f.store.blocks[channelID], hash[:])
	f.store.height[channelID] = uint64(len(f.store.blocks[channelID]))
}

// Ensure BlockFetcher implements the application.BlockFetcher interface.
var _ interface {
	FetchBlockHashes(ctx context.Context, channelID string, startBlock, endBlock uint64) ([][]byte, error)
	FetchLedgerHeight(ctx context.Context, channelID string) (uint64, error)
} = (*BlockFetcher)(nil)
