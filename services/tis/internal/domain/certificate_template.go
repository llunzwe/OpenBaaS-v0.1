package domain

import (
	"fmt"
	"time"
)

// CertificateTemplate represents a template for issuing certificates.
type CertificateTemplate struct {
	id                   string
	name                 string
	identityType         IdentityType
	keyAlgorithm         string
	signatureHash        string
	maxValidityDays      int32
	keyUsage             []string
	extendedKeyUsage     []string
	requireSan           bool
	autoRenewal          bool
	renewalTriggerDays   int32
	createdAt            time.Time
	tenantID             string
	requireHardwareToken bool
	policyOids           map[string]string
}

// NewCertificateTemplate creates a new certificate template.
func NewCertificateTemplate(tenantID, name string, identityType IdentityType, keyAlgorithm string, maxValidityDays int32) (*CertificateTemplate, error) {
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if maxValidityDays <= 0 {
		maxValidityDays = 365
	}
	now := time.Now().UTC()
	return &CertificateTemplate{
		tenantID:        tenantID,
		name:            name,
		identityType:    identityType,
		keyAlgorithm:    keyAlgorithm,
		maxValidityDays: maxValidityDays,
		createdAt:       now,
	}, nil
}

func (t *CertificateTemplate) ID() string                { return t.id }
func (t *CertificateTemplate) Name() string              { return t.name }
func (t *CertificateTemplate) IdentityType() IdentityType { return t.identityType }
func (t *CertificateTemplate) KeyAlgorithm() string      { return t.keyAlgorithm }
func (t *CertificateTemplate) SignatureHash() string     { return t.signatureHash }
func (t *CertificateTemplate) MaxValidityDays() int32    { return t.maxValidityDays }
func (t *CertificateTemplate) KeyUsage() []string        { return t.keyUsage }
func (t *CertificateTemplate) ExtendedKeyUsage() []string { return t.extendedKeyUsage }
func (t *CertificateTemplate) RequireSan() bool          { return t.requireSan }
func (t *CertificateTemplate) AutoRenewal() bool         { return t.autoRenewal }
func (t *CertificateTemplate) RenewalTriggerDays() int32 { return t.renewalTriggerDays }
func (t *CertificateTemplate) CreatedAt() time.Time      { return t.createdAt }
func (t *CertificateTemplate) TenantID() string          { return t.tenantID }
func (t *CertificateTemplate) RequireHardwareToken() bool { return t.requireHardwareToken }
func (t *CertificateTemplate) PolicyOids() map[string]string { return t.policyOids }

func (t *CertificateTemplate) SetID(id string) { t.id = id }

// ReconstructCertificateTemplate restores a template from persistence.
func ReconstructCertificateTemplate(id, name string, identityType IdentityType, keyAlgorithm, signatureHash string, maxValidityDays int32, keyUsage, extendedKeyUsage []string, requireSan, autoRenewal bool, renewalTriggerDays int32, createdAt time.Time, tenantID string, requireHardwareToken bool, policyOids map[string]string) *CertificateTemplate {
	return &CertificateTemplate{
		id:                   id,
		name:                 name,
		identityType:         identityType,
		keyAlgorithm:         keyAlgorithm,
		signatureHash:        signatureHash,
		maxValidityDays:      maxValidityDays,
		keyUsage:             keyUsage,
		extendedKeyUsage:     extendedKeyUsage,
		requireSan:           requireSan,
		autoRenewal:          autoRenewal,
		renewalTriggerDays:   renewalTriggerDays,
		createdAt:            createdAt,
		tenantID:             tenantID,
		requireHardwareToken: requireHardwareToken,
		policyOids:           policyOids,
	}
}
