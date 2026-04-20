package domain

import (
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/shared/go/pkg/validators"
)

// IdentityType classifies the kind of principal.
type IdentityType string

const (
	IdentityTypeClient   IdentityType = "CLIENT"
	IdentityTypePeer     IdentityType = "PEER"
	IdentityTypeOrderer  IdentityType = "ORDERER"
	IdentityTypeAdmin    IdentityType = "ADMIN"
	IdentityTypeUser     IdentityType = "USER"
	IdentityTypeService  IdentityType = "SERVICE"
)

// IdentityStatus represents the lifecycle state of an identity.
type IdentityStatus string

const (
	IdentityStatusEnrolling IdentityStatus = "ENROLLING"
	IdentityStatusActive    IdentityStatus = "ACTIVE"
	IdentityStatusRenewing  IdentityStatus = "RENEWING"
	IdentityStatusRevoked   IdentityStatus = "REVOKED"
	IdentityStatusArchived  IdentityStatus = "ARCHIVED"
)

// Identity is the aggregate root for cryptographic principals.
type Identity struct {
	id               string
	tenantID         string
	enrollmentID     string
	identityType     IdentityType
	status           IdentityStatus
	role             string
	certificateSerial string
	certificatePEM   string
	createdAt        time.Time
	updatedAt        time.Time
}

// NewIdentity creates a new identity with validation.
func NewIdentity(tenantID, enrollmentID string, identityType IdentityType, role string) (*Identity, error) {
	if err := validators.ValidateNotEmpty("tenant_id", tenantID); err != nil {
		return nil, err
	}
	if err := validators.ValidateEnrollmentID(enrollmentID); err != nil {
		return nil, err
	}
	if role == "" {
		return nil, fmt.Errorf("role is required")
	}

	now := time.Now().UTC()
	return &Identity{
		tenantID:     tenantID,
		enrollmentID: enrollmentID,
		identityType: identityType,
		status:       IdentityStatusEnrolling,
		role:         role,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

// ID returns the identity ID.
func (i *Identity) ID() string { return i.id }

// TenantID returns the parent tenant ID.
func (i *Identity) TenantID() string { return i.tenantID }

// EnrollmentID returns the enrollment identifier.
func (i *Identity) EnrollmentID() string { return i.enrollmentID }

// Type returns the identity type.
func (i *Identity) Type() IdentityType { return i.identityType }

// Status returns the current identity status.
func (i *Identity) Status() IdentityStatus { return i.status }

// Role returns the assigned role.
func (i *Identity) Role() string { return i.role }

// CertificateSerial returns the certificate serial number.
func (i *Identity) CertificateSerial() string { return i.certificateSerial }

// CertificatePEM returns the certificate PEM.
func (i *Identity) CertificatePEM() string { return i.certificatePEM }

// CreatedAt returns the creation timestamp.
func (i *Identity) CreatedAt() time.Time { return i.createdAt }

// SetID assigns the identity ID (called by repository after persistence).
func (i *Identity) SetID(id string) { i.id = id }

// SetCertificate assigns the X.509 certificate.
func (i *Identity) SetCertificate(serial, pem string) {
	i.certificateSerial = serial
	i.certificatePEM = pem
	i.status = IdentityStatusActive
	i.updatedAt = time.Now().UTC()
}

// Revoke permanently invalidates the identity.
func (i *Identity) Revoke(reason, caseNumber string) error {
	if i.status == IdentityStatusRevoked {
		return fmt.Errorf("identity is already revoked")
	}
	if reason == "" {
		return fmt.Errorf("revocation reason is required")
	}
	i.status = IdentityStatusRevoked
	i.updatedAt = time.Now().UTC()
	return nil
}

// Renew transitions the identity to RENEWING status for certificate re-issuance.
func (i *Identity) Renew() error {
	if i.status != IdentityStatusActive {
		return fmt.Errorf("identity must be ACTIVE to renew, current status: %s", i.status)
	}
	i.status = IdentityStatusRenewing
	i.updatedAt = time.Now().UTC()
	return nil
}

// ActivateCertificate sets a new certificate and transitions to ACTIVE.
func (i *Identity) ActivateCertificate(serial, pem string) {
	i.certificateSerial = serial
	i.certificatePEM = pem
	i.status = IdentityStatusActive
	i.updatedAt = time.Now().UTC()
}

// IsValid checks if the identity can be used for authentication.
func (i *Identity) IsValid() bool {
	return i.status == IdentityStatusActive || i.status == IdentityStatusRenewing
}

// ReconstructIdentity restores an identity from persistence without validation.
// This should only be called by repositories.
func ReconstructIdentity(id, tenantID, enrollmentID string, identityType IdentityType, status IdentityStatus, role, certSerial, certPEM string, createdAt, updatedAt time.Time) *Identity {
	return &Identity{
		id:                id,
		tenantID:          tenantID,
		enrollmentID:      enrollmentID,
		identityType:      identityType,
		status:            status,
		role:              role,
		certificateSerial: certSerial,
		certificatePEM:    certPEM,
		createdAt:         createdAt,
		updatedAt:         updatedAt,
	}
}
