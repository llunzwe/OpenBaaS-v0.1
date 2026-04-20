package grpc_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log/slog"
	"testing"
	"time"

	commonv1 "github.com/sovereign-baas-kernel/gen/go/common/v1"
	tisv1 "github.com/sovereign-baas-kernel/gen/go/control/tis/v1"
	auditadapter "github.com/sovereign-baas-kernel/services/tis/internal/adapters/audit"
	tisgrpc "github.com/sovereign-baas-kernel/services/tis/internal/adapters/grpc"
	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/tis/internal/application"
	sharedaudit "github.com/sovereign-baas-kernel/shared/go/pkg/audit"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func TestServer_CreateTenant(t *testing.T) {
	// Build all handlers with mock adapters
	tenantRepo := mock.NewTenantRepository()
	identityRepo := mock.NewIdentityRepository()
	cryptoAuth := mock.NewCryptographicAuthority()
	auditLog := auditadapter.NewAdapter(sharedaudit.NewInMemoryLogger())
	events := mock.NewEventPublisher()

	idempotency := mock.NewIdempotencyStore()
	createTenant := application.NewCreateTenantHandler(tenantRepo, cryptoAuth, auditLog, events, idempotency)
	enrollIdentity := application.NewEnrollIdentityHandler(tenantRepo, identityRepo, cryptoAuth, auditLog, events, idempotency)
	revokeIdentity := application.NewRevokeIdentityHandler(identityRepo, cryptoAuth, auditLog, events)
	getTenant := application.NewGetTenantHandler(tenantRepo)
	listTenants := application.NewListTenantsHandler(tenantRepo)
	getIdentity := application.NewGetIdentityHandler(identityRepo)
	listIdentities := application.NewListIdentitiesHandler(identityRepo)
	getMSPTarball := application.NewGetMSPTarballHandler(tenantRepo)
	getCRL := application.NewGetCRLHandler(tenantRepo, cryptoAuth)

	server := tisgrpc.NewServer(
		createTenant, enrollIdentity, revokeIdentity,
		getTenant, listTenants, getIdentity, listIdentities,
		getMSPTarball, getCRL,
		slog.Default(),
	)

	gs, lis, err := server.StartListener("127.0.0.1:0", nil)
	if err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	defer gs.Stop()
	defer lis.Close()

	// Connect client
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := tisv1.NewTenantIdentityServiceClient(conn)

	t.Run("create tenant successfully", func(t *testing.T) {
		resp, err := client.CreateTenant(ctx, &tisv1.CreateTenantRequest{
			Context: &commonv1.RequestContext{
				CorrelationId: "test-001",
				SpiffeId:      "spiffe://baas.zw/admin/alice",
			},
			LegalName:           "Test Corp",
			Tier:                commonv1.ServiceTier_SERVICE_TIER_ENTERPRISE,
			AdminEmail:          "admin@test.com",
			SecondAdminSpiffeId: "spiffe://baas.zw/admin/bob",
		})
		if err != nil {
			t.Fatalf("CreateTenant failed: %v", err)
		}
		if resp.GetTenant() == nil {
			t.Fatal("expected tenant in response")
		}
		if resp.GetTenant().Status != commonv1.TenantStatus_TENANT_STATUS_ACTIVE {
			t.Errorf("expected ACTIVE status, got %v", resp.GetTenant().Status)
		}
		if resp.GetTenant().MspId == "" {
			t.Error("expected MSP ID")
		}
	})

	t.Run("create tenant with same admin rejected", func(t *testing.T) {
		_, err := client.CreateTenant(ctx, &tisv1.CreateTenantRequest{
			Context: &commonv1.RequestContext{
				CorrelationId: "test-002",
				SpiffeId:      "spiffe://baas.zw/admin/alice",
			},
			LegalName:           "Test Corp 2",
			Tier:                commonv1.ServiceTier_SERVICE_TIER_STANDARD,
			AdminEmail:          "admin2@test.com",
			SecondAdminSpiffeId: "spiffe://baas.zw/admin/alice",
		})
		if err == nil {
			t.Fatal("expected error for same admin")
		}
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.Internal {
			t.Errorf("expected Internal error, got %v", st.Code())
		}
	})
}

