package domain_test

import (
	"testing"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

func TestNewTenant(t *testing.T) {
	mspID, _ := domain.NewMSPIdentifier("AcmeMSP")

	tests := []struct {
		name      string
		legalName string
		tier      string
		adminEmail string
		mspID     domain.MSPIdentifier
		wantErr   bool
	}{
		{
			name:      "valid tenant",
			legalName: "Acme Corp",
			tier:      "enterprise",
			adminEmail: "admin@acme.com",
			mspID:     mspID,
			wantErr:   false,
		},
		{
			name:      "empty legal name",
			legalName: "",
			tier:      "enterprise",
			adminEmail: "admin@acme.com",
			mspID:     mspID,
			wantErr:   true,
		},
		{
			name:      "empty admin email",
			legalName: "Acme Corp",
			tier:      "enterprise",
			adminEmail: "",
			mspID:     mspID,
			wantErr:   true,
		},
		{
			name:      "empty tier",
			legalName: "Acme Corp",
			tier:      "",
			adminEmail: "admin@acme.com",
			mspID:     mspID,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tenant, err := domain.NewTenant(tt.legalName, tt.tier, tt.adminEmail, tt.mspID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewTenant() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if tenant.Status() != domain.TenantStatusPending {
				t.Errorf("expected status PENDING, got %s", tenant.Status())
			}
			if tenant.MSPID() != tt.mspID {
				t.Errorf("expected MSPID %s, got %s", tt.mspID, tenant.MSPID())
			}
			if tenant.LegalName() != tt.legalName {
				t.Errorf("expected legal name %s, got %s", tt.legalName, tenant.LegalName())
			}
		})
	}
}

func TestTenantActivate(t *testing.T) {
	mspID, _ := domain.NewMSPIdentifier("AcmeMSP")

	tests := []struct {
		name         string
		admin1       string
		admin2       string
		wantErr      bool
		errContains  string
		expectedStatus domain.TenantStatus
	}{
		{
			name:         "valid activation with two distinct admins",
			admin1:       "spiffe://baas.zw/admin/alice",
			admin2:       "spiffe://baas.zw/admin/bob",
			wantErr:      false,
			expectedStatus: domain.TenantStatusActive,
		},
		{
			name:        "same admin twice",
			admin1:      "spiffe://baas.zw/admin/alice",
			admin2:      "spiffe://baas.zw/admin/alice",
			wantErr:     true,
			errContains: "four-eyes",
		},
		{
			name:        "empty admin1",
			admin1:      "",
			admin2:      "spiffe://baas.zw/admin/bob",
			wantErr:     true,
			errContains: "both administrator",
		},
		{
			name:        "empty admin2",
			admin1:      "spiffe://baas.zw/admin/alice",
			admin2:      "",
			wantErr:     true,
			errContains: "both administrator",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Fresh tenant for each test since activation mutates state
			freshTenant, _ := domain.NewTenant("Acme Corp", "enterprise", "admin@acme.com", mspID)
			err := freshTenant.Activate(tt.admin1, tt.admin2)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Activate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("expected error to contain %q, got %q", tt.errContains, err.Error())
				}
			}
			if !tt.wantErr && freshTenant.Status() != tt.expectedStatus {
				t.Errorf("expected status %s, got %s", tt.expectedStatus, freshTenant.Status())
			}
		})
	}
}

func TestTenantActivateOnlyFromPending(t *testing.T) {
	mspID, _ := domain.NewMSPIdentifier("AcmeMSP")
	tenant, _ := domain.NewTenant("Acme Corp", "enterprise", "admin@acme.com", mspID)
	_ = tenant.Activate("spiffe://baas.zw/admin/alice", "spiffe://baas.zw/admin/bob")

	// Try to activate again
	err := tenant.Activate("spiffe://baas.zw/admin/charlie", "spiffe://baas.zw/admin/dave")
	if err == nil {
		t.Fatal("expected error activating already active tenant")
	}
	if !contains(err.Error(), "must be PENDING") {
		t.Errorf("expected 'must be PENDING' error, got %q", err.Error())
	}
}

