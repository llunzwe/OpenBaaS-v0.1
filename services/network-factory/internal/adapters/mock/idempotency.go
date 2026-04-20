package mock

import (
	"context"
	"sync"
)

// IdempotencyStore is an in-memory mock.
type IdempotencyStore struct {
	mu   sync.RWMutex
	data map[string]string
}

// NewIdempotencyStore creates a new mock store.
func NewIdempotencyStore() *IdempotencyStore {
	return &IdempotencyStore{data: make(map[string]string)}
}

// GetChannelID gets the channel ID.
func (s *IdempotencyStore) GetChannelID(ctx context.Context, correlationID string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[correlationID], nil
}

// SetChannelID sets the channel ID.
func (s *IdempotencyStore) SetChannelID(ctx context.Context, correlationID, channelID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[correlationID] = channelID
	return nil
}
