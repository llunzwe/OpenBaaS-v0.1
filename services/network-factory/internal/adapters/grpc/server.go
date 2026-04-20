package grpc

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	commonv1 "github.com/sovereign-baas-kernel/gen/go/common/v1"
	factoryv1 "github.com/sovereign-baas-kernel/gen/go/control/factory/v1"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/application"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Server implements the NetworkFactoryService gRPC interface.
type Server struct {
	factoryv1.UnimplementedNetworkFactoryServiceServer
	createChannel         *application.CreateChannelHandler
	getChannel            *application.GetChannelHandler
	listChannels          *application.ListChannelsHandler
	updateChannelStatus   *application.UpdateChannelStatusHandler
	addPeer               *application.AddPeerHandler
	removePeer            *application.RemovePeerHandler
	listPeers             *application.ListPeersHandler
	addOrderer            *application.AddOrdererHandler
	listOrderers          *application.ListOrderersHandler
	getConnectionProfile  *application.GetConnectionProfileHandler
	getProvisioningStatus *application.GetProvisioningStatusHandler
	logger                *slog.Logger
}

// NewServer creates a new gRPC server.
func NewServer(
	createChannel *application.CreateChannelHandler,
	getChannel *application.GetChannelHandler,
	listChannels *application.ListChannelsHandler,
	updateChannelStatus *application.UpdateChannelStatusHandler,
	addPeer *application.AddPeerHandler,
	removePeer *application.RemovePeerHandler,
	listPeers *application.ListPeersHandler,
	addOrderer *application.AddOrdererHandler,
	listOrderers *application.ListOrderersHandler,
	getConnectionProfile *application.GetConnectionProfileHandler,
	getProvisioningStatus *application.GetProvisioningStatusHandler,
	logger *slog.Logger,
) *Server {
	return &Server{
		createChannel:         createChannel,
		getChannel:            getChannel,
		listChannels:          listChannels,
		updateChannelStatus:   updateChannelStatus,
		addPeer:               addPeer,
		removePeer:            removePeer,
		listPeers:             listPeers,
		addOrderer:            addOrderer,
		listOrderers:          listOrderers,
		getConnectionProfile:  getConnectionProfile,
		getProvisioningStatus: getProvisioningStatus,
		logger:                logger,
	}
}

// StartListener starts the gRPC listener.
func (s *Server) StartListener(addr string) (*grpc.Server, net.Listener, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, nil, fmt.Errorf("listen: %w", err)
	}
	grpcServer := grpc.NewServer()
	factoryv1.RegisterNetworkFactoryServiceServer(grpcServer, s)
	return grpcServer, lis, nil
}

func errorResponse(msg string) *commonv1.ErrorResponse {
	return &commonv1.ErrorResponse{Errors: []*commonv1.ErrorDetail{{Message: msg}}}
}

func (s *Server) CreateChannel(ctx context.Context, req *factoryv1.CreateChannelRequest) (*factoryv1.CreateChannelResponse, error) {
	if req.GetContext() == nil || req.GetChannelId() == "" {
		return &factoryv1.CreateChannelResponse{Result: &factoryv1.CreateChannelResponse_Error{Error: errorResponse("missing context or channel_id")}}, nil
	}

	var requiredLocs []domain.FactorySiteLocation
	for _, loc := range req.GetRequiredLocations() {
		requiredLocs = append(requiredLocs, protoToDomainLocation(loc))
	}
	var caps []domain.ChannelCapability
	for _, cap := range req.GetCapabilities() {
		caps = append(caps, domain.ChannelCapability{Type: cap.GetCapabilityType(), Version: cap.GetVersion()})
	}

	result, err := s.createChannel.Handle(ctx, application.CreateChannelRequest{
		ChannelID:         req.GetChannelId(),
		ConsortiumName:    req.GetConsortiumName(),
		MemberMSPIDs:      req.GetMemberMspIds(),
		EndorsementPolicy: req.GetEndorsementPolicy(),
		PeerCount:         int(req.GetPeerCount()),
		RequiredLocations: requiredLocs,
		Capabilities:      caps,
		CreatedBy:         req.GetContext().GetSpiffeId(),
		TenantID:          req.GetContext().GetTenantId(),
		CorrelationID:     req.GetContext().GetIdempotencyKey(),
	})
	if err != nil {
		return &factoryv1.CreateChannelResponse{Result: &factoryv1.CreateChannelResponse_Error{Error: errorResponse(err.Error())}}, nil
	}

	return &factoryv1.CreateChannelResponse{
		Result: &factoryv1.CreateChannelResponse_Success{
			Success: &factoryv1.CreateChannelSuccess{
				Channel:            domainChannelToProto(result.Channel),
				ProvisioningTaskId: result.Task.ID(),
			},
		},
	}, nil
}

