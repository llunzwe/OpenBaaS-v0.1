package domain

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/shared/go/pkg/validators"
)

// PackageType represents the kind of chaincode package.
type PackageType string

const (
	PackageTypeSourceArchive  PackageType = "SOURCE_ARCHIVE"
	PackageTypeContainerImage PackageType = "CONTAINER_IMAGE"
	PackageTypePrebuiltBinary PackageType = "PREBUILT_BINARY"
)

// ChaincodePackage is the aggregate root for submitted chaincode packages.
type ChaincodePackage struct {
	id              string
	chaincodeID     string
	version         string
	packageType     PackageType
	checksum        []byte
	packageSize     int64
	language        string
	channelID       string
	tenantID        string
	submittedAt     time.Time
	submittedBy     string
	packageBytesHash []byte
}

// NewChaincodePackage creates a new package with validation.
func NewChaincodePackage(chaincodeID, version string, packageType PackageType, checksum []byte, packageSize int64, language, channelID, tenantID, submittedBy string) (*ChaincodePackage, error) {
	if err := validators.ValidateNotEmpty("chaincode_id", chaincodeID); err != nil {
		return nil, err
	}
	if err := validators.ValidateNotEmpty("version", version); err != nil {
		return nil, err
	}
	if packageType == "" {
		return nil, fmt.Errorf("package_type is required")
	}
	if len(checksum) == 0 {
		return nil, fmt.Errorf("checksum is required")
	}
	if packageSize <= 0 {
		return nil, fmt.Errorf("package_size must be positive")
	}
	if err := validators.ValidateNotEmpty("channel_id", channelID); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	return &ChaincodePackage{
		chaincodeID:  chaincodeID,
		version:      version,
		packageType:  packageType,
		checksum:     checksum,
		packageSize:  packageSize,
		language:     language,
		channelID:    channelID,
		tenantID:     tenantID,
		submittedAt:  now,
		submittedBy:  submittedBy,
	}, nil
}

// ID returns the package ID.
func (p *ChaincodePackage) ID() string { return p.id }

// ChaincodeID returns the chaincode identifier.
func (p *ChaincodePackage) ChaincodeID() string { return p.chaincodeID }

// Version returns the package version.
func (p *ChaincodePackage) Version() string { return p.version }

// PackageType returns the package type.
func (p *ChaincodePackage) Type() PackageType { return p.packageType }

// Checksum returns the SHA-256 checksum.
func (p *ChaincodePackage) Checksum() []byte { return p.checksum }

// PackageSize returns the size in bytes.
func (p *ChaincodePackage) PackageSize() int64 { return p.packageSize }

// Language returns the programming language.
func (p *ChaincodePackage) Language() string { return p.language }

// ChannelID returns the target channel.
func (p *ChaincodePackage) ChannelID() string { return p.channelID }

// TenantID returns the owning tenant.
func (p *ChaincodePackage) TenantID() string { return p.tenantID }

// SubmittedAt returns the submission timestamp.
func (p *ChaincodePackage) SubmittedAt() time.Time { return p.submittedAt }

// SubmittedBy returns the submitter SPIFFE ID.
func (p *ChaincodePackage) SubmittedBy() string { return p.submittedBy }

// PackageBytesHash returns the hash of package bytes.
func (p *ChaincodePackage) PackageBytesHash() []byte { return p.packageBytesHash }

// SetID assigns the package ID (called by repository after persistence).
func (p *ChaincodePackage) SetID(id string) { p.id = id }

// SetPackageBytesHash assigns the package bytes hash.
func (p *ChaincodePackage) SetPackageBytesHash(hash []byte) {
	p.packageBytesHash = hash
}

// ValidateChecksum verifies the provided data against the stored checksum.
func (p *ChaincodePackage) ValidateChecksum(data []byte) error {
	h := sha256.New()
	if _, err := h.Write(data); err != nil {
		return fmt.Errorf("checksum computation failed: %w", err)
	}
	computed := h.Sum(nil)
	if string(computed) != string(p.checksum) {
		return fmt.Errorf("checksum mismatch: computed %x, expected %x", computed, p.checksum)
	}
	return nil
}

// ReconstructChaincodePackage restores a package from persistence without validation.
func ReconstructChaincodePackage(id, chaincodeID, version string, packageType PackageType, checksum []byte, packageSize int64, language, channelID, tenantID, submittedBy string, packageBytesHash []byte, submittedAt time.Time) *ChaincodePackage {
	return &ChaincodePackage{
		id:               id,
		chaincodeID:      chaincodeID,
		version:          version,
		packageType:      packageType,
		checksum:         checksum,
		packageSize:      packageSize,
		language:         language,
		channelID:        channelID,
		tenantID:         tenantID,
		submittedBy:      submittedBy,
		packageBytesHash: packageBytesHash,
		submittedAt:      submittedAt,
	}
}
