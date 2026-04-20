package domain_test

import (
	"crypto/sha256"
	"testing"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

func TestNewDeploymentRecord(t *testing.T) {
	checksum := sha256.Sum256([]byte("pkg"))

	tests := []struct {
		name        string
		chaincodeID string
		version     string
		channelID   string
		checksum    []byte
		wantErr     bool
	}{
		{
			name:        "valid deployment",
			chaincodeID: "mycc",
			version:     "1.0",
			channelID:   "mychannel",
			checksum:    checksum[:],
			wantErr:     false,
		},
		{
			name:        "empty chaincode_id",
			chaincodeID: "",
			version:     "1.0",
			channelID:   "mychannel",
			checksum:    checksum[:],
			wantErr:     true,
		},
		{
			name:        "empty version",
			chaincodeID: "mycc",
			version:     "",
			channelID:   "mychannel",
			checksum:    checksum[:],
			wantErr:     true,
		},
		{
			name:        "empty channel_id",
			chaincodeID: "mycc",
			version:     "1.0",
			channelID:   "",
			checksum:    checksum[:],
			wantErr:     true,
		},
		{
			name:        "missing checksum",
			chaincodeID: "mycc",
			version:     "1.0",
			channelID:   "mychannel",
			checksum:    nil,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := domain.NewDeploymentRecord(
				tt.chaincodeID, tt.version, "1", "tenant-1", tt.channelID, "pkg-1", tt.checksum,
			)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewDeploymentRecord() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if d.Status() != domain.DeploymentStatusSubmitted {
				t.Errorf("expected status SUBMITTED, got %s", d.Status())
			}
		})
	}
}

func TestDeploymentStateMachine(t *testing.T) {
	checksum := sha256.Sum256([]byte("pkg"))

	t.Run("submitted to scanning to pending approval", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		if err := d.TransitionToScanning(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Status() != domain.DeploymentStatusScanning {
			t.Errorf("expected SCANNING, got %s", d.Status())
		}
		if err := d.TransitionToPendingApproval(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Status() != domain.DeploymentStatusPendingApproval {
			t.Errorf("expected PENDING_APPROVAL, got %s", d.Status())
		}
	})

	t.Run("invalid scanning transition", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		_ = d.TransitionToScanning()
		_ = d.TransitionToPendingApproval()
		if err := d.TransitionToScanning(); err == nil {
			t.Error("expected error transitioning from PENDING_APPROVAL to SCANNING")
		}
	})

	t.Run("add approvals and commit", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		d.SetID("dep-test-1")
		_ = d.TransitionToScanning()
		_ = d.TransitionToPendingApproval()

		approval1, _ := domain.NewApproval("Org1", "spiffe://test/admin1", []byte("sig1"), domain.ApprovalTypeTenantAdmin, d.ID())
		if err := d.AddApproval(*approval1); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Status() != domain.DeploymentStatusApprovedTenant {
			t.Errorf("expected APPROVED_TENANT, got %s", d.Status())
		}

		approval2, _ := domain.NewApproval("Org2", "spiffe://test/admin2", []byte("sig2"), domain.ApprovalTypeSecurityOfficer, d.ID())
		if err := d.AddApproval(*approval2); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !d.IsFullyApproved() {
			t.Error("expected deployment to be fully approved")
		}

		if err := d.Commit("spiffe://test/committer", "10"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Status() != domain.DeploymentStatusCommitted {
			t.Errorf("expected COMMITTED, got %s", d.Status())
		}
	})

	t.Run("duplicate approval type rejected", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		d.SetID("dep-test-2")
		_ = d.TransitionToScanning()
		_ = d.TransitionToPendingApproval()

		approval1, _ := domain.NewApproval("Org1", "spiffe://test/admin1", []byte("sig1"), domain.ApprovalTypeTenantAdmin, d.ID())
		_ = d.AddApproval(*approval1)

		approval2, _ := domain.NewApproval("Org1b", "spiffe://test/admin1b", []byte("sig1b"), domain.ApprovalTypeTenantAdmin, d.ID())
		if err := d.AddApproval(*approval2); err == nil {
			t.Error("expected error for duplicate approval type")
		}
	})

	t.Run("commit without both approvals rejected", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		_ = d.TransitionToScanning()
		_ = d.TransitionToPendingApproval()

		if err := d.Commit("spiffe://test/committer", "10"); err == nil {
			t.Error("expected error committing without approvals")
		}
	})
}

func TestEmergencyHalt(t *testing.T) {
	checksum := sha256.Sum256([]byte("pkg"))

	tests := []struct {
		name       string
		setup      func(*domain.DeploymentRecord)
		wantErr    bool
		wantStatus domain.DeploymentStatus
	}{
		{
			name:       "halt from submitted",
			setup:      func(d *domain.DeploymentRecord) {},
			wantErr:    false,
			wantStatus: domain.DeploymentStatusHalted,
		},
		{
			name: "halt from committed",
			setup: func(d *domain.DeploymentRecord) {
				d.SetID("dep-halt-1")
				_ = d.TransitionToScanning()
				_ = d.TransitionToPendingApproval()
				a1, _ := domain.NewApproval("Org1", "spiffe://a", []byte("s1"), domain.ApprovalTypeTenantAdmin, d.ID())
				a2, _ := domain.NewApproval("Org2", "spiffe://b", []byte("s2"), domain.ApprovalTypeSecurityOfficer, d.ID())
				_ = d.AddApproval(*a1)
				_ = d.AddApproval(*a2)
				_ = d.Commit("spiffe://c", "10")
			},
			wantErr:    false,
			wantStatus: domain.DeploymentStatusHalted,
		},
		{
			name: "halt already halted",
			setup: func(d *domain.DeploymentRecord) {
				_ = d.EmergencyHalt()
			},
			wantErr:    true,
			wantStatus: domain.DeploymentStatusHalted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
			tt.setup(d)
			err := d.EmergencyHalt()
			if (err != nil) != tt.wantErr {
				t.Fatalf("EmergencyHalt() error = %v, wantErr %v", err, tt.wantErr)
			}
			if d.Status() != tt.wantStatus {
				t.Errorf("expected status %s, got %s", tt.wantStatus, d.Status())
			}
		})
	}
}