func (s *Server) GetChannel(ctx context.Context, req *factoryv1.GetChannelRequest) (*factoryv1.GetChannelResponse, error) {
	ch, err := s.getChannel.Handle(ctx, req.GetChannelId())
	if err != nil {
		return &factoryv1.GetChannelResponse{Result: &factoryv1.GetChannelResponse_Error{Error: errorResponse(err.Error())}}, nil
	}
	return &factoryv1.GetChannelResponse{Result: &factoryv1.GetChannelResponse_Channel{Channel: domainChannelToProto(ch)}}, nil
}

func (s *Server) ListChannels(ctx context.Context, req *factoryv1.ListChannelsRequest) (*factoryv1.ListChannelsResponse, error) {
	var status *domain.ChannelStatus
	if req.GetFilterStatus() != factoryv1.ChannelStatus_CHANNEL_STATUS_UNSPECIFIED {
		st := protoToDomainStatus(req.GetFilterStatus())
		status = &st
	}
	limit, offset := 50, 0
	if req.GetPagination() != nil {
		limit = int(req.GetPagination().GetPageSize())
	}
	result, err := s.listChannels.Handle(ctx, req.GetTenantId(), status, limit, offset)
	if err != nil {
		return &factoryv1.ListChannelsResponse{Channels: nil, Pagination: &commonv1.PaginationResponse{TotalCount: 0, HasMore: false}}, nil
	}
	var channels []*factoryv1.Channel
	for _, ch := range result.Channels {
		channels = append(channels, domainChannelToProto(ch))
	}
	return &factoryv1.ListChannelsResponse{
		Channels:   channels,
		Pagination: &commonv1.PaginationResponse{TotalCount: int32(len(channels)), HasMore: false},
	}, nil
}

func (s *Server) UpdateChannelStatus(ctx context.Context, req *factoryv1.UpdateChannelStatusRequest) (*factoryv1.UpdateChannelStatusResponse, error) {
	ch, err := s.updateChannelStatus.Handle(ctx, req.GetChannelId(), protoToDomainStatus(req.GetNewStatus()), req.GetReason(), req.GetContext().GetSpiffeId())
	if err != nil {
		return &factoryv1.UpdateChannelStatusResponse{Result: &factoryv1.UpdateChannelStatusResponse_Error{Error: errorResponse(err.Error())}}, nil
	}
	return &factoryv1.UpdateChannelStatusResponse{Result: &factoryv1.UpdateChannelStatusResponse_Channel{Channel: domainChannelToProto(ch)}}, nil
}

func (s *Server) AddPeer(ctx context.Context, req *factoryv1.AddPeerRequest) (*factoryv1.AddPeerResponse, error) {
	peerReq := req.GetPeer()
	peer, err := domain.NewPeer(peerReq.GetMspId(), peerReq.GetHost(), int(peerReq.GetPort()), protoToDomainLocation(peerReq.GetLocation()), protoToDomainRole(peerReq.GetRole()), peerReq.GetTlsEnabled(), peerReq.GetTlsCertHash())
	if err != nil {
		return &factoryv1.AddPeerResponse{Result: &factoryv1.AddPeerResponse_Error{Error: errorResponse(err.Error())}}, nil
	}
	peer.SetID("")

	_, task, err := s.addPeer.Handle(ctx, application.AddPeerRequest{
		ChannelID:     req.GetChannelId(),
		Peer:          *peer,
		ActorSPIFFEID: req.GetContext().GetSpiffeId(),
	})
	if err != nil {
		return &factoryv1.AddPeerResponse{Result: &factoryv1.AddPeerResponse_Error{Error: errorResponse(err.Error())}}, nil
	}
	return &factoryv1.AddPeerResponse{
		Result: &factoryv1.AddPeerResponse_Success{
			Success: &factoryv1.AddPeerSuccess{TaskId: task.ID(), PeerId: peer.ID()},
		},
	}, nil
}

func (s *Server) RemovePeer(ctx context.Context, req *factoryv1.RemovePeerRequest) (*factoryv1.RemovePeerResponse, error) {
	_, task, err := s.removePeer.Handle(ctx, application.RemovePeerRequest{
		ChannelID:     req.GetChannelId(),
		MSPID:         req.GetMspId(),
		Reason:        req.GetReason(),
		ActorSPIFFEID: req.GetContext().GetSpiffeId(),
	})
	if err != nil {
		return &factoryv1.RemovePeerResponse{Result: &factoryv1.RemovePeerResponse_Error{Error: errorResponse(err.Error())}}, nil
	}
	return &factoryv1.RemovePeerResponse{Result: &factoryv1.RemovePeerResponse_Success{Success: &factoryv1.RemovePeerSuccess{TaskId: task.ID()}}}, nil
}

