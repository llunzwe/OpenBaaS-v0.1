// Package application provides use-case handlers for the Bridge service.
package application

import (
	"context"
	"log/slog"

	bridgev1 "github.com/sovereign-baas-kernel/gen/go/control/bridge/v1"
	fabricv1 "github.com/sovereign-baas-kernel/gen/go/data/fabric/v1"
)

// DeliverHandler handles block delivery operations from the Data Plane.
type DeliverHandler struct {
	logger *slog.Logger
}

// NewDeliverHandler creates a new DeliverHandler.
func NewDeliverHandler(logger *slog.Logger) *DeliverHandler {
	return &DeliverHandler{logger: logger}
}

// Deliver returns a stub list of full blocks.
func (h *DeliverHandler) Deliver(ctx context.Context, req *bridgev1.DeliverRequest) ([]*fabricv1.FabricBlock, error) {
	h.logger.Info("Deliver", "channel_id", req.GetChannelId())
	return []*fabricv1.FabricBlock{
		{
			BlockNumber: 0,
			BlockHash:   []byte("stub-hash"),
		},
	}, nil
}

// DeliverFiltered returns a stub list of filtered blocks.
func (h *DeliverHandler) DeliverFiltered(ctx context.Context, req *bridgev1.DeliverRequest) ([]*fabricv1.FilteredBlock, error) {
	h.logger.Info("DeliverFiltered", "channel_id", req.GetChannelId())
	return []*fabricv1.FilteredBlock{
		{
			ChannelId:   req.GetChannelId(),
			BlockNumber: 0,
			BlockHash:   []byte("stub-hash"),
		},
	}, nil
}

// DeliverWithPrivateData returns a stub list of blocks with private data.
func (h *DeliverHandler) DeliverWithPrivateData(ctx context.Context, req *bridgev1.DeliverRequest) ([]*fabricv1.PrivateDataBlock, error) {
	h.logger.Info("DeliverWithPrivateData", "channel_id", req.GetChannelId())
	return []*fabricv1.PrivateDataBlock{
		{
			Block: &fabricv1.FabricBlock{
				BlockNumber: 0,
				BlockHash:   []byte("stub-hash"),
			},
		},
	}, nil
}

// SeekPosition returns the current stream position.
func (h *DeliverHandler) SeekPosition(ctx context.Context, req *bridgev1.SeekPositionRequest) (*bridgev1.SeekPositionResponse, error) {
	h.logger.Info("SeekPosition", "channel_id", req.GetChannelId())
	return &bridgev1.SeekPositionResponse{
		CurrentBlockNumber: 0,
		CurrentBlockHash:   []byte("stub-hash"),
		IsStreaming:        false,
	}, nil
}
