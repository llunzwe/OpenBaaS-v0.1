package grpc

import (
	factoryv1 "github.com/sovereign-baas-kernel/gen/go/control/factory/v1"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func protoToDomainStatus(s factoryv1.ChannelStatus) domain.ChannelStatus {
	switch s {
	case factoryv1.ChannelStatus_CHANNEL_STATUS_PENDING_GENESIS:
		return domain.ChannelStatusPendingGenesis
	case factoryv1.ChannelStatus_CHANNEL_STATUS_GENESIS_CREATED:
		return domain.ChannelStatusGenesisCreated
	case factoryv1.ChannelStatus_CHANNEL_STATUS_PEERS_JOINING:
		return domain.ChannelStatusPeersJoining
	case factoryv1.ChannelStatus_CHANNEL_STATUS_ANCHOR_PEERS_SETTING:
		return domain.ChannelStatusAnchorPeersSetting
	case factoryv1.ChannelStatus_CHANNEL_STATUS_ACTIVE:
		return domain.ChannelStatusActive
	case factoryv1.ChannelStatus_CHANNEL_STATUS_DEGRADED:
		return domain.ChannelStatusDegraded
	case factoryv1.ChannelStatus_CHANNEL_STATUS_FROZEN:
		return domain.ChannelStatusFrozen
	case factoryv1.ChannelStatus_CHANNEL_STATUS_FAILED:
		return domain.ChannelStatusFailed
	case factoryv1.ChannelStatus_CHANNEL_STATUS_ARCHIVED:
		return domain.ChannelStatusArchived
	default:
		return domain.ChannelStatusPendingGenesis
	}
}

func domainStatusToProto(s domain.ChannelStatus) factoryv1.ChannelStatus {
	switch s {
	case domain.ChannelStatusPendingGenesis:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_PENDING_GENESIS
	case domain.ChannelStatusGenesisCreated:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_GENESIS_CREATED
	case domain.ChannelStatusPeersJoining:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_PEERS_JOINING
	case domain.ChannelStatusAnchorPeersSetting:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_ANCHOR_PEERS_SETTING
	case domain.ChannelStatusActive:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_ACTIVE
	case domain.ChannelStatusDegraded:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_DEGRADED
	case domain.ChannelStatusFrozen:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_FROZEN
	case domain.ChannelStatusFailed:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_FAILED
	case domain.ChannelStatusArchived:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_ARCHIVED
	default:
		return factoryv1.ChannelStatus_CHANNEL_STATUS_UNSPECIFIED
	}
}

func protoToDomainLocation(l factoryv1.FactorySiteLocation) domain.FactorySiteLocation {
	switch l {
	case factoryv1.FactorySiteLocation_SITE_LOCATION_RACKZAR:
		return domain.FactorySiteLocationRackzar
	case factoryv1.FactorySiteLocation_SITE_LOCATION_TELONE:
		return domain.FactorySiteLocationTelone
	case factoryv1.FactorySiteLocation_SITE_LOCATION_THIRD_SITE:
		return domain.FactorySiteLocationThirdSite
	default:
		return domain.FactorySiteLocationRackzar
	}
}

func domainLocationToProto(l domain.FactorySiteLocation) factoryv1.FactorySiteLocation {
	switch l {
	case domain.FactorySiteLocationRackzar:
		return factoryv1.FactorySiteLocation_SITE_LOCATION_RACKZAR
	case domain.FactorySiteLocationTelone:
		return factoryv1.FactorySiteLocation_SITE_LOCATION_TELONE
	case domain.FactorySiteLocationThirdSite:
		return factoryv1.FactorySiteLocation_SITE_LOCATION_THIRD_SITE
	default:
		return factoryv1.FactorySiteLocation_SITE_LOCATION_UNSPECIFIED
	}
}

func protoToDomainRole(r factoryv1.PeerRole) domain.PeerRole {
	switch r {
	case factoryv1.PeerRole_PEER_ROLE_COMMITTING:
		return domain.PeerRoleCommitting
	case factoryv1.PeerRole_PEER_ROLE_ENDORSING:
		return domain.PeerRoleEndorsing
	case factoryv1.PeerRole_PEER_ROLE_ANCHOR:
		return domain.PeerRoleAnchor
	case factoryv1.PeerRole_PEER_ROLE_LEADER:
		return domain.PeerRoleLeader
	default:
		return domain.PeerRoleCommitting
	}
}

func domainRoleToProto(r domain.PeerRole) factoryv1.PeerRole {
	switch r {
	case domain.PeerRoleCommitting:
		return factoryv1.PeerRole_PEER_ROLE_COMMITTING
	case domain.PeerRoleEndorsing:
		return factoryv1.PeerRole_PEER_ROLE_ENDORSING
	case domain.PeerRoleAnchor:
		return factoryv1.PeerRole_PEER_ROLE_ANCHOR
	case domain.PeerRoleLeader:
		return factoryv1.PeerRole_PEER_ROLE_LEADER
	default:
		return factoryv1.PeerRole_PEER_ROLE_UNSPECIFIED
	}
}

func domainStatusToProtoTask(s domain.ProvisioningStatus) factoryv1.ProvisioningStatus {
	switch s {
	case domain.ProvisioningStatusPending:
		return factoryv1.ProvisioningStatus_PROVISIONING_STATUS_PENDING
	case domain.ProvisioningStatusInProgress:
		return factoryv1.ProvisioningStatus_PROVISIONING_STATUS_IN_PROGRESS
	case domain.ProvisioningStatusCompleted:
		return factoryv1.ProvisioningStatus_PROVISIONING_STATUS_COMPLETED
	case domain.ProvisioningStatusFailed:
		return factoryv1.ProvisioningStatus_PROVISIONING_STATUS_FAILED
	case domain.ProvisioningStatusRetrying:
		return factoryv1.ProvisioningStatus_PROVISIONING_STATUS_RETRYING
	default:
		return factoryv1.ProvisioningStatus_PROVISIONING_STATUS_UNSPECIFIED
	}
}

func domainChannelToProto(ch *domain.Channel) *factoryv1.Channel {
	if ch == nil {
		return nil
	}
	return &factoryv1.Channel{
		Id:               ch.ID(),
		ChannelId:        ch.ChannelID(),
		ConsortiumName:   ch.ConsortiumName(),
		MemberMspIds:     ch.MemberMSPIDs(),
		EndorsementPolicy: ch.EndorsementPolicy(),
		Status:           domainStatusToProto(ch.Status()),
		GenesisBlockHash: ch.GenesisBlockHash(),
		CreatedAt:        timestamppb.New(ch.CreatedAt()),
		UpdatedAt:        timestamppb.New(ch.UpdatedAt()),
		CreatedBy:        ch.CreatedBy(),
		UpdatedBy:        ch.UpdatedBy(),
	}
}

func domainPeerToProto(p domain.Peer) *factoryv1.FactoryPeerEndpoint {
	return &factoryv1.FactoryPeerEndpoint{
		MspId:       p.MSPID(),
		Host:        p.Host(),
		Port:        int32(p.Port()),
		Location:    domainLocationToProto(p.Location()),
		Role:        domainRoleToProto(p.Role()),
		TlsEnabled:  p.TLSEnabled(),
		TlsCertHash: p.TLSCertHash(),
	}
}

func domainOrdererToProto(o domain.Orderer) *factoryv1.FactoryOrdererEndpoint {
	return &factoryv1.FactoryOrdererEndpoint{
		MspId:      o.MSPID(),
		Host:       o.Host(),
		Port:       int32(o.Port()),
		Location:   domainLocationToProto(o.Location()),
		RaftNodeId: int32(o.RaftNodeID()),
		IsLeader:   o.IsLeader(),
		TlsEnabled: o.TLSEnabled(),
		TlsCertHash: o.TLSCertHash(),
	}
}

func domainProfileToProto(p *domain.ConnectionProfile) *factoryv1.ConnectionProfile {
	if p == nil {
		return nil
	}
	var peers []*factoryv1.FactoryPeerEndpoint
	for _, ep := range p.Peers {
		peers = append(peers, &factoryv1.FactoryPeerEndpoint{
			MspId:      ep.MSPID,
			Host:       ep.Host,
			Port:       int32(ep.Port),
			Location:   domainLocationToProto(ep.Location),
			Role:       domainRoleToProto(ep.Role),
			TlsEnabled: ep.TLSEnabled,
		})
	}
	var orderers []*factoryv1.FactoryOrdererEndpoint
	for _, ep := range p.Orderers {
		orderers = append(orderers, &factoryv1.FactoryOrdererEndpoint{
			MspId:      ep.MSPID,
			Host:       ep.Host,
			Port:       int32(ep.Port),
			Location:   domainLocationToProto(ep.Location),
			RaftNodeId: int32(ep.RaftNodeID),
			IsLeader:   ep.IsLeader,
			TlsEnabled: ep.TLSEnabled,
		})
	}
	return &factoryv1.ConnectionProfile{
		ChannelId: p.ChannelID,
		Peers:     peers,
		Orderers:  orderers,
	}
}

func domainTaskToProto(t *domain.ProvisioningTask) *factoryv1.ProvisioningTask {
	if t == nil {
		return nil
	}
	var completedAt, lastRetryAt *timestamppb.Timestamp
	if t.CompletedAt() != nil {
		completedAt = timestamppb.New(*t.CompletedAt())
	}
	if t.LastRetryAt() != nil {
		lastRetryAt = timestamppb.New(*t.LastRetryAt())
	}
	return &factoryv1.ProvisioningTask{
		Id:             t.ID(),
		ChannelId:      t.ChannelID(),
		OperationType:  t.OperationType(),
		Status:         domainStatusToProtoTask(t.Status()),
		IdempotencyKey: t.IdempotencyKey(),
		ErrorMessage:   t.ErrorMessage(),
		RetryCount:     int32(t.RetryCount()),
		StartedAt:      timestamppb.New(t.StartedAt()),
		CompletedAt:    completedAt,
		LastRetryAt:    lastRetryAt,
	}
}
