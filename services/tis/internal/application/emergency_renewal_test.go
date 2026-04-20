package application_test

import (
	"context"
	"testing"

	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/tis/internal/application"
)

func TestEmergencyRenewalHandler(t *testing.T) {
	ctx := context.Background()
	cryptoAuth := mock.NewCryptographicAuthority()
	auditLog := mock.NewAuditLogger()
	identityRepo := mock.NewIdentityRepository()

	handler := application.NewEmergencyRenewalHandler(cryptoAuth, auditLog, identityRepo)

	t.Run("successful emergency renewal", func(t *testing.T) {
		req := application.EmergencyRenewalRequest{
			CSR:   generateTestCSR(t),
			MSPID: "TestMSP",
			AuthorizingOfficers: []string{
				"officer-a",
				"officer-b",
				"officer-c",
			},
		}

		result, err := handler.EmergencyRenew(ctx, req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result.CertificatePEM) == 0 {
			t.Error("expected certificate PEM")
		}
		if result.AuditLogID == "" {
			t.Error("expected audit log ID")
		}
		if len(auditLog.Events) == 0 {
			t.Error("expected audit event")
		}
	})

	t.Run("missing csr rejected", func(t *testing.T) {
		req := application.EmergencyRenewalRequest{
			MSPID: "TestMSP",
			AuthorizingOfficers: []string{
				"officer-a",
				"officer-b",
				"officer-c",
			},
		}

		_, err := handler.EmergencyRenew(ctx, req)
		if err == nil {
			t.Fatal("expected error for missing CSR")
		}
		if !contains(err.Error(), "CSR") {
			t.Errorf("expected CSR error, got: %v", err)
		}
	})

	t.Run("missing mspid rejected", func(t *testing.T) {
		req := application.EmergencyRenewalRequest{
			CSR: generateTestCSR(t),
			AuthorizingOfficers: []string{
				"officer-a",
				"officer-b",
				"officer-c",
			},
		}

		_, err := handler.EmergencyRenew(ctx, req)
		if err == nil {
			t.Fatal("expected error for missing MSPID")
		}
	})

	t.Run("insufficient officers rejected", func(t *testing.T) {
		req := application.EmergencyRenewalRequest{
			CSR:   generateTestCSR(t),
			MSPID: "TestMSP",
			AuthorizingOfficers: []string{
				"officer-a",
				"officer-b",
			},
		}

		_, err := handler.EmergencyRenew(ctx, req)
		if err == nil {
			t.Fatal("expected error for insufficient officers")
		}
		if !contains(err.Error(), "at least 3") {
			t.Errorf("expected 'at least 3' error, got: %v", err)
		}
	})

	t.Run("duplicate officers rejected", func(t *testing.T) {
		req := application.EmergencyRenewalRequest{
			CSR:   generateTestCSR(t),
			MSPID: "TestMSP",
			AuthorizingOfficers: []string{
				"officer-a",
				"officer-a",
				"officer-a",
			},
		}

		_, err := handler.EmergencyRenew(ctx, req)
		if err == nil {
			t.Fatal("expected error for duplicate officers")
		}
		if !contains(err.Error(), "distinct") {
			t.Errorf("expected 'distinct' error, got: %v", err)
		}
	})

	t.Run("two distinct out of three accepted", func(t *testing.T) {
		req := application.EmergencyRenewalRequest{
			CSR:   generateTestCSR(t),
			MSPID: "TestMSP",
			AuthorizingOfficers: []string{
				"officer-a",
				"officer-a",
				"officer-b",
			},
		}

		result, err := handler.EmergencyRenew(ctx, req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result == nil {
			t.Fatal("expected result")
		}
	})

	t.Run("empty officer identifier rejected", func(t *testing.T) {
		req := application.EmergencyRenewalRequest{
			CSR:   generateTestCSR(t),
			MSPID: "TestMSP",
			AuthorizingOfficers: []string{
				"officer-a",
				"",
				"officer-b",
			},
		}

		_, err := handler.EmergencyRenew(ctx, req)
		if err == nil {
			t.Fatal("expected error for empty officer identifier")
		}
	})
}
