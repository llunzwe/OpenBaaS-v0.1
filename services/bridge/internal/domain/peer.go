// Package domain provides aggregate roots and value objects for the Bridge service.
package domain

// Peer represents a Hyperledger Fabric peer node in the data plane.
type Peer struct {
	Endpoint    string
	MSPID       string
	BlockHeight int64
	Reachable   bool
}
