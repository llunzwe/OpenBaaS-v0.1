package framework

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// Validator provides ISO/IEC 27001/20000 compliant validation and sanitisation.
type Validator struct {
	retentionPolicy time.Duration
}

// NewValidator creates a Validator with the specified retention policy.
func NewValidator(retention time.Duration) *Validator {
	return &Validator{retentionPolicy: retention}
}

// SanitizeSQL performs basic SQL injection mitigation by escaping single quotes.
func (v *Validator) SanitizeSQL(input string) string {
	return strings.ReplaceAll(input, "'", "''")
}

// SanitizeXSS strips common HTML script tags to mitigate XSS.
func (v *Validator) SanitizeXSS(input string) string {
	re := regexp.MustCompile(`(?i)<script[^>]*>.*?</script>`)
	return re.ReplaceAllString(input, "")
}

// PreventPathTraversal rejects paths containing parent directory references.
func (v *Validator) PreventPathTraversal(path string) (string, error) {
	if strings.Contains(path, "..") {
		return "", fmt.Errorf("path traversal detected in %q", path)
	}
	return path, nil
}

// MaskPII replaces values for sensitive keys with a mask string.
func (v *Validator) MaskPII(data map[string]interface{}, piiKeys []string) map[string]interface{} {
	if data == nil {
		return nil
	}
	out := make(map[string]interface{}, len(data))
	set := make(map[string]struct{}, len(piiKeys))
	for _, k := range piiKeys {
		set[strings.ToLower(k)] = struct{}{}
	}
	for k, val := range data {
		if _, ok := set[strings.ToLower(k)]; ok {
			out[k] = "***MASKED***"
		} else {
			out[k] = val
		}
	}
	return out
}

// DetectPII scans map keys for likely personally-identifiable-information patterns.
func (v *Validator) DetectPII(data map[string]interface{}) []string {
	var found []string
	patterns := []string{"password", "secret", "ssn", "passport", "nationalid", "dob", "email", "phone"}
	for k := range data {
		lower := strings.ToLower(k)
		for _, p := range patterns {
			if strings.Contains(lower, p) {
				found = append(found, k)
				break
			}
		}
	}
	return found
}

// GenerateAuditRecord creates a compliance AuditRecord.
func (v *Validator) GenerateAuditRecord(actor, action, resource, outcome string, details map[string]string) domain.AuditRecord {
	return domain.AuditRecord{
		RecordID:  fmt.Sprintf("audit-%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
		Actor:     actor,
		Action:    action,
		Resource:  resource,
		Outcome:   outcome,
		Details:   details,
	}
}

// VerifyEncryptionAtRest returns an error if encryption at rest is not enabled.
func (v *Validator) VerifyEncryptionAtRest(enabled bool) error {
	if !enabled {
		return fmt.Errorf("encryption at rest is not enabled")
	}
	return nil
}

// VerifyEncryptionInTransit returns an error if encryption in transit is not enabled.
func (v *Validator) VerifyEncryptionInTransit(enabled bool) error {
	if !enabled {
		return fmt.Errorf("encryption in transit is not enabled")
	}
	return nil
}
