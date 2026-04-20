package domain

import "fmt"

// Peer represents a peer endpoint in a Fabric channel.
type Peer struct {
	id          string
	mspID       string
	host        string
	port        int
	location    FactorySiteLocation
	role        PeerRole
	tlsEnabled  bool
	tlsCertHash []byte
}

// NewPeer creates a new peer with validation.
func NewPeer(mspID, host string, port int, location FactorySiteLocation, role PeerRole, tlsEnabled bool, tlsCertHash []byte) (*Peer, error) {
	if mspID == "" {
		return nil, fmt.Errorf("peer msp_id is required")
	}
	if host == "" {
		return nil, fmt.Errorf("peer host is required")
	}
	if port <= 0 || port > 65535 {
		return nil, fmt.Errorf("peer port must be between 1 and 65535")
	}
	if location == "" {
		return nil, fmt.Errorf("peer location is required")
	}
	if !location.IsValid() {
		return nil, fmt.Errorf("peer location %s is not valid", location)
	}

	return &Peer{
		mspID:       mspID,
		host:        host,
		port:        port,
		location:    location,
		role:        role,
		tlsEnabled:  tlsEnabled,
		tlsCertHash: append([]byte(nil), tlsCertHash...),
	}, nil
}

func (p *Peer) ID() string                { return p.id }
func (p *Peer) MSPID() string             { return p.mspID }
func (p *Peer) Host() string              { return p.host }
func (p *Peer) Port() int                 { return p.port }
func (p *Peer) Location() FactorySiteLocation { return p.location }
func (p *Peer) Role() PeerRole            { return p.role }
func (p *Peer) TLSEnabled() bool          { return p.tlsEnabled }
func (p *Peer) TLSCertHash() []byte       { return append([]byte(nil), p.tlsCertHash...) }
func (p *Peer) SetID(id string)           { p.id = id }

// Validate checks the peer configuration.
func (p *Peer) Validate() error {
	if p.mspID == "" {
		return fmt.Errorf("peer msp_id is required")
	}
	if p.host == "" {
		return fmt.Errorf("peer host is required")
	}
	if p.port <= 0 || p.port > 65535 {
		return fmt.Errorf("peer port must be between 1 and 65535")
	}
	if p.location == "" {
		return fmt.Errorf("peer location is required")
	}
	if !p.location.IsValid() {
		return fmt.Errorf("peer location %s is not valid", p.location)
	}
	return nil
}

// ReconstructPeer restores a peer from persistence without validation.
func ReconstructPeer(id, mspID, host string, port int, location FactorySiteLocation, role PeerRole, tlsEnabled bool, tlsCertHash []byte) *Peer {
	return &Peer{
		id: id, mspID: mspID, host: host, port: port,
		location: location, role: role,
		tlsEnabled: tlsEnabled, tlsCertHash: tlsCertHash,
	}
}
