package domain

import (
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/shared/go/pkg/validators"
)

// ChannelStatus represents the lifecycle state of a channel.
type ChannelStatus string

const (
	ChannelStatusPendingGenesis     ChannelStatus = "PENDING_GENESIS"
	ChannelStatusGenesisCreated     ChannelStatus = "GENESIS_CREATED"
	ChannelStatusPeersJoining       ChannelStatus = "PEERS_JOINING"
	ChannelStatusAnchorPeersSetting ChannelStatus = "ANCHOR_PEERS_SETTING"
	ChannelStatusActive             ChannelStatus = "ACTIVE"
	ChannelStatusDegraded           ChannelStatus = "DEGRADED"
	ChannelStatusFrozen             ChannelStatus = "FROZEN"
	ChannelStatusFailed             ChannelStatus = "FAILED"
	ChannelStatusArchived           ChannelStatus = "ARCHIVED"
)

// PeerRole represents the role of a peer in a channel.
type PeerRole string

const (
	PeerRoleCommitting PeerRole = "COMMITTING"
	PeerRoleEndorsing  PeerRole = "ENDORSING"
	PeerRoleAnchor     PeerRole = "ANCHOR"
	PeerRoleLeader     PeerRole = "LEADER"
)

// FactorySiteLocation represents a physical site location.
type FactorySiteLocation string

const (
	FactorySiteLocationRackzar   FactorySiteLocation = "RACKZAR"
	FactorySiteLocationTelone    FactorySiteLocation = "TELONE"
	FactorySiteLocationThirdSite FactorySiteLocation = "THIRD_SITE"
)

// IsValid returns true if the site location is known.
func (s FactorySiteLocation) IsValid() bool {
	switch s {
	case FactorySiteLocationRackzar, FactorySiteLocationTelone, FactorySiteLocationThirdSite:
		return true
	}
	return false
}

// ChannelCapability represents a channel capability.
type ChannelCapability struct {
	Type    string
	Version string
}

// Channel is the aggregate root for Hyperledger Fabric channel management.
type Channel struct {
	id                string
	channelID         string
	consortiumName    string
	memberMSPIDs      []string
	endorsementPolicy string
	peerCount         int
	requiredLocations []FactorySiteLocation
	capabilities      []ChannelCapability
	status            ChannelStatus
	genesisBlockHash  []byte
	createdAt         time.Time
	updatedAt         time.Time
	createdBy         string
	updatedBy         string
	peers             []Peer
	orderers          []Orderer
}

// NewChannel creates a new channel with validation.
func NewChannel(channelID, consortiumName, endorsementPolicy string, memberMSPIDs []string, peerCount int, requiredLocations []FactorySiteLocation, capabilities []ChannelCapability, createdBy string) (*Channel, error) {
	if err := validators.ValidateChannelID(channelID); err != nil {
		return nil, err
	}
	if err := validators.ValidateNotEmpty("consortium_name", consortiumName); err != nil {
		return nil, err
	}
	if len(memberMSPIDs) == 0 {
		return nil, fmt.Errorf("at least one member_msp_id is required")
	}
	for _, mspID := range memberMSPIDs {
		if err := validators.ValidateMSPID(mspID); err != nil {
			return nil, fmt.Errorf("invalid member_msp_id: %w", err)
		}
	}
	if peerCount <= 0 {
		return nil, fmt.Errorf("peer_count must be positive")
	}

	now := time.Now().UTC()
	return &Channel{
		channelID:         channelID,
		consortiumName:    consortiumName,
		memberMSPIDs:      append([]string(nil), memberMSPIDs...),
		endorsementPolicy: endorsementPolicy,
		peerCount:         peerCount,
		requiredLocations: append([]FactorySiteLocation(nil), requiredLocations...),
		capabilities:      append([]ChannelCapability(nil), capabilities...),
		status:            ChannelStatusPendingGenesis,
		createdAt:         now,
		updatedAt:         now,
		createdBy:         createdBy,
	}, nil
}

