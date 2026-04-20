package domain

import (
	"fmt"

	"github.com/sovereign-baas-kernel/shared/go/pkg/validators"
)

// Orderer is an entity representing a channel orderer.
type Orderer struct {
	id          string
	mspID       string
	host        string
	port        int
	location    FactorySiteLocation
	raftNodeID  int
	isLeader    bool
	tlsEnabled  bool
	tlsCertHash []byte
}

// NewOrderer creates a new orderer with validation.
func NewOrderer(mspID, host string, port int, location FactorySiteLocation, raftNodeID int, isLeader, tlsEnabled bool, tlsCertHash []byte) (*Orderer, error) {
	if err := validators.ValidateMSPID(mspID); err != nil {
		return nil, fmt.Errorf("invalid orderer msp_id: %w", err)
	}
	if host == "" {
		return nil, fmt.Errorf("orderer host is required")
	}
	if port <= 0 || port > 65535 {
		return nil, fmt.Errorf("orderer port must be between 1 and 65535")
	}

	return &Orderer{
		mspID:       mspID,
		host:        host,
		port:        port,
		location:    location,
		raftNodeID:  raftNodeID,
		isLeader:    isLeader,
		tlsEnabled:  tlsEnabled,
		tlsCertHash: append([]byte(nil), tlsCertHash...),
	}, nil
}

func (o *Orderer) ID() string                { return o.id }
func (o *Orderer) MSPID() string             { return o.mspID }
func (o *Orderer) Host() string              { return o.host }
func (o *Orderer) Port() int                 { return o.port }
func (o *Orderer) Location() FactorySiteLocation { return o.location }
func (o *Orderer) RaftNodeID() int           { return o.raftNodeID }
func (o *Orderer) IsLeader() bool            { return o.isLeader }
func (o *Orderer) TLSEnabled() bool          { return o.tlsEnabled }
func (o *Orderer) TLSCertHash() []byte       { return append([]byte(nil), o.tlsCertHash...) }
func (o *Orderer) SetID(id string)           { o.id = id }

// ReconstructOrderer restores an orderer from persistence without validation.
func ReconstructOrderer(id, mspID, host string, port int, location FactorySiteLocation, raftNodeID int, isLeader, tlsEnabled bool, tlsCertHash []byte) *Orderer {
	return &Orderer{
		id: id, mspID: mspID, host: host, port: port,
		location: location, raftNodeID: raftNodeID,
		isLeader: isLeader, tlsEnabled: tlsEnabled, tlsCertHash: tlsCertHash,
	}
}
