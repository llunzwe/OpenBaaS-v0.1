package domain

import (
	"fmt"
	"math"
	"time"
)

const (
	// HumanCertificateGracePeriod is the renewal grace period for human identities (60 days).
	HumanCertificateGracePeriod = 60 * 24 * time.Hour
	// ServiceCertificateGracePeriod is the renewal grace period for service identities (14 days).
	ServiceCertificateGracePeriod = 14 * 24 * time.Hour
	// CRLMinCacheDuration is the minimum time a CRL should be cached.
	CRLMinCacheDuration = 48 * time.Hour
	// CRLMaxStaleness is the maximum acceptable staleness for a cached CRL.
	CRLMaxStaleness = 72 * time.Hour
)

// Certificate represents a signed X.509 certificate with expiry and identity metadata.
type Certificate struct {
	SerialNumber string
	PEM          string
	NotAfter     time.Time
	IdentityType IdentityType
}

// CRLCacheEntry represents a cached CRL record.
type CRLCacheEntry struct {
	MSPID       string
	CRLDER      []byte
	GeneratedAt time.Time
	ExpiresAt   time.Time
	CachedAt    time.Time
}

// DaysUntilExpiry returns the number of whole days until the certificate expires.
// Returns a negative value if the certificate has already expired.
func (c *Certificate) DaysUntilExpiry() int {
	if c.NotAfter.IsZero() {
		return 0
	}
	return int(math.Ceil(time.Until(c.NotAfter).Hours() / 24))
}

// IsWithinGracePeriod returns true if the certificate is within its identity-type
// specific grace period before expiry.
func (c *Certificate) IsWithinGracePeriod() bool {
	grace := c.gracePeriod()
	if grace == 0 || c.NotAfter.IsZero() {
		return false
	}
	return time.Until(c.NotAfter) <= grace
}

// gracePeriod selects the appropriate grace period based on identity type.
func (c *Certificate) gracePeriod() time.Duration {
	switch c.IdentityType {
	case IdentityTypeUser, IdentityTypeAdmin, IdentityTypeClient:
		return HumanCertificateGracePeriod
	case IdentityTypeService, IdentityTypePeer, IdentityTypeOrderer:
		return ServiceCertificateGracePeriod
	default:
		return HumanCertificateGracePeriod
	}
}

// ValidateGracePeriod returns an error if the certificate is not within its grace period.
func (c *Certificate) ValidateGracePeriod() error {
	if c.NotAfter.IsZero() {
		return fmt.Errorf("certificate has no expiry date")
	}
	if c.IsWithinGracePeriod() {
		return nil
	}
	return fmt.Errorf("certificate is outside the %v grace period (expires %s)", c.gracePeriod(), c.NotAfter.Format(time.RFC3339))
}
