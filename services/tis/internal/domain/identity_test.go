package domain_test

import (
	"testing"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

func TestNewIdentity(t *testing.T) {
	tests := []struct {
		name         string
		tenantID     string
		enrollmentID string
		identityType domain.IdentityType
		role         string
		wantErr      bool
	}{
		{
			name:         "valid identity",
			tenantID:     "tenant-123",
			enrollmentID: "alice@acme.com",
			identityType: domain.IdentityTypeUser,
			role:         "admin",
			wantErr:      false,
		},
		{
			name:         "empty tenant id",
			tenantID:     "",
			enrollmentID: "alice@acme.com",
			identityType: domain.IdentityTypeUser,
			role:         "admin",
			wantErr:      true,
		},
		{
			name:         "empty enrollment id",
			tenantID:     "tenant-123",
			enrollmentID: "",
			identityType: domain.IdentityTypeUser,
			role:         "admin",
			wantErr:      true,
		},
		{
			name:         "empty role",
			tenantID:     "tenant-123",
			enrollmentID: "alice@acme.com",
			identityType: domain.IdentityTypeUser,
			role:         "",
			wantErr:      true,
		},
		{
			name:         "invalid enrollment id chars",
			tenantID:     "tenant-123",
			enrollmentID: "alice!@#$%",
			identityType: domain.IdentityTypeUser,
			role:         "admin",
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			identity, err := domain.NewIdentity(tt.tenantID, tt.enrollmentID, tt.identityType, tt.role)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewIdentity() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if identity.Status() != domain.IdentityStatusEnrolling {
				t.Errorf("expected status ENROLLING, got %s", identity.Status())
			}
			if identity.TenantID() != tt.tenantID {
				t.Errorf("expected tenantID %s, got %s", tt.tenantID, identity.TenantID())
			}
			if identity.Type() != tt.identityType {
				t.Errorf("expected type %s, got %s", tt.identityType, identity.Type())
			}
		})
	}
}

func TestIdentityCertificateAssignment(t *testing.T) {
	identity, _ := domain.NewIdentity("tenant-123", "alice@acme.com", domain.IdentityTypeUser, "admin")

	serial := "abc123"
	pem := "-----BEGIN CERTIFICATE-----\nCERT\n-----END CERTIFICATE-----"

	identity.SetCertificate(serial, pem)

	if identity.Status() != domain.IdentityStatusActive {
		t.Errorf("expected status ACTIVE after certificate assignment, got %s", identity.Status())
	}
	if identity.CertificateSerial() != serial {
		t.Errorf("expected serial %s, got %s", serial, identity.CertificateSerial())
	}
	if identity.CertificatePEM() != pem {
		t.Errorf("expected PEM %s, got %s", pem, identity.CertificatePEM())
	}
}

func TestIdentityRevoke(t *testing.T) {
	t.Run("revoke active identity", func(t *testing.T) {
		identity, _ := domain.NewIdentity("tenant-123", "alice@acme.com", domain.IdentityTypeUser, "admin")
		identity.SetCertificate("serial-1", "pem-data")

		err := identity.Revoke("key compromise", "CASE-2024-001")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if identity.Status() != domain.IdentityStatusRevoked {
			t.Errorf("expected REVOKED, got %s", identity.Status())
		}
	})

	t.Run("revoke requires reason", func(t *testing.T) {
		identity, _ := domain.NewIdentity("tenant-123", "alice@acme.com", domain.IdentityTypeUser, "admin")
		identity.SetCertificate("serial-1", "pem-data")

		err := identity.Revoke("", "CASE-2024-001")
		if err == nil {
			t.Fatal("expected error for empty reason")
		}
	})

	t.Run("double revoke fails", func(t *testing.T) {
		identity, _ := domain.NewIdentity("tenant-123", "alice@acme.com", domain.IdentityTypeUser, "admin")
		identity.SetCertificate("serial-1", "pem-data")
		_ = identity.Revoke("key compromise", "CASE-2024-001")

		err := identity.Revoke("affiliation changed", "CASE-2024-002")
		if err == nil {
			t.Fatal("expected error on double revoke")
		}
	})
}

func TestIdentityIsValid(t *testing.T) {
	t.Run("enrolling is not valid", func(t *testing.T) {
		identity, _ := domain.NewIdentity("tenant-123", "alice@acme.com", domain.IdentityTypeUser, "admin")
		if identity.IsValid() {
			t.Error("enrolling identity should not be valid")
		}
	})

	t.Run("active is valid", func(t *testing.T) {
		identity, _ := domain.NewIdentity("tenant-123", "alice@acme.com", domain.IdentityTypeUser, "admin")
		identity.SetCertificate("serial-1", "pem-data")
		if !identity.IsValid() {
			t.Error("active identity should be valid")
		}
	})

	t.Run("revoked is not valid", func(t *testing.T) {
		identity, _ := domain.NewIdentity("tenant-123", "alice@acme.com", domain.IdentityTypeUser, "admin")
		identity.SetCertificate("serial-1", "pem-data")
		_ = identity.Revoke("key compromise", "CASE-2024-001")
		if identity.IsValid() {
			t.Error("revoked identity should not be valid")
		}
	})
}

func TestIdentityTypes(t *testing.T) {
	types := []domain.IdentityType{
		domain.IdentityTypeClient,
		domain.IdentityTypePeer,
		domain.IdentityTypeOrderer,
		domain.IdentityTypeAdmin,
		domain.IdentityTypeUser,
		domain.IdentityTypeService,
	}

	for _, it := range types {
		identity, err := domain.NewIdentity("tenant-123", "test@example.com", it, "role")
		if err != nil {
			t.Fatalf("failed to create identity with type %s: %v", it, err)
		}
		if identity.Type() != it {
			t.Errorf("expected type %s, got %s", it, identity.Type())
		}
	}
}
