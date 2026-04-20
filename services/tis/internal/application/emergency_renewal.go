package application

import (
	"context"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
)

// EmergencyRenewalRequest encapsulates the inputs for an emergency certificate renewal.
type EmergencyRenewalRequest struct {
	CSR                 []byte
	MSPID               string
	AuthorizingOfficers []string
}

// EmergencyRenewalResult contains the output of a successful emergency renewal.
type EmergencyRenewalResult struct {
	CertificatePEM []byte
	IssuedAt       time.Time
	AuditLogID     string
}

// EmergencyRenewalHandler orchestrates emergency certificate renewals with dual authorization.
type EmergencyRenewalHandler struct {
	authority  domain.CryptographicAuthority
	audit      domain.AuditLogger
	identities domain.IdentityRepository
}

// NewEmergencyRenewalHandler constructs the handler with its dependencies.
func NewEmergencyRenewalHandler(
	authority domain.CryptographicAuthority,
	audit domain.AuditLogger,
	identities domain.IdentityRepository,
) *EmergencyRenewalHandler {
	return &EmergencyRenewalHandler{
		authority:  authority,
		audit:      audit,
		identities: identities,
	}
}

// EmergencyRenew performs an emergency certificate renewal after validating
// dual authorization (at least 2 distinct officers out of 3 required).
func (h *EmergencyRenewalHandler) EmergencyRenew(ctx context.Context, req EmergencyRenewalRequest) (*EmergencyRenewalResult, error) {
	if err := h.validateRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Issue certificate using the cryptographic authority.
	// For emergency renewal we use a generic identity type since the request
	// does not carry the original identity metadata.
	cert, err := h.authority.SignCertificate(ctx, req.CSR, domain.CertificateSigningParams{
		EnrollmentID: "emergency-renewal",
		IdentityType: domain.IdentityTypeService,
		Role:         "emergency",
		TenantID:     req.MSPID,
	})
	if err != nil {
		return nil, fmt.Errorf("certificate signing failed: %w", err)
	}

	issuedAt := time.Now().UTC()
	auditID := crypto.CanonicalHashHex(req.MSPID, fmt.Sprintf("%d", issuedAt.UnixNano()))

	// Audit log with defensive bounds check
	actor := "system"
	if len(req.AuthorizingOfficers) >= 2 {
		actor = req.AuthorizingOfficers[0] + "," + req.AuthorizingOfficers[1]
	} else if len(req.AuthorizingOfficers) == 1 {
		actor = req.AuthorizingOfficers[0]
	}
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    req.MSPID,
		Action:      "EMERGENCY_CERTIFICATE_RENEWAL",
		Actor:       actor,
		PayloadHash: crypto.CanonicalHash(string(req.CSR)),
	}); err != nil {
		// Non-fatal: certificate was already issued
		_ = err
	}

	return &EmergencyRenewalResult{
		CertificatePEM: []byte(cert.PEM),
		IssuedAt:       issuedAt,
		AuditLogID:     auditID,
	}, nil
}

// validateRequest enforces dual-authorization rules.
func (h *EmergencyRenewalHandler) validateRequest(req EmergencyRenewalRequest) error {
	if len(req.CSR) == 0 {
		return fmt.Errorf("CSR is required")
	}
	if req.MSPID == "" {
		return fmt.Errorf("MSPID is required")
	}
	// Require at least 3 officers to be provided (2-of-3 principle).
	if len(req.AuthorizingOfficers) < 3 {
		return fmt.Errorf("at least 3 authorizing officers are required")
	}
	distinct := make(map[string]struct{})
	for _, officer := range req.AuthorizingOfficers {
		if officer == "" {
			return fmt.Errorf("authorizing officer identifiers must not be empty")
		}
		distinct[officer] = struct{}{}
	}
	if len(distinct) < 2 {
		return fmt.Errorf("at least 2 distinct authorizing officers are required")
	}
	return nil
}
