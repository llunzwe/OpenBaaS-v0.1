package application

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
)

// EnrollIdentityCommand encapsulates the inputs for identity enrollment.
type EnrollIdentityCommand struct {
	TenantID      string
	EnrollmentID  string
	IdentityType  domain.IdentityType
	Role          string
	CSR           []byte
	ActorSPIFFEID string
	CorrelationID string
}

// EnrollIdentityHandler orchestrates identity enrollment.
type EnrollIdentityHandler struct {
	tenants     domain.TenantRepository
	identities  domain.IdentityRepository
	authority   domain.CryptographicAuthority
	audit       domain.AuditLogger
	events      domain.EventPublisher
	idempotency domain.IdempotencyStore
}

// NewEnrollIdentityHandler constructs the handler with its dependencies.
func NewEnrollIdentityHandler(
	tenants domain.TenantRepository,
	identities domain.IdentityRepository,
	authority domain.CryptographicAuthority,
	audit domain.AuditLogger,
	events domain.EventPublisher,
	idempotency domain.IdempotencyStore,
) *EnrollIdentityHandler {
	return &EnrollIdentityHandler{
		tenants:     tenants,
		identities:  identities,
		authority:   authority,
		audit:       audit,
		events:      events,
		idempotency: idempotency,
	}
}

// Handle executes the identity enrollment use case.
func (h *EnrollIdentityHandler) Handle(ctx context.Context, cmd EnrollIdentityCommand) (*domain.Identity, error) {
	// 0. Idempotency check
	if cmd.CorrelationID != "" {
		existingID, err := h.idempotency.GetIdentityID(ctx, cmd.CorrelationID)
		if err != nil {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if existingID != "" {
			identity, err := h.identities.FindByID(ctx, existingID)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch idempotent identity: %w", err)
			}
			return identity, nil
		}
	}

	// 1. Verify tenant exists and is active
	tenant, err := h.tenants.FindByID(ctx, cmd.TenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant lookup failed: %w", err)
	}
	if !tenant.CanEnrollIdentity() {
		return nil, fmt.Errorf("tenant %s is not active", cmd.TenantID)
	}

	// 2. Create domain aggregate
	identity, err := domain.NewIdentity(cmd.TenantID, cmd.EnrollmentID, cmd.IdentityType, cmd.Role)
	if err != nil {
		return nil, fmt.Errorf("identity creation failed: %w", err)
	}

	// 3. Sign certificate
	cert, err := h.authority.SignCertificate(ctx, cmd.CSR, domain.CertificateSigningParams{
		EnrollmentID: cmd.EnrollmentID,
		IdentityType: cmd.IdentityType,
		Role:         cmd.Role,
		TenantID:     cmd.TenantID,
	})
	if err != nil {
		return nil, fmt.Errorf("certificate signing failed: %w", err)
	}
	identity.SetCertificate(cert.SerialNumber, cert.PEM)

	// 4. Persist
	if err := h.identities.Save(ctx, identity); err != nil {
		return nil, fmt.Errorf("identity persistence failed: %w", err)
	}

	// 5. Record idempotency
	if cmd.CorrelationID != "" {
		if err := h.idempotency.SetIdentityID(ctx, cmd.CorrelationID, identity.ID(), cmd.TenantID); err != nil {
			slog.Default().Warn("idempotency store failed", "error", err, "identity_id", identity.ID())
		}
	}

	// 6. Audit
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    identity.ID(),
		Action:      "IDENTITY_ENROLLED",
		Actor:       cmd.ActorSPIFFEID,
		PayloadHash: crypto.CanonicalHash(cert.SerialNumber),
	}); err != nil {
		// Non-fatal: identity is already enrolled, but audit failure is serious
		// TODO: escalate to alerting system in production
	}

	// 7. Publish domain event
	if err := h.events.PublishIdentityEnrolled(ctx, domain.IdentityEnrolledEvent{
		IdentityID:   identity.ID(),
		TenantID:     cmd.TenantID,
		EnrollmentID: cmd.EnrollmentID,
		Role:         cmd.Role,
	}); err != nil {
		// Non-fatal: identity is already enrolled
		// TODO: escalate to alerting system in production
	}

	return identity, nil
}
