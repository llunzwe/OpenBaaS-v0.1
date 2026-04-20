// Package application provides use-case handlers for the Bridge service.
package application

import (
	"context"
	"log/slog"

	bridgev1 "github.com/sovereign-baas-kernel/gen/go/control/bridge/v1"
	fabricv1 "github.com/sovereign-baas-kernel/gen/go/data/fabric/v1"
)

// QueryHandler handles read-only ledger queries against the Data Plane.
type QueryHandler struct {
	logger *slog.Logger
}

// NewQueryHandler creates a new QueryHandler.
func NewQueryHandler(logger *slog.Logger) *QueryHandler {
	return &QueryHandler{logger: logger}
}

// GetBlockByNumber queries a block by its number.
func (h *QueryHandler) GetBlockByNumber(ctx context.Context, req *bridgev1.GetBlockByNumberRequest) (*bridgev1.GetBlockByNumberResponse, error) {
	h.logger.Info("GetBlockByNumber", "channel_id", req.GetChannelId(), "block", req.GetBlockNumber())
	return &bridgev1.GetBlockByNumberResponse{
		Result: &bridgev1.GetBlockByNumberResponse_Block{
			Block: &fabricv1.FabricBlock{
				BlockNumber: req.GetBlockNumber(),
				BlockHash:   []byte("stub-hash"),
			},
		},
	}, nil
}

// GetBlockByHash queries a block by its hash.
func (h *QueryHandler) GetBlockByHash(ctx context.Context, req *bridgev1.GetBlockByHashRequest) (*bridgev1.GetBlockByHashResponse, error) {
	h.logger.Info("GetBlockByHash", "channel_id", req.GetChannelId())
	return &bridgev1.GetBlockByHashResponse{
		Result: &bridgev1.GetBlockByHashResponse_Block{
			Block: &fabricv1.FabricBlock{
				BlockNumber: 0,
				BlockHash:   req.GetBlockHash(),
			},
		},
	}, nil
}

// GetTransactionByID queries a transaction by its ID.
func (h *QueryHandler) GetTransactionByID(ctx context.Context, req *bridgev1.GetTransactionByIDRequest) (*bridgev1.GetTransactionByIDResponse, error) {
	h.logger.Info("GetTransactionByID", "channel_id", req.GetChannelId(), "tx_id", req.GetTransactionId())
	return &bridgev1.GetTransactionByIDResponse{
		Result: &bridgev1.GetTransactionByIDResponse_Envelope{
			Envelope: &fabricv1.FabricTransactionEnvelope{
				TransactionId: req.GetTransactionId(),
				RawEnvelope:   []byte("stub-envelope"),
			},
		},
	}, nil
}

// QueryChainInfo queries high-level chain information.
func (h *QueryHandler) QueryChainInfo(ctx context.Context, req *bridgev1.BridgeQueryChainInfoRequest) (*bridgev1.BridgeQueryChainInfoResponse, error) {
	h.logger.Info("QueryChainInfo", "channel_id", req.GetChannelId())
	return &bridgev1.BridgeQueryChainInfoResponse{
		Result: &bridgev1.BridgeQueryChainInfoResponse_ChainInfo{
			ChainInfo: &fabricv1.QueryChainInfoResponse{
				Height:            1,
				CurrentBlockHash:  []byte("stub-hash"),
				PreviousBlockHash: []byte("stub-prev-hash"),
			},
		},
	}, nil
}

// QueryChannels returns the list of channels a peer has joined.
func (h *QueryHandler) QueryChannels(ctx context.Context, req *bridgev1.BridgeQueryChannelsRequest) (*bridgev1.BridgeQueryChannelsResponse, error) {
	h.logger.Info("QueryChannels", "target_peer", req.GetTargetPeer())
	return &bridgev1.BridgeQueryChannelsResponse{
		Result: &bridgev1.BridgeQueryChannelsResponse_Channels{
			Channels: &fabricv1.QueryChannelsResponse{
				Channels: []*fabricv1.ChannelInfo{
					{ChannelId: "stub-channel"},
				},
			},
		},
	}, nil
}

// QueryInstalledChaincodes returns chaincodes installed on a peer.
func (h *QueryHandler) QueryInstalledChaincodes(ctx context.Context, req *bridgev1.BridgeQueryInstalledChaincodesRequest) (*bridgev1.BridgeQueryInstalledChaincodesResponse, error) {
	h.logger.Info("QueryInstalledChaincodes", "target_peer", req.GetTargetPeer())
	return &bridgev1.BridgeQueryInstalledChaincodesResponse{
		Result: &bridgev1.BridgeQueryInstalledChaincodesResponse_Chaincodes{
			Chaincodes: &fabricv1.QueryInstalledChaincodesResponse{
				Chaincodes: []*fabricv1.InstalledChaincodeInfo{
					{PackageId: "stub-package-id", Label: "stub-label"},
				},
			},
		},
	}, nil
}

// QueryChaincodeDefinitions returns committed chaincode definitions on a channel.
func (h *QueryHandler) QueryChaincodeDefinitions(ctx context.Context, req *bridgev1.QueryChaincodeDefinitionsRequest) (*bridgev1.QueryChaincodeDefinitionsResponse, error) {
	h.logger.Info("QueryChaincodeDefinitions", "channel_id", req.GetChannelId())
	return &bridgev1.QueryChaincodeDefinitionsResponse{
		Result: &bridgev1.QueryChaincodeDefinitionsResponse_Definitions{
			Definitions: &fabricv1.QueryCommittedChaincodesResponse{
				Definitions: []*fabricv1.ChaincodeDefinition{
					{Name: "stub-cc", Version: "1.0", Sequence: 1},
				},
			},
		},
	}, nil
}

// CheckCommitReadiness checks whether a chaincode definition is ready to be committed.
func (h *QueryHandler) CheckCommitReadiness(ctx context.Context, req *bridgev1.BridgeCheckCommitReadinessRequest) (*bridgev1.BridgeCheckCommitReadinessResponse, error) {
	h.logger.Info("CheckCommitReadiness", "channel_id", req.GetChannelId(), "chaincode", req.GetChaincodeName())
	return &bridgev1.BridgeCheckCommitReadinessResponse{
		Result: &bridgev1.BridgeCheckCommitReadinessResponse_Readiness{
			Readiness: &fabricv1.CheckCommitReadinessResponse{
				Approvals: map[string]bool{"MSP1": true},
			},
		},
	}, nil
}

// QueryCommittedChaincode returns the committed definition for a chaincode.
func (h *QueryHandler) QueryCommittedChaincode(ctx context.Context, req *bridgev1.BridgeQueryCommittedChaincodeRequest) (*bridgev1.BridgeQueryCommittedChaincodeResponse, error) {
	h.logger.Info("QueryCommittedChaincode", "channel_id", req.GetChannelId(), "chaincode", req.GetChaincodeName())
	return &bridgev1.BridgeQueryCommittedChaincodeResponse{
		Result: &bridgev1.BridgeQueryCommittedChaincodeResponse_Committed{
			Committed: &fabricv1.QueryCommittedChaincodeResponse{
				Definition: &fabricv1.ChaincodeDefinition{
					Name:    req.GetChaincodeName(),
					Version: "1.0",
					Sequence: 1,
				},
			},
		},
	}, nil
}
