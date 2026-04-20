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

	clmv1 "github.com/sovereign-baas-kernel/gen/go/control/clm/v1"
	"github.com/sovereign-baas-kernel/services/clm/internal/application"
	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// Server implements the ChaincodeLifecycleManagerService gRPC API.
type Server struct {
	clmv1.UnimplementedChaincodeLifecycleManagerServiceServer
	submitPackage     *application.SubmitPackageHandler
	installChaincode  *application.InstallChaincodeHandler
	approveChaincode  *application.ApproveChaincodeHandler
	commitChaincode   *application.CommitChaincodeHandler
	getDeployment     *application.GetDeploymentHandler
	listDeployments   *application.ListDeploymentsHandler
	emergencyHalt     *application.EmergencyHaltHandler
	emergencyResume   *application.EmergencyResumeHandler
	rollbackChaincode *application.RollbackChaincodeHandler
	logger            *slog.Logger
}

// NewServer constructs the gRPC server with all application handlers.
func NewServer(
	submitPackage *application.SubmitPackageHandler,
	installChaincode *application.InstallChaincodeHandler,
	approveChaincode *application.ApproveChaincodeHandler,
	commitChaincode *application.CommitChaincodeHandler,
	getDeployment *application.GetDeploymentHandler,
	listDeployments *application.ListDeploymentsHandler,
	emergencyHalt *application.EmergencyHaltHandler,
	emergencyResume *application.EmergencyResumeHandler,
	rollbackChaincode *application.RollbackChaincodeHandler,
	logger *slog.Logger,
) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		submitPackage:     submitPackage,
		installChaincode:  installChaincode,
		approveChaincode:  approveChaincode,
		commitChaincode:   commitChaincode,
		getDeployment:     getDeployment,
		listDeployments:   listDeployments,
		emergencyHalt:     emergencyHalt,
		emergencyResume:   emergencyResume,
		rollbackChaincode: rollbackChaincode,
		logger:            logger,
	}
}

// Register registers the server on the given gRPC server instance.
func (s *Server) Register(gs *grpc.Server) {
	clmv1.RegisterChaincodeLifecycleManagerServiceServer(gs, s)
}

func validatePackageID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("package_id is required")
	}
	return nil
}

func validateDeploymentID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("deployment_id is required")
	}
	return nil
}

func validateChaincodeID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("chaincode_id is required")
	}
	return nil
}

func validateChannelID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("channel_id is required")
	}
	return nil
}