func TestServer_GetIdentity(t *testing.T) {
	tenantRepo := mock.NewTenantRepository()
	identityRepo := mock.NewIdentityRepository()
	cryptoAuth := mock.NewCryptographicAuthority()
	auditLog := auditadapter.NewAdapter(sharedaudit.NewInMemoryLogger())
	events := mock.NewEventPublisher()

	idempotency := mock.NewIdempotencyStore()
	createTenant := application.NewCreateTenantHandler(tenantRepo, cryptoAuth, auditLog, events, idempotency)
	enrollIdentity := application.NewEnrollIdentityHandler(tenantRepo, identityRepo, cryptoAuth, auditLog, events, idempotency)
	revokeIdentity := application.NewRevokeIdentityHandler(identityRepo, cryptoAuth, auditLog, events)
	getTenant := application.NewGetTenantHandler(tenantRepo)
	listTenants := application.NewListTenantsHandler(tenantRepo)
	getIdentity := application.NewGetIdentityHandler(identityRepo)
	listIdentities := application.NewListIdentitiesHandler(identityRepo)
	getMSPTarball := application.NewGetMSPTarballHandler(tenantRepo)
	getCRL := application.NewGetCRLHandler(tenantRepo, cryptoAuth)

	server := tisgrpc.NewServer(
		createTenant, enrollIdentity, revokeIdentity,
		getTenant, listTenants, getIdentity, listIdentities,
		getMSPTarball, getCRL,
		slog.Default(),
	)

	gs, lis, err := server.StartListener("127.0.0.1:0", nil)
	if err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	defer gs.Stop()
	defer lis.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := tisv1.NewTenantIdentityServiceClient(conn)

	// Create tenant first
	createResp, err := client.CreateTenant(ctx, &tisv1.CreateTenantRequest{
		Context: &commonv1.RequestContext{
			CorrelationId: "test-003",
			SpiffeId:      "spiffe://baas.zw/admin/alice",
		},
		LegalName:           "Identity Test Corp",
		Tier:                commonv1.ServiceTier_SERVICE_TIER_ENTERPRISE,
		AdminEmail:          "admin@identity.com",
		SecondAdminSpiffeId: "spiffe://baas.zw/admin/bob",
	})
	if err != nil {
		t.Fatalf("CreateTenant failed: %v", err)
	}

	// Enroll identity
	enrollResp, err := client.EnrollIdentity(ctx, &tisv1.EnrollIdentityRequest{
		Context: &commonv1.RequestContext{
			CorrelationId: "test-004",
			SpiffeId:      "spiffe://baas.zw/admin/alice",
		},
		TenantId:     createResp.GetTenant().GetId(),
		EnrollmentId: "alice@identity.com",
		Type:         commonv1.IdentityType_IDENTITY_TYPE_USER,
		Role:         commonv1.IdentityRole_IDENTITY_ROLE_TENANT_ADMIN,
		Csr:          generateTestCSR(t),
	})
	if err != nil {
		t.Fatalf("EnrollIdentity failed: %v", err)
	}

	t.Run("get identity by id", func(t *testing.T) {
		resp, err := client.GetIdentity(ctx, &tisv1.GetIdentityRequest{
			Identifier: &tisv1.GetIdentityRequest_Id{Id: enrollResp.GetSuccess().GetIdentity().GetId()},
		})
		if err != nil {
			t.Fatalf("GetIdentity failed: %v", err)
		}
		if resp.GetIdentity() == nil {
			t.Fatal("expected identity in response")
		}
		if resp.GetIdentity().GetId() != enrollResp.GetSuccess().GetIdentity().GetId() {
			t.Errorf("ID mismatch")
		}
	})

	t.Run("list identities", func(t *testing.T) {
		resp, err := client.ListIdentities(ctx, &tisv1.ListIdentitiesRequest{
			TenantId: createResp.GetTenant().GetId(),
		})
		if err != nil {
			t.Fatalf("ListIdentities failed: %v", err)
		}
		if len(resp.Identities) != 1 {
			t.Errorf("expected 1 identity, got %d", len(resp.Identities))
		}
	})

	t.Run("get nonexistent identity", func(t *testing.T) {
		_, err := client.GetIdentity(ctx, &tisv1.GetIdentityRequest{
			Identifier: &tisv1.GetIdentityRequest_Id{Id: "00000000-0000-0000-0000-000000000000"},
		})
		if err == nil {
			t.Fatal("expected error")
		}
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.NotFound {
			t.Errorf("expected NotFound, got %v", st.Code())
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