func TestTenantStatusTransitions(t *testing.T) {
	mspID, _ := domain.NewMSPIdentifier("AcmeMSP")
	
	t.Run("suspend active tenant", func(t *testing.T) {
		tenant, _ := domain.NewTenant("Acme", "standard", "admin@acme.com", mspID)
		_ = tenant.Activate("spiffe://baas.zw/admin/a", "spiffe://baas.zw/admin/b")
		err := tenant.Suspend("payment overdue")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tenant.Status() != domain.TenantStatusSuspended {
			t.Errorf("expected SUSPENDED, got %s", tenant.Status())
		}
	})

	t.Run("suspend requires reason", func(t *testing.T) {
		tenant, _ := domain.NewTenant("Acme", "standard", "admin@acme.com", mspID)
		_ = tenant.Activate("spiffe://baas.zw/admin/a", "spiffe://baas.zw/admin/b")
		err := tenant.Suspend("")
		if err == nil {
			t.Fatal("expected error for empty reason")
		}
	})

	t.Run("terminate active tenant", func(t *testing.T) {
		tenant, _ := domain.NewTenant("Acme", "standard", "admin@acme.com", mspID)
		_ = tenant.Activate("spiffe://baas.zw/admin/a", "spiffe://baas.zw/admin/b")
		err := tenant.Terminate()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tenant.Status() != domain.TenantStatusTerminated {
			t.Errorf("expected TERMINATED, got %s", tenant.Status())
		}
	})

	t.Run("terminate suspended tenant", func(t *testing.T) {
		tenant, _ := domain.NewTenant("Acme", "standard", "admin@acme.com", mspID)
		_ = tenant.Activate("spiffe://baas.zw/admin/a", "spiffe://baas.zw/admin/b")
		_ = tenant.Suspend("violation")
		err := tenant.Terminate()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tenant.Status() != domain.TenantStatusTerminated {
			t.Errorf("expected TERMINATED, got %s", tenant.Status())
		}
	})

	t.Run("cannot terminate pending tenant", func(t *testing.T) {
		tenant, _ := domain.NewTenant("Acme", "standard", "admin@acme.com", mspID)
		err := tenant.Terminate()
		if err == nil {
			t.Fatal("expected error terminating pending tenant")
		}
	})
}

func TestTenantCanEnrollIdentity(t *testing.T) {
	mspID, _ := domain.NewMSPIdentifier("AcmeMSP")
	
	t.Run("pending tenant cannot enroll", func(t *testing.T) {
		tenant, _ := domain.NewTenant("Acme", "standard", "admin@acme.com", mspID)
		if tenant.CanEnrollIdentity() {
			t.Error("pending tenant should not allow enrollment")
		}
	})

	t.Run("active tenant can enroll", func(t *testing.T) {
		tenant, _ := domain.NewTenant("Acme", "standard", "admin@acme.com", mspID)
		_ = tenant.Activate("spiffe://baas.zw/admin/a", "spiffe://baas.zw/admin/b")
		if !tenant.CanEnrollIdentity() {
			t.Error("active tenant should allow enrollment")
		}
	})
}

func TestTenantCertificates(t *testing.T) {
	mspID, _ := domain.NewMSPIdentifier("AcmeMSP")
	tenant, _ := domain.NewTenant("Acme", "standard", "admin@acme.com", mspID)

	rootCert := "-----BEGIN CERTIFICATE-----\nROOT\n-----END CERTIFICATE-----"
	intermediateCert := "-----BEGIN CERTIFICATE-----\nINTERMEDIATE\n-----END CERTIFICATE-----"

	tenant.SetCertificates(rootCert, intermediateCert)

	if tenant.RootCert() != rootCert {
		t.Errorf("root cert mismatch")
	}
	if tenant.IntermediateCert() != intermediateCert {
		t.Errorf("intermediate cert mismatch")
	}
}

func TestNewMSPIdentifier(t *testing.T) {
	tests := []struct {
		name    string
		mspID   string
		wantErr bool
	}{
		{"valid", "AcmeMSP", false},
		{"valid with numbers", "Org2MSP", false},
		{"empty", "", true},
		{"lowercase start", "acmeMSP", true},
		{"missing suffix", "Acme", true},
		{"too long", string(make([]byte, 65)), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := domain.NewMSPIdentifier(tt.mspID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewMSPIdentifier(%q) error = %v, wantErr %v", tt.mspID, err, tt.wantErr)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr))
}

func containsAt(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
