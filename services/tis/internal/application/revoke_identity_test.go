package application_test

import (
	"context"
	"testing"

	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/tis/internal/application"
	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

func TestRevokeIdentityHandler(t *testing.T) {
	ctx := context.Background()
	identityRepo := mock.NewIdentityRepository()
	cryptoAuth := mock.NewCryptographicAuthority()
	auditLog := mock.NewAuditLogger()
	publisher := mock.NewEventPublisher()

	handler := application.NewRevokeIdentityHandler(identityRepo, cryptoAuth, auditLog, publisher)

	// Seed an active identity
	activeIdentity, _ := domain.NewIdentity("tenant-abc-123", "alice@test.com", domain.IdentityTypeUser, "admin")
	activeIdentity.SetID("identity-abc-123")
	activeIdentity.SetCertificate("serial-123", "-----BEGIN CERTIFICATE-----\nMOCK\n-----END CERTIFICATE-----")
	_ = identityRepo.Save(ctx, activeIdentity)

	t.Run("successful revocation", func(t *testing.T) {
		cmd := application.RevokeIdentityCommand{
			IdentityID:    activeIdentity.ID(),
			Reason:        "key compromise",
			CaseNumber:    "CASE-2024-001",
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		}

		err := handler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify identity is revoked
		revoked, _ := identityRepo.FindByID(ctx, activeIdentity.ID())
		if revoked.Status() != domain.IdentityStatusRevoked {
			t.Errorf("expected REVOKED status, got %s", revoked.Status())
		}
	})

	t.Run("double revocation rejected", func(t *testing.T) {
		// activeIdentity is already revoked from previous test - need a fresh one
		freshIdentity, _ := domain.NewIdentity("tenant-abc-123", "bob@test.com", domain.IdentityTypeUser, "admin")
		freshIdentity.SetID("identity-fresh-123")
		freshIdentity.SetCertificate("serial-456", "-----BEGIN CERTIFICATE-----\nMOCK2\n-----END CERTIFICATE-----")
		_ = identityRepo.Save(ctx, freshIdentity)

		// First revocation
		_ = handler.Handle(ctx, application.RevokeIdentityCommand{
			IdentityID:    freshIdentity.ID(),
			Reason:        "key compromise",
			CaseNumber:    "CASE-2024-002",
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		})

		// Second revocation should fail
		err := handler.Handle(ctx, application.RevokeIdentityCommand{
			IdentityID:    freshIdentity.ID(),
			Reason:        "affiliation changed",
			CaseNumber:    "CASE-2024-003",
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		})
		if err == nil {
			t.Fatal("expected error for double revocation")
		}
	})

	t.Run("missing reason rejected", func(t *testing.T) {
		freshIdentity, _ := domain.NewIdentity("tenant-abc-123", "charlie@test.com", domain.IdentityTypeUser, "admin")
		freshIdentity.SetID("identity-charlie-123")
		freshIdentity.SetCertificate("serial-789", "-----BEGIN CERTIFICATE-----\nMOCK3\n-----END CERTIFICATE-----")
		_ = identityRepo.Save(ctx, freshIdentity)

		err := handler.Handle(ctx, application.RevokeIdentityCommand{
			IdentityID:    freshIdentity.ID(),
			Reason:        "",
			CaseNumber:    "CASE-2024-004",
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		})
		if err == nil {
			t.Fatal("expected error for missing reason")
		}
	})

	t.Run("nonexistent identity rejected", func(t *testing.T) {
		err := handler.Handle(ctx, application.RevokeIdentityCommand{
			IdentityID:    "nonexistent-id",
			Reason:        "key compromise",
			CaseNumber:    "CASE-2024-005",
			ActorSPIFFEID: "spiffe://baas.zw/admin/alice",
		})
		if err == nil {
			t.Fatal("expected error for nonexistent identity")
		}
		if !contains(err.Error(), "not found") {
			t.Errorf("expected 'not found' error, got: %v", err)
		}
	})
}
