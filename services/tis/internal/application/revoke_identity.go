package application

import (
	"context"
	"fmt"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
)

// RevokeIdentityCommand encapsulates the inputs for identity revocation.
type RevokeIdentityCommand struct {
	IdentityID    string
	Reason        string
	CaseNumber    string
	ActorSPIFFEID string
}

// RevokeIdentityHandler orchestrates identity revocation.
type RevokeIdentityHandler struct {
	identities domain.IdentityRepository
	authority  domain.CryptographicAuthority
	audit      domain.AuditLogger
	events     domain.EventPublisher
}

// NewRevokeIdentityHandler constructs the handler with its dependencies.
func NewRevokeIdentityHandler(
	identities domain.IdentityRepository,
	authority domain.CryptographicAuthority,
	audit domain.AuditLogger,
	events domain.EventPublisher,
) *RevokeIdentityHandler {
	return &RevokeIdentityHandler{
		identities: identities,
		authority:  authority,
		audit:      audit,
		events:     events,
	}
}

// Handle executes the identity revocation use case.
func (h *RevokeIdentityHandler) Handle(ctx context.Context, cmd RevokeIdentityCommand) error {
	// 1. Find identity
	identity, err := h.identities.FindByID(ctx, cmd.IdentityID)
	if err != nil {
		return fmt.Errorf("identity lookup failed: %w", err)
	}

	// 2. Revoke certificate
	entry, err := h.authority.RevokeCertificate(ctx, identity.CertificateSerial(), cmd.Reason)
	if err != nil {
		return fmt.Errorf("certificate revocation failed: %w", err)
	}

	// 3. Update domain aggregate
	if err := identity.Revoke(cmd.Reason, cmd.CaseNumber); err != nil {
		return fmt.Errorf("identity revocation failed: %w", err)
	}

	// 4. Persist (append-only: new row with REVOKED status)
	if err := h.identities.Save(ctx, identity); err != nil {
		return fmt.Errorf("identity persistence failed: %w", err)
	}

	// 5. Audit
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    identity.ID(),
		Action:      "IDENTITY_REVOKED",
		Actor:       cmd.ActorSPIFFEID,
		PayloadHash: crypto.CanonicalHash(cmd.Reason),
	}); err != nil {
		// Non-fatal: identity is already revoked, but audit failure is serious
		// TODO: escalate to alerting system in production
	}

	// 6. Publish domain event
	if err := h.events.PublishIdentityRevoked(ctx, domain.IdentityRevokedEvent{
		IdentityID: identity.ID(),
		TenantID:   identity.TenantID(),
		Reason:     cmd.Reason,
		CRL:        entry.CRL,
	}); err != nil {
		// Non-fatal: identity is already revoked
		// TODO: escalate to alerting system in production
	}

	return nil
}