func (c *Channel) ID() string                        { return c.id }
func (c *Channel) ChannelID() string                 { return c.channelID }
func (c *Channel) ConsortiumName() string            { return c.consortiumName }
func (c *Channel) MemberMSPIDs() []string            { return append([]string(nil), c.memberMSPIDs...) }
func (c *Channel) EndorsementPolicy() string         { return c.endorsementPolicy }
func (c *Channel) PeerCount() int                    { return c.peerCount }
func (c *Channel) RequiredLocations() []FactorySiteLocation { return append([]FactorySiteLocation(nil), c.requiredLocations...) }
func (c *Channel) Capabilities() []ChannelCapability { return append([]ChannelCapability(nil), c.capabilities...) }
func (c *Channel) Status() ChannelStatus             { return c.status }
func (c *Channel) GenesisBlockHash() []byte          { return append([]byte(nil), c.genesisBlockHash...) }
func (c *Channel) CreatedAt() time.Time              { return c.createdAt }
func (c *Channel) UpdatedAt() time.Time              { return c.updatedAt }
func (c *Channel) CreatedBy() string                 { return c.createdBy }
func (c *Channel) UpdatedBy() string                 { return c.updatedBy }

func (c *Channel) Peers() []Peer {
	result := make([]Peer, len(c.peers))
	copy(result, c.peers)
	return result
}

func (c *Channel) Orderers() []Orderer {
	result := make([]Orderer, len(c.orderers))
	copy(result, c.orderers)
	return result
}

func (c *Channel) SetID(id string) { c.id = id }

func (c *Channel) SetGenesisBlockHash(hash []byte) {
	c.genesisBlockHash = append([]byte(nil), hash...)
	c.status = ChannelStatusGenesisCreated
	c.updatedAt = time.Now().UTC()
}

func (c *Channel) UpdateStatus(newStatus ChannelStatus, reason string) error {
	if !isValidTransition(c.status, newStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", c.status, newStatus)
	}
	if newStatus == ChannelStatusFailed && reason == "" {
		return fmt.Errorf("reason is required when transitioning to FAILED")
	}
	c.status = newStatus
	c.updatedAt = time.Now().UTC()
	return nil
}

func isValidTransition(from, to ChannelStatus) bool {
	switch from {
	case ChannelStatusPendingGenesis:
		return to == ChannelStatusGenesisCreated || to == ChannelStatusFailed || to == ChannelStatusArchived
	case ChannelStatusGenesisCreated:
		return to == ChannelStatusPeersJoining || to == ChannelStatusFailed || to == ChannelStatusArchived
	case ChannelStatusPeersJoining:
		return to == ChannelStatusAnchorPeersSetting || to == ChannelStatusFailed || to == ChannelStatusArchived
	case ChannelStatusAnchorPeersSetting:
		return to == ChannelStatusActive || to == ChannelStatusFailed || to == ChannelStatusArchived
	case ChannelStatusActive:
		return to == ChannelStatusDegraded || to == ChannelStatusFrozen || to == ChannelStatusFailed || to == ChannelStatusArchived
	case ChannelStatusDegraded:
		return to == ChannelStatusActive || to == ChannelStatusFrozen || to == ChannelStatusFailed || to == ChannelStatusArchived
	case ChannelStatusFrozen:
		return to == ChannelStatusActive || to == ChannelStatusDegraded || to == ChannelStatusArchived
	case ChannelStatusFailed:
		return to == ChannelStatusArchived
	case ChannelStatusArchived:
		return false
	default:
		return false
	}
}

func (c *Channel) AddPeer(peer Peer) error {
	if c.status != ChannelStatusGenesisCreated && c.status != ChannelStatusPeersJoining &&
		c.status != ChannelStatusAnchorPeersSetting && c.status != ChannelStatusActive &&
		c.status != ChannelStatusDegraded {
		return fmt.Errorf("cannot add peer to channel in status %s", c.status)
	}
	for _, p := range c.peers {
		if p.mspID == peer.mspID && p.host == peer.host && p.port == peer.port {
			return fmt.Errorf("peer already exists: %s@%s:%d", peer.mspID, peer.host, peer.port)
		}
	}
	c.peers = append(c.peers, peer)
	c.updatedAt = time.Now().UTC()

	if c.status == ChannelStatusGenesisCreated {
		c.status = ChannelStatusPeersJoining
	}
	anchorCount := 0
	for _, p := range c.peers {
		if p.role == PeerRoleAnchor {
			anchorCount++
		}
	}
	if c.status == ChannelStatusPeersJoining && anchorCount > 0 {
		c.status = ChannelStatusAnchorPeersSetting
	}
	if c.status == ChannelStatusAnchorPeersSetting && anchorCount >= 2 {
		c.status = ChannelStatusActive
	}
	return nil
}

