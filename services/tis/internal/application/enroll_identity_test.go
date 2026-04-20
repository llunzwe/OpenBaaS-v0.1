package application_test

import (
	"context"
	"testing"

	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/tis/internal/application"
	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

func TestEnrollIdentityHandler(t *testing.T) {
	ctx := context.Background()
	tenantRepo := mock.NewTenantRepository()
	identityRepo := mock.NewIdentityRepository()
	cryptoAuth := mock.NewCryptographicAuthority()
	auditLog := mock.NewAuditLogger()
	publisher := mock.NewEventPublisher()

	idempotency := mock.NewIdempotencyStore()
	handler := application.NewEnrollIdentityHandler(tenantRepo, identityRepo, cryptoAuth, auditLog, publisher, idempotency)

	// Seed an active tenant
	mspID, _ := domain.NewMSPIdentifier("TestCorpMSP")
	activeTenant, _ := domain.NewTenant("Test Corp", "enterprise", "admin@test.com", mspID)
	activeTenant.SetID("tenant-abc-123")
	_ = activeTenant.Activate("spiffe://baas.zw/admin/a", "spiffe://baas.zw/admin/b")
	_ = tenantRepo.Save(ctx, activeTenant)

	t.Run("successful enrollment", func(t *testing.T) {
		cmd := application.EnrollIdentityCommand{
			TenantID:      activeTenant.ID(),
			EnrollmentID:  "alice@test.com",
			IdentityType:  domain.IdentityTypeUser,
			Role:          "admin",
			CSR:           generateTestCSR(t),
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		}

		identity, err := handler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if identity.ID() == "" {
			t.Error("expected identity to have an ID")
		}
		if identity.Status() != domain.IdentityStatusActive {
			t.Errorf("expected status ACTIVE, got %s", identity.Status())
		}
		if identity.CertificateSerial() == "" {
			t.Error("expected certificate serial to be set")
		}
		if identity.CertificatePEM() == "" {
			t.Error("expected certificate PEM to be set")
		}
	})

	t.Run("inactive tenant rejected", func(t *testing.T) {
		// Create a pending tenant
		pendingMSP, _ := domain.NewMSPIdentifier("PendingCorpMSP")
		pendingTenant, _ := domain.NewTenant("Pending Corp", "standard", "admin@pending.com", pendingMSP)
		pendingTenant.SetID("tenant-pending-123")
		_ = tenantRepo.Save(ctx, pendingTenant)

		cmd := application.EnrollIdentityCommand{
			TenantID:      pendingTenant.ID(),
			EnrollmentID:  "bob@pending.com",
			IdentityType:  domain.IdentityTypeUser,
			Role:          "user",
			CSR:           generateTestCSR(t),
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		}

		_, err := handler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error for inactive tenant")
		}
		if !contains(err.Error(), "not active") {
			t.Errorf("expected 'not active' error, got: %v", err)
		}
	})

	t.Run("nonexistent tenant rejected", func(t *testing.T) {
		cmd := application.EnrollIdentityCommand{
			TenantID:      "nonexistent-tenant",
			EnrollmentID:  "charlie@nowhere.com",
			IdentityType:  domain.IdentityTypeUser,
			Role:          "user",
			CSR:           generateTestCSR(t),
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		}

		_, err := handler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error for nonexistent tenant")
		}
		if !contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})

	t.Run("invalid enrollment ID rejected", func(t *testing.T) {
		cmd := application.EnrollIdentityCommand{
			TenantID:      activeTenant.ID(),
			EnrollmentID:  "bad!id",
			IdentityType:  domain.IdentityTypeUser,
			Role:          "user",
			CSR:           generateTestCSR(t),
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		}

		_, err := handler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error for invalid enrollment ID")
		}
	})
}
