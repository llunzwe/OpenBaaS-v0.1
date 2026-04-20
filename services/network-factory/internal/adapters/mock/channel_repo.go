package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// ChannelRepository is an in-memory fake for domain.ChannelRepository.
type ChannelRepository struct {
	mu          sync.RWMutex
	channels    map[string]*domain.Channel
	byChannelID map[string]*domain.Channel
}

// NewChannelRepository creates a new fake channel repository.
func NewChannelRepository() *ChannelRepository {
	return &ChannelRepository{
		channels:    make(map[string]*domain.Channel),
		byChannelID: make(map[string]*domain.Channel),
	}
}

// Save stores the channel in memory.
func (r *ChannelRepository) Save(ctx context.Context, channel *domain.Channel) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if channel.ID() == "" {
		channel.SetID(uuid.New().String())
	}
	r.channels[channel.ID()] = channel
	r.byChannelID[channel.ChannelID()] = channel
	return nil
}

// FindByID retrieves a channel by its UUID.
func (r *ChannelRepository) FindByID(ctx context.Context, id string) (*domain.Channel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	channel, ok := r.channels[id]
	if !ok {
		return nil, fmt.Errorf("channel not found: %s", id)
	}
	return channel, nil
}

// FindByChannelID retrieves a channel by its channel ID.
func (r *ChannelRepository) FindByChannelID(ctx context.Context, channelID string) (*domain.Channel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	channel, ok := r.byChannelID[channelID]
	if !ok {
		return nil, fmt.Errorf("channel not found: %s", channelID)
	}
	return channel, nil
}

// UpdateStatus updates the status of a channel.
func (r *ChannelRepository) UpdateStatus(ctx context.Context, id string, status domain.ChannelStatus, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	channel, ok := r.channels[id]
	if !ok {
		return fmt.Errorf("channel not found: %s", id)
	}
	return channel.UpdateStatus(status, reason)
}

// ListByTenant returns all channels (tenant filtering is a no-op in the mock).
func (r *ChannelRepository) ListByTenant(ctx context.Context, tenantID string, status *domain.ChannelStatus, limit, offset int) ([]*domain.Channel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Channel
	for _, ch := range r.channels {
		if status != nil && ch.Status() != *status {
			continue
		}
		result = append(result, ch)
	}

	if offset > len(result) {
		return []*domain.Channel{}, nil
	}
	result = result[offset:]
	if limit > 0 && limit < len(result) {
		result = result[:limit]
	}
	return result, nil
}