// SubmitPackage handles package submission requests.
func (s *Server) SubmitPackage(ctx context.Context, req *clmv1.SubmitPackageRequest) (*clmv1.SubmitPackageResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validateChaincodeID(req.ChaincodeId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateChannelID(req.ChannelId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	pkgType := mapProtoPackageType(req.PackageType)
	pkg, err := s.submitPackage.Handle(ctx, application.SubmitPackageCommand{
		ChaincodeID:    req.ChaincodeId,
		Version:        req.Version,
		PackageTarball: req.PackageTarball,
		Language:       req.Language,
		ChannelID:      req.ChannelId,
		PackageType:    pkgType,
		TenantID:       req.Context.TenantId,
		SubmittedBy:    req.Context.SpiffeId,
		CorrelationID:  req.Context.CorrelationId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &clmv1.SubmitPackageResponse{
		Result: &clmv1.SubmitPackageResponse_Success{
			Success: &clmv1.SubmitPackageSuccess{
				Package: &clmv1.CLMChaincodePackage{
					Id:          pkg.ID(),
					ChaincodeId: pkg.ChaincodeID(),
					Version:     pkg.Version(),
					PackageType: req.PackageType,
					Checksum:    pkg.Checksum(),
					PackageSize: pkg.PackageSize(),
					Language:    pkg.Language(),
					ChannelId:   pkg.ChannelID(),
					TenantId:    pkg.TenantID(),
				},
				ScanTaskId: "scan-" + pkg.ID(),
			},
		},
	}, nil
}

// GetPackage implements the GetPackage RPC.
func (s *Server) GetPackage(ctx context.Context, req *clmv1.GetPackageRequest) (*clmv1.GetPackageResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validatePackageID(req.PackageId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return nil, status.Error(codes.Unimplemented, "GetPackage not yet implemented")
}

// GetPackageSBOM implements the GetPackageSBOM RPC.
func (s *Server) GetPackageSBOM(ctx context.Context, req *clmv1.GetPackageSBOMRequest) (*clmv1.GetPackageSBOMResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetPackageSBOM not yet implemented")
}

// InstallChaincode handles chaincode installation requests.
func (s *Server) InstallChaincode(ctx context.Context, req *clmv1.CLMInstallChaincodeRequest) (*clmv1.CLMInstallChaincodeResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validatePackageID(req.PackageId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	deployment, err := s.installChaincode.Handle(ctx, application.InstallChaincodeCommand{
		PackageID:   req.PackageId,
		TargetPeers: req.TargetPeers,
		Actor:       req.Context.SpiffeId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &clmv1.CLMInstallChaincodeResponse{
		Result: &clmv1.CLMInstallChaincodeResponse_Success{
			Success: &clmv1.CLMInstallChaincodeSuccess{
				TaskId:         "install-" + deployment.ID(),
				InstalledPeers: req.TargetPeers,
			},
		},
	}, nil
}

// ApproveChaincode handles chaincode approval requests.
func (s *Server) ApproveChaincode(ctx context.Context, req *clmv1.CLMApproveChaincodeRequest) (*clmv1.CLMApproveChaincodeResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validateDeploymentID(req.DeploymentId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	approvalType := mapProtoApprovalType(req.ApprovalType)
	deployment, err := s.approveChaincode.Handle(ctx, application.ApproveChaincodeCommand{
		DeploymentID:      req.DeploymentId,
		ApprovalType:      approvalType,
		ApprovalSignature: req.ApprovalSignature,
		Organization:      req.Context.TenantId,
		ApproverSpiffeID:  req.Context.SpiffeId,
		Actor:             req.Context.SpiffeId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	var protoApprovals []*clmv1.Approval
	for _, a := range deployment.Approvals() {
		protoApprovals = append(protoApprovals, &clmv1.Approval{
			Organization:     a.Organization(),
			ApproverSpiffeId: a.ApproverSpiffeID(),
			Signature:        a.Signature(),
			ApprovalType:     mapApprovalType(a.ApprovalType()),
			DeploymentId:     a.DeploymentID(),
		})
	}

	return &clmv1.CLMApproveChaincodeResponse{
		Result: &clmv1.CLMApproveChaincodeResponse_Success{
			Success: &clmv1.CLMApproveChaincodeSuccess{
				Deployment: mapDeploymentRecord(deployment),
				Approvals:  protoApprovals,
				FullyApproved: deployment.IsFullyApproved(),
			},
		},
	}, nil
}

// CommitChaincode handles chaincode commit requests.
func (s *Server) CommitChaincode(ctx context.Context, req *clmv1.CLMCommitChaincodeRequest) (*clmv1.CLMCommitChaincodeResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validateDeploymentID(req.DeploymentId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	deployment, err := s.commitChaincode.Handle(ctx, application.CommitChaincodeCommand{
		DeploymentID: req.DeploymentId,
		CommittedBy:  req.Context.SpiffeId,
		BlockNumber:  "0",
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &clmv1.CLMCommitChaincodeResponse{
		Result: &clmv1.CLMCommitChaincodeResponse_Success{
			Success: &clmv1.CLMCommitChaincodeSuccess{
				Deployment: mapDeploymentRecord(deployment),
			},
		},
	}, nil
}

// GetDeployment implements the GetDeployment RPC.
func (s *Server) GetDeployment(ctx context.Context, req *clmv1.GetDeploymentRequest) (*clmv1.GetDeploymentResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validateDeploymentID(req.DeploymentId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	deployment, err := s.getDeployment.Handle(ctx, application.GetDeploymentQuery{
		DeploymentID: req.DeploymentId,
	})
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &clmv1.GetDeploymentResponse{
		Result: &clmv1.GetDeploymentResponse_Success{
			Success: &clmv1.GetDeploymentSuccess{
				Deployment: mapDeploymentRecord(deployment),
			},
		},
	}, nil
}

// ListDeployments implements the ListDeployments RPC.
func (s *Server) ListDeployments(ctx context.Context, req *clmv1.ListDeploymentsRequest) (*clmv1.ListDeploymentsResponse, error) {
	var statusFilter *domain.DeploymentStatus
	if req.FilterStatus != clmv1.DeploymentStatus_DEPLOYMENT_STATUS_UNSPECIFIED {
		st := mapProtoDeploymentStatus(req.FilterStatus)
		statusFilter = &st
	}

	pageSize := 50
	if req.Pagination != nil && req.Pagination.PageSize > 0 {
		pageSize = int(req.Pagination.PageSize)
	}

	deployments, err := s.listDeployments.Handle(ctx, application.ListDeploymentsQuery{
		ChannelID:   req.ChannelId,
		ChaincodeID: req.ChaincodeId,
		Status:      statusFilter,
		Limit:       pageSize,
		Offset:      0,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	var protoDeployments []*clmv1.DeploymentRecord
	for _, d := range deployments {
		protoDeployments = append(protoDeployments, mapDeploymentRecord(d))
	}

	return &clmv1.ListDeploymentsResponse{
		Deployments: protoDeployments,
	}, nil
}

// DefineChaincode implements the DefineChaincode RPC.
func (s *Server) DefineChaincode(ctx context.Context, req *clmv1.DefineChaincodeRequest) (*clmv1.DefineChaincodeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "DefineChaincode not yet implemented")
}

// GetChaincodeDefinition implements the GetChaincodeDefinition RPC.
func (s *Server) GetChaincodeDefinition(ctx context.Context, req *clmv1.GetChaincodeDefinitionRequest) (*clmv1.GetChaincodeDefinitionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetChaincodeDefinition not yet implemented")
}

// CheckCommitReadiness implements the CheckCommitReadiness RPC.
func (s *Server) CheckCommitReadiness(ctx context.Context, req *clmv1.CLMCheckCommitReadinessRequest) (*clmv1.CLMCheckCommitReadinessResponse, error) {
	return nil, status.Error(codes.Unimplemented, "CheckCommitReadiness not yet implemented")
}

// QueryCommittedChaincode implements the QueryCommittedChaincode RPC.
func (s *Server) QueryCommittedChaincode(ctx context.Context, req *clmv1.CLMQueryCommittedChaincodeRequest) (*clmv1.CLMQueryCommittedChaincodeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "QueryCommittedChaincode not yet implemented")
}

// QueryInstalledChaincodes implements the QueryInstalledChaincodes RPC.
func (s *Server) QueryInstalledChaincodes(ctx context.Context, req *clmv1.CLMQueryInstalledChaincodesRequest) (*clmv1.CLMQueryInstalledChaincodesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "QueryInstalledChaincodes not yet implemented")
}

// DefineCollection implements the DefineCollection RPC.
func (s *Server) DefineCollection(ctx context.Context, req *clmv1.DefineCollectionRequest) (*clmv1.DefineCollectionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "DefineCollection not yet implemented")
}

// GetCollection implements the GetCollection RPC.
func (s *Server) GetCollection(ctx context.Context, req *clmv1.GetCollectionRequest) (*clmv1.GetCollectionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetCollection not yet implemented")
}

// ListCollections implements the ListCollections RPC.
func (s *Server) ListCollections(ctx context.Context, req *clmv1.ListCollectionsRequest) (*clmv1.ListCollectionsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListCollections not yet implemented")
}

// BuildChaincode implements the BuildChaincode RPC.
func (s *Server) BuildChaincode(ctx context.Context, req *clmv1.CLMBuildChaincodeRequest) (*clmv1.CLMBuildChaincodeResponse, error) {
	return nil, status.Error(codes.Unimplemented, "BuildChaincode not yet implemented")
}

// GetBuildStatus implements the GetBuildStatus RPC.
func (s *Server) GetBuildStatus(ctx context.Context, req *clmv1.GetBuildStatusRequest) (*clmv1.GetBuildStatusResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetBuildStatus not yet implemented")
}

// EmergencyHalt handles emergency halt requests.
func (s *Server) EmergencyHalt(ctx context.Context, req *clmv1.EmergencyHaltRequest) (*clmv1.EmergencyHaltResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validateChaincodeID(req.ChaincodeId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if strings.TrimSpace(req.Reason) == "" {
		return nil, status.Error(codes.InvalidArgument, "reason is required")
	}

	// Find deployment by chaincode and channel to halt
	deployments, err := s.listDeployments.Handle(ctx, application.ListDeploymentsQuery{
		ChaincodeID: req.ChaincodeId,
		ChannelID:   req.AffectedChannelId,
		Limit:       1,
	})
	if err != nil || len(deployments) == 0 {
		return nil, status.Error(codes.NotFound, "no active deployment found for chaincode")
	}

	deployment, err := s.emergencyHalt.Handle(ctx, application.EmergencyHaltCommand{
		DeploymentID: deployments[0].ID(),
		ChaincodeID:  req.ChaincodeId,
		Reason:       req.Reason,
		ChannelID:    req.AffectedChannelId,
		Actor:        req.Context.SpiffeId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &clmv1.EmergencyHaltResponse{
		Result: &clmv1.EmergencyHaltResponse_Success{
			Success: &clmv1.EmergencyHaltSuccess{
				HaltId: "halt-" + deployment.ID(),
			},
		},
	}, nil
}

// EmergencyResume handles emergency resume requests.
func (s *Server) EmergencyResume(ctx context.Context, req *clmv1.EmergencyResumeRequest) (*clmv1.EmergencyResumeResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validateChaincodeID(req.ChaincodeId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// Find deployment by chaincode to resume
	deployments, err := s.listDeployments.Handle(ctx, application.ListDeploymentsQuery{
		ChaincodeID: req.ChaincodeId,
		Limit:       1,
	})
	if err != nil || len(deployments) == 0 {
		return nil, status.Error(codes.NotFound, "no halted deployment found for chaincode")
	}

	deployment, err := s.emergencyResume.Handle(ctx, application.EmergencyResumeCommand{
		DeploymentID: deployments[0].ID(),
		Actor:        req.Context.SpiffeId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &clmv1.EmergencyResumeResponse{
		Result: &clmv1.EmergencyResumeResponse_Success{
			Success: &clmv1.EmergencyResumeSuccess{
				DeploymentId: deployment.ID(),
			},
		},
	}, nil
}

// RollbackChaincode handles rollback requests.
func (s *Server) RollbackChaincode(ctx context.Context, req *clmv1.RollbackChaincodeRequest) (*clmv1.RollbackChaincodeResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if err := validateChaincodeID(req.ChaincodeId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateChannelID(req.ChannelId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if strings.TrimSpace(req.TargetVersion) == "" {
		return nil, status.Error(codes.InvalidArgument, "target_version is required")
	}

	// Find deployment by chaincode and channel
	deployments, err := s.listDeployments.Handle(ctx, application.ListDeploymentsQuery{
		ChaincodeID: req.ChaincodeId,
		ChannelID:   req.ChannelId,
		Limit:       1,
	})
	if err != nil || len(deployments) == 0 {
		return nil, status.Error(codes.NotFound, "no deployment found for chaincode")
	}

	deployment, err := s.rollbackChaincode.Handle(ctx, application.RollbackChaincodeCommand{
		DeploymentID:  deployments[0].ID(),
		TargetVersion: req.TargetVersion,
		ChannelID:     req.ChannelId,
		Actor:         req.Context.SpiffeId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &clmv1.RollbackChaincodeResponse{
		Result: &clmv1.RollbackChaincodeResponse_Deployment{
			Deployment: mapDeploymentRecord(deployment),
		},
	}, nil
}

// GetScanReport implements the GetScanReport RPC.
func (s *Server) GetScanReport(ctx context.Context, req *clmv1.GetScanReportRequest) (*clmv1.GetScanReportResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetScanReport not yet implemented")
}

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
	opts = append(opts, grpc.ChainUnaryInterceptor(
		authInterceptor(tlsConfig != nil, allowedSPIFFEIDs),
		loggingInterceptor(s.logger),
	))

	gs := grpc.NewServer(opts...)
	s.Register(gs)

	go func() {
		if err := gs.Serve(lis); err != nil {
			s.logger.Error("gRPC server error", "error", err)
		}
	}()

	return gs, lis, nil
}

func authInterceptor(requireTLS bool, allowedSPIFFEIDs []string) grpc.UnaryServerInterceptor {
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

type spiffeIDKey struct{}

// SPIFFEIDFromContext returns the validated SPIFFE ID from the gRPC context.
func SPIFFEIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(spiffeIDKey{}).(string)
	return id, ok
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

func loggingInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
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

// --- Mapping helpers ---

func mapProtoPackageType(t clmv1.PackageType) domain.PackageType {
	switch t {
	case clmv1.PackageType_PACKAGE_TYPE_SOURCE_ARCHIVE:
		return domain.PackageTypeSourceArchive
	case clmv1.PackageType_PACKAGE_TYPE_CONTAINER_IMAGE:
		return domain.PackageTypeContainerImage
	case clmv1.PackageType_PACKAGE_TYPE_PREBUILT_BINARY:
		return domain.PackageTypePrebuiltBinary
	default:
		return domain.PackageTypeSourceArchive
	}
}

func mapPackageType(t domain.PackageType) clmv1.PackageType {
	switch t {
	case domain.PackageTypeSourceArchive:
		return clmv1.PackageType_PACKAGE_TYPE_SOURCE_ARCHIVE
	case domain.PackageTypeContainerImage:
		return clmv1.PackageType_PACKAGE_TYPE_CONTAINER_IMAGE
	case domain.PackageTypePrebuiltBinary:
		return clmv1.PackageType_PACKAGE_TYPE_PREBUILT_BINARY
	default:
		return clmv1.PackageType_PACKAGE_TYPE_UNSPECIFIED
	}
}

func mapProtoDeploymentStatus(s clmv1.DeploymentStatus) domain.DeploymentStatus {
	switch s {
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_SUBMITTED:
		return domain.DeploymentStatusSubmitted
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_SCANNING:
		return domain.DeploymentStatusScanning
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_PENDING_APPROVAL:
		return domain.DeploymentStatusPendingApproval
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_APPROVED_TENANT:
		return domain.DeploymentStatusApprovedTenant
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_APPROVED_SECURITY:
		return domain.DeploymentStatusApprovedSecurity
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_COMMITTED:
		return domain.DeploymentStatusCommitted
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_REJECTED:
		return domain.DeploymentStatusRejected
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_HALTED:
		return domain.DeploymentStatusHalted
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_DEPRECATED:
		return domain.DeploymentStatusDeprecated
	case clmv1.DeploymentStatus_DEPLOYMENT_STATUS_ROLLING_BACK:
		return domain.DeploymentStatusRollingBack
	default:
		return domain.DeploymentStatusSubmitted
	}
}

func mapDeploymentStatus(s domain.DeploymentStatus) clmv1.DeploymentStatus {
	switch s {
	case domain.DeploymentStatusSubmitted:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_SUBMITTED
	case domain.DeploymentStatusScanning:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_SCANNING
	case domain.DeploymentStatusPendingApproval:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_PENDING_APPROVAL
	case domain.DeploymentStatusApprovedTenant:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_APPROVED_TENANT
	case domain.DeploymentStatusApprovedSecurity:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_APPROVED_SECURITY
	case domain.DeploymentStatusCommitted:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_COMMITTED
	case domain.DeploymentStatusRejected:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_REJECTED
	case domain.DeploymentStatusHalted:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_HALTED
	case domain.DeploymentStatusDeprecated:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_DEPRECATED
	case domain.DeploymentStatusRollingBack:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_ROLLING_BACK
	default:
		return clmv1.DeploymentStatus_DEPLOYMENT_STATUS_UNSPECIFIED
	}
}

func mapProtoApprovalType(t clmv1.ApprovalType) domain.ApprovalType {
	switch t {
	case clmv1.ApprovalType_APPROVAL_TYPE_TENANT_ADMIN:
		return domain.ApprovalTypeTenantAdmin
	case clmv1.ApprovalType_APPROVAL_TYPE_SECURITY_OFFICER:
		return domain.ApprovalTypeSecurityOfficer
	case clmv1.ApprovalType_APPROVAL_TYPE_AUTO_CI:
		return domain.ApprovalTypeAutoCI
	case clmv1.ApprovalType_APPROVAL_TYPE_BAAS_OPERATOR:
		return domain.ApprovalTypeBaaSOperator
	default:
		return domain.ApprovalTypeTenantAdmin
	}
}

func mapApprovalType(t domain.ApprovalType) clmv1.ApprovalType {
	switch t {
	case domain.ApprovalTypeTenantAdmin:
		return clmv1.ApprovalType_APPROVAL_TYPE_TENANT_ADMIN
	case domain.ApprovalTypeSecurityOfficer:
		return clmv1.ApprovalType_APPROVAL_TYPE_SECURITY_OFFICER
	case domain.ApprovalTypeAutoCI:
		return clmv1.ApprovalType_APPROVAL_TYPE_AUTO_CI
	case domain.ApprovalTypeBaaSOperator:
		return clmv1.ApprovalType_APPROVAL_TYPE_BAAS_OPERATOR
	default:
		return clmv1.ApprovalType_APPROVAL_TYPE_UNSPECIFIED
	}
}

func mapDeploymentRecord(d *domain.DeploymentRecord) *clmv1.DeploymentRecord {
	return &clmv1.DeploymentRecord{
		Id:              d.ID(),
		ChaincodeId:     d.ChaincodeID(),
		Version:         d.Version(),
		Sequence:        d.Sequence(),
		Status:          mapDeploymentStatus(d.Status()),
		PackageChecksum: d.PackageChecksum(),
		CommittedBlock:  d.CommittedBlock(),
		TenantId:        d.TenantID(),
		ChannelId:       d.ChannelID(),
		PackageId:       d.PackageID(),
		DefinitionHash:  d.DefinitionHash(),
	}
}