func TestEmergencyResume(t *testing.T) {
	checksum := sha256.Sum256([]byte("pkg"))

	t.Run("resume from halted", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		_ = d.EmergencyHalt()
		if err := d.EmergencyResume(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Status() != domain.DeploymentStatusPendingApproval {
			t.Errorf("expected PENDING_APPROVAL, got %s", d.Status())
		}
	})

	t.Run("resume from non-halted fails", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		if err := d.EmergencyResume(); err == nil {
			t.Error("expected error resuming non-halted deployment")
		}
	})
}

func TestRollback(t *testing.T) {
	checksum := sha256.Sum256([]byte("pkg"))

	t.Run("rollback committed deployment", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		d.SetID("dep-rollback-1")
		_ = d.TransitionToScanning()
		_ = d.TransitionToPendingApproval()
		a1, _ := domain.NewApproval("Org1", "spiffe://a", []byte("s1"), domain.ApprovalTypeTenantAdmin, d.ID())
		a2, _ := domain.NewApproval("Org2", "spiffe://b", []byte("s2"), domain.ApprovalTypeSecurityOfficer, d.ID())
		_ = d.AddApproval(*a1)
		_ = d.AddApproval(*a2)
		_ = d.Commit("spiffe://c", "10")

		if err := d.Rollback("0.9", "mychannel"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if d.Status() != domain.DeploymentStatusRollingBack {
			t.Errorf("expected ROLLING_BACK, got %s", d.Status())
		}
	})

	t.Run("rollback channel mismatch", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		d.SetID("dep-rollback-2")
		_ = d.TransitionToScanning()
		_ = d.TransitionToPendingApproval()
		a1, _ := domain.NewApproval("Org1", "spiffe://a", []byte("s1"), domain.ApprovalTypeTenantAdmin, d.ID())
		a2, _ := domain.NewApproval("Org2", "spiffe://b", []byte("s2"), domain.ApprovalTypeSecurityOfficer, d.ID())
		_ = d.AddApproval(*a1)
		_ = d.AddApproval(*a2)
		_ = d.Commit("spiffe://c", "10")

		if err := d.Rollback("0.9", "otherchannel"); err == nil {
			t.Error("expected error for channel mismatch")
		}
	})

	t.Run("rollback same version", func(t *testing.T) {
		d, _ := domain.NewDeploymentRecord("mycc", "1.0", "1", "tenant-1", "mychannel", "pkg-1", checksum[:])
		d.SetID("dep-rollback-3")
		_ = d.TransitionToScanning()
		_ = d.TransitionToPendingApproval()
		a1, _ := domain.NewApproval("Org1", "spiffe://a", []byte("s1"), domain.ApprovalTypeTenantAdmin, d.ID())
		a2, _ := domain.NewApproval("Org2", "spiffe://b", []byte("s2"), domain.ApprovalTypeSecurityOfficer, d.ID())
		_ = d.AddApproval(*a1)
		_ = d.AddApproval(*a2)
		_ = d.Commit("spiffe://c", "10")

		if err := d.Rollback("1.0", "mychannel"); err == nil {
			t.Error("expected error for same version rollback")
		}
	})
}

func TestApprovalFourEyes(t *testing.T) {
	tests := []struct {
		name    string
		org     string
		spiffe  string
		sig     []byte
		appType domain.ApprovalType
		depID   string
		wantErr bool
	}{
		{
			name:    "valid approval",
			org:     "Org1",
			spiffe:  "spiffe://test/admin",
			sig:     []byte("signature"),
			appType: domain.ApprovalTypeTenantAdmin,
			depID:   "dep-1",
			wantErr: false,
		},
		{
			name:    "empty organization",
			org:     "",
			spiffe:  "spiffe://test/admin",
			sig:     []byte("signature"),
			appType: domain.ApprovalTypeTenantAdmin,
			depID:   "dep-1",
			wantErr: true,
		},
		{
			name:    "empty spiffe_id",
			org:     "Org1",
			spiffe:  "",
			sig:     []byte("signature"),
			appType: domain.ApprovalTypeTenantAdmin,
			depID:   "dep-1",
			wantErr: true,
		},
		{
			name:    "empty signature",
			org:     "Org1",
			spiffe:  "spiffe://test/admin",
			sig:     nil,
			appType: domain.ApprovalTypeTenantAdmin,
			depID:   "dep-1",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := domain.NewApproval(tt.org, tt.spiffe, tt.sig, tt.appType, tt.depID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewApproval() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
