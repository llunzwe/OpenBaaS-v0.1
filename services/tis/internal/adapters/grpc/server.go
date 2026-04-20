package grpc

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	commonv1 "github.com/sovereign-baas-kernel/gen/go/common/v1"
	tisv1 "github.com/sovereign-baas-kernel/gen/go/control/tis/v1"
	"github.com/sovereign-baas-kernel/services/tis/internal/application"
	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// Server implements the TenantIdentityService gRPC API.
type Server struct {
	tisv1.UnimplementedTenantIdentityServiceServer
	createTenant     *application.CreateTenantHandler
	enrollIdentity   *application.EnrollIdentityHandler
	revokeIdentity   *application.RevokeIdentityHandler
	getTenant        *application.GetTenantHandler
	listTenants      *application.ListTenantsHandler
	getIdentity      *application.GetIdentityHandler
	listIdentities   *application.ListIdentitiesHandler
	getMSPTarball    *application.GetMSPTarballHandler
	getCRL           *application.GetCRLHandler
	logger           *slog.Logger
}

// NewServer constructs the gRPC server with all application handlers.
func NewServer(
	createTenant *application.CreateTenantHandler,
	enrollIdentity *application.EnrollIdentityHandler,
	revokeIdentity *application.RevokeIdentityHandler,
	getTenant *application.GetTenantHandler,
	listTenants *application.ListTenantsHandler,
	getIdentity *application.GetIdentityHandler,
	listIdentities *application.ListIdentitiesHandler,
	getMSPTarball *application.GetMSPTarballHandler,
	getCRL *application.GetCRLHandler,
	logger *slog.Logger,
) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		createTenant:    createTenant,
		enrollIdentity:  enrollIdentity,
		revokeIdentity:  revokeIdentity,
		getTenant:       getTenant,
		listTenants:     listTenants,
		getIdentity:     getIdentity,
		listIdentities:  listIdentities,
		getMSPTarball:   getMSPTarball,
		getCRL:          getCRL,
		logger:          logger,
	}
}

// Register registers the server on the given gRPC server instance.
func (s *Server) Register(gs *grpc.Server) {
	tisv1.RegisterTenantIdentityServiceServer(gs, s)
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func validateEmail(email string) error {
	if strings.TrimSpace(email) == "" {
		return fmt.Errorf("admin_email is required")
	}
	if len(email) > 256 {
		return fmt.Errorf("admin_email must be at most 256 characters")
	}
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("admin_email is not a valid email address")
	}
	return nil
}

func validateSPIFFEID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("SPIFFE ID is required")
	}
	if !strings.HasPrefix(id, "spiffe://") {
		return fmt.Errorf("SPIFFE ID must start with spiffe://")
	}
	return nil
}

func validateLegalName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("legal_name is required")
	}
	if len(name) > 256 {
		return fmt.Errorf("legal_name must be at most 256 characters")
	}
	return nil
}

func validateTenantID(id string) error {
	return validateUUID("tenant_id", id)
}

func validateIdentityID(id string) error {
	return validateUUID("identity_id", id)
}

func validateUUID(field, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%s is required", field)
	}
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%s must be a valid UUID", field)
	}
	return nil
}

func validateCSR(csr []byte) error {
	if len(csr) == 0 {
		return fmt.Errorf("csr is required")
	}
	return nil
}

func validateReason(reason string) error {
	if strings.TrimSpace(reason) == "" {
		return fmt.Errorf("reason is required")
	}
	return nil
}

