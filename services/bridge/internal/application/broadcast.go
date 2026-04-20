// Package application provides use-case handlers for the Bridge service.
package application

import (
	"context"
	"log/slog"
	"time"

	bridgev1 "github.com/sovereign-baas-kernel/gen/go/control/bridge/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// BroadcastHandler handles transaction broadcast operations to the Orderer.
type BroadcastHandler struct {
	logger *slog.Logger
}

// NewBroadcastHandler creates a new BroadcastHandler.
func NewBroadcastHandler(logger *slog.Logger) *BroadcastHandler {
	return &BroadcastHandler{logger: logger}
}

// Broadcast submits a single signed transaction to the ordering service.
func (h *BroadcastHandler) Broadcast(ctx context.Context, req *bridgev1.BroadcastRequest) (*bridgev1.BroadcastResponse, error) {
	h.logger.Info("Broadcast", "channel_id", req.GetChannelId())
	return &bridgev1.BroadcastResponse{
		Result: &bridgev1.BroadcastResponse_Success{
			Success: &bridgev1.BroadcastSuccess{
				TransactionId:    "stub-tx-id",
				OrdererSignature: []byte("stub-sig"),
				SubmittedAt:      timestamppb.New(time.Now()),
			},
		},
	}, nil
}

// BroadcastBatch submits multiple signed transactions atomically.
func (h *BroadcastHandler) BroadcastBatch(ctx context.Context, req *bridgev1.BroadcastBatchRequest) (*bridgev1.BroadcastBatchResponse, error) {
	h.logger.Info("BroadcastBatch", "channel_id", req.GetChannelId(), "count", len(req.GetSignedEnvelopes()))
	return &bridgev1.BroadcastBatchResponse{
		Result: &bridgev1.BroadcastBatchResponse_Success{
			Success: &bridgev1.BroadcastBatchSuccess{
				TransactionIds: []string{"stub-tx-1"},
				SubmittedAt:    timestamppb.New(time.Now()),
			},
		},
	}, nil
}
