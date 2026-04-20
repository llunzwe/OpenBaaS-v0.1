// Package application provides use-case handlers for the Bridge service.
package application

import (
	"context"
	"log/slog"

	bridgev1 "github.com/sovereign-baas-kernel/gen/go/control/bridge/v1"
)

// EndorserHandler handles endorsement operations against Fabric peers.
type EndorserHandler struct {
	logger *slog.Logger
}

// NewEndorserHandler creates a new EndorserHandler.
func NewEndorserHandler(logger *slog.Logger) *EndorserHandler {
	return &EndorserHandler{logger: logger}
}

// ProcessProposal submits a transaction proposal for endorsement.
func (h *EndorserHandler) ProcessProposal(ctx context.Context, req *bridgev1.ProcessProposalRequest) (*bridgev1.ProcessProposalResponse, error) {
	h.logger.Info("ProcessProposal", "channel_id", req.GetChannelId(), "chaincode", req.GetChaincodeId(), "function", req.GetFunction())
	return &bridgev1.ProcessProposalResponse{
		Result: &bridgev1.ProcessProposalResponse_Success{
			Success: &bridgev1.ProposalSuccess{
				ResponsePayload:  []byte("stub-payload"),
				ReadWriteSet:     []byte("stub-rwset"),
				Endorsement:      []byte("stub-endorsement"),
				EndorserMspId:    "MSP1",
				EndorserEndpoint: req.GetTargetPeer(),
				Status:           200,
				Message:          "success",
				LatencyMs:        42,
			},
		},
	}, nil
}
