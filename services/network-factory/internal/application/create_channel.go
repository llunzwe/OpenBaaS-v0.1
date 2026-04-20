package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// CreateChannelHandler orchestrates channel creation.
type CreateChannelHandler struct {
	channels   domain.ChannelRepository
	tasks      domain.ProvisioningTaskRepository
	events     domain.EventPublisher
	audit      domain.AuditLogger
	idempotency domain.IdempotencyStore
}

// NewCreateChannelHandler creates a new handler.
func NewCreateChannelHandler(channels domain.ChannelRepository, tasks domain.ProvisioningTaskRepository, events domain.EventPublisher, audit domain.AuditLogger, idempotency domain.IdempotencyStore) *CreateChannelHandler {
	return &CreateChannelHandler{channels: channels, tasks: tasks, events: events, audit: audit, idempotency: idempotency}
}

// CreateChannelRequest is the input for creating a channel.
type CreateChannelRequest struct {
	ChannelID         string
	ConsortiumName    string
	MemberMSPIDs      []string
	EndorsementPolicy string
	PeerCount         int
	RequiredLocations []domain.FactorySiteLocation
	Capabilities      []domain.ChannelCapability
	CreatedBy         string
	TenantID          string
	CorrelationID     string
}

// CreateChannelResult contains the created channel and task.
type CreateChannelResult struct {
	Channel *domain.Channel
	Task    *domain.ProvisioningTask
}

// Handle creates a new channel and provisioning task.
func (h *CreateChannelHandler) Handle(ctx context.Context, req CreateChannelRequest) (*CreateChannelResult, error) {
	if req.CorrelationID != "" {
		existing, err := h.idempotency.GetChannelID(ctx, req.CorrelationID)
		if err == nil && existing != "" {
			ch, err := h.channels.FindByID(ctx, existing)
			if err == nil {
				return &CreateChannelResult{Channel: ch}, nil
			}
		}
	}

	ch, err := domain.NewChannel(req.ChannelID, req.ConsortiumName, req.EndorsementPolicy, req.MemberMSPIDs, req.PeerCount, req.RequiredLocations, req.Capabilities, req.CreatedBy)
	if err != nil {
		return nil, err
	}
	ch.SetID(uuid.New().String())

	if err := h.channels.Save(ctx, ch); err != nil {
		return nil, fmt.Errorf("save channel: %w", err)
	}

	task, err := domain.NewProvisioningTask(ch.ChannelID(), "CREATE_CHANNEL", req.CorrelationID)
	if err != nil {
		return nil, err
	}
	task.SetID(uuid.New().String())
	task.Start()

	if err := h.tasks.Save(ctx, task); err != nil {
		return nil, fmt.Errorf("save task: %w", err)
	}

	if req.CorrelationID != "" {
		_ = h.idempotency.SetChannelID(ctx, req.CorrelationID, ch.ID())
	}

	_ = h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID: ch.ID(),
		Action:   "CHANNEL_CREATED",
		Actor:    req.CreatedBy,
	})

	_ = h.events.PublishChannelCreated(ctx, domain.ChannelCreatedEvent{
		ChannelID:      ch.ChannelID(),
		ConsortiumName: ch.ConsortiumName(),
		MemberMSPIDs:   ch.MemberMSPIDs(),
		TenantID:       req.TenantID,
	})

	return &CreateChannelResult{Channel: ch, Task: task}, nil
}