// CreateTenant handles tenant creation requests.
func (s *Server) CreateTenant(ctx context.Context, req *tisv1.CreateTenantRequest) (*tisv1.CreateTenantResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}

	if err := validateLegalName(req.LegalName); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateEmail(req.AdminEmail); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateSPIFFEID(req.Context.SpiffeId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if req.SecondAdminSpiffeId != "" {
		if err := validateSPIFFEID(req.SecondAdminSpiffeId); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}

	tenant, err := s.createTenant.Handle(ctx, application.CreateTenantCommand{
		LegalName:      req.LegalName,
		Tier:           mapServiceTierToString(req.Tier),
		AdminEmail:     req.AdminEmail,
		Admin1SPIFFEID: req.Context.SpiffeId,
		Admin2SPIFFEID: req.SecondAdminSpiffeId,
		CorrelationID:  req.Context.CorrelationId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &tisv1.CreateTenantResponse{
		Result: &tisv1.CreateTenantResponse_Tenant{
			Tenant: &tisv1.Tenant{
				Id:        tenant.ID(),
				MspId:     string(tenant.MSPID()),
				LegalName: tenant.LegalName(),
				Status:    mapTenantStatus(tenant.Status()),
			},
		},
	}, nil
}

// EnrollIdentity handles identity enrollment requests.
func (s *Server) EnrollIdentity(ctx context.Context, req *tisv1.EnrollIdentityRequest) (*tisv1.EnrollIdentityResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}

	if err := validateTenantID(req.TenantId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateCSR(req.Csr); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateSPIFFEID(req.Context.SpiffeId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	identityType := mapProtoIdentityType(req.Type)
	identity, err := s.enrollIdentity.Handle(ctx, application.EnrollIdentityCommand{
		TenantID:      req.TenantId,
		EnrollmentID:  req.EnrollmentId,
		IdentityType:  identityType,
		Role:          mapIdentityRoleToString(req.Role),
		CSR:           req.Csr,
		ActorSPIFFEID: req.Context.SpiffeId,
		CorrelationID: req.Context.CorrelationId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &tisv1.EnrollIdentityResponse{
		Result: &tisv1.EnrollIdentityResponse_Success{
			Success: &tisv1.EnrollIdentitySuccess{
				Identity: &tisv1.Identity{
					Id:           identity.ID(),
					TenantId:     identity.TenantID(),
					EnrollmentId: identity.EnrollmentID(),
					Type:         req.Type,
					Status:       mapIdentityStatus(identity.Status()),
					Role:         mapStringToIdentityRole(identity.Role()),
				},
			},
		},
	}, nil
}

// RevokeIdentity handles identity revocation requests.
func (s *Server) RevokeIdentity(ctx context.Context, req *tisv1.RevokeIdentityRequest) (*tisv1.RevokeIdentityResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}

	if err := validateIdentityID(req.IdentityId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	reason := mapRevocationReasonToString(req.Reason)
	if err := validateReason(reason); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validateSPIFFEID(req.Context.SpiffeId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	err := s.revokeIdentity.Handle(ctx, application.RevokeIdentityCommand{
		IdentityID:    req.IdentityId,
		Reason:        reason,
		CaseNumber:    req.CaseNumber,
		ActorSPIFFEID: req.Context.SpiffeId,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &tisv1.RevokeIdentityResponse{
		Result: &tisv1.RevokeIdentityResponse_Revocation{
			Revocation: &tisv1.RevocationRecord{
				IdentityId: req.IdentityId,
				Reason:     req.Reason,
			},
		},
	}, nil
}

// GetTenant implements the GetTenant RPC.
func (s *Server) GetTenant(ctx context.Context, req *tisv1.TISGetTenantRequest) (*tisv1.TISGetTenantResponse, error) {
	var tenant *domain.Tenant
	var err error

	switch ident := req.Identifier.(type) {
	case *tisv1.TISGetTenantRequest_Id:
		tenant, err = s.getTenant.Handle(ctx, application.GetTenantQuery{TenantID: ident.Id})
	case *tisv1.TISGetTenantRequest_MspId:
		mspID, mspErr := domain.NewMSPIdentifier(ident.MspId)
		if mspErr != nil {
			return nil, status.Error(codes.InvalidArgument, mspErr.Error())
		}
		tenant, err = s.getTenant.Handle(ctx, application.GetTenantQuery{MSPIdentifier: mspID})
	default:
		return nil, status.Error(codes.InvalidArgument, "identifier required")
	}

	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &tisv1.TISGetTenantResponse{
		Result: &tisv1.TISGetTenantResponse_Tenant{
			Tenant: &tisv1.Tenant{
				Id:        tenant.ID(),
				MspId:     string(tenant.MSPID()),
				LegalName: tenant.LegalName(),
				Status:    mapTenantStatus(tenant.Status()),
			},
		},
	}, nil
}

// ListTenants implements the ListTenants RPC.
func (s *Server) ListTenants(ctx context.Context, req *tisv1.ListTenantsRequest) (*tisv1.ListTenantsResponse, error) {
	var statusFilter *domain.TenantStatus
	if req.FilterStatus != commonv1.TenantStatus_TENANT_STATUS_UNSPECIFIED {
		st := mapProtoTenantStatus(req.FilterStatus)
		statusFilter = &st
	}

	pageSize := 50
	if req.Pagination != nil && req.Pagination.PageSize > 0 {
		pageSize = int(req.Pagination.PageSize)
	}

	tenants, err := s.listTenants.Handle(ctx, application.ListTenantsQuery{
		Status: statusFilter,
		Limit:  pageSize,
		Offset: 0, // TODO: implement page_token-based pagination
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	var protoTenants []*tisv1.Tenant
	for _, tenant := range tenants {
		protoTenants = append(protoTenants, &tisv1.Tenant{
			Id:        tenant.ID(),
			MspId:     string(tenant.MSPID()),
			LegalName: tenant.LegalName(),
			Status:    mapTenantStatus(tenant.Status()),
		})
	}

	return &tisv1.ListTenantsResponse{
		Tenants: protoTenants,
	}, nil
}

// UpdateTenantStatus implements the UpdateTenantStatus RPC.
func (s *Server) UpdateTenantStatus(ctx context.Context, req *tisv1.UpdateTenantStatusRequest) (*tisv1.UpdateTenantStatusResponse, error) {
	if req.Context == nil {
		return nil, status.Error(codes.InvalidArgument, "request context is required")
	}
	if req.TenantId == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id is required")
	}

	newStatus := mapProtoTenantStatus(req.NewStatus)
	if newStatus == domain.TenantStatusPending {
		return nil, status.Error(codes.InvalidArgument, "invalid target status")
	}

	// TODO: implement full UpdateTenantStatus command handler
	_ = newStatus
	_ = req.Context.SpiffeId
	return nil, status.Error(codes.Unimplemented, "UpdateTenantStatus persistence not yet implemented")
}

// GetIdentity implements the GetIdentity RPC.
func (s *Server) GetIdentity(ctx context.Context, req *tisv1.GetIdentityRequest) (*tisv1.GetIdentityResponse, error) {
	var identity *domain.Identity
	var err error

	switch ident := req.Identifier.(type) {
	case *tisv1.GetIdentityRequest_Id:
		identity, err = s.getIdentity.Handle(ctx, application.GetIdentityQuery{IdentityID: ident.Id})
	case *tisv1.GetIdentityRequest_EnrollmentId:
		// Requires tenant lookup by enrollment ID; for now, return not found if not implemented
		return nil, status.Error(codes.Unimplemented, "lookup by enrollment ID requires repository support")
	default:
		return nil, status.Error(codes.InvalidArgument, "identifier required")
	}

	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &tisv1.GetIdentityResponse{
		Result: &tisv1.GetIdentityResponse_Identity{
			Identity: &tisv1.Identity{
				Id:           identity.ID(),
				TenantId:     identity.TenantID(),
				EnrollmentId: identity.EnrollmentID(),
				Type:         mapIdentityType(identity.Type()),
				Status:       mapIdentityStatus(identity.Status()),
				Role:         mapStringToIdentityRole(identity.Role()),
			},
		},
	}, nil
}

// ListIdentities implements the ListIdentities RPC.
func (s *Server) ListIdentities(ctx context.Context, req *tisv1.ListIdentitiesRequest) (*tisv1.ListIdentitiesResponse, error) {
	var statusFilter *domain.IdentityStatus
	if req.FilterStatus != commonv1.IdentityStatus_IDENTITY_STATUS_UNSPECIFIED {
		s := mapProtoIdentityStatus(req.FilterStatus)
		statusFilter = &s
	}

	identities, err := s.listIdentities.Handle(ctx, application.ListIdentitiesQuery{
		TenantID: req.TenantId,
		Status:   statusFilter,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	var protoIdentities []*tisv1.Identity
	for _, identity := range identities {
		protoIdentities = append(protoIdentities, &tisv1.Identity{
			Id:           identity.ID(),
			TenantId:     identity.TenantID(),
			EnrollmentId: identity.EnrollmentID(),
			Type:         mapIdentityType(identity.Type()),
			Status:       mapIdentityStatus(identity.Status()),
			Role:         mapStringToIdentityRole(identity.Role()),
		})
	}

	return &tisv1.ListIdentitiesResponse{
		Identities: protoIdentities,
	}, nil
}

// GetMSPTarball implements the GetMSPTarball RPC.
func (s *Server) GetMSPTarball(ctx context.Context, req *tisv1.GetMSPTarballRequest) (*tisv1.GetMSPTarballResponse, error) {
	// Look up tenant by MSP ID to resolve to canonical tenant UUID
	mspID, err := domain.NewMSPIdentifier(req.MspId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	tenant, err := s.getTenant.Handle(ctx, application.GetTenantQuery{MSPIdentifier: mspID})
	if err != nil {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("tenant with MSP ID %s not found", req.MspId))
	}

	tarball, err := s.getMSPTarball.Handle(ctx, application.GetMSPTarballQuery{TenantID: tenant.ID()})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &tisv1.GetMSPTarballResponse{
		Result: &tisv1.GetMSPTarballResponse_Bundle{
			Bundle: &commonv1.MSPBundle{
				MspId:   req.MspId,
				Tarball: tarball,
			},
		},
	}, nil
}

// GetCRL implements the GetCRL RPC.
func (s *Server) GetCRL(ctx context.Context, req *tisv1.TISGetCRLRequest) (*tisv1.TISGetCRLResponse, error) {
	if req.MspId == "" {
		return nil, status.Error(codes.InvalidArgument, "msp_id is required")
	}
	mspID, err := domain.NewMSPIdentifier(req.MspId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	crl, err := s.getCRL.Handle(ctx, application.GetCRLQuery{TenantID: string(mspID)})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &tisv1.TISGetCRLResponse{
		Result: &tisv1.TISGetCRLResponse_Crl{
			Crl: &tisv1.CRLResponse{
				CrlDer: crl,
			},
		},
	}, nil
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
	// Add unary interceptors for authentication and logging
	// Only enforce mTLS peer validation when TLS is configured.
	// Allowed SPIFFE IDs can be configured via SPIFFE_ID_ALLOWLIST env var (comma-separated).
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

// authInterceptor returns an interceptor that validates mTLS peer credentials
// when the server is running with TLS enabled. It extracts and validates the
// SPIFFE ID from the client certificate against a configured allowlist.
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

		// Propagate validated SPIFFE ID in context for downstream use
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

// extractSPIFFEID extracts the SPIFFE URI from TLS peer credentials.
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

// loggingInterceptor logs all gRPC requests with structured fields.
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

func mapTenantStatus(s domain.TenantStatus) commonv1.TenantStatus {
	switch s {
	case domain.TenantStatusPending:
		return commonv1.TenantStatus_TENANT_STATUS_PENDING
	case domain.TenantStatusActive:
		return commonv1.TenantStatus_TENANT_STATUS_ACTIVE
	case domain.TenantStatusSuspended:
		return commonv1.TenantStatus_TENANT_STATUS_SUSPENDED
	case domain.TenantStatusTerminated:
		return commonv1.TenantStatus_TENANT_STATUS_TERMINATED
	default:
		return commonv1.TenantStatus_TENANT_STATUS_UNSPECIFIED
	}
}

func mapProtoTenantStatus(s commonv1.TenantStatus) domain.TenantStatus {
	switch s {
	case commonv1.TenantStatus_TENANT_STATUS_PENDING:
		return domain.TenantStatusPending
	case commonv1.TenantStatus_TENANT_STATUS_ACTIVE:
		return domain.TenantStatusActive
	case commonv1.TenantStatus_TENANT_STATUS_SUSPENDED:
		return domain.TenantStatusSuspended
	case commonv1.TenantStatus_TENANT_STATUS_TERMINATED:
		return domain.TenantStatusTerminated
	default:
		return domain.TenantStatusPending
	}
}

func mapIdentityStatus(s domain.IdentityStatus) commonv1.IdentityStatus {
	switch s {
	case domain.IdentityStatusEnrolling:
		return commonv1.IdentityStatus_IDENTITY_STATUS_ENROLLING
	case domain.IdentityStatusActive:
		return commonv1.IdentityStatus_IDENTITY_STATUS_ACTIVE
	case domain.IdentityStatusRenewing:
		return commonv1.IdentityStatus_IDENTITY_STATUS_RENEWING
	case domain.IdentityStatusRevoked:
		return commonv1.IdentityStatus_IDENTITY_STATUS_REVOKED
	case domain.IdentityStatusArchived:
		return commonv1.IdentityStatus_IDENTITY_STATUS_ARCHIVED
	default:
		return commonv1.IdentityStatus_IDENTITY_STATUS_UNSPECIFIED
	}
}

func mapProtoIdentityStatus(s commonv1.IdentityStatus) domain.IdentityStatus {
	switch s {
	case commonv1.IdentityStatus_IDENTITY_STATUS_ENROLLING:
		return domain.IdentityStatusEnrolling
	case commonv1.IdentityStatus_IDENTITY_STATUS_ACTIVE:
		return domain.IdentityStatusActive
	case commonv1.IdentityStatus_IDENTITY_STATUS_RENEWING:
		return domain.IdentityStatusRenewing
	case commonv1.IdentityStatus_IDENTITY_STATUS_REVOKED:
		return domain.IdentityStatusRevoked
	case commonv1.IdentityStatus_IDENTITY_STATUS_ARCHIVED:
		return domain.IdentityStatusArchived
	default:
		return domain.IdentityStatusEnrolling
	}
}

func mapIdentityType(t domain.IdentityType) commonv1.IdentityType {
	switch t {
	case domain.IdentityTypeClient:
		return commonv1.IdentityType_IDENTITY_TYPE_CLIENT
	case domain.IdentityTypePeer:
		return commonv1.IdentityType_IDENTITY_TYPE_PEER
	case domain.IdentityTypeOrderer:
		return commonv1.IdentityType_IDENTITY_TYPE_ORDERER
	case domain.IdentityTypeAdmin:
		return commonv1.IdentityType_IDENTITY_TYPE_ADMIN
	case domain.IdentityTypeUser:
		return commonv1.IdentityType_IDENTITY_TYPE_USER
	case domain.IdentityTypeService:
		return commonv1.IdentityType_IDENTITY_TYPE_SERVICE
	default:
		return commonv1.IdentityType_IDENTITY_TYPE_UNSPECIFIED
	}
}

func mapProtoIdentityType(t commonv1.IdentityType) domain.IdentityType {
	switch t {
	case commonv1.IdentityType_IDENTITY_TYPE_CLIENT:
		return domain.IdentityTypeClient
	case commonv1.IdentityType_IDENTITY_TYPE_PEER:
		return domain.IdentityTypePeer
	case commonv1.IdentityType_IDENTITY_TYPE_ORDERER:
		return domain.IdentityTypeOrderer
	case commonv1.IdentityType_IDENTITY_TYPE_ADMIN:
		return domain.IdentityTypeAdmin
	case commonv1.IdentityType_IDENTITY_TYPE_USER:
		return domain.IdentityTypeUser
	case commonv1.IdentityType_IDENTITY_TYPE_SERVICE:
		return domain.IdentityTypeService
	default:
		return domain.IdentityTypeClient
	}
}

func mapServiceTierToString(t commonv1.ServiceTier) string {
	switch t {
	case commonv1.ServiceTier_SERVICE_TIER_STARTER:
		return "starter"
	case commonv1.ServiceTier_SERVICE_TIER_STANDARD:
		return "standard"
	case commonv1.ServiceTier_SERVICE_TIER_PREMIUM:
		return "premium"
	case commonv1.ServiceTier_SERVICE_TIER_ENTERPRISE:
		return "enterprise"
	case commonv1.ServiceTier_SERVICE_TIER_SOVEREIGN:
		return "sovereign"
	default:
		return ""
	}
}

func mapIdentityRoleToString(r commonv1.IdentityRole) string {
	switch r {
	case commonv1.IdentityRole_IDENTITY_ROLE_TENANT_ADMIN:
		return "tenant_admin"
	case commonv1.IdentityRole_IDENTITY_ROLE_TENANT_USER:
		return "tenant_user"
	case commonv1.IdentityRole_IDENTITY_ROLE_CHAINCODE_DEVELOPER:
		return "chaincode_developer"
	case commonv1.IdentityRole_IDENTITY_ROLE_SECURITY_OFFICER:
		return "security_officer"
	case commonv1.IdentityRole_IDENTITY_ROLE_COMPLIANCE_OFFICER:
		return "compliance_officer"
	case commonv1.IdentityRole_IDENTITY_ROLE_BAAS_ADMIN:
		return "baas_admin"
	case commonv1.IdentityRole_IDENTITY_ROLE_BAAS_CISO:
		return "baas_ciso"
	case commonv1.IdentityRole_IDENTITY_ROLE_REGULATOR:
		return "regulator"
	case commonv1.IdentityRole_IDENTITY_ROLE_AUDITOR:
		return "auditor"
	default:
		return ""
	}
}

func mapStringToIdentityRole(s string) commonv1.IdentityRole {
	switch s {
	case "tenant_admin":
		return commonv1.IdentityRole_IDENTITY_ROLE_TENANT_ADMIN
	case "tenant_user":
		return commonv1.IdentityRole_IDENTITY_ROLE_TENANT_USER
	case "chaincode_developer":
		return commonv1.IdentityRole_IDENTITY_ROLE_CHAINCODE_DEVELOPER
	case "security_officer":
		return commonv1.IdentityRole_IDENTITY_ROLE_SECURITY_OFFICER
	case "compliance_officer":
		return commonv1.IdentityRole_IDENTITY_ROLE_COMPLIANCE_OFFICER
	case "baas_admin":
		return commonv1.IdentityRole_IDENTITY_ROLE_BAAS_ADMIN
	case "baas_ciso":
		return commonv1.IdentityRole_IDENTITY_ROLE_BAAS_CISO
	case "regulator":
		return commonv1.IdentityRole_IDENTITY_ROLE_REGULATOR
	case "auditor":
		return commonv1.IdentityRole_IDENTITY_ROLE_AUDITOR
	default:
		return commonv1.IdentityRole_IDENTITY_ROLE_UNSPECIFIED
	}
}

func mapRevocationReasonToString(r commonv1.RevocationReason) string {
	switch r {
	case commonv1.RevocationReason_REVOCATION_REASON_CESSATION_OF_OPERATION:
		return "cessation_of_operation"
	case commonv1.RevocationReason_REVOCATION_REASON_AFFILIATION_CHANGED:
		return "affiliation_changed"
	case commonv1.RevocationReason_REVOCATION_REASON_SUPERSEDED:
		return "superseded"
	case commonv1.RevocationReason_REVOCATION_REASON_KEY_COMPROMISE:
		return "key_compromise"
	case commonv1.RevocationReason_REVOCATION_REASON_PRIVILEGE_WITHDRAWN:
		return "privilege_withdrawn"
	case commonv1.RevocationReason_REVOCATION_REASON_AA_COMPROMISE:
		return "aa_compromise"
	case commonv1.RevocationReason_REVOCATION_REASON_REGULATORY_ORDER:
		return "regulatory_order"
	case commonv1.RevocationReason_REVOCATION_REASON_EMERGENCY_HALT:
		return "emergency_halt"
	default:
		return ""
	}
}
