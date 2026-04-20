package postgresql_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/postgresql"
	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

func cleanupIdentities(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.Exec("TRUNCATE TABLE tis.identities CASCADE")
	if err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}
}

func TestIdentityRepository_SaveAndFind(t *testing.T) {
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("set INTEGRATION=1 to run PostgreSQL integration tests")
	}

	ctx := context.Background()
	db := getTestDB(t)
	defer db.Close()
	cleanupIdentities(t, db)
	cleanupTenants(t, db)

	// Create a tenant first (identities need a valid tenant_id UUID)
	tenantRepo := postgresql.NewTenantRepository(db)
	mspID, _ := domain.NewMSPIdentifier("TestIdentityMSP")
	tenant, _ := domain.NewTenant("Identity Test", "standard", "admin@test.com", mspID)
	_ = tenantRepo.Save(ctx, tenant)

	repo := postgresql.NewIdentityRepository(db)

	identity, _ := domain.NewIdentity(tenant.ID(), "test-alice@example.com", domain.IdentityTypeUser, "admin")
	identity.SetCertificate("serial-abc", "cert-pem-data")

	t.Run("save identity", func(t *testing.T) {
		err := repo.Save(ctx, identity)
		if err != nil {
			t.Fatalf("save failed: %v", err)
		}
		if identity.ID() == "" {
			t.Fatal("expected identity to have ID after save")
		}
	})

	t.Run("find by ID", func(t *testing.T) {
		found, err := repo.FindByID(ctx, identity.ID())
		if err != nil {
			t.Fatalf("find by ID failed: %v", err)
		}
		if found.ID() != identity.ID() {
			t.Errorf("ID mismatch")
		}
		if found.TenantID() != identity.TenantID() {
			t.Errorf("TenantID mismatch")
		}
		if found.EnrollmentID() != identity.EnrollmentID() {
			t.Errorf("EnrollmentID mismatch")
		}
		if found.Status() != identity.Status() {
			t.Errorf("Status mismatch: expected %s, got %s", identity.Status(), found.Status())
		}
		if found.CertificateSerial() != identity.CertificateSerial() {
			t.Errorf("CertificateSerial mismatch")
		}
	})

	t.Run("find by serial number", func(t *testing.T) {
		found, err := repo.FindBySerialNumber(ctx, identity.CertificateSerial())
		if err != nil {
			t.Fatalf("find by serial failed: %v", err)
		}
		if found.ID() != identity.ID() {
			t.Errorf("ID mismatch")
		}
	})

	t.Run("find by enrollment ID", func(t *testing.T) {
		found, err := repo.FindByEnrollmentID(ctx, identity.TenantID(), identity.EnrollmentID())
		if err != nil {
			t.Fatalf("find by enrollment failed: %v", err)
		}
		if found.ID() != identity.ID() {
			t.Errorf("ID mismatch")
		}
	})

	t.Run("find nonexistent", func(t *testing.T) {
		_, err := repo.FindByID(ctx, "00000000-0000-0000-0000-000000000000")
		if err == nil {
			t.Fatal("expected error for nonexistent identity")
		}
	})
}

func TestIdentityRepository_ListByTenant(t *testing.T) {
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("set INTEGRATION=1 to run PostgreSQL integration tests")
	}

	ctx := context.Background()
	db := getTestDB(t)
	defer db.Close()
	cleanupIdentities(t, db)
	cleanupTenants(t, db)

	// Create a tenant first
	tenantRepo := postgresql.NewTenantRepository(db)
	mspID, _ := domain.NewMSPIdentifier("TestListMSP")
	tenant, _ := domain.NewTenant("List Test", "standard", "admin@list.com", mspID)
	_ = tenantRepo.Save(ctx, tenant)

	repo := postgresql.NewIdentityRepository(db)
	tenantID := tenant.ID()

	// Create two identities
	id1, _ := domain.NewIdentity(tenantID, "test-user1@example.com", domain.IdentityTypeUser, "admin")
	id1.SetCertificate("serial-1", "cert-1")
	_ = repo.Save(ctx, id1)

	id2, _ := domain.NewIdentity(tenantID, "test-user2@example.com", domain.IdentityTypePeer, "peer")
	id2.SetCertificate("serial-2", "cert-2")
	_ = repo.Save(ctx, id2)

	t.Run("list all", func(t *testing.T) {
		identities, err := repo.ListByTenant(ctx, tenantID, nil)
		if err != nil {
			t.Fatalf("list failed: %v", err)
		}
		if len(identities) != 2 {
			t.Errorf("expected 2 identities, got %d", len(identities))
		}
	})

	t.Run("list by status", func(t *testing.T) {
		active := domain.IdentityStatusActive
		identities, err := repo.ListByTenant(ctx, tenantID, &active)
		if err != nil {
			t.Fatalf("list failed: %v", err)
		}
		if len(identities) != 2 {
			t.Errorf("expected 2 active identities, got %d", len(identities))
		}
	})

	t.Run("list by enrolling status", func(t *testing.T) {
		enrolling := domain.IdentityStatusEnrolling
		identities, err := repo.ListByTenant(ctx, tenantID, &enrolling)
		if err != nil {
			t.Fatalf("list failed: %v", err)
		}
		if len(identities) != 0 {
			t.Errorf("expected 0 enrolling identities, got %d", len(identities))
		}
	})
}
