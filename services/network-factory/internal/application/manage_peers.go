package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// ---------------------------------------------------------------------------
// AddPeer
// ---------------------------------------------------------------------------

// AddPeerRequest is the input for adding a peer.
type AddPeerRequest struct {
	ChannelID     string
	Peer          domain.Peer
	ActorSPIFFEID string
}

// AddPeerHandler orchestrates peer addition.
type AddPeerHandler struct {
	channels domain.ChannelRepository
	tasks    domain.ProvisioningTaskRepository
}

// NewAddPeerHandler constructs the handler.
func NewAddPeerHandler(channels domain.ChannelRepository, tasks domain.ProvisioningTaskRepository) *AddPeerHandler {
	return &AddPeerHandler{channels: channels, tasks: tasks}
}

// Handle executes the add peer use case.
func (h *AddPeerHandler) Handle(ctx context.Context, req AddPeerRequest) (*domain.Channel, *domain.ProvisioningTask, error) {
	ch, err := h.channels.FindByChannelID(ctx, req.ChannelID)
	if err != nil {
		return nil, nil, fmt.Errorf("find channel: %w", err)
	}
	if err := ch.AddPeer(req.Peer); err != nil {
		return nil, nil, err
	}
	if err := h.channels.UpdateStatus(ctx, ch.ID(), ch.Status(), "peer_added"); err != nil {
		return nil, nil, fmt.Errorf("update channel: %w", err)
	}

	task, err := domain.NewProvisioningTask(ch.ChannelID(), "ADD_PEER", "")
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
// RemovePeer
// ---------------------------------------------------------------------------

// RemovePeerRequest is the input for removing a peer.
type RemovePeerRequest struct {
	ChannelID     string
	MSPID         string
	Reason        string
	ActorSPIFFEID string
}

// RemovePeerHandler orchestrates peer removal.
type RemovePeerHandler struct {
	channels domain.ChannelRepository
	tasks    domain.ProvisioningTaskRepository
}

// NewRemovePeerHandler constructs the handler.
func NewRemovePeerHandler(channels domain.ChannelRepository, tasks domain.ProvisioningTaskRepository) *RemovePeerHandler {
	return &RemovePeerHandler{channels: channels, tasks: tasks}
}

// Handle executes the remove peer use case.
func (h *RemovePeerHandler) Handle(ctx context.Context, req RemovePeerRequest) (*domain.Channel, *domain.ProvisioningTask, error) {
	ch, err := h.channels.FindByChannelID(ctx, req.ChannelID)
	if err != nil {
		return nil, nil, fmt.Errorf("find channel: %w", err)
	}
	if err := ch.RemovePeer(req.MSPID, req.Reason); err != nil {
		return nil, nil, err
	}
	if err := h.channels.UpdateStatus(ctx, ch.ID(), ch.Status(), "peer_removed"); err != nil {
		return nil, nil, fmt.Errorf("update channel: %w", err)
	}

	task, err := domain.NewProvisioningTask(ch.ChannelID(), "REMOVE_PEER", "")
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
// ListPeers
// ---------------------------------------------------------------------------

// ListPeersHandler handles peer listing.
type ListPeersHandler struct {
	channels domain.ChannelRepository
}

// NewListPeersHandler constructs the handler.
func NewListPeersHandler(channels domain.ChannelRepository) *ListPeersHandler {
	return &ListPeersHandler{channels: channels}
}

// Handle executes the query. Since the repository does not expose ListPeers directly,
// we load the channel and return its peers.
func (h *ListPeersHandler) Handle(ctx context.Context, channelID string, role *domain.PeerRole, location *domain.FactorySiteLocation) ([]domain.Peer, error) {
	ch, err := h.channels.FindByChannelID(ctx, channelID)
	if err != nil {
		return nil, fmt.Errorf("find channel: %w", err)
	}
	peers := ch.Peers()
	var result []domain.Peer
	for _, p := range peers {
		if role != nil && p.Role() != *role {
			continue
		}
		if location != nil && p.Location() != *location {
			continue
		}
		result = append(result, p)
	}
	return result, nil
}