func (s *Server) ListPeers(ctx context.Context, req *factoryv1.ListPeersRequest) (*factoryv1.ListPeersResponse, error) {
	var role *domain.PeerRole
	if req.GetFilterRole() != factoryv1.PeerRole_PEER_ROLE_UNSPECIFIED {
		r := protoToDomainRole(req.GetFilterRole())
		role = &r
	}
	var location *domain.FactorySiteLocation
	if req.GetFilterLocation() != factoryv1.FactorySiteLocation_SITE_LOCATION_UNSPECIFIED {
		l := protoToDomainLocation(req.GetFilterLocation())
		location = &l
	}
	peers, err := s.listPeers.Handle(ctx, req.GetChannelId(), role, location)
	if err != nil {
		return &factoryv1.ListPeersResponse{Peers: nil, Pagination: &commonv1.PaginationResponse{TotalCount: 0, HasMore: false}}, nil
	}
	var result []*factoryv1.FactoryPeerEndpoint
	for _, p := range peers {
		result = append(result, domainPeerToProto(p))
	}
	return &factoryv1.ListPeersResponse{
		Peers:      result,
		Pagination: &commonv1.PaginationResponse{TotalCount: int32(len(result)), HasMore: false},
	}, nil
}

func (s *Server) AddOrderer(ctx context.Context, req *factoryv1.AddOrdererRequest) (*factoryv1.AddOrdererResponse, error) {
	ordererReq := req.GetOrderer()
	orderer, err := domain.NewOrderer(ordererReq.GetMspId(), ordererReq.GetHost(), int(ordererReq.GetPort()), protoToDomainLocation(ordererReq.GetLocation()), int(ordererReq.GetRaftNodeId()), ordererReq.GetIsLeader(), ordererReq.GetTlsEnabled(), ordererReq.GetTlsCertHash())
	if err != nil {
		return &factoryv1.AddOrdererResponse{Result: &factoryv1.AddOrdererResponse_Error{Error: errorResponse(err.Error())}}, nil
	}
	orderer.SetID("")

	_, task, err := s.addOrderer.Handle(ctx, application.AddOrdererRequest{
		ChannelID:     req.GetChannelId(),
		Orderer:       *orderer,
		ActorSPIFFEID: req.GetContext().GetSpiffeId(),
	})
	if err != nil {
		return &factoryv1.AddOrdererResponse{Result: &factoryv1.AddOrdererResponse_Error{Error: errorResponse(err.Error())}}, nil
	}
	return &factoryv1.AddOrdererResponse{
		Result: &factoryv1.AddOrdererResponse_Success{
			Success: &factoryv1.AddOrdererSuccess{TaskId: task.ID()},
		},
	}, nil
}

func (s *Server) ListOrderers(ctx context.Context, req *factoryv1.ListOrderersRequest) (*factoryv1.ListOrderersResponse, error) {
	orderers, err := s.listOrderers.Handle(ctx, req.GetChannelId())
	if err != nil {
		return &factoryv1.ListOrderersResponse{Orderers: nil, Pagination: &commonv1.PaginationResponse{TotalCount: 0, HasMore: false}}, nil
	}
	var result []*factoryv1.FactoryOrdererEndpoint
	for _, o := range orderers {
		result = append(result, domainOrdererToProto(o))
	}
	return &factoryv1.ListOrderersResponse{
		Orderers:   result,
		Pagination: &commonv1.PaginationResponse{TotalCount: int32(len(result)), HasMore: false},
	}, nil
}

func (s *Server) UpdateChannelConfig(ctx context.Context, req *factoryv1.UpdateChannelConfigRequest) (*factoryv1.UpdateChannelConfigResponse, error) {
	return nil, status.Error(codes.Unimplemented, "UpdateChannelConfig not implemented")
}

func (s *Server) GetConnectionProfile(ctx context.Context, req *factoryv1.GetConnectionProfileRequest) (*factoryv1.GetConnectionProfileResponse, error) {
	profile, err := s.getConnectionProfile.Handle(ctx, req.GetChannelId())
	if err != nil {
		return &factoryv1.GetConnectionProfileResponse{Result: &factoryv1.GetConnectionProfileResponse_Error{Error: errorResponse(err.Error())}}, nil
	}
	return &factoryv1.GetConnectionProfileResponse{
		Result: &factoryv1.GetConnectionProfileResponse_Profile{
			Profile: domainProfileToProto(profile),
		},
	}, nil
}

func (s *Server) GetProvisioningStatus(ctx context.Context, req *factoryv1.GetProvisioningStatusRequest) (*factoryv1.GetProvisioningStatusResponse, error) {
	task, err := s.getProvisioningStatus.Handle(ctx, req.GetTaskId())
	if err != nil {
		return &factoryv1.GetProvisioningStatusResponse{Task: nil, Steps: nil}, nil
	}
	return &factoryv1.GetProvisioningStatusResponse{
		Task: domainTaskToProto(task),
		Steps: []*factoryv1.ProvisioningStep{
			{StepName: task.OperationType(), Status: domainStatusToProtoTask(task.Status()), StartedAt: timestamppb.New(task.StartedAt())},
		},
	}, nil
}

func (s *Server) GetConfigHistory(ctx context.Context, req *factoryv1.GetConfigHistoryRequest) (*factoryv1.GetConfigHistoryResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetConfigHistory not implemented")
}
