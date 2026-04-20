package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// ---------------------------------------------------------------------------
// AddOrderer
// ---------------------------------------------------------------------------

// AddOrdererRequest is the input for adding an orderer.
type AddOrdererRequest struct {
	ChannelID     string
	Orderer       domain.Orderer
	ActorSPIFFEID string
}

// AddOrdererHandler orchestrates orderer addition.
type AddOrdererHandler struct {
	channels domain.ChannelRepository
	tasks    domain.ProvisioningTaskRepository
}

// NewAddOrdererHandler constructs the handler.
func NewAddOrdererHandler(channels domain.ChannelRepository, tasks domain.ProvisioningTaskRepository) *AddOrdererHandler {
	return &AddOrdererHandler{channels: channels, tasks: tasks}
}

// Handle executes the add orderer use case.
func (h *AddOrdererHandler) Handle(ctx context.Context, req AddOrdererRequest) (*domain.Channel, *domain.ProvisioningTask, error) {
	ch, err := h.channels.FindByChannelID(ctx, req.ChannelID)
	if err != nil {
		return nil, nil, fmt.Errorf("find channel: %w", err)
	}
	if err := ch.AddOrderer(req.Orderer); err != nil {
		return nil, nil, err
	}
	if err := h.channels.UpdateStatus(ctx, ch.ID(), ch.Status(), "orderer_added"); err != nil {
		return nil, nil, fmt.Errorf("update channel: %w", err)
	}

	task, err := domain.NewProvisioningTask(ch.ChannelID(), "ADD_ORDERER", "")
	if err != nil {
		return nil, nil, err
	}
	task.SetID(uuid.New().String())
	task.Start()
	if err := h.tasks.Save(ctx, task); err != nil {
		return nil, nil, fmt.Errorf("save task: %w", err)
	}
	return ch, task, nil
}

// ---------------------------------------------------------------------------
// ListOrderers
// ---------------------------------------------------------------------------

// ListOrderersHandler handles orderer listing.
type ListOrderersHandler struct {
	channels domain.ChannelRepository
}

// NewListOrderersHandler constructs the handler.
func NewListOrderersHandler(channels domain.ChannelRepository) *ListOrderersHandler {
	return &ListOrderersHandler{channels: channels}
}

// Handle executes the query by loading the channel and returning its orderers.
func (h *ListOrderersHandler) Handle(ctx context.Context, channelID string) ([]domain.Orderer, error) {
	ch, err := h.channels.FindByChannelID(ctx, channelID)
	if err != nil {
		return nil, fmt.Errorf("find channel: %w", err)
	}
	return ch.Orderers(), nil
}
