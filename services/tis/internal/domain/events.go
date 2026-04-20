package domain

// Domain events published by the Tenant Identity Service.

// TenantCreatedEvent is emitted when a new tenant is created.
type TenantCreatedEvent struct {
	TenantID       string
	MSPID          string
	RootCertificate []byte
}

// IdentityEnrolledEvent is emitted when an identity is successfully enrolled.
type IdentityEnrolledEvent struct {
	IdentityID   string
	TenantID     string
	EnrollmentID string
	Role         string
}

// IdentityRevokedEvent is emitted when an identity is revoked.
type IdentityRevokedEvent struct {
	IdentityID   string
	TenantID     string
	Reason       string
	CRL          []byte
}

// CertificateRenewedEvent is emitted when a certificate is renewed.
type CertificateRenewedEvent struct {
	IdentityID      string
	TenantID        string
	NewSerialNumber string
}
