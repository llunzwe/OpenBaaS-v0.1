package domain

import (
	"context"
	"time"
)

// TenantRepository is the persistence port for Tenant aggregates.
type TenantRepository interface {
	Save(ctx context.Context, tenant *Tenant) error
	FindByID(ctx context.Context, id string) (*Tenant, error)
	FindByMSPID(ctx context.Context, mspID MSPIdentifier) (*Tenant, error)
	ExistsByMSPID(ctx context.Context, mspID MSPIdentifier) (bool, error)
	UpdateStatus(ctx context.Context, id string, status TenantStatus, actor string) error
	ListAll(ctx context.Context, status *TenantStatus, limit, offset int) ([]*Tenant, error)
}

// IdentityRepository is the persistence port for Identity aggregates.
type IdentityRepository interface {
	Save(ctx context.Context, identity *Identity) error
	Update(ctx context.Context, identity *Identity) error
	FindByID(ctx context.Context, id string) (*Identity, error)
	FindBySerialNumber(ctx context.Context, serial string) (*Identity, error)
	FindByEnrollmentID(ctx context.Context, tenantID string, enrollmentID string) (*Identity, error)
	ListByTenant(ctx context.Context, tenantID string, status *IdentityStatus) ([]*Identity, error)
}

// CryptographicAuthority is the port for certificate operations.
type CryptographicAuthority interface {
	GenerateIntermediateCA(ctx context.Context, mspID MSPIdentifier) (*CertificateHierarchy, error)
	SignCertificate(ctx context.Context, csr []byte, template CertificateSigningParams) (*Certificate, error)
	RevokeCertificate(ctx context.Context, serialNumber string, reason string) (*RevocationEntry, error)
	GenerateCRL(ctx context.Context, mspID MSPIdentifier) ([]byte, error)
}

// AuditLogger is the port for immutable audit logging.
type AuditLogger interface {
	LogEvent(ctx context.Context, event AuditEvent) error
}

// EventPublisher is the port for publishing domain events.
type EventPublisher interface {
	PublishTenantCreated(ctx context.Context, event TenantCreatedEvent) error
	PublishIdentityEnrolled(ctx context.Context, event IdentityEnrolledEvent) error
	PublishIdentityRevoked(ctx context.Context, event IdentityRevokedEvent) error
	PublishCertificateRenewed(ctx context.Context, event CertificateRenewedEvent) error
}

// CRLCache is the port for caching Certificate Revocation Lists.
type CRLCache interface {
	GetCachedCRL(ctx context.Context, mspID string) (*CRLCacheEntry, error)
	StoreCRL(ctx context.Context, entry *CRLCacheEntry) error
	IsCacheValid(ctx context.Context, mspID string) (bool, error)
}

// IdempotencyStore is the port for deduplicating requests by correlation ID.
type IdempotencyStore interface {
	GetTenantID(ctx context.Context, correlationID string) (string, error)
	SetTenantID(ctx context.Context, correlationID, tenantID string) error
	GetIdentityID(ctx context.Context, correlationID string) (string, error)
	SetIdentityID(ctx context.Context, correlationID, identityID, tenantID string) error
}

// ApiKeyRepository is the persistence port for API keys.
type ApiKeyRepository interface {
	Save(ctx context.Context, key *ApiKey) error
	FindByID(ctx context.Context, id string) (*ApiKey, error)
	ListByTenant(ctx context.Context, tenantID string, identityID string, activeOnly bool, limit, offset int) ([]*ApiKey, error)
	Revoke(ctx context.Context, id string, reason, revokedBy string) error
}

// ServicePrincipalRepository is the persistence port for service principals.
type ServicePrincipalRepository interface {
	Save(ctx context.Context, sp *ServicePrincipal) error
	FindByID(ctx context.Context, id string) (*ServicePrincipal, error)
	FindByClientID(ctx context.Context, clientID string) (*ServicePrincipal, error)
	ListByTenant(ctx context.Context, tenantID string, activeOnly bool, limit, offset int) ([]*ServicePrincipal, error)
	Revoke(ctx context.Context, id string, reason, revokedBy string) error
}

// MfaEnrollmentRepository is the persistence port for MFA enrollments.
type MfaEnrollmentRepository interface {
	Save(ctx context.Context, enrollment *MfaEnrollment) error
	FindByID(ctx context.Context, id string) (*MfaEnrollment, error)
	ListByIdentity(ctx context.Context, identityID string, activeOnly bool, limit, offset int) ([]*MfaEnrollment, error)
	Revoke(ctx context.Context, id string) error
	UpdateVerified(ctx context.Context, id string, verified bool) error
}

// IdentityAttributeRepository is the persistence port for identity attributes.
type IdentityAttributeRepository interface {
	Save(ctx context.Context, attr *IdentityAttribute) error
	FindByID(ctx context.Context, id string) (*IdentityAttribute, error)
	ListByIdentity(ctx context.Context, identityID string, activeOnly bool, limit, offset int) ([]*IdentityAttribute, error)
	Deactivate(ctx context.Context, id string) error
}

// IntermediateCARepository is the persistence port for intermediate CAs.
type IntermediateCARepository interface {
	Save(ctx context.Context, ca *IntermediateCA) error
	FindByID(ctx context.Context, id string) (*IntermediateCA, error)
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*IntermediateCA, error)
	UpdateCRL(ctx context.Context, id string, crlDER []byte) error
}

// CertificateTemplateRepository is the persistence port for certificate templates.
type CertificateTemplateRepository interface {
	FindByID(ctx context.Context, id string) (*CertificateTemplate, error)
	ListAll(ctx context.Context, identityType *IdentityType, limit, offset int) ([]*CertificateTemplate, error)
}

// HsmKeyRepository is the persistence port for HSM key metadata.
type HsmKeyRepository interface {
	ListByTenant(ctx context.Context, tenantID string) ([]*HsmKeyMetadata, error)
}

// AuditRecordRepository is the persistence port for audit and history records.
type AuditRecordRepository interface {
	GetIdentityLoginHistory(ctx context.Context, identityID string, startTime, endTime *time.Time, limit, offset int) ([]*IdentityLoginHistory, error)
	GetTenantHistory(ctx context.Context, tenantID string, startVersion, endVersion int32, limit, offset int) ([]*TenantHistoryRecord, error)
	GetTenantHashChain(ctx context.Context, tenantID string) ([]*HashChainLink, error)
}

// AuditEvent represents an auditable action within TIS.
type AuditEvent struct {
	EntityID    string
	Action      string
	Actor       string
	PayloadHash []byte
}

// CertificateHierarchy contains the generated CA certificates.
type CertificateHierarchy struct {
	RootCertificate         string
	IntermediateCertificate string
	IntermediateKeyID       string
}

// CertificateSigningParams defines parameters for certificate signing.
type CertificateSigningParams struct {
	EnrollmentID string
	IdentityType IdentityType
	Role         string
	TenantID     string
}

// RevocationEntry represents a certificate revocation.
type RevocationEntry struct {
	SerialNumber string
	Reason       string
	CRL          []byte
}
