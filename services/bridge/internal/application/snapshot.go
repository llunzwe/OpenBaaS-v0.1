// Package application provides use-case handlers for the Bridge service.
package application

import (
	"context"
	"log/slog"
	"time"

	bridgev1 "github.com/sovereign-baas-kernel/gen/go/control/bridge/v1"
	fabricv1 "github.com/sovereign-baas-kernel/gen/go/data/fabric/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// SnapshotHandler handles snapshot operations for channel bootstrapping.
type SnapshotHandler struct {
	logger *slog.Logger
}

// NewSnapshotHandler creates a new SnapshotHandler.
func NewSnapshotHandler(logger *slog.Logger) *SnapshotHandler {
	return &SnapshotHandler{logger: logger}
}

// RequestSnapshot requests a snapshot from a peer.
func (h *SnapshotHandler) RequestSnapshot(ctx context.Context, req *bridgev1.RequestSnapshotRequest) (*bridgev1.RequestSnapshotResponse, error) {
	h.logger.Info("RequestSnapshot", "channel_id", req.GetChannelId())
	return &bridgev1.RequestSnapshotResponse{
		Result: &bridgev1.RequestSnapshotResponse_Success{
			Success: &bridgev1.SnapshotRequestSuccess{
				SnapshotId:   "stub-snapshot-id",
				BlockNumber:  100,
				RequestedAt:  timestamppb.New(time.Now()),
			},
		},
	}, nil
}

// CancelSnapshot cancels an in-progress snapshot.
func (h *SnapshotHandler) CancelSnapshot(ctx context.Context, req *bridgev1.CancelSnapshotRequest) (*bridgev1.CancelSnapshotResponse, error) {
	h.logger.Info("CancelSnapshot", "channel_id", req.GetChannelId(), "snapshot_id", req.GetSnapshotId())
	return &bridgev1.CancelSnapshotResponse{
		Result: &bridgev1.CancelSnapshotResponse_Success{
			Success: &bridgev1.CancelSnapshotSuccess{
				SnapshotId:  req.GetSnapshotId(),
				CancelledAt: timestamppb.New(time.Now()),
			},
		},
	}, nil
}

// QuerySnapshotStatus queries the status of a snapshot.
func (h *SnapshotHandler) QuerySnapshotStatus(ctx context.Context, req *bridgev1.QuerySnapshotStatusRequest) (*bridgev1.QuerySnapshotStatusResponse, error) {
	h.logger.Info("QuerySnapshotStatus", "channel_id", req.GetChannelId(), "snapshot_id", req.GetSnapshotId())
	return &bridgev1.QuerySnapshotStatusResponse{
		Result: &bridgev1.QuerySnapshotStatusResponse_Status{
			Status: &fabricv1.SnapshotStatus{
				ChannelId:       req.GetChannelId(),
				BlockNumber:     100,
				State:           fabricv1.SnapshotState_SNAPSHOT_STATE_COMPLETED,
				ProgressPercent: 100,
				StoragePath:     "/var/snapshots/stub",
			},
		},
	}, nil
}

// JoinBySnapshot joins a peer to a channel using a snapshot.
func (h *SnapshotHandler) JoinBySnapshot(ctx context.Context, req *bridgev1.JoinBySnapshotRequest) (*bridgev1.JoinBySnapshotResponse, error) {
	h.logger.Info("JoinBySnapshot", "channel_id", req.GetChannelId(), "peer", req.GetTargetPeer())
	return &bridgev1.JoinBySnapshotResponse{
		Result: &bridgev1.JoinBySnapshotResponse_Success{
			Success: &bridgev1.JoinBySnapshotSuccess{
				TaskId:    "stub-task-id",
				StartedAt: timestamppb.New(time.Now()),
			},
		},
	}, nil
}

// JoinBySnapshotStatus queries the status of a join-by-snapshot operation.
func (h *SnapshotHandler) JoinBySnapshotStatus(ctx context.Context, req *bridgev1.JoinBySnapshotStatusRequest) (*bridgev1.JoinBySnapshotStatusResponse, error) {
	h.logger.Info("JoinBySnapshotStatus", "channel_id", req.GetChannelId(), "peer", req.GetTargetPeer())
	return &bridgev1.JoinBySnapshotStatusResponse{
		Result: &bridgev1.JoinBySnapshotStatusResponse_Status{
			Status: &bridgev1.JoinBySnapshotStatus{
				InProgress:     false,
				ProgressPercent: 100,
				CompletedAt:    timestamppb.New(time.Now()),
			},
		},
	}, nil
}
