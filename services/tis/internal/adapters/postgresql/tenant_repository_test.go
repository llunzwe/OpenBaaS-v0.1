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

func getTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://dev:dev@localhost:5434/baas?sslmode=disable"
	}
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("failed to ping database: %v", err)
	}
	return db
}

func cleanupTenants(t *testing.T, db *sql.DB) {
	t.Helper()
	_, err := db.Exec("TRUNCATE TABLE tis.tenants CASCADE")
	if err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}
}

func TestTenantRepository_SaveAndFind(t *testing.T) {
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("set INTEGRATION=1 to run PostgreSQL integration tests")
	}

	ctx := context.Background()
	db := getTestDB(t)
	defer db.Close()
	cleanupTenants(t, db)

	repo := postgresql.NewTenantRepository(db)

	mspID, _ := domain.NewMSPIdentifier("TestCorpMSP")
	tenant, _ := domain.NewTenant("Test Corp", "enterprise", "admin@test.com", mspID)
	tenant.SetCertificates("root-cert-pem", "intermediate-cert-pem")

	t.Run("save tenant", func(t *testing.T) {
		err := repo.Save(ctx, tenant)
		if err != nil {
			t.Fatalf("save failed: %v", err)
		}
		if tenant.ID() == "" {
			t.Fatal("expected tenant to have ID after save")
		}
	})

	t.Run("find by ID", func(t *testing.T) {
		found, err := repo.FindByID(ctx, tenant.ID())
		if err != nil {
			t.Fatalf("find by ID failed: %v", err)
		}
		if found.ID() != tenant.ID() {
			t.Errorf("ID mismatch: expected %s, got %s", tenant.ID(), found.ID())
		}
		if found.MSPID() != tenant.MSPID() {
			t.Errorf("MSPID mismatch: expected %s, got %s", tenant.MSPID(), found.MSPID())
		}
		if found.LegalName() != tenant.LegalName() {
			t.Errorf("LegalName mismatch: expected %s, got %s", tenant.LegalName(), found.LegalName())
		}
		if found.Status() != tenant.Status() {
			t.Errorf("Status mismatch: expected %s, got %s", tenant.Status(), found.Status())
		}
		if found.RootCert() != tenant.RootCert() {
			t.Errorf("RootCert mismatch")
		}
		if found.IntermediateCert() != tenant.IntermediateCert() {
			t.Errorf("IntermediateCert mismatch")
		}
	})

	t.Run("find by MSPID", func(t *testing.T) {
		found, err := repo.FindByMSPID(ctx, tenant.MSPID())
		if err != nil {
			t.Fatalf("find by MSPID failed: %v", err)
		}
		if found.ID() != tenant.ID() {
			t.Errorf("ID mismatch")
		}
	})

	t.Run("exists by MSPID", func(t *testing.T) {
		exists, err := repo.ExistsByMSPID(ctx, tenant.MSPID())
		if err != nil {
			t.Fatalf("exists check failed: %v", err)
		}
		if !exists {
			t.Error("expected tenant to exist")
		}
	})

	t.Run("not exists by MSPID", func(t *testing.T) {
		otherMSP, _ := domain.NewMSPIdentifier("NonexistentMSP")
		exists, err := repo.ExistsByMSPID(ctx, otherMSP)
		if err != nil {
			t.Fatalf("exists check failed: %v", err)
		}
		if exists {
			t.Error("expected tenant to not exist")
		}
	})

	t.Run("find nonexistent", func(t *testing.T) {
		_, err := repo.FindByID(ctx, "00000000-0000-0000-0000-000000000000")
		if err == nil {
			t.Fatal("expected error for nonexistent tenant")
		}
	})
}

func TestTenantRepository_UpdateStatus(t *testing.T) {
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("set INTEGRATION=1 to run PostgreSQL integration tests")
	}

	ctx := context.Background()
	db := getTestDB(t)
	defer db.Close()
	cleanupTenants(t, db)

	repo := postgresql.NewTenantRepository(db)

	mspID, _ := domain.NewMSPIdentifier("TestStatusMSP")
	tenant, _ := domain.NewTenant("Status Test", "standard", "admin@status.com", mspID)
	_ = repo.Save(ctx, tenant)

	err := repo.UpdateStatus(ctx, tenant.ID(), domain.TenantStatusActive, "spiffe://baas.zw/admin/alice")
	if err != nil {
		t.Fatalf("update status failed: %v", err)
	}

	found, err := repo.FindByID(ctx, tenant.ID())
	if err != nil {
		t.Fatalf("find after update failed: %v", err)
	}
	if found.Status() != domain.TenantStatusActive {
		t.Errorf("expected ACTIVE, got %s", found.Status())
	}
}
