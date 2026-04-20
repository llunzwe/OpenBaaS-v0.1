// Package domain provides aggregate roots and value objects for the Bridge service.
package domain

// Orderer represents a Hyperledger Fabric ordering service node.
type Orderer struct {
	Endpoint  string
	MSPID     string
	RaftTerm  uint64
	IsLeader  bool
	Reachable bool
}