func (c *Channel) RemovePeer(mspID, reason string) error {
	if c.status == ChannelStatusArchived || c.status == ChannelStatusFailed {
		return fmt.Errorf("cannot remove peer from channel in status %s", c.status)
	}
	if reason == "" {
		return fmt.Errorf("reason is required to remove peer")
	}
	found := false
	filtered := make([]Peer, 0, len(c.peers))
	for _, p := range c.peers {
		if p.mspID == mspID {
			found = true
			continue
		}
		filtered = append(filtered, p)
	}
	if !found {
		return fmt.Errorf("peer with msp_id %s not found", mspID)
	}
	c.peers = filtered
	c.updatedAt = time.Now().UTC()
	return nil
}

func (c *Channel) AddOrderer(orderer Orderer) error {
	if c.status == ChannelStatusArchived || c.status == ChannelStatusFailed {
		return fmt.Errorf("cannot add orderer to channel in status %s", c.status)
	}
	for _, o := range c.orderers {
		if o.mspID == orderer.mspID && o.host == orderer.host && o.port == orderer.port {
			return fmt.Errorf("orderer already exists: %s@%s:%d", orderer.mspID, orderer.host, orderer.port)
		}
	}
	c.orderers = append(c.orderers, orderer)
	c.updatedAt = time.Now().UTC()
	return nil
}

func (c *Channel) RemoveOrderer(mspID, reason string) error {
	if c.status == ChannelStatusArchived || c.status == ChannelStatusFailed {
		return fmt.Errorf("cannot remove orderer from channel in status %s", c.status)
	}
	if reason == "" {
		return fmt.Errorf("reason is required to remove orderer")
	}
	found := false
	filtered := make([]Orderer, 0, len(c.orderers))
	for _, o := range c.orderers {
		if o.mspID == mspID {
			found = true
			continue
		}
		filtered = append(filtered, o)
	}
	if !found {
		return fmt.Errorf("orderer with msp_id %s not found", mspID)
	}
	c.orderers = filtered
	c.updatedAt = time.Now().UTC()
	return nil
}

func (c *Channel) GetConnectionProfile() *ConnectionProfile {
	peers := make([]PeerEndpoint, len(c.peers))
	for i, p := range c.peers {
		peers[i] = PeerEndpoint{
			MSPID: p.mspID, Host: p.host, Port: p.port,
			Location: p.location, Role: p.role, TLSEnabled: p.tlsEnabled,
		}
	}
	orderers := make([]OrdererEndpoint, len(c.orderers))
	for i, o := range c.orderers {
		orderers[i] = OrdererEndpoint{
			MSPID: o.mspID, Host: o.host, Port: o.port,
			Location: o.location, RaftNodeID: o.raftNodeID,
			IsLeader: o.isLeader, TLSEnabled: o.tlsEnabled,
		}
	}
	return &ConnectionProfile{
		ChannelID: c.channelID, Peers: peers, Orderers: orderers,
	}
}

// ConnectionProfile provides a Fabric SDK compatible connection profile.
type ConnectionProfile struct {
	ChannelID string
	Peers     []PeerEndpoint
	Orderers  []OrdererEndpoint
}

// PeerEndpoint is a simplified peer representation for connection profiles.
type PeerEndpoint struct {
	MSPID       string
	Host        string
	Port        int
	Location    FactorySiteLocation
	Role        PeerRole
	TLSEnabled  bool
}

// OrdererEndpoint is a simplified orderer representation for connection profiles.
type OrdererEndpoint struct {
	MSPID       string
	Host        string
	Port        int
	Location    FactorySiteLocation
	RaftNodeID  int
	IsLeader    bool
	TLSEnabled  bool
}

// ReconstructChannel restores a channel from persistence without validation.
func ReconstructChannel(id, channelID, consortiumName string, memberMSPIDs []string, endorsementPolicy string, peerCount int, requiredLocations []FactorySiteLocation, capabilities []ChannelCapability, status ChannelStatus, genesisBlockHash []byte, createdAt, updatedAt time.Time, createdBy, updatedBy string, peers []Peer, orderers []Orderer) *Channel {
	return &Channel{
		id: id, channelID: channelID, consortiumName: consortiumName,
		memberMSPIDs: memberMSPIDs, endorsementPolicy: endorsementPolicy,
		peerCount: peerCount, requiredLocations: requiredLocations,
		capabilities: capabilities, status: status,
		genesisBlockHash: genesisBlockHash,
		createdAt: createdAt, updatedAt: updatedAt,
		createdBy: createdBy, updatedBy: updatedBy,
		peers: peers, orderers: orderers,
	}
}
