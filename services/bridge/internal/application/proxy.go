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

// ProxyHandler handles administrative proxy operations to the Data Plane.
type ProxyHandler struct {
	logger *slog.Logger
}

// NewProxyHandler creates a new ProxyHandler.
func NewProxyHandler(logger *slog.Logger) *ProxyHandler {
	return &ProxyHandler{logger: logger}
}

// CreateChannel proxies a channel creation request to Fabric.
func (h *ProxyHandler) CreateChannel(ctx context.Context, req *bridgev1.BridgeCreateChannelRequest) (*bridgev1.BridgeCreateChannelResponse, error) {
	h.logger.Info("CreateChannel", "correlation_id", req.GetContext().GetCorrelationId())
	return &bridgev1.BridgeCreateChannelResponse{
		Result: &bridgev1.BridgeCreateChannelResponse_Success{
			Success: &bridgev1.BridgeCreateChannelSuccess{
				ChannelId:   "stub-channel",
				BlockNumber: 0,
				BlockHash:   []byte("stub-hash"),
			},
		},
	}, nil
}

// SubmitConfigUpdate proxies a configuration update to Fabric.
func (h *ProxyHandler) SubmitConfigUpdate(ctx context.Context, req *bridgev1.SubmitConfigUpdateRequest) (*bridgev1.SubmitConfigUpdateResponse, error) {
	h.logger.Info("SubmitConfigUpdate", "channel_id", req.GetChannelId())
	return &bridgev1.SubmitConfigUpdateResponse{
		Result: &bridgev1.SubmitConfigUpdateResponse_Success{
			Success: &bridgev1.SubmitConfigUpdateSuccess{
				BlockNumber: 1,
				BlockHash:   []byte("stub-config-hash"),
			},
		},
	}, nil
}

// InstallChaincode installs a chaincode package on a peer.
func (h *ProxyHandler) InstallChaincode(ctx context.Context, peerEndpoint string, packageBytes []byte) (*bridgev1.BridgeInstallChaincodeResponse, error) {
	h.logger.Info("InstallChaincode", "peer", peerEndpoint, "package_size", len(packageBytes))
	return &bridgev1.BridgeInstallChaincodeResponse{
		Result: &bridgev1.BridgeInstallChaincodeResponse_Success{
			Success: &bridgev1.BridgeInstallChaincodeSuccess{
				Label:        "stub-label",
				PackageId:    "stub-package-id",
				PeerEndpoint: peerEndpoint,
			},
		},
	}, nil
}

// ApproveChaincode approves a chaincode definition for a channel.
func (h *ProxyHandler) ApproveChaincode(ctx context.Context, req *bridgev1.BridgeApproveChaincodeRequest) (*bridgev1.BridgeApproveChaincodeResponse, error) {
	h.logger.Info("ApproveChaincode", "channel_id", req.GetChannelId(), "chaincode", req.GetChaincodeName())
	return &bridgev1.BridgeApproveChaincodeResponse{
		Result: &bridgev1.BridgeApproveChaincodeResponse_Success{
			Success: &bridgev1.BridgeApproveChaincodeSuccess{
				BlockNumber: 1,
				BlockHash:   []byte("stub-approval-hash"),
			},
		},
	}, nil
}

// CommitChaincode commits a chaincode definition to a channel.
func (h *ProxyHandler) CommitChaincode(ctx context.Context, req *bridgev1.BridgeCommitChaincodeRequest) (*bridgev1.BridgeCommitChaincodeResponse, error) {
	h.logger.Info("CommitChaincode", "channel_id", req.GetChannelId(), "chaincode", req.GetChaincodeName())
	return &bridgev1.BridgeCommitChaincodeResponse{
		Result: &bridgev1.BridgeCommitChaincodeResponse_Success{
			Success: &bridgev1.BridgeCommitChaincodeSuccess{
				BlockNumber: 1,
				BlockHash:   []byte("stub-commit-hash"),
			},
		},
	}, nil
}

// JoinChannel joins a peer to a channel.
func (h *ProxyHandler) JoinChannel(ctx context.Context, req *bridgev1.JoinChannelRequest) (*bridgev1.JoinChannelResponse, error) {
	h.logger.Info("JoinChannel", "peer", req.GetPeerEndpoint(), "channel_id", req.GetChannelId())
	return &bridgev1.JoinChannelResponse{
		Result: &bridgev1.JoinChannelResponse_Success{
			Success: &bridgev1.JoinChannelSuccess{
				BlockHeight: 0,
			},
		},
	}, nil
}

