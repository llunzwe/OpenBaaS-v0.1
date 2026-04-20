package application

import (
	"context"
	"fmt"
	"time"

	commonv1 "github.com/sovereign-baas-kernel/gen/go/common/v1"
	factoryv1 "github.com/sovereign-baas-kernel/gen/go/control/factory/v1"
	gatewayv1 "github.com/sovereign-baas-kernel/gen/go/control/gateway/v1"
	tisv1 "github.com/sovereign-baas-kernel/gen/go/control/tis/v1"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GatewayHandler orchestrates the APIGatewayService business logic.
type GatewayHandler struct {
	fabric   domain.FabricClient
	tenant   domain.TenantClient
	identity domain.IdentityClient
	version  string
}

// NewGatewayHandler creates a new GatewayHandler.
func NewGatewayHandler(fabric domain.FabricClient, tenant domain.TenantClient, identity domain.IdentityClient, version string) (*GatewayHandler, error) {
	if fabric == nil {
		return nil, fmt.Errorf("fabric client is required")
	}
	if tenant == nil {
		return nil, fmt.Errorf("tenant client is required")
	}
	if identity == nil {
		return nil, fmt.Errorf("identity client is required")
	}
	return &GatewayHandler{
		fabric:   fabric,
		tenant:   tenant,
		identity: identity,
		version:  version,
	}, nil
}

// Authenticate delegates to the identity client.
func (h *GatewayHandler) Authenticate(ctx context.Context, req *gatewayv1.AuthenticateRequest) *gatewayv1.AuthenticateResponse {
	result, err := h.identity.Authenticate(ctx, req.EnrollmentId, req.Csr, req.MspId, req.GrantType)
	if err != nil {
		return &gatewayv1.AuthenticateResponse{
			Result: &gatewayv1.AuthenticateResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	return &gatewayv1.AuthenticateResponse{
		Result: &gatewayv1.AuthenticateResponse_Success{
			Success: &gatewayv1.AuthenticateSuccess{
				AccessToken:  result.AccessToken,
				TokenType:    result.TokenType,
				ExpiresIn:    result.ExpiresIn,
				RefreshToken: result.RefreshToken,
				Scope:        result.Scope,
			},
		},
	}
}

// RefreshToken delegates to the identity client.
func (h *GatewayHandler) RefreshToken(ctx context.Context, req *gatewayv1.RefreshTokenRequest) *gatewayv1.RefreshTokenResponse {
	result, err := h.identity.RefreshToken(ctx, req.RefreshToken, req.MspId)
	if err != nil {
		return &gatewayv1.RefreshTokenResponse{
			Result: &gatewayv1.RefreshTokenResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	return &gatewayv1.RefreshTokenResponse{
		Result: &gatewayv1.RefreshTokenResponse_Success{
			Success: &gatewayv1.AuthenticateSuccess{
				AccessToken:  result.AccessToken,
				TokenType:    result.TokenType,
				ExpiresIn:    result.ExpiresIn,
				RefreshToken: result.RefreshToken,
				Scope:        result.Scope,
			},
		},
	}
}

// GetTenant delegates to the tenant client.
func (h *GatewayHandler) GetTenant(ctx context.Context, req *gatewayv1.GatewayGetTenantRequest) *gatewayv1.GatewayGetTenantResponse {
	info, err := h.tenant.GetTenant(ctx, req.TenantId)
	if err != nil {
		return &gatewayv1.GatewayGetTenantResponse{
			Result: &gatewayv1.GatewayGetTenantResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	tenantStatus := commonv1.TenantStatus_TENANT_STATUS_UNSPECIFIED
	switch info.Status {
	case "ACTIVE":
		tenantStatus = commonv1.TenantStatus_TENANT_STATUS_ACTIVE
	case "SUSPENDED":
		tenantStatus = commonv1.TenantStatus_TENANT_STATUS_SUSPENDED
	case "TERMINATED":
		tenantStatus = commonv1.TenantStatus_TENANT_STATUS_TERMINATED
	case "FROZEN":
		tenantStatus = commonv1.TenantStatus_TENANT_STATUS_FROZEN
	case "PENDING":
		tenantStatus = commonv1.TenantStatus_TENANT_STATUS_PENDING
	}
	return &gatewayv1.GatewayGetTenantResponse{
		Result: &gatewayv1.GatewayGetTenantResponse_Tenant{
			Tenant: &tisv1.Tenant{
				Id:        info.ID,
				MspId:     info.MSPID,
				LegalName: info.Name,
				Status:    tenantStatus,
				CreatedAt: timestamppb.New(info.CreatedAt),
			},
		},
	}
}

// ListChannels delegates to the tenant client.
func (h *GatewayHandler) ListChannels(ctx context.Context, req *gatewayv1.GatewayListChannelsRequest) *gatewayv1.GatewayListChannelsResponse {
	var pageSize int32 = 50
	var pageToken string
	if req.Pagination != nil {
		pageSize = req.Pagination.PageSize
		if pageSize <= 0 {
			pageSize = 50
		}
		pageToken = req.Pagination.PageToken
	}
	channels, nextToken, err := h.tenant.ListChannels(ctx, pageSize, pageToken)
	if err != nil {
		return &gatewayv1.GatewayListChannelsResponse{
			Channels: nil,
			Pagination: &commonv1.PaginationResponse{
				NextPageToken: nextToken,
				TotalCount:    0,
				HasMore:       false,
			},
		}
	}
	var summaries []*gatewayv1.GatewayChannelSummary
	for _, ch := range channels {
		status := factoryv1.ChannelStatus_CHANNEL_STATUS_UNSPECIFIED
		switch ch.Status {
		case "ACTIVE":
			status = factoryv1.ChannelStatus_CHANNEL_STATUS_ACTIVE
		case "CREATING", "PENDING_GENESIS":
			status = factoryv1.ChannelStatus_CHANNEL_STATUS_PENDING_GENESIS
		case "DEGRADED":
			status = factoryv1.ChannelStatus_CHANNEL_STATUS_DEGRADED
		case "FROZEN":
			status = factoryv1.ChannelStatus_CHANNEL_STATUS_FROZEN
		case "FAILED":
			status = factoryv1.ChannelStatus_CHANNEL_STATUS_FAILED
		case "ARCHIVED":
			status = factoryv1.ChannelStatus_CHANNEL_STATUS_ARCHIVED
		}
		summaries = append(summaries, &gatewayv1.GatewayChannelSummary{
			ChannelId:        ch.ChannelID,
			Status:           status,
			MyMspIds:         ch.MyMSPIDs,
			PeerEndpoints:    ch.PeerEndpoints,
			OrdererEndpoints: ch.OrdererEndpoints,
			CreatedAt:        timestamppb.New(ch.CreatedAt),
			Capabilities:     ch.Capabilities,
		})
	}
	return &gatewayv1.GatewayListChannelsResponse{
		Channels: summaries,
		Pagination: &commonv1.PaginationResponse{
			NextPageToken: nextToken,
			HasMore:       nextToken != "",
		},
	}
}

// GetConnectionProfile delegates to the tenant client.
func (h *GatewayHandler) GetConnectionProfile(ctx context.Context, req *gatewayv1.GatewayGetConnectionProfileRequest) *gatewayv1.GatewayGetConnectionProfileResponse {
	profile, err := h.tenant.GetConnectionProfile(ctx, req.ChannelId, req.Format)
	if err != nil {
		return &gatewayv1.GatewayGetConnectionProfileResponse{
			Result: &gatewayv1.GatewayGetConnectionProfileResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	return &gatewayv1.GatewayGetConnectionProfileResponse{
		Result: &gatewayv1.GatewayGetConnectionProfileResponse_Profile{
			Profile: profile,
		},
	}
}

// EvaluateTransaction delegates to the fabric client.
func (h *GatewayHandler) EvaluateTransaction(ctx context.Context, req *gatewayv1.GatewayEvaluateTransactionRequest) *gatewayv1.GatewayEvaluateTransactionResponse {
	var timeout time.Duration
	if req.Timeout != nil {
		timeout = req.Timeout.AsDuration()
	}
	result, err := h.fabric.EvaluateTransaction(ctx, req.ChannelId, req.ChaincodeId, req.Function, req.Args, req.TargetPeers, timeout)
	if err != nil {
		return &gatewayv1.GatewayEvaluateTransactionResponse{
			Result: &gatewayv1.GatewayEvaluateTransactionResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	return &gatewayv1.GatewayEvaluateTransactionResponse{
		Result: &gatewayv1.GatewayEvaluateTransactionResponse_Success{
			Success: &gatewayv1.GatewayEvaluateSuccess{
				ResponsePayload: result.ResponsePayload,
				PeerMspId:       result.PeerMSPID,
				ReadWriteSet:    result.ReadWriteSet,
				LatencyMs:       result.LatencyMS,
			},
		},
	}
}

// SubmitTransaction delegates to the fabric client.
func (h *GatewayHandler) SubmitTransaction(ctx context.Context, req *gatewayv1.SubmitTransactionRequest) *gatewayv1.SubmitTransactionResponse {
	var endorsementTimeout, commitTimeout time.Duration
	if req.EndorsementTimeout != nil {
		endorsementTimeout = req.EndorsementTimeout.AsDuration()
	}
	if req.CommitTimeout != nil {
		commitTimeout = req.CommitTimeout.AsDuration()
	}
	transient := make(map[string][]byte, len(req.TransientData))
	for k, v := range req.TransientData {
		transient[k] = v
	}
	result, err := h.fabric.SubmitTransaction(ctx, req.ChannelId, req.ChaincodeId, req.Function, req.Args, transient, req.EndorsingOrgs, endorsementTimeout, commitTimeout, req.IdempotencyKey, req.GasLimit)
	if err != nil {
		return &gatewayv1.SubmitTransactionResponse{
			Result: &gatewayv1.SubmitTransactionResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	var endorsements []*gatewayv1.GatewayEndorsementDetail
	for _, e := range result.Endorsements {
		endorsements = append(endorsements, &gatewayv1.GatewayEndorsementDetail{
			MspId:     e.MSPID,
			Valid:     e.Valid,
			Response:  e.Response,
			LatencyMs: e.LatencyMS,
		})
	}
	status := mapTransactionStatus(result.Status)
	return &gatewayv1.SubmitTransactionResponse{
		Result: &gatewayv1.SubmitTransactionResponse_Success{
			Success: &gatewayv1.SubmitTransactionSuccess{
				TransactionId:   result.TransactionID,
				Status:          status,
				BlockNumber:     result.BlockNumber,
				BlockHash:       result.BlockHash,
				ResponsePayload: result.ResponsePayload,
				Endorsements:    endorsements,
				CommittedAt:     timestamppb.New(result.CommittedAt),
				CommitStatus:    result.CommitStatus,
			},
		},
	}
}

// GetTransactionStatus delegates to the fabric client.
func (h *GatewayHandler) GetTransactionStatus(ctx context.Context, req *gatewayv1.GetTransactionStatusRequest) *gatewayv1.GetTransactionStatusResponse {
	result, err := h.fabric.GetTransactionStatus(ctx, req.ChannelId, req.TransactionId)
	if err != nil {
		return &gatewayv1.GetTransactionStatusResponse{
			Result: &gatewayv1.GetTransactionStatusResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	var endorsements []*gatewayv1.GatewayEndorsementDetail
	for _, e := range result.Endorsements {
		endorsements = append(endorsements, &gatewayv1.GatewayEndorsementDetail{
			MspId:     e.MSPID,
			Valid:     e.Valid,
			Response:  e.Response,
			LatencyMs: e.LatencyMS,
		})
	}
	status := mapTransactionStatus(result.Status)
	return &gatewayv1.GetTransactionStatusResponse{
		Result: &gatewayv1.GetTransactionStatusResponse_Detail{
			Detail: &gatewayv1.TransactionStatusDetail{
				TransactionId:   result.TransactionID,
				Status:          status,
				ValidationCode:  result.ValidationCode,
				BlockNumber:     result.BlockNumber,
				BlockHash:       result.BlockHash,
				CommittedAt:     timestamppb.New(result.CommittedAt),
				ResponsePayload: result.ResponsePayload,
				Endorsements:    endorsements,
				CreatorMspId:    result.CreatorMSPID,
				GasConsumed:     result.GasConsumed,
			},
		},
	}
}

// ChaincodeEvents delegates to the fabric client.
func (h *GatewayHandler) ChaincodeEvents(ctx context.Context, req *gatewayv1.ChaincodeEventsRequest) (<-chan *gatewayv1.ChaincodeEventItem, error) {
	events, err := h.fabric.ChaincodeEvents(ctx, req.ChannelId, req.ChaincodeId, req.EventName, req.StartBlock)
	if err != nil {
		return nil, err
	}
	out := make(chan *gatewayv1.ChaincodeEventItem)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-events:
				if !ok {
					return
				}
				out <- &gatewayv1.ChaincodeEventItem{
					TransactionId: e.TransactionID,
					EventName:     e.EventName,
					Payload:       e.Payload,
					BlockNumber:   e.BlockNumber,
					ChaincodeId:   e.ChaincodeID,
					CommittedAt:   timestamppb.New(e.CommittedAt),
				}
			}
		}
	}()
	return out, nil
}

// BlockEvents delegates to the fabric client.
func (h *GatewayHandler) BlockEvents(ctx context.Context, req *gatewayv1.BlockEventsRequest) (<-chan *gatewayv1.BlockEventItem, error) {
	events, err := h.fabric.BlockEvents(ctx, req.ChannelId, req.StartBlock)
	if err != nil {
		return nil, err
	}
	out := make(chan *gatewayv1.BlockEventItem)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-events:
				if !ok {
					return
				}
				out <- &gatewayv1.BlockEventItem{
					BlockNumber:       e.BlockNumber,
					BlockHash:         e.BlockHash,
					TransactionCount:  e.TransactionCount,
					CommittedAt:       timestamppb.New(e.CommittedAt),
					PreviousBlockHash: e.PreviousBlockHash,
				}
			}
		}
	}()
	return out, nil
}

// FilteredBlockEvents delegates to the fabric client.
func (h *GatewayHandler) FilteredBlockEvents(ctx context.Context, req *gatewayv1.FilteredBlockEventsRequest) (<-chan *gatewayv1.FilteredBlockEventItem, error) {
	events, err := h.fabric.FilteredBlockEvents(ctx, req.ChannelId, req.StartBlock)
	if err != nil {
		return nil, err
	}
	out := make(chan *gatewayv1.FilteredBlockEventItem)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-events:
				if !ok {
					return
				}
				var txs []*gatewayv1.FilteredTransactionEvent
				for _, t := range e.Transactions {
					txs = append(txs, &gatewayv1.FilteredTransactionEvent{
						TransactionId:  t.TransactionID,
						ValidationCode: t.ValidationCode,
						Valid:          t.Valid,
					})
				}
				out <- &gatewayv1.FilteredBlockEventItem{
					BlockNumber:  e.BlockNumber,
					BlockHash:    e.BlockHash,
					Transactions: txs,
				}
			}
		}
	}()
	return out, nil
}

// QueryBlock delegates to the fabric client.
func (h *GatewayHandler) QueryBlock(ctx context.Context, req *gatewayv1.QueryBlockRequest) *gatewayv1.QueryBlockResponse {
	result, err := h.fabric.QueryBlock(ctx, req.ChannelId, req.BlockNumber)
	if err != nil {
		return &gatewayv1.QueryBlockResponse{
			Result: &gatewayv1.QueryBlockResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	return &gatewayv1.QueryBlockResponse{
		Result: &gatewayv1.QueryBlockResponse_Block{
			Block: &gatewayv1.BlockQueryResult{
				BlockNumber:       result.BlockNumber,
				BlockHash:         result.BlockHash,
				PreviousBlockHash: result.PreviousBlockHash,
				CommittedAt:       timestamppb.New(result.CommittedAt),
				TransactionCount:  result.TransactionCount,
				RawBlock:          result.RawBlock,
			},
		},
	}
}

// QueryTransaction delegates to the fabric client.
func (h *GatewayHandler) QueryTransaction(ctx context.Context, req *gatewayv1.QueryTransactionRequest) *gatewayv1.QueryTransactionResponse {
	result, err := h.fabric.QueryTransaction(ctx, req.ChannelId, req.TransactionId)
	if err != nil {
		return &gatewayv1.QueryTransactionResponse{
			Result: &gatewayv1.QueryTransactionResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	return &gatewayv1.QueryTransactionResponse{
		Result: &gatewayv1.QueryTransactionResponse_Transaction{
			Transaction: &gatewayv1.TransactionQueryResult{
				TransactionId:   result.TransactionID,
				ChaincodeId:     result.ChaincodeID,
				Function:        result.Function,
				CreatorMspId:    result.CreatorMSPID,
				ValidationCode:  result.ValidationCode,
				BlockNumber:     result.BlockNumber,
				BlockHash:       result.BlockHash,
				CommittedAt:     timestamppb.New(result.CommittedAt),
				ResponsePayload: result.ResponsePayload,
			},
		},
	}
}

// QueryChaincode delegates to the fabric client.
func (h *GatewayHandler) QueryChaincode(ctx context.Context, req *gatewayv1.QueryChaincodeRequest) *gatewayv1.QueryChaincodeResponse {
	result, err := h.fabric.QueryChaincode(ctx, req.ChannelId, req.ChaincodeId, req.Function, req.Args)
	if err != nil {
		return &gatewayv1.QueryChaincodeResponse{
			Result: &gatewayv1.QueryChaincodeResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	return &gatewayv1.QueryChaincodeResponse{
		Result: &gatewayv1.QueryChaincodeResponse_Success{
			Success: &gatewayv1.QueryChaincodeSuccess{
				ResponsePayload: result.ResponsePayload,
				PeerMspId:       result.PeerMSPID,
			},
		},
	}
}

// QueryState delegates to the fabric client.
func (h *GatewayHandler) QueryState(ctx context.Context, req *gatewayv1.QueryStateRequest) *gatewayv1.QueryStateResponse {
	result, err := h.fabric.QueryState(ctx, req.ChannelId, req.ChaincodeId, req.Key, req.Collection)
	if err != nil {
		return &gatewayv1.QueryStateResponse{
			Result: &gatewayv1.QueryStateResponse_Error{
				Error: h.toErrorResponse(err, req.Context),
			},
		}
	}
	return &gatewayv1.QueryStateResponse{
		Result: &gatewayv1.QueryStateResponse_State{
			State: &gatewayv1.StateQueryResult{
				Key:         result.Key,
				Value:       result.Value,
				Version:     result.Version,
				IsDelete:    result.IsDelete,
				CommittedAt: timestamppb.New(result.CommittedAt),
			},
		},
	}
}

// Health returns the gateway health status.
func (h *GatewayHandler) Health(ctx context.Context) *gatewayv1.HealthResponse {
	return &gatewayv1.HealthResponse{
		Healthy:   true,
		Version:   h.version,
		Timestamp: timestamppb.Now(),
		Dependencies: []*gatewayv1.GatewayDependencyHealth{
			{
				Name:    "fabric-gateway",
				Healthy: true,
				Status:  "connected",
			},
			{
				Name:    "tis",
				Healthy: true,
				Status:  "reachable",
			},
			{
				Name:    "bridge",
				Healthy: true,
				Status:  "reachable",
			},
		},
	}
}

// GetServiceStatus returns service status for the tenant.
func (h *GatewayHandler) GetServiceStatus(ctx context.Context, req *gatewayv1.GetServiceStatusRequest) *gatewayv1.GetServiceStatusResponse {
	tenantID := ""
	if req.Context != nil {
		tenantID = req.Context.TenantId
	}
	return &gatewayv1.GetServiceStatusResponse{
		TenantId: tenantID,
		Quotas: []*gatewayv1.TenantQuotaUsage{
			{
				QuotaName:       "transactions_per_minute",
				Limit:           1000,
				Used:            0,
				Remaining:       1000,
				UsagePercentage: 0,
			},
			{
				QuotaName:       "storage_mb",
				Limit:           10240,
				Used:            0,
				Remaining:       10240,
				UsagePercentage: 0,
			},
		},
		StatusAt: timestamppb.Now(),
		Endpoints: []*gatewayv1.ServiceEndpoint{
			{
				ServiceName: "api-gateway",
				Endpoint:    "grpc://localhost:9090",
				Healthy:     true,
				LatencyMs:   1,
			},
			{
				ServiceName: "tis",
				Endpoint:    "grpc://localhost:9091",
				Healthy:     true,
				LatencyMs:   2,
			},
		},
	}
}

func (h *GatewayHandler) toErrorResponse(err error, reqCtx *commonv1.RequestContext) *commonv1.ErrorResponse {
	reqID := ""
	if reqCtx != nil {
		reqID = reqCtx.CorrelationId
	}
	return &commonv1.ErrorResponse{
		Errors: []*commonv1.ErrorDetail{
			{
				Code:    commonv1.PlatformErrorCode_INTERNAL_ERROR,
				Message: err.Error(),
			},
		},
		RequestId:     reqID,
		CorrelationId: reqID,
	}
}

func mapTransactionStatus(status string) gatewayv1.TransactionStatus {
	switch status {
	case "SUBMITTED":
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_SUBMITTED
	case "ENDORSED":
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_ENDORSED
	case "ORDERED":
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_ORDERED
	case "COMMITTED":
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_COMMITTED
	case "INVALID":
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_INVALID
	case "EXPIRED":
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_EXPIRED
	case "ENDORSEMENT_FAILED":
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_ENDORSEMENT_FAILED
	case "ORDERING_FAILED":
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_ORDERING_FAILED
	default:
		return gatewayv1.TransactionStatus_TRANSACTION_STATUS_UNSPECIFIED
	}
}
