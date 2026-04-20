package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"
)

func TestCheckpoint_Validate(t *testing.T) {
	tests := []struct {
		name      string
		checkpoint Checkpoint
		wantErr   bool
		errMsg    string
	}{
		{
			name: "valid checkpoint",
			checkpoint: Checkpoint{
				ChannelID:        "channel1",
				StartBlock:       0,
				EndBlock:         99,
				MerkleRoot:       make([]byte, 32),
				OrdererSignature: make([]byte, 32),
				OrdererMSPID:     "Org1MSP",
				BlockHashes:      make([][]byte, 100),
			},
			wantErr: false,
		},
		{
			name: "missing channel_id",
			checkpoint: Checkpoint{
				StartBlock:       0,
				EndBlock:         99,
				MerkleRoot:       make([]byte, 32),
				OrdererSignature: make([]byte, 32),
				OrdererMSPID:     "Org1MSP",
				BlockHashes:      make([][]byte, 100),
			},
			wantErr: true,
			errMsg:  "channel_id is required",
		},
		{
			name: "start_block exceeds end_block",
			checkpoint: Checkpoint{
				ChannelID:        "channel1",
				StartBlock:       100,
				EndBlock:         99,
				MerkleRoot:       make([]byte, 32),
				OrdererSignature: make([]byte, 32),
				OrdererMSPID:     "Org1MSP",
				BlockHashes:      make([][]byte, 100),
			},
			wantErr: true,
			errMsg:  "start_block (100) cannot exceed end_block (99)",
		},
		{
			name: "missing merkle_root",
			checkpoint: Checkpoint{
				ChannelID:        "channel1",
				StartBlock:       0,
				EndBlock:         99,
				OrdererSignature: make([]byte, 32),
				OrdererMSPID:     "Org1MSP",
				BlockHashes:      make([][]byte, 100),
			},
			wantErr: true,
			errMsg:  "merkle_root is required",
		},
		{
			name: "missing orderer_signature",
			checkpoint: Checkpoint{
				ChannelID:    "channel1",
				StartBlock:   0,
				EndBlock:     99,
				MerkleRoot:   make([]byte, 32),
				OrdererMSPID: "Org1MSP",
				BlockHashes:  make([][]byte, 100),
			},
			wantErr: true,
			errMsg:  "orderer_signature is required",
		},
		{
			name: "missing orderer_msp_id",
			checkpoint: Checkpoint{
				ChannelID:        "channel1",
				StartBlock:       0,
				EndBlock:         99,
				MerkleRoot:       make([]byte, 32),
				OrdererSignature: make([]byte, 32),
				BlockHashes:      make([][]byte, 100),
			},
			wantErr: true,
			errMsg:  "orderer_msp_id is required",
		},
		{
			name: "wrong block hash count",
			checkpoint: Checkpoint{
				ChannelID:        "channel1",
				StartBlock:       0,
				EndBlock:         99,
				MerkleRoot:       make([]byte, 32),
				OrdererSignature: make([]byte, 32),
				OrdererMSPID:     "Org1MSP",
				BlockHashes:      make([][]byte, 50),
			},
			wantErr: true,
			errMsg:  "expected 100 block hashes, got 50",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.checkpoint.Validate()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if err.Error() != tt.errMsg {
					t.Errorf("expected error %q, got %q", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestCheckpoint_ComputeRowHash(t *testing.T) {
	cp := &Checkpoint{
		ID:                     "cp-test-1",
		ChannelID:              "channel1",
		StartBlock:             0,
		EndBlock:               99,
		MerkleRoot:             []byte("merkle-root-hash-here-12345678"),
		PreviousCheckpointHash: []byte("prev-hash-here-1234567890123456"),
		OrdererMSPID:           "Org1MSP",
		CreatedAt:              time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	hash1 := cp.ComputeRowHash()
	hash2 := cp.ComputeRowHash()

	if len(hash1) == 0 {
		t.Fatal("expected non-empty hash")
	}

	if hex.EncodeToString(hash1) != hex.EncodeToString(hash2) {
		t.Fatal("expected deterministic hash")
	}

	// Mutate and verify hash changes
	cp.EndBlock = 100
	hash3 := cp.ComputeRowHash()
	if hex.EncodeToString(hash1) == hex.EncodeToString(hash3) {
		t.Fatal("expected hash to change after mutation")
	}
}

func TestMerkleTree_NewMerkleTree(t *testing.T) {
	leaves := [][]byte{
		sha256Sum([]byte("block1")),
		sha256Sum([]byte("block2")),
		sha256Sum([]byte("block3")),
		sha256Sum([]byte("block4")),
	}

	mt := NewMerkleTree(leaves)

	if mt.Root == nil || len(mt.Root) == 0 {
		t.Fatal("expected non-empty merkle root")
	}

	if len(mt.Leaves) != 4 {
		t.Fatalf("expected 4 leaves, got %d", len(mt.Leaves))
	}
}

func TestMerkleTree_NewMerkleTree_OddLeaves(t *testing.T) {
	leaves := [][]byte{
		sha256Sum([]byte("block1")),
		sha256Sum([]byte("block2")),
		sha256Sum([]byte("block3")),
	}

	mt := NewMerkleTree(leaves)

	if mt.Root == nil || len(mt.Root) == 0 {
		t.Fatal("expected non-empty merkle root for odd leaf count")
	}
}

func TestMerkleTree_NewMerkleTree_Empty(t *testing.T) {
	mt := NewMerkleTree([][]byte{})

	if mt.Root != nil && len(mt.Root) != 0 {
		t.Fatal("expected empty root for empty leaves")
	}
}

func TestMerkleTree_VerifyInclusion(t *testing.T) {
	leaves := [][]byte{
		sha256Sum([]byte("block1")),
		sha256Sum([]byte("block2")),
		sha256Sum([]byte("block3")),
	}

	mt := NewMerkleTree(leaves)

	if !mt.VerifyInclusion(leaves[0]) {
		t.Fatal("expected inclusion verification to succeed for existing leaf")
	}

	if mt.VerifyInclusion(sha256Sum([]byte("nonexistent"))) {
		t.Fatal("expected inclusion verification to fail for non-existent leaf")
	}
}

func TestMerkleTree_VerifyMerkleProof_NotImplemented(t *testing.T) {
	mt := NewMerkleTree([][]byte{
		sha256Sum([]byte("block1")),
	})

	if mt.VerifyMerkleProof(0, mt.Leaves[0], nil, mt.Root) {
		t.Fatal("expected unimplemented VerifyMerkleProof to return false")
	}
}

func sha256Sum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}
