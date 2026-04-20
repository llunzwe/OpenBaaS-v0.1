package application_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"testing"

	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/tis/internal/application"
)

func TestCreateTenantHandler(t *testing.T) {
	ctx := context.Background()
	repo := mock.NewTenantRepository()
	cryptoAuth := mock.NewCryptographicAuthority()
	auditLog := mock.NewAuditLogger()
	publisher := mock.NewEventPublisher()

	idempotency := mock.NewIdempotencyStore()
	handler := application.NewCreateTenantHandler(repo, cryptoAuth, auditLog, publisher, idempotency)

	t.Run("successful tenant creation", func(t *testing.T) {
		cmd := application.CreateTenantCommand{
			LegalName:      "Acme Corporation",
			Tier:           "enterprise",
			AdminEmail:     "admin@acme.com",
			Admin1SPIFFEID: "spiffe://baas.zw/admin/alice",
			Admin2SPIFFEID: "spiffe://baas.zw/admin/bob",
			CorrelationID:  "corr-123",
		}

		// Pre-create a mock tenant in the repo with matching MSP ID so ExistsByMSPID returns true
		// Actually we want it to NOT exist. The mock starts empty.
		tenant, err := handler.Handle(ctx, cmd)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if tenant.ID() == "" {
			t.Error("expected tenant to have an ID after creation")
		}
		if tenant.Status() != "ACTIVE" {
			t.Errorf("expected status ACTIVE, got %s", tenant.Status())
		}
		if tenant.RootCert() == "" {
			t.Error("expected root certificate to be set")
		}
		if tenant.IntermediateCert() == "" {
			t.Error("expected intermediate certificate to be set")
		}
		if len(auditLog.Events) != 1 {
			t.Errorf("expected 1 audit event, got %d", len(auditLog.Events))
		}
	})

	t.Run("duplicate MSP ID rejected", func(t *testing.T) {
		// Override MSP ID generation to be deterministic for this test
		originalFn := application.GenerateMSPIDFn
		application.GenerateMSPIDFn = func(legalName string) string {
			return "DuplicateMSP"
		}
		defer func() { application.GenerateMSPIDFn = originalFn }()

		// First creation should succeed
		cmd1 := application.CreateTenantCommand{
			LegalName:      "Test Corp",
			Tier:           "enterprise",
			AdminEmail:     "admin@test.com",
			Admin1SPIFFEID: "spiffe://baas.zw/admin/alice",
			Admin2SPIFFEID: "spiffe://baas.zw/admin/bob",
			CorrelationID:  "corr-dup-1",
		}
		_, err := handler.Handle(ctx, cmd1)
		if err != nil {
			t.Fatalf("unexpected error on first creation: %v", err)
		}

		// Second creation with same MSP ID should fail
		cmd2 := application.CreateTenantCommand{
			LegalName:      "Another Corp",
			Tier:           "standard",
			AdminEmail:     "admin@another.com",
			Admin1SPIFFEID: "spiffe://baas.zw/admin/charlie",
			Admin2SPIFFEID: "spiffe://baas.zw/admin/dave",
			CorrelationID:  "corr-dup-2",
		}
		_, err = handler.Handle(ctx, cmd2)
		if err == nil {
			t.Fatal("expected error for duplicate MSP ID")
		}
		if !contains(err.Error(), "already exists") {
			t.Errorf("expected 'already exists' error, got: %v", err)
		}
	})

	t.Run("four-eyes violation rejected", func(t *testing.T) {
		cmd := application.CreateTenantCommand{
			LegalName:      "Beta Corp",
			Tier:           "standard",
			AdminEmail:     "admin@beta.com",
			Admin1SPIFFEID: "spiffe://baas.zw/admin/same",
			Admin2SPIFFEID: "spiffe://baas.zw/admin/same",
			CorrelationID:  "corr-789",
		}

		_, err := handler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error for same admin")
		}
		if !contains(err.Error(), "four-eyes") {
			t.Errorf("expected 'four-eyes' error, got: %v", err)
		}
	})

	t.Run("missing admin2 rejected", func(t *testing.T) {
		cmd := application.CreateTenantCommand{
			LegalName:      "Gamma Corp",
			Tier:           "standard",
			AdminEmail:     "admin@gamma.com",
			Admin1SPIFFEID: "spiffe://baas.zw/admin/alice",
			Admin2SPIFFEID: "",
			CorrelationID:  "corr-abc",
		}

		_, err := handler.Handle(ctx, cmd)
		if err == nil {
			t.Fatal("expected error for missing admin2")
		}
	})
}

func generateTestCSR(t *testing.T) []byte {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatalf("generate test CSR key: %v", err)
	}
	template := &x509.CertificateRequest{
		Subject: pkix.Name{
			CommonName: "test-user",
		},
	}
	csrDER, err := x509.CreateCertificateRequest(rand.Reader, template, priv)
	if err != nil {
		t.Fatalf("create test CSR: %v", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: csrDER})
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
