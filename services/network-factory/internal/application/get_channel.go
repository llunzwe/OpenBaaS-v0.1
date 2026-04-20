package application

import (
	"context"
	"fmt"

	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// GetChannelHandler retrieves a channel by ID.
type GetChannelHandler struct {
	channels domain.ChannelRepository
}

// NewGetChannelHandler creates a new handler.
func NewGetChannelHandler(channels domain.ChannelRepository) *GetChannelHandler {
	return &GetChannelHandler{channels: channels}
}

// Handle retrieves the channel.
func (h *GetChannelHandler) Handle(ctx context.Context, channelID string) (*domain.Channel, error) {
	ch, err := h.channels.FindByChannelID(ctx, channelID)
	if err != nil {
		return nil, fmt.Errorf("find channel: %w", err)
	}
	return ch, nil
}

// ListChannelsHandler lists channels for a tenant.
type ListChannelsHandler struct {
	channels domain.ChannelRepository
}

// NewListChannelsHandler creates a new handler.
func NewListChannelsHandler(channels domain.ChannelRepository) *ListChannelsHandler {
	return &ListChannelsHandler{channels: channels}
}

// ListChannelsResult contains channels and total count.
type ListChannelsResult struct {
	Channels []*domain.Channel
	Total    int
}

// Handle lists channels.
func (h *ListChannelsHandler) Handle(ctx context.Context, tenantID string, status *domain.ChannelStatus, limit, offset int) (*ListChannelsResult, error) {
	channels, err := h.channels.ListByTenant(ctx, tenantID, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list channels: %w", err)
	}
	return &ListChannelsResult{Channels: channels}, nil
}

// UpdateChannelStatusHandler updates channel status.
type UpdateChannelStatusHandler struct {
	channels domain.ChannelRepository
	audit    domain.AuditLogger
}

// NewUpdateChannelStatusHandler creates a new handler.
func NewUpdateChannelStatusHandler(channels domain.ChannelRepository, audit domain.AuditLogger) *UpdateChannelStatusHandler {
	return &UpdateChannelStatusHandler{channels: channels, audit: audit}
}

// Handle updates the status.
func (h *UpdateChannelStatusHandler) Handle(ctx context.Context, channelID string, newStatus domain.ChannelStatus, reason, actor string) (*domain.Channel, error) {
	ch, err := h.channels.FindByChannelID(ctx, channelID)
	if err != nil {
		return nil, fmt.Errorf("find channel: %w", err)
	}
	if err := ch.UpdateStatus(newStatus, reason); err != nil {
		return nil, err
	}
	if err := h.channels.UpdateStatus(ctx, ch.ID(), newStatus, reason); err != nil {
		return nil, fmt.Errorf("update status: %w", err)
	}
	_ = h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID: ch.ID(),
		Action:   fmt.Sprintf("STATUS_%s", newStatus),
		Actor:    actor,
	})
	return ch, nil
}
