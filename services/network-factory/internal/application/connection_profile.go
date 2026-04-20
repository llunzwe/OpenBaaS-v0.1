package application

import (
	"context"
	"fmt"

	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// GetConnectionProfileHandler handles connection profile retrieval.
type GetConnectionProfileHandler struct {
	channels domain.ChannelRepository
}

// NewGetConnectionProfileHandler constructs the handler.
func NewGetConnectionProfileHandler(channels domain.ChannelRepository) *GetConnectionProfileHandler {
	return &GetConnectionProfileHandler{channels: channels}
}

// Handle executes the query.
func (h *GetConnectionProfileHandler) Handle(ctx context.Context, channelID string) (*domain.ConnectionProfile, error) {
	ch, err := h.channels.FindByChannelID(ctx, channelID)
	if err != nil {
		return nil, fmt.Errorf("find channel: %w", err)
	}
	return ch.GetConnectionProfile(), nil
}
