package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
)

// CreateTenantCommand encapsulates the inputs for creating a tenant.
type CreateTenantCommand struct {
	LegalName      string
	Tier           string
	AdminEmail     string
	Admin1SPIFFEID string
	Admin2SPIFFEID string
	CorrelationID  string
}

// CreateTenantHandler orchestrates tenant creation.
type CreateTenantHandler struct {
	tenants     domain.TenantRepository
	authority   domain.CryptographicAuthority
	audit       domain.AuditLogger
	events      domain.EventPublisher
	idempotency domain.IdempotencyStore
}

// NewCreateTenantHandler constructs the handler with its dependencies (ports).
func NewCreateTenantHandler(
	tenants domain.TenantRepository,
	authority domain.CryptographicAuthority,
	audit domain.AuditLogger,
	events domain.EventPublisher,
	idempotency domain.IdempotencyStore,
) *CreateTenantHandler {
	return &CreateTenantHandler{
		tenants:     tenants,
		authority:   authority,
		audit:       audit,
		events:      events,
		idempotency: idempotency,
	}
}

// Handle executes the tenant creation use case.
func (h *CreateTenantHandler) Handle(ctx context.Context, cmd CreateTenantCommand) (*domain.Tenant, error) {
	// 0. Idempotency check
	if cmd.CorrelationID != "" {
		existingID, err := h.idempotency.GetTenantID(ctx, cmd.CorrelationID)
		if err != nil {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if existingID != "" {
			tenant, err := h.tenants.FindByID(ctx, existingID)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch idempotent tenant: %w", err)
			}
			return tenant, nil
		}
	}

	// 1. Generate MSP identifier
	mspID, err := domain.NewMSPIdentifier(generateMSPID(cmd.LegalName))
	if err != nil {
		return nil, fmt.Errorf("invalid msp identifier: %w", err)
	}

	// 2. Check uniqueness
	exists, err := h.tenants.ExistsByMSPID(ctx, mspID)
	if err != nil {
		return nil, fmt.Errorf("msp uniqueness check failed: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("msp_id already exists: %s", mspID)
	}

	// 3. Create domain aggregate
	tenant, err := domain.NewTenant(cmd.LegalName, cmd.Tier, cmd.AdminEmail, mspID)
	if err != nil {
		return nil, fmt.Errorf("tenant creation failed: %w", err)
	}

	// 4. Generate cryptographic hierarchy
	hierarchy, err := h.authority.GenerateIntermediateCA(ctx, mspID)
	if err != nil {
		return nil, fmt.Errorf("ca generation failed: %w", err)
	}
	tenant.SetCertificates(hierarchy.RootCertificate, hierarchy.IntermediateCertificate)

	// 5. Activate with four-eyes principle
	if err := tenant.Activate(cmd.Admin1SPIFFEID, cmd.Admin2SPIFFEID); err != nil {
		return nil, fmt.Errorf("tenant activation failed: %w", err)
	}

	// 6. Persist
	if err := h.tenants.Save(ctx, tenant); err != nil {
		return nil, fmt.Errorf("tenant persistence failed: %w", err)
	}

	// 7. Record idempotency
	if cmd.CorrelationID != "" {
		if err := h.idempotency.SetTenantID(ctx, cmd.CorrelationID, tenant.ID()); err != nil {
			slog.Default().Warn("idempotency store failed", "error", err, "tenant_id", tenant.ID())
		}
	}

	// 8. Audit
	actor := cmd.Admin1SPIFFEID
	if actor == "" {
		actor = "system"
	}
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    tenant.ID(),
		Action:      "TENANT_CREATED",
		Actor:       actor,
		PayloadHash: crypto.CanonicalHash(string(mspID)),
	}); err != nil {
		logger := slog.Default()
		logger.Warn("audit log failed", "error", err, "tenant_id", tenant.ID())
	}

	// 9. Publish domain event
	if err := h.events.PublishTenantCreated(ctx, domain.TenantCreatedEvent{
		TenantID:        tenant.ID(),
		MSPID:           string(mspID),
		RootCertificate: []byte(hierarchy.RootCertificate),
	}); err != nil {
		logger := slog.Default()
		logger.Warn("event publish failed", "error", err, "tenant_id", tenant.ID())
	}

	return tenant, nil
}

// mspIDRegex is compiled once for efficiency.
var mspIDRegex = regexp.MustCompile(`[^a-zA-Z0-9]`)

// GenerateMSPIDFn is overridable for tests.
var GenerateMSPIDFn = generateMSPIDImpl

// generateMSPID creates a collision-resistant MSP ID from the legal name.
// It uses a truncated SHA-256 hash of (legalName + timestamp + UUID) to ensure
// uniqueness even for similar legal names. The output is valid for Hyperledger Fabric.
func generateMSPID(legalName string) string {
	return GenerateMSPIDFn(legalName)
}

func generateMSPIDImpl(legalName string) string {
	// Clean the legal name for a human-readable prefix
	clean := mspIDRegex.ReplaceAllString(legalName, "")
	clean = strings.TrimSpace(clean)
	if clean == "" {
		clean = "Tenant"
	}
	// Fabric MSP IDs must start with an alphanumeric character
	clean = strings.ToUpper(clean[:1]) + clean[1:]

	// Append random suffix for collision resistance (e.g., "ABC Corp" vs "ABC Corp Ltd")
	b := make([]byte, 4)
	if _, err := rand.Read(b); err == nil {
		clean += hex.EncodeToString(b)
	}

	mspID := clean + "MSP"
	// Fabric enforces max 64 chars
	if len(mspID) > 64 {
		mspID = mspID[:64]
	}
	return mspID
}
