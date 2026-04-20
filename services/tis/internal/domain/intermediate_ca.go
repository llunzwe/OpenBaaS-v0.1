package domain

import (
	"fmt"
	"time"
)

// IntermediateCAStatus represents the lifecycle state of an intermediate CA.
type IntermediateCAStatus string

const (
	IntermediateCAStatusActive    IntermediateCAStatus = "ACTIVE"
	IntermediateCAStatusSuspended IntermediateCAStatus = "SUSPENDED"
	IntermediateCAStatusRevoked   IntermediateCAStatus = "REVOKED"
	IntermediateCAStatusExpired   IntermediateCAStatus = "EXPIRED"
)

// IntermediateCA represents an intermediate certificate authority.
type IntermediateCA struct {
	id                      string
	tenantID                string
	parentCaID              string
	name                    string
	certificateSerial       string
	certificatePEM          string
	crlDistributionPoint    string
	crlDistributionURL      string
	nextCrlAt               *time.Time
	issuedCertificateCount  int64
	revokedCertificateCount int64
	keyAlgorithm            string
	maxValidityDays         int32
	autoRenewal             bool
	caConfig                map[string]string
	status                  IntermediateCAStatus
	createdAt               time.Time
	updatedAt               time.Time
	createdBy               string
}

// NewIntermediateCA creates a new intermediate CA.
func NewIntermediateCA(tenantID, parentCaID, name string, maxValidityDays int32, autoRenewal bool, createdBy string) (*IntermediateCA, error) {
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	now := time.Now().UTC()
	return &IntermediateCA{
		tenantID:        tenantID,
		parentCaID:      parentCaID,
		name:            name,
		maxValidityDays: maxValidityDays,
		autoRenewal:     autoRenewal,
		status:          IntermediateCAStatusActive,
		createdAt:       now,
		updatedAt:       now,
		createdBy:       createdBy,
	}, nil
}

func (ca *IntermediateCA) ID() string                      { return ca.id }
func (ca *IntermediateCA) TenantID() string                { return ca.tenantID }
func (ca *IntermediateCA) ParentCaID() string              { return ca.parentCaID }
func (ca *IntermediateCA) Name() string                    { return ca.name }
func (ca *IntermediateCA) CertificateSerial() string       { return ca.certificateSerial }
func (ca *IntermediateCA) CertificatePEM() string          { return ca.certificatePEM }
func (ca *IntermediateCA) CrlDistributionPoint() string    { return ca.crlDistributionPoint }
func (ca *IntermediateCA) CrlDistributionURL() string      { return ca.crlDistributionURL }
func (ca *IntermediateCA) NextCrlAt() *time.Time           { return ca.nextCrlAt }
func (ca *IntermediateCA) IssuedCertificateCount() int64   { return ca.issuedCertificateCount }
func (ca *IntermediateCA) RevokedCertificateCount() int64  { return ca.revokedCertificateCount }
func (ca *IntermediateCA) KeyAlgorithm() string            { return ca.keyAlgorithm }
func (ca *IntermediateCA) MaxValidityDays() int32          { return ca.maxValidityDays }
func (ca *IntermediateCA) AutoRenewal() bool               { return ca.autoRenewal }
func (ca *IntermediateCA) CaConfig() map[string]string     { return ca.caConfig }
func (ca *IntermediateCA) Status() IntermediateCAStatus    { return ca.status }
func (ca *IntermediateCA) CreatedAt() time.Time            { return ca.createdAt }
func (ca *IntermediateCA) UpdatedAt() time.Time            { return ca.updatedAt }
func (ca *IntermediateCA) CreatedBy() string               { return ca.createdBy }

func (ca *IntermediateCA) SetID(id string)                         { ca.id = id }
func (ca *IntermediateCA) SetCertificate(serial, pem string)       { ca.certificateSerial = serial; ca.certificatePEM = pem; ca.updatedAt = time.Now().UTC() }
func (ca *IntermediateCA) SetCrlDistributionPoint(dp, url string)  { ca.crlDistributionPoint = dp; ca.crlDistributionURL = url; ca.updatedAt = time.Now().UTC() }
func (ca *IntermediateCA) SetNextCrlAt(t time.Time)                { ca.nextCrlAt = &t; ca.updatedAt = time.Now().UTC() }
func (ca *IntermediateCA) SetStatus(s IntermediateCAStatus)        { ca.status = s; ca.updatedAt = time.Now().UTC() }

// ReconstructIntermediateCA restores an intermediate CA from persistence.
func ReconstructIntermediateCA(id, tenantID, parentCaID, name, certificateSerial, certificatePEM, crlDistributionPoint, crlDistributionURL string, nextCrlAt *time.Time, issuedCertificateCount, revokedCertificateCount int64, keyAlgorithm string, maxValidityDays int32, autoRenewal bool, caConfig map[string]string, status IntermediateCAStatus, createdAt, updatedAt time.Time, createdBy string) *IntermediateCA {
	return &IntermediateCA{
		id:                      id,
		tenantID:                tenantID,
		parentCaID:              parentCaID,
		name:                    name,
		certificateSerial:       certificateSerial,
		certificatePEM:          certificatePEM,
		crlDistributionPoint:    crlDistributionPoint,
		crlDistributionURL:      crlDistributionURL,
		nextCrlAt:               nextCrlAt,
		issuedCertificateCount:  issuedCertificateCount,
		revokedCertificateCount: revokedCertificateCount,
		keyAlgorithm:            keyAlgorithm,
		maxValidityDays:         maxValidityDays,
		autoRenewal:             autoRenewal,
		caConfig:                caConfig,
		status:                  status,
		createdAt:               createdAt,
		updatedAt:               updatedAt,
		createdBy:               createdBy,
	}
}