// DeliverBlocks streams blocks from the data plane.
func (h *ProxyHandler) DeliverBlocks(ctx context.Context, req *bridgev1.DeliverBlocksRequest) ([]*bridgev1.DeliverBlocksResponse, error) {
	h.logger.Info("DeliverBlocks", "channel_id", req.GetChannelId(), "start_block", req.GetStartBlock())
	// Return a single stub block
	return []*bridgev1.DeliverBlocksResponse{
		{
			Result: &bridgev1.DeliverBlocksResponse_Block{
				Block: &fabricv1.FabricBlock{
					BlockNumber: 0,
					BlockHash:   []byte("stub-block-hash"),
				},
			},
		},
	}, nil
}

// SubmitOracleTransaction submits an oracle payload to the data plane.
func (h *ProxyHandler) SubmitOracleTransaction(ctx context.Context, req *bridgev1.SubmitOracleTransactionRequest) (*bridgev1.SubmitOracleTransactionResponse, error) {
	h.logger.Info("SubmitOracleTransaction", "channel_id", req.GetChannelId(), "source_id", req.GetSourceId())
	return &bridgev1.SubmitOracleTransactionResponse{
		Result: &bridgev1.SubmitOracleTransactionResponse_Success{
			Success: &bridgev1.SubmitOracleTransactionSuccess{
				TransactionId: "stub-tx-id",
				BlockNumber:   1,
			},
		},
	}, nil
}

// GetCRL retrieves a Certificate Revocation List for an MSP.
func (h *ProxyHandler) GetCRL(ctx context.Context, req *bridgev1.BridgeGetCRLRequest) (*bridgev1.BridgeGetCRLResponse, error) {
	h.logger.Info("GetCRL", "msp_id", req.GetMspId())
	return &bridgev1.BridgeGetCRLResponse{
		Result: &bridgev1.BridgeGetCRLResponse_Crl{
			Crl: &bridgev1.CRLResult{
				CrlDer:       []byte("stub-crl"),
				GeneratedAt:  timestamppb.New(time.Now()),
				NextUpdate:   timestamppb.New(time.Now().Add(24 * time.Hour)),
				RevokedCount: 0,
			},
		},
	}, nil
}

// GetLatestCRL retrieves the latest CRL for an MSP.
func (h *ProxyHandler) GetLatestCRL(ctx context.Context, req *bridgev1.BridgeGetLatestCRLRequest) (*bridgev1.BridgeGetLatestCRLResponse, error) {
	h.logger.Info("GetLatestCRL", "msp_id", req.GetMspId())
	return &bridgev1.BridgeGetLatestCRLResponse{
		Result: &bridgev1.BridgeGetLatestCRLResponse_Crl{
			Crl: &bridgev1.CRLResult{
				CrlDer:       []byte("stub-crl-latest"),
				GeneratedAt:  timestamppb.New(time.Now()),
				NextUpdate:   timestamppb.New(time.Now().Add(24 * time.Hour)),
				RevokedCount: 0,
			},
		},
	}, nil
}

// SubmitAuditTransaction submits an audit attestation transaction.
func (h *ProxyHandler) SubmitAuditTransaction(ctx context.Context, req *bridgev1.SubmitAuditTransactionRequest) (*bridgev1.SubmitAuditTransactionResponse, error) {
	h.logger.Info("SubmitAuditTransaction", "audit_type", req.GetAuditType())
	return &bridgev1.SubmitAuditTransactionResponse{
		Result: &bridgev1.SubmitAuditTransactionResponse_Success{
			Success: &bridgev1.SubmitAuditTransactionSuccess{
				TransactionId: "stub-audit-tx",
				BlockNumber:   1,
				BlockHash:     []byte("stub-audit-hash"),
			},
		},
	}, nil
}

// GetBridgeHealth returns the aggregate health of the bridge and its peers/orderers.
func (h *ProxyHandler) GetBridgeHealth(ctx context.Context, req *bridgev1.GetBridgeHealthRequest) (*bridgev1.GetBridgeHealthResponse, error) {
	h.logger.Info("GetBridgeHealth")
	return &bridgev1.GetBridgeHealthResponse{
		Healthy:             true,
		PeerStatus:          []*bridgev1.BridgePeerStatus{},
		OrdererStatus:       []*bridgev1.BridgeOrdererStatus{},
		CurrentLeader:       "stub-leader",
		PendingTransactions: 0,
	}, nil
}
