// Package grpc provides the gRPC server for the Bridge service.
//
// It implements the full Bridge gRPC API surface: Proxy, Deliver, Endorser,
// Broadcast, Query, and Snapshot services. mTLS peer authentication with
// SPIFFE ID extraction is enforced when TLS is configured.
package grpc

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"time"

	bridgev1 "github.com/sovereign-baas-kernel/gen/go/control/bridge/v1"
	fabricv1 "github.com/sovereign-baas-kernel/gen/go/data/fabric/v1"
	"github.com/sovereign-baas-kernel/services/bridge/internal/application"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// Server implements the Bridge gRPC API surface.
type Server struct {
	bridgev1.UnimplementedBridgeProxyServiceServer
	bridgev1.UnimplementedBridgeDeliverServiceServer
	bridgev1.UnimplementedBridgeEndorserServiceServer
	bridgev1.UnimplementedBridgeBroadcastServiceServer
	bridgev1.UnimplementedBridgeQueryServiceServer
	bridgev1.UnimplementedBridgeSnapshotServiceServer

	proxyHandler     *application.ProxyHandler
	deliverHandler   *application.DeliverHandler
	broadcastHandler *application.BroadcastHandler
	queryHandler     *application.QueryHandler
	snapshotHandler  *application.SnapshotHandler
	endorserHandler  *application.EndorserHandler
	logger           *slog.Logger
}

// NewServer constructs the gRPC server with all application handlers.
func NewServer(
	proxyHandler *application.ProxyHandler,
	deliverHandler *application.DeliverHandler,
	broadcastHandler *application.BroadcastHandler,
	queryHandler *application.QueryHandler,
	snapshotHandler *application.SnapshotHandler,
	endorserHandler *application.EndorserHandler,
	logger *slog.Logger,
) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		proxyHandler:     proxyHandler,
		deliverHandler:   deliverHandler,
		broadcastHandler: broadcastHandler,
		queryHandler:     queryHandler,
		snapshotHandler:  snapshotHandler,
		endorserHandler:  endorserHandler,
		logger:           logger,
	}
}

// Register registers all Bridge services on the given gRPC server instance.
func (s *Server) Register(gs *grpc.Server) {
	bridgev1.RegisterBridgeProxyServiceServer(gs, s)
	bridgev1.RegisterBridgeDeliverServiceServer(gs, s)
	bridgev1.RegisterBridgeEndorserServiceServer(gs, s)
	bridgev1.RegisterBridgeBroadcastServiceServer(gs, s)
	bridgev1.RegisterBridgeQueryServiceServer(gs, s)
	bridgev1.RegisterBridgeSnapshotServiceServer(gs, s)
}

// ============================================================================
// BridgeProxyService (12 RPCs)
// ============================================================================

// CreateChannel handles channel creation requests.
func (s *Server) CreateChannel(ctx context.Context, req *bridgev1.BridgeCreateChannelRequest) (*bridgev1.BridgeCreateChannelResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.CreateChannel(ctx, req)
}

// SubmitConfigUpdate handles configuration update submissions.
func (s *Server) SubmitConfigUpdate(ctx context.Context, req *bridgev1.SubmitConfigUpdateRequest) (*bridgev1.SubmitConfigUpdateResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.SubmitConfigUpdate(ctx, req)
}

// InstallChaincode handles client-streaming chaincode package installation.
func (s *Server) InstallChaincode(stream grpc.ClientStreamingServer[bridgev1.BridgeInstallChaincodeRequest, bridgev1.BridgeInstallChaincodeResponse]) error {
	ctx := stream.Context()
	var peerEndpoint string
	var packageBytes []byte

	for {
		req, err := stream.Recv()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return status.Error(codes.Internal, err.Error())
		}
		if req.GetContext() == nil {
			return status.Error(codes.InvalidArgument, "request context is required")
		}
		peerEndpoint = req.GetPeerEndpoint()
		packageBytes = append(packageBytes, req.GetPackageBytes()...)
	}

	resp, err := s.proxyHandler.InstallChaincode(ctx, peerEndpoint, packageBytes)
	if err != nil {
		return err
	}
	return stream.SendAndClose(resp)
}

