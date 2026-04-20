package mock

import (
	"context"

	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// EventPublisher is a no-op mock.
type EventPublisher struct{}

// NewEventPublisher creates a new mock event publisher.
func NewEventPublisher() *EventPublisher { return &EventPublisher{} }

// PublishChannelCreated is a no-op.
func (e *EventPublisher) PublishChannelCreated(ctx context.Context, event domain.ChannelCreatedEvent) error { return nil }

// PublishPeerAdded is a no-op.
func (e *EventPublisher) PublishPeerAdded(ctx context.Context, event domain.PeerAddedEvent) error { return nil }

// PublishOrdererAdded is a no-op.
func (e *EventPublisher) PublishOrdererAdded(ctx context.Context, event domain.OrdererAddedEvent) error { return nil }
