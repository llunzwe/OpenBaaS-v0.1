package grpc

import (
	"context"
	"encoding/hex"
	"fmt"
	"time"

	gatewayv1 "github.com/sovereign-baas-kernel/gen/go/control/gateway/v1"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/adapters/openapi"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/application"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// WebhookRepository persists and queries webhook subscriptions.
type WebhookRepository interface {
	Save(ctx context.Context, sub *domain.WebhookSubscription) error
	GetByTenant(ctx context.Context, tenantID string) ([]domain.WebhookSubscription, error)
}

// JWTValidator validates JWT tokens for gRPC requests.
type JWTValidator interface {
	ValidateToken(ctx context.Context, tokenString string) (*JWTClaims, error)
}

// JWTClaims represents the expected claims in a tenant JWT.
type JWTClaims struct {
	TenantID string
	Role     string
}

// Server implements both RESTGatewayService and APIGatewayService gRPC APIs.
type Server struct {
	gatewayv1.UnimplementedRESTGatewayServiceServer
	gatewayv1.UnimplementedAPIGatewayServiceServer
	generator      *openapi.Generator
	webhooks       WebhookRepository
	gatewayHandler *application.GatewayHandler
	jwtValidator   JWTValidator
}

// NewServer constructs the gRPC server.
func NewServer(generator *openapi.Generator, webhooks WebhookRepository, gatewayHandler *application.GatewayHandler, jwtValidator JWTValidator) (*Server, error) {
	if generator == nil {
		return nil, fmt.Errorf("generator is required")
	}
	if gatewayHandler == nil {
		return nil, fmt.Errorf("gateway handler is required")
	}
	return &Server{
		generator:      generator,
		webhooks:       webhooks,
		gatewayHandler: gatewayHandler,
		jwtValidator:   jwtValidator,
	}, nil
}

// Register registers both REST and API Gateway services on the given gRPC server instance.
func (s *Server) Register(gs *grpc.Server) {
	gatewayv1.RegisterRESTGatewayServiceServer(gs, s)
	gatewayv1.RegisterAPIGatewayServiceServer(gs, s)
}

func requestIDFromGRPCContext(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("x-request-id"); len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}

func (s *Server) grpcError(ctx context.Context, code codes.Code, message string) error {
	if reqID := requestIDFromGRPCContext(ctx); reqID != "" {
		message = message + " (request_id: " + reqID + ")"
	}
	return status.Error(code, message)
}

// =============================================================================
// RESTGatewayService (existing)
// =============================================================================

// GetChaincodeOpenAPI returns an OpenAPI 3.0 spec for a deployed chaincode.
func (s *Server) GetChaincodeOpenAPI(ctx context.Context, req *gatewayv1.GetChaincodeOpenAPIRequest) (*gatewayv1.GetChaincodeOpenAPIResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return nil, s.grpcError(ctx, codes.Unimplemented, "GetChaincodeOpenAPI requires Fabric Gateway chaincode metadata discovery; see ADR-010")
}

// SubmitTransactionREST accepts a JSON-encoded transaction request.
func (s *Server) SubmitTransactionREST(ctx context.Context, req *gatewayv1.SubmitTransactionRESTRequest) (*gatewayv1.SubmitTransactionRESTResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return nil, s.grpcError(ctx, codes.Unimplemented, "SubmitTransactionREST requires Fabric Gateway integration; see ADR-010")
}

// QueryTransactionREST executes a read-only chaincode query via REST.
func (s *Server) QueryTransactionREST(ctx context.Context, req *gatewayv1.QueryTransactionRESTRequest) (*gatewayv1.QueryTransactionRESTResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return nil, s.grpcError(ctx, codes.Unimplemented, "QueryTransactionREST requires Fabric Gateway integration; see ADR-010")
}

// GetTransactionStatusREST polls for transaction completion status.
func (s *Server) GetTransactionStatusREST(ctx context.Context, req *gatewayv1.GetTransactionStatusRESTRequest) (*gatewayv1.GetTransactionStatusRESTResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return nil, s.grpcError(ctx, codes.Unimplemented, "GetTransactionStatusREST requires Fabric Gateway integration; see ADR-010")
}

// RegisterWebhook registers a tenant webhook for async transaction notifications.
func (s *Server) RegisterWebhook(ctx context.Context, req *gatewayv1.RegisterWebhookRequest) (*gatewayv1.RegisterWebhookResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	if s.webhooks == nil {
		return nil, s.grpcError(ctx, codes.Unavailable, "webhook repository not configured")
	}
	if req.Context.TenantId == "" {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "tenant_id is required")
	}

	secret, err := crypto.GenerateWebhookSecret()
	if err != nil {
		return nil, s.grpcError(ctx, codes.Internal, "failed to generate webhook secret")
	}
	webhookID, err := crypto.GenerateWebhookID()
	if err != nil {
		return nil, s.grpcError(ctx, codes.Internal, "failed to generate webhook ID")
	}

	secretHash := crypto.CanonicalHash(secret)
	now := time.Now().UTC()
	sub := &domain.WebhookSubscription{
		ID:          webhookID,
		TenantID:    req.Context.TenantId,
		ChannelID:   req.ChannelId,
		ChaincodeID: req.ChaincodeId,
		URL:         req.Url,
		EventTypes:  req.EventTypes,
		SecretHash:  secretHash,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.webhooks.Save(ctx, sub); err != nil {
		return nil, s.grpcError(ctx, codes.Internal, "persistence failed")
	}

	return &gatewayv1.RegisterWebhookResponse{
		Result: &gatewayv1.RegisterWebhookResponse_Registered{
			Registered: &gatewayv1.WebhookRegistered{
				WebhookId:  webhookID,
				Url:        req.Url,
				SecretHash: hex.EncodeToString(secretHash[:]),
				CreatedAt:  timestamppb.New(now),
			},
		},
	}, nil
}

// ListWebhooks lists registered webhooks for a tenant.
func (s *Server) ListWebhooks(ctx context.Context, req *gatewayv1.ListWebhooksRequest) (*gatewayv1.ListWebhooksResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	if s.webhooks == nil {
		return nil, s.grpcError(ctx, codes.Unavailable, "webhook repository not configured")
	}
	if req.Context.TenantId == "" {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "tenant_id is required")
	}

	subs, err := s.webhooks.GetByTenant(ctx, req.Context.TenantId)
	if err != nil {
		return nil, s.grpcError(ctx, codes.Internal, "query failed")
	}

	var protoSubs []*gatewayv1.WebhookSubscription
	for _, sub := range subs {
		protoSubs = append(protoSubs, &gatewayv1.WebhookSubscription{
			WebhookId:   sub.ID,
			ChannelId:   sub.ChannelID,
			ChaincodeId: sub.ChaincodeID,
			Url:         sub.URL,
			EventTypes:  sub.EventTypes,
			Active:      sub.Active,
			CreatedAt:   timestamppb.New(sub.CreatedAt),
			UpdatedAt:   timestamppb.New(sub.UpdatedAt),
		})
	}

	return &gatewayv1.ListWebhooksResponse{
		Webhooks: protoSubs,
	}, nil
}

