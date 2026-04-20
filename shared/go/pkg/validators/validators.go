package validators

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	mspIDRegex      = regexp.MustCompile(`^[A-Z][a-zA-Z0-9]*MSP$`)
	spiffeIDRegex   = regexp.MustCompile(`^spiffe://baas\.zw(/[a-z0-9-]+)+$`)
	enrollmentRegex = regexp.MustCompile(`^[a-zA-Z0-9._@-]+$`)
	channelIDRegex  = regexp.MustCompile(`^[a-z][a-z0-9-]{2,63}$`)
)

// ValidateMSPID checks MSP identifier format: [A-Z][a-zA-Z0-9]*MSP, max 64 chars.
func ValidateMSPID(mspID string) error {
	if len(mspID) == 0 || len(mspID) > 64 {
		return fmt.Errorf("msp_id must be 1-64 characters")
	}
	if !mspIDRegex.MatchString(mspID) {
		return fmt.Errorf("msp_id must match format [A-Z][a-zA-Z0-9]*MSP")
	}
	return nil
}

// ValidateSPIFFEID checks SPIFFE URI format.
func ValidateSPIFFEID(spiffeID string) error {
	if !spiffeIDRegex.MatchString(spiffeID) {
		return fmt.Errorf("invalid SPIFFE ID format: %s", spiffeID)
	}
	return nil
}

// ValidateEnrollmentID checks enrollment identifier format.
func ValidateEnrollmentID(enrollmentID string) error {
	if len(enrollmentID) == 0 || len(enrollmentID) > 256 {
		return fmt.Errorf("enrollment_id must be 1-256 characters")
	}
	if !enrollmentRegex.MatchString(enrollmentID) {
		return fmt.Errorf("enrollment_id contains invalid characters")
	}
	return nil
}

// ValidateChannelID checks DNS-compatible channel identifier.
func ValidateChannelID(channelID string) error {
	if !channelIDRegex.MatchString(channelID) {
		return fmt.Errorf("channel_id must be DNS-compatible: [a-z][a-z0-9-]{2,63}")
	}
	return nil
}

// ValidateNotEmpty checks that a string is not empty after trimming.
func ValidateNotEmpty(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", name)
	}
	return nil
}
