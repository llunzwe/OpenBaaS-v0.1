package domain

import (
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/shared/go/pkg/validators"
)

// TenantStatus represents the lifecycle state of a tenant.
type TenantStatus string

const (
	TenantStatusPending    TenantStatus = "PENDING"
	TenantStatusActive     TenantStatus = "ACTIVE"
	TenantStatusSuspended  TenantStatus = "SUSPENDED"
	TenantStatusTerminated TenantStatus = "TERMINATED"
)

// Tenant is the aggregate root for tenant identity management.
type Tenant struct {
	id              string
	mspID           MSPIdentifier
	legalName       string
	status          TenantStatus
	rootCert        string
	intermediateCert string
	tier            string
	adminEmail      string
	createdAt       time.Time
	updatedAt       time.Time
}

// MSPIdentifier is a validated tenant identifier.
type MSPIdentifier string

// NewMSPIdentifier validates and creates an MSP identifier.
func NewMSPIdentifier(raw string) (MSPIdentifier, error) {
	if err := validators.ValidateMSPID(raw); err != nil {
		return "", err
	}
	return MSPIdentifier(raw), nil
}

// NewTenant creates a new tenant with validation.
func NewTenant(legalName, tier, adminEmail string, mspID MSPIdentifier) (*Tenant, error) {
	if err := validators.ValidateNotEmpty("legal_name", legalName); err != nil {
		return nil, err
	}
	if err := validators.ValidateNotEmpty("admin_email", adminEmail); err != nil {
		return nil, err
	}
	if err := validators.ValidateNotEmpty("tier", tier); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &Tenant{
		mspID:      mspID,
		legalName:  legalName,
		status:     TenantStatusPending,
		tier:       tier,
		adminEmail: adminEmail,
		createdAt:  now,
		updatedAt:  now,
	}, nil
}

// ID returns the tenant ID.
func (t *Tenant) ID() string { return t.id }

// MSPID returns the MSP identifier.
func (t *Tenant) MSPID() MSPIdentifier { return t.mspID }

// Status returns the current tenant status.
func (t *Tenant) Status() TenantStatus { return t.status }

// LegalName returns the legal entity name.
func (t *Tenant) LegalName() string { return t.legalName }

// Tier returns the service tier.
func (t *Tenant) Tier() string { return t.tier }

// AdminEmail returns the administrator email.
func (t *Tenant) AdminEmail() string { return t.adminEmail }

// RootCert returns the root certificate PEM.
func (t *Tenant) RootCert() string { return t.rootCert }

// IntermediateCert returns the intermediate certificate PEM.
func (t *Tenant) IntermediateCert() string { return t.intermediateCert }

// CreatedAt returns the creation timestamp.
func (t *Tenant) CreatedAt() time.Time { return t.createdAt }

// UpdatedAt returns the last update timestamp.
func (t *Tenant) UpdatedAt() time.Time { return t.updatedAt }

// SetID assigns the tenant ID (called by repository after persistence).
func (t *Tenant) SetID(id string) { t.id = id }

// SetCertificates assigns the cryptographic certificates.
func (t *Tenant) SetCertificates(rootCert, intermediateCert string) {
	t.rootCert = rootCert
	t.intermediateCert = intermediateCert
	t.updatedAt = time.Now().UTC()
}

// Activate transitions the tenant from PENDING to ACTIVE.
// Requires two distinct administrator signatures (four-eyes principle).
func (t *Tenant) Activate(admin1SPIFFEID, admin2SPIFFEID string) error {
	if t.status != TenantStatusPending {
		return fmt.Errorf("tenant must be PENDING to activate, current status: %s", t.status)
	}
	if admin1SPIFFEID == "" || admin2SPIFFEID == "" {
		return fmt.Errorf("both administrator signatures are required")
	}
	if admin1SPIFFEID == admin2SPIFFEID {
		return fmt.Errorf("four-eyes principle requires two distinct administrators")
	}

	t.status = TenantStatusActive
	t.updatedAt = time.Now().UTC()
	return nil
}

// Suspend transitions the tenant to SUSPENDED.
func (t *Tenant) Suspend(reason string) error {
	if t.status != TenantStatusActive {
		return fmt.Errorf("tenant must be ACTIVE to suspend, current status: %s", t.status)
	}
	if reason == "" {
		return fmt.Errorf("suspension reason is required")
	}
	t.status = TenantStatusSuspended
	t.updatedAt = time.Now().UTC()
	return nil
}

// Terminate transitions the tenant to TERMINATED.
func (t *Tenant) Terminate() error {
	if t.status != TenantStatusActive && t.status != TenantStatusSuspended {
		return fmt.Errorf("tenant must be ACTIVE or SUSPENDED to terminate, current status: %s", t.status)
	}
	t.status = TenantStatusTerminated
	t.updatedAt = time.Now().UTC()
	return nil
}

// CanEnrollIdentity checks if the tenant allows identity enrollment.
func (t *Tenant) CanEnrollIdentity() bool {
	return t.status == TenantStatusActive
}

// ReconstructTenant restores a tenant from persistence without validation.
// This should only be called by repositories.
func ReconstructTenant(id string, mspID MSPIdentifier, legalName, tier, adminEmail string, status TenantStatus, rootCert, intermediateCert string, createdAt, updatedAt time.Time) *Tenant {
	return &Tenant{
		id:               id,
		mspID:            mspID,
		legalName:        legalName,
		status:           status,
		rootCert:         rootCert,
		intermediateCert: intermediateCert,
		tier:             tier,
		adminEmail:       adminEmail,
		createdAt:        createdAt,
		updatedAt:        updatedAt,
	}
}