// =============================================================================
// APIGatewayService (new)
// =============================================================================

// Authenticate authenticates an identity and returns an access token.
func (s *Server) Authenticate(ctx context.Context, req *gatewayv1.AuthenticateRequest) (*gatewayv1.AuthenticateResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.Authenticate(ctx, req), nil
}

// RefreshToken refreshes an access token using a refresh token.
func (s *Server) RefreshToken(ctx context.Context, req *gatewayv1.RefreshTokenRequest) (*gatewayv1.RefreshTokenResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.RefreshToken(ctx, req), nil
}

// GetTenant returns tenant metadata.
func (s *Server) GetTenant(ctx context.Context, req *gatewayv1.GatewayGetTenantRequest) (*gatewayv1.GatewayGetTenantResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.GetTenant(ctx, req), nil
}

// ListChannels returns a list of channels accessible to the tenant.
func (s *Server) ListChannels(ctx context.Context, req *gatewayv1.GatewayListChannelsRequest) (*gatewayv1.GatewayListChannelsResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.ListChannels(ctx, req), nil
}

// GetConnectionProfile returns a connection profile for a channel.
func (s *Server) GetConnectionProfile(ctx context.Context, req *gatewayv1.GatewayGetConnectionProfileRequest) (*gatewayv1.GatewayGetConnectionProfileResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.GetConnectionProfile(ctx, req), nil
}

// EvaluateTransaction evaluates a read-only transaction on a single peer.
func (s *Server) EvaluateTransaction(ctx context.Context, req *gatewayv1.GatewayEvaluateTransactionRequest) (*gatewayv1.GatewayEvaluateTransactionResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.EvaluateTransaction(ctx, req), nil
}

