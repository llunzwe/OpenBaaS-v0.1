package application

import (
	"fmt"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// CertificateLifecycleHandler orchestrates certificate expiry checks and grace-period validation.
type CertificateLifecycleHandler struct{}

// NewCertificateLifecycleHandler creates a new certificate lifecycle handler.
func NewCertificateLifecycleHandler() *CertificateLifecycleHandler {
	return &CertificateLifecycleHandler{}
}

// CheckExpiry returns the number of days until expiry and whether the certificate
// is within its grace period.
func (h *CertificateLifecycleHandler) CheckExpiry(cert *domain.Certificate) (days int, grace bool, err error) {
	if cert == nil {
		return 0, false, fmt.Errorf("certificate is nil")
	}
	if cert.NotAfter.IsZero() {
		return 0, false, fmt.Errorf("certificate has no expiry date")
	}
	days = cert.DaysUntilExpiry()
	grace = cert.IsWithinGracePeriod()
	return days, grace, nil
}

// ValidateGracePeriod returns an error if the certificate is outside its grace period.
func (h *CertificateLifecycleHandler) ValidateGracePeriod(cert *domain.Certificate) error {
	if cert == nil {
		return fmt.Errorf("certificate is nil")
	}
	return cert.ValidateGracePeriod()
}

// ShouldWarn returns whether a warning should be raised and the warning level.
// Warnings are triggered at 90, 60, and 30 days before expiry.
func (h *CertificateLifecycleHandler) ShouldWarn(cert *domain.Certificate) (warn bool, level string) {
	if cert == nil || cert.NotAfter.IsZero() {
		return false, ""
	}
	days := cert.DaysUntilExpiry()
	if days <= 0 {
		return true, "critical"
	}
	if days <= 30 {
		return true, "critical"
	}
	if days <= 60 {
		return true, "warning"
	}
	if days <= 90 {
		return true, "info"
	}
	return false, ""
}
