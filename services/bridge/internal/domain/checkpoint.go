// Package domain provides aggregate roots and value objects for the Bridge service.
//
// Checkpoint aggregates represent cryptographic receipts of block sequence
// integrity, enabling regulatory auditors to verify ordering correctness without
// direct platform access. Merkle trees are computed using SHA-256.
//
// ISO/IEC 27001: Audit trail integrity
// ISO/IEC 22301: Business continuity through verifiable records
package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// CheckpointInterval is the number of blocks between checkpoints.
const CheckpointInterval = 100

// Checkpoint represents a cryptographic receipt for a range of blocks.
type Checkpoint struct {
	ID                   string
	ChannelID            string
	StartBlock           uint64
	EndBlock             uint64
	MerkleRoot           []byte
	PreviousCheckpointHash []byte
	OrdererSignature     []byte
	OrdererMSPID         string
	CreatedAt            time.Time
	BlockHashes          [][]byte
	RowHash              []byte
}

// Validate performs structural validation on the checkpoint.
func (c *Checkpoint) Validate() error {
	if c.ChannelID == "" {
		return fmt.Errorf("channel_id is required")
	}
	if c.StartBlock > c.EndBlock {
		return fmt.Errorf("start_block (%d) cannot exceed end_block (%d)", c.StartBlock, c.EndBlock)
	}
	if len(c.MerkleRoot) == 0 {
		return fmt.Errorf("merkle_root is required")
	}
	if len(c.OrdererSignature) == 0 {
		return fmt.Errorf("orderer_signature is required")
	}
	if c.OrdererMSPID == "" {
		return fmt.Errorf("orderer_msp_id is required")
	}
	expectedCount := c.EndBlock - c.StartBlock + 1
	if uint64(len(c.BlockHashes)) != expectedCount {
		return fmt.Errorf("expected %d block hashes, got %d", expectedCount, len(c.BlockHashes))
	}
	return nil
}

// ComputeRowHash calculates the SHA-256 hash of this checkpoint's immutable fields.
func (c *Checkpoint) ComputeRowHash() []byte {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%d|%d|%s|%s|%s|%s",
		c.ID, c.ChannelID, c.StartBlock, c.EndBlock,
		hex.EncodeToString(c.MerkleRoot),
		hex.EncodeToString(c.PreviousCheckpointHash),
		c.OrdererMSPID,
		c.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	return h.Sum(nil)
}

// MerkleTree builds a binary Merkle tree from leaf hashes and computes the root.
type MerkleTree struct {
	Leaves [][]byte
	Root   []byte
}

// NewMerkleTree constructs a Merkle tree from block hashes.
// If the number of leaves is odd, the last leaf is duplicated (Bitcoin-style).
func NewMerkleTree(leaves [][]byte) *MerkleTree {
	if len(leaves) == 0 {
		return &MerkleTree{}
	}
	mt := &MerkleTree{Leaves: leaves}
	mt.Root = mt.computeRoot(leaves)
	return mt
}

// computeRoot recursively computes the Merkle root.
func (mt *MerkleTree) computeRoot(level [][]byte) []byte {
	if len(level) == 1 {
		return level[0]
	}

	// Clone the slice to avoid mutating the caller's data
	level = append([][]byte(nil), level...)

	// Pad with last element if odd count
	if len(level)%2 == 1 {
		level = append(level, level[len(level)-1])
	}

	nextLevel := make([][]byte, 0, len(level)/2)
	for i := 0; i < len(level); i += 2 {
		h := sha256.New()
		h.Write(level[i])
		h.Write(level[i+1])
		nextLevel = append(nextLevel, h.Sum(nil))
	}
	return mt.computeRoot(nextLevel)
}

// VerifyInclusion checks whether the given leaf hash is part of this tree by
// re-computing the Merkle root. This does NOT verify a Merkle proof path;
// for that, use VerifyMerkleProof with the full sibling path.
func (mt *MerkleTree) VerifyInclusion(leafHash []byte) bool {
	for _, leaf := range mt.Leaves {
		if string(leaf) == string(leafHash) {
			return true
		}
	}
	return false
}

// VerifyMerkleProof verifies a Merkle proof path for a leaf at the given index.
// proof contains the sibling hashes from leaf to root. This is the cryptographically
// sound way to verify inclusion without trusting the full tree.
// TODO: implement proper Merkle path verification (see ADR-010)
func (mt *MerkleTree) VerifyMerkleProof(leafIndex int, leafHash []byte, proof [][]byte, root []byte) bool {
	_ = leafIndex
	_ = leafHash
	_ = proof
	_ = root
	return false // Not yet implemented
}