// SubmitTransaction submits a transaction for endorsement, ordering, and commit.
func (s *Server) SubmitTransaction(ctx context.Context, req *gatewayv1.SubmitTransactionRequest) (*gatewayv1.SubmitTransactionResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.SubmitTransaction(ctx, req), nil
}

// GetTransactionStatus returns the status of a previously submitted transaction.
func (s *Server) GetTransactionStatus(ctx context.Context, req *gatewayv1.GetTransactionStatusRequest) (*gatewayv1.GetTransactionStatusResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.GetTransactionStatus(ctx, req), nil
}

// ChaincodeEvents streams chaincode events for a channel.
func (s *Server) ChaincodeEvents(req *gatewayv1.ChaincodeEventsRequest, stream grpc.ServerStreamingServer[gatewayv1.ChaincodeEventItem]) error {
	ctx := stream.Context()
	if req.Context == nil {
		return s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	events, err := s.gatewayHandler.ChaincodeEvents(ctx, req)
	if err != nil {
		return s.grpcError(ctx, codes.Internal, err.Error())
	}
	for event := range events {
		if err := stream.Send(event); err != nil {
			return s.grpcError(ctx, codes.Internal, "stream send failed: "+err.Error())
		}
	}
	return nil
}

// BlockEvents streams full block events for a channel.
func (s *Server) BlockEvents(req *gatewayv1.BlockEventsRequest, stream grpc.ServerStreamingServer[gatewayv1.BlockEventItem]) error {
	ctx := stream.Context()
	if req.Context == nil {
		return s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	events, err := s.gatewayHandler.BlockEvents(ctx, req)
	if err != nil {
		return s.grpcError(ctx, codes.Internal, err.Error())
	}
	for event := range events {
		if err := stream.Send(event); err != nil {
			return s.grpcError(ctx, codes.Internal, "stream send failed: "+err.Error())
		}
	}
	return nil
}

// FilteredBlockEvents streams filtered block events for a channel.
func (s *Server) FilteredBlockEvents(req *gatewayv1.FilteredBlockEventsRequest, stream grpc.ServerStreamingServer[gatewayv1.FilteredBlockEventItem]) error {
	ctx := stream.Context()
	if req.Context == nil {
		return s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	events, err := s.gatewayHandler.FilteredBlockEvents(ctx, req)
	if err != nil {
		return s.grpcError(ctx, codes.Internal, err.Error())
	}
	for event := range events {
		if err := stream.Send(event); err != nil {
			return s.grpcError(ctx, codes.Internal, "stream send failed: "+err.Error())
		}
	}
	return nil
}

// QueryBlock queries a block by block number.
func (s *Server) QueryBlock(ctx context.Context, req *gatewayv1.QueryBlockRequest) (*gatewayv1.QueryBlockResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.QueryBlock(ctx, req), nil
}

// QueryTransaction queries a transaction by transaction ID.
func (s *Server) QueryTransaction(ctx context.Context, req *gatewayv1.QueryTransactionRequest) (*gatewayv1.QueryTransactionResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.QueryTransaction(ctx, req), nil
}

// QueryChaincode queries a chaincode function (read-only).
func (s *Server) QueryChaincode(ctx context.Context, req *gatewayv1.QueryChaincodeRequest) (*gatewayv1.QueryChaincodeResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.QueryChaincode(ctx, req), nil
}

// QueryState queries a single state key.
func (s *Server) QueryState(ctx context.Context, req *gatewayv1.QueryStateRequest) (*gatewayv1.QueryStateResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.QueryState(ctx, req), nil
}

// Health returns the overall gateway health.
func (s *Server) Health(ctx context.Context, req *gatewayv1.HealthRequest) (*gatewayv1.HealthResponse, error) {
	return s.gatewayHandler.Health(ctx), nil
}

// GetServiceStatus returns per-tenant service status and quotas.
func (s *Server) GetServiceStatus(ctx context.Context, req *gatewayv1.GetServiceStatusRequest) (*gatewayv1.GetServiceStatusResponse, error) {
	if req.Context == nil {
		return nil, s.grpcError(ctx, codes.InvalidArgument, "request context is required")
	}
	return s.gatewayHandler.GetServiceStatus(ctx, req), nil
}