// ApproveChaincode handles chaincode definition approval.
func (s *Server) ApproveChaincode(ctx context.Context, req *bridgev1.BridgeApproveChaincodeRequest) (*bridgev1.BridgeApproveChaincodeResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.ApproveChaincode(ctx, req)
}

// CommitChaincode handles chaincode definition commit.
func (s *Server) CommitChaincode(ctx context.Context, req *bridgev1.BridgeCommitChaincodeRequest) (*bridgev1.BridgeCommitChaincodeResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.CommitChaincode(ctx, req)
}

// JoinChannel handles peer channel join requests.
func (s *Server) JoinChannel(ctx context.Context, req *bridgev1.JoinChannelRequest) (*bridgev1.JoinChannelResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.JoinChannel(ctx, req)
}

// DeliverBlocks handles server-streaming block delivery.
func (s *Server) DeliverBlocks(req *bridgev1.DeliverBlocksRequest, stream grpc.ServerStreamingServer[bridgev1.DeliverBlocksResponse]) error {
	if req.GetContext() == nil {
		return status.Error(codes.InvalidArgument, "request context is required")
	}
	ctx := stream.Context()
	blocks, err := s.proxyHandler.DeliverBlocks(ctx, req)
	if err != nil {
		return err
	}
	for _, block := range blocks {
		if err := stream.Send(block); err != nil {
			return status.Error(codes.Internal, err.Error())
		}
	}
	return nil
}

// SubmitOracleTransaction handles oracle transaction submission.
func (s *Server) SubmitOracleTransaction(ctx context.Context, req *bridgev1.SubmitOracleTransactionRequest) (*bridgev1.SubmitOracleTransactionResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.SubmitOracleTransaction(ctx, req)
}

// GetCRL handles CRL retrieval requests.
func (s *Server) GetCRL(ctx context.Context, req *bridgev1.BridgeGetCRLRequest) (*bridgev1.BridgeGetCRLResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.GetCRL(ctx, req)
}

// GetLatestCRL handles latest CRL retrieval requests.
func (s *Server) GetLatestCRL(ctx context.Context, req *bridgev1.BridgeGetLatestCRLRequest) (*bridgev1.BridgeGetLatestCRLResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.GetLatestCRL(ctx, req)
}

// SubmitAuditTransaction handles audit attestation submission.
func (s *Server) SubmitAuditTransaction(ctx context.Context, req *bridgev1.SubmitAuditTransactionRequest) (*bridgev1.SubmitAuditTransactionResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.proxyHandler.SubmitAuditTransaction(ctx, req)
}

// GetBridgeHealth handles health check requests.
func (s *Server) GetBridgeHealth(ctx context.Context, req *bridgev1.GetBridgeHealthRequest) (*bridgev1.GetBridgeHealthResponse, error) {
	return s.proxyHandler.GetBridgeHealth(ctx, req)
}

// ============================================================================
// BridgeDeliverService (4 RPCs)
// ============================================================================

// Deliver streams full blocks.
func (s *Server) Deliver(req *bridgev1.DeliverRequest, stream grpc.ServerStreamingServer[fabricv1.FabricBlock]) error {
	if req.GetContext() == nil {
		return status.Error(codes.InvalidArgument, "request context is required")
	}
	ctx := stream.Context()
	blocks, err := s.deliverHandler.Deliver(ctx, req)
	if err != nil {
		return err
	}
	for _, block := range blocks {
		if err := stream.Send(block); err != nil {
			return status.Error(codes.Internal, err.Error())
		}
	}
	return nil
}

// DeliverFiltered streams lightweight filtered blocks.
func (s *Server) DeliverFiltered(req *bridgev1.DeliverRequest, stream grpc.ServerStreamingServer[fabricv1.FilteredBlock]) error {
	if req.GetContext() == nil {
		return status.Error(codes.InvalidArgument, "request context is required")
	}
	ctx := stream.Context()
	blocks, err := s.deliverHandler.DeliverFiltered(ctx, req)
	if err != nil {
		return err
	}
	for _, block := range blocks {
		if err := stream.Send(block); err != nil {
			return status.Error(codes.Internal, err.Error())
		}
	}
	return nil
}

// DeliverWithPrivateData streams blocks with private data collections.
func (s *Server) DeliverWithPrivateData(req *bridgev1.DeliverRequest, stream grpc.ServerStreamingServer[fabricv1.PrivateDataBlock]) error {
	if req.GetContext() == nil {
		return status.Error(codes.InvalidArgument, "request context is required")
	}
	ctx := stream.Context()
	blocks, err := s.deliverHandler.DeliverWithPrivateData(ctx, req)
	if err != nil {
		return err
	}
	for _, block := range blocks {
		if err := stream.Send(block); err != nil {
			return status.Error(codes.Internal, err.Error())
		}
	}
	return nil
}

// SeekPosition returns the current stream position.
func (s *Server) SeekPosition(ctx context.Context, req *bridgev1.SeekPositionRequest) (*bridgev1.SeekPositionResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.deliverHandler.SeekPosition(ctx, req)
}

// ============================================================================
// BridgeEndorserService (1 RPC)
// ============================================================================

// ProcessProposal submits a transaction proposal for endorsement.
func (s *Server) ProcessProposal(ctx context.Context, req *bridgev1.ProcessProposalRequest) (*bridgev1.ProcessProposalResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.endorserHandler.ProcessProposal(ctx, req)
}

// ============================================================================
// BridgeBroadcastService (2 RPCs)
// ============================================================================

// Broadcast submits a signed transaction to the ordering service.
func (s *Server) Broadcast(ctx context.Context, req *bridgev1.BroadcastRequest) (*bridgev1.BroadcastResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.broadcastHandler.Broadcast(ctx, req)
}

// BroadcastBatch submits multiple transactions atomically.
func (s *Server) BroadcastBatch(ctx context.Context, req *bridgev1.BroadcastBatchRequest) (*bridgev1.BroadcastBatchResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.broadcastHandler.BroadcastBatch(ctx, req)
}

// ============================================================================
// BridgeQueryService (9 RPCs)
// ============================================================================

// GetBlockByNumber queries a block by number.
func (s *Server) GetBlockByNumber(ctx context.Context, req *bridgev1.GetBlockByNumberRequest) (*bridgev1.GetBlockByNumberResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.GetBlockByNumber(ctx, req)
}

// GetBlockByHash queries a block by hash.
func (s *Server) GetBlockByHash(ctx context.Context, req *bridgev1.GetBlockByHashRequest) (*bridgev1.GetBlockByHashResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.GetBlockByHash(ctx, req)
}

// GetTransactionByID queries a transaction by ID.
func (s *Server) GetTransactionByID(ctx context.Context, req *bridgev1.GetTransactionByIDRequest) (*bridgev1.GetTransactionByIDResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.GetTransactionByID(ctx, req)
}

// QueryChainInfo queries high-level chain information.
func (s *Server) QueryChainInfo(ctx context.Context, req *bridgev1.BridgeQueryChainInfoRequest) (*bridgev1.BridgeQueryChainInfoResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.QueryChainInfo(ctx, req)
}

// QueryChannels returns channels joined by a peer.
func (s *Server) QueryChannels(ctx context.Context, req *bridgev1.BridgeQueryChannelsRequest) (*bridgev1.BridgeQueryChannelsResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.QueryChannels(ctx, req)
}

// QueryInstalledChaincodes returns installed chaincodes on a peer.
func (s *Server) QueryInstalledChaincodes(ctx context.Context, req *bridgev1.BridgeQueryInstalledChaincodesRequest) (*bridgev1.BridgeQueryInstalledChaincodesResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.QueryInstalledChaincodes(ctx, req)
}

// QueryChaincodeDefinitions returns committed chaincode definitions.
func (s *Server) QueryChaincodeDefinitions(ctx context.Context, req *bridgev1.QueryChaincodeDefinitionsRequest) (*bridgev1.QueryChaincodeDefinitionsResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.QueryChaincodeDefinitions(ctx, req)
}

// CheckCommitReadiness checks if a chaincode is ready to commit.
func (s *Server) CheckCommitReadiness(ctx context.Context, req *bridgev1.BridgeCheckCommitReadinessRequest) (*bridgev1.BridgeCheckCommitReadinessResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.CheckCommitReadiness(ctx, req)
}

// QueryCommittedChaincode returns the committed definition for a chaincode.
func (s *Server) QueryCommittedChaincode(ctx context.Context, req *bridgev1.BridgeQueryCommittedChaincodeRequest) (*bridgev1.BridgeQueryCommittedChaincodeResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.queryHandler.QueryCommittedChaincode(ctx, req)
}

// ============================================================================
// BridgeSnapshotService (5 RPCs)
// ============================================================================

// RequestSnapshot requests a snapshot.
func (s *Server) RequestSnapshot(ctx context.Context, req *bridgev1.RequestSnapshotRequest) (*bridgev1.RequestSnapshotResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.snapshotHandler.RequestSnapshot(ctx, req)
}

// CancelSnapshot cancels a snapshot.
func (s *Server) CancelSnapshot(ctx context.Context, req *bridgev1.CancelSnapshotRequest) (*bridgev1.CancelSnapshotResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.snapshotHandler.CancelSnapshot(ctx, req)
}

// QuerySnapshotStatus queries snapshot status.
func (s *Server) QuerySnapshotStatus(ctx context.Context, req *bridgev1.QuerySnapshotStatusRequest) (*bridgev1.QuerySnapshotStatusResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.snapshotHandler.QuerySnapshotStatus(ctx, req)
}

// JoinBySnapshot joins a channel using a snapshot.
func (s *Server) JoinBySnapshot(ctx context.Context, req *bridgev1.JoinBySnapshotRequest) (*bridgev1.JoinBySnapshotResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.snapshotHandler.JoinBySnapshot(ctx, req)
}

// JoinBySnapshotStatus queries join-by-snapshot status.
func (s *Server) JoinBySnapshotStatus(ctx context.Context, req *bridgev1.JoinBySnapshotStatusRequest) (*bridgev1.JoinBySnapshotStatusResponse, error) {
	if req.GetContext() == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	return s.snapshotHandler.JoinBySnapshotStatus(ctx, req)
}

// ============================================================================
// Server lifecycle
// ============================================================================

// StartListener starts the gRPC server on the given address with optional mTLS.
func (s *Server) StartListener(addr string, tlsConfig *tls.Config) (*grpc.Server, net.Listener, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to listen: %w", err)
	}

	var opts []grpc.ServerOption
	if tlsConfig != nil {
		creds := credentials.NewTLS(tlsConfig)
		opts = append(opts, grpc.Creds(creds))
	}

	var allowedSPIFFEIDs []string
	if env := os.Getenv("SPIFFE_ID_ALLOWLIST"); env != "" {
		allowedSPIFFEIDs = strings.Split(env, ",")
		for i := range allowedSPIFFEIDs {
			allowedSPIFFEIDs[i] = strings.TrimSpace(allowedSPIFFEIDs[i])
		}
	}

	opts = append(opts,
		grpc.ChainUnaryInterceptor(
			authUnaryInterceptor(tlsConfig != nil, allowedSPIFFEIDs),
			loggingUnaryInterceptor(s.logger),
		),
		grpc.ChainStreamInterceptor(
			authStreamInterceptor(tlsConfig != nil, allowedSPIFFEIDs),
			loggingStreamInterceptor(s.logger),
		),
	)

	gs := grpc.NewServer(opts...)
	s.Register(gs)

	go func() {
		if err := gs.Serve(lis); err != nil {
			s.logger.Error("gRPC server error", "error", err)
		}
	}()

	return gs, lis, nil
}

// ============================================================================
// Authentication interceptors
// ============================================================================

type spiffeIDKey struct{}

// SPIFFEIDFromContext returns the validated SPIFFE ID from the gRPC context.
func SPIFFEIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(spiffeIDKey{}).(string)
	return id, ok
}

func authUnaryInterceptor(requireTLS bool, allowedSPIFFEIDs []string) grpc.UnaryServerInterceptor {
	allowed := make(map[string]struct{}, len(allowedSPIFFEIDs))
	for _, id := range allowedSPIFFEIDs {
		if id != "" {
			allowed[id] = struct{}{}
		}
	}

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if !requireTLS {
			return handler(ctx, req)
		}
		p, ok := peer.FromContext(ctx)
		if !ok || p == nil || p.AuthInfo == nil {
			return nil, status.Error(codes.Unauthenticated, "mTLS peer authentication required")
		}

		spiffeID, err := extractSPIFFEID(p.AuthInfo)
		if err != nil {
			return nil, status.Errorf(codes.Unauthenticated, "invalid peer certificate: %v", err)
		}

		if len(allowed) > 0 {
			if _, ok := allowed[spiffeID]; !ok {
				return nil, status.Errorf(codes.PermissionDenied, "SPIFFE ID %q not in allowlist", spiffeID)
			}
		}

		ctx = context.WithValue(ctx, spiffeIDKey{}, spiffeID)
		return handler(ctx, req)
	}
}

func authStreamInterceptor(requireTLS bool, allowedSPIFFEIDs []string) grpc.StreamServerInterceptor {
	allowed := make(map[string]struct{}, len(allowedSPIFFEIDs))
	for _, id := range allowedSPIFFEIDs {
		if id != "" {
			allowed[id] = struct{}{}
		}
	}

	return func(srv interface{}, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if !requireTLS {
			return handler(srv, stream)
		}
		ctx := stream.Context()
		p, ok := peer.FromContext(ctx)
		if !ok || p == nil || p.AuthInfo == nil {
			return status.Error(codes.Unauthenticated, "mTLS peer authentication required")
		}

		spiffeID, err := extractSPIFFEID(p.AuthInfo)
		if err != nil {
			return status.Errorf(codes.Unauthenticated, "invalid peer certificate: %v", err)
		}

		if len(allowed) > 0 {
			if _, ok := allowed[spiffeID]; !ok {
				return status.Errorf(codes.PermissionDenied, "SPIFFE ID %q not in allowlist", spiffeID)
			}
		}

		return handler(srv, &wrappedStream{ServerStream: stream, ctx: context.WithValue(ctx, spiffeIDKey{}, spiffeID)})
	}
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
	return w.ctx
}

func extractSPIFFEID(authInfo credentials.AuthInfo) (string, error) {
	tlsInfo, ok := authInfo.(credentials.TLSInfo)
	if !ok {
		return "", fmt.Errorf("auth info is not TLS")
	}
	state := tlsInfo.State
	if len(state.PeerCertificates) == 0 {
		return "", fmt.Errorf("no peer certificates presented")
	}
	cert := state.PeerCertificates[0]
	for _, uri := range cert.URIs {
		if uri.Scheme == "spiffe" {
			return uri.String(), nil
		}
	}
	return "", fmt.Errorf("no SPIFFE URI SAN found in certificate")
}

// ============================================================================
// Logging interceptors
// ============================================================================

func loggingUnaryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		logger.Info("gRPC request",
			"method", info.FullMethod,
			"duration_ms", time.Since(start).Milliseconds(),
			"error", err,
		)
		return resp, err
	}
}

func loggingStreamInterceptor(logger *slog.Logger) grpc.StreamServerInterceptor {
	return func(srv interface{}, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		err := handler(srv, stream)
		logger.Info("gRPC stream",
			"method", info.FullMethod,
			"duration_ms", time.Since(start).Milliseconds(),
			"error", err,
		)
		return err
	}
}
