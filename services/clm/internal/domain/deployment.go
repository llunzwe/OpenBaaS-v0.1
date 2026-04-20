package domain

import (
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/shared/go/pkg/validators"
)

// DeploymentStatus represents the lifecycle state of a deployment.
type DeploymentStatus string

const (
	DeploymentStatusSubmitted        DeploymentStatus = "SUBMITTED"
	DeploymentStatusScanning         DeploymentStatus = "SCANNING"
	DeploymentStatusPendingApproval  DeploymentStatus = "PENDING_APPROVAL"
	DeploymentStatusApprovedTenant   DeploymentStatus = "APPROVED_TENANT"
	DeploymentStatusApprovedSecurity DeploymentStatus = "APPROVED_SECURITY"
	DeploymentStatusCommitted        DeploymentStatus = "COMMITTED"
	DeploymentStatusRejected         DeploymentStatus = "REJECTED"
	DeploymentStatusHalted           DeploymentStatus = "HALTED"
	DeploymentStatusDeprecated       DeploymentStatus = "DEPRECATED"
	DeploymentStatusRollingBack      DeploymentStatus = "ROLLING_BACK"
)

// DeploymentRecord is the aggregate root for chaincode deployments.
type DeploymentRecord struct {
	id              string
	chaincodeID     string
	version         string
	sequence        string
	status          DeploymentStatus
	packageChecksum []byte
	committedBlock  string
	tenantID        string
	channelID       string
	submittedAt     time.Time
	committedAt     *time.Time
	committedBy     string
	packageID       string
	definitionHash  []byte
	approvals       []Approval
}

// NewDeploymentRecord creates a new deployment with validation.
func NewDeploymentRecord(chaincodeID, version, sequence, tenantID, channelID, packageID string, packageChecksum []byte) (*DeploymentRecord, error) {
	if err := validators.ValidateNotEmpty("chaincode_id", chaincodeID); err != nil {
		return nil, err
	}
	if err := validators.ValidateNotEmpty("version", version); err != nil {
		return nil, err
	}
	if err := validators.ValidateNotEmpty("channel_id", channelID); err != nil {
		return nil, err
	}
	if len(packageChecksum) == 0 {
		return nil, fmt.Errorf("package_checksum is required")
	}

	now := time.Now().UTC()
	return &DeploymentRecord{
		chaincodeID:     chaincodeID,
		version:         version,
		sequence:        sequence,
		status:          DeploymentStatusSubmitted,
		packageChecksum: packageChecksum,
		tenantID:        tenantID,
		channelID:       channelID,
		packageID:       packageID,
		submittedAt:     now,
		approvals:       make([]Approval, 0),
	}, nil
}

// ID returns the deployment ID.
func (d *DeploymentRecord) ID() string { return d.id }

// ChaincodeID returns the chaincode identifier.
func (d *DeploymentRecord) ChaincodeID() string { return d.chaincodeID }

// Version returns the deployment version.
func (d *DeploymentRecord) Version() string { return d.version }

// Sequence returns the sequence number.
func (d *DeploymentRecord) Sequence() string { return d.sequence }

// Status returns the current deployment status.
func (d *DeploymentRecord) Status() DeploymentStatus { return d.status }

// PackageChecksum returns the package checksum.
func (d *DeploymentRecord) PackageChecksum() []byte { return d.packageChecksum }

// TenantID returns the tenant ID.
func (d *DeploymentRecord) TenantID() string { return d.tenantID }

// ChannelID returns the channel ID.
func (d *DeploymentRecord) ChannelID() string { return d.channelID }

// SubmittedAt returns the submission timestamp.
func (d *DeploymentRecord) SubmittedAt() time.Time { return d.submittedAt }

// CommittedAt returns the commit timestamp.
func (d *DeploymentRecord) CommittedAt() *time.Time { return d.committedAt }

// CommittedBy returns the committer SPIFFE ID.
func (d *DeploymentRecord) CommittedBy() string { return d.committedBy }

// PackageID returns the package identifier.
func (d *DeploymentRecord) PackageID() string { return d.packageID }

// DefinitionHash returns the definition hash.
func (d *DeploymentRecord) DefinitionHash() []byte { return d.definitionHash }

// CommittedBlock returns the committed block number.
func (d *DeploymentRecord) CommittedBlock() string { return d.committedBlock }

// Approvals returns the current approvals.
func (d *DeploymentRecord) Approvals() []Approval { return d.approvals }

// SetID assigns the deployment ID (called by repository after persistence).
func (d *DeploymentRecord) SetID(id string) { d.id = id }

// TransitionToScanning moves the deployment from SUBMITTED to SCANNING.
func (d *DeploymentRecord) TransitionToScanning() error {
	if d.status != DeploymentStatusSubmitted {
		return fmt.Errorf("deployment must be SUBMITTED to start scanning, current status: %s", d.status)
	}
	d.status = DeploymentStatusScanning
	return nil
}

// TransitionToPendingApproval moves the deployment to PENDING_APPROVAL.
func (d *DeploymentRecord) TransitionToPendingApproval() error {
	if d.status != DeploymentStatusScanning {
		return fmt.Errorf("deployment must be SCANNING to transition to pending approval, current status: %s", d.status)
	}
	d.status = DeploymentStatusPendingApproval
	return nil
}

// AddApproval records an approval and advances status if both approvals received.
func (d *DeploymentRecord) AddApproval(approval Approval) error {
	if d.status != DeploymentStatusPendingApproval && d.status != DeploymentStatusApprovedTenant && d.status != DeploymentStatusApprovedSecurity {
		return fmt.Errorf("deployment must be in an approval state to add approval, current status: %s", d.status)
	}

	// Four-eyes principle: prevent duplicate approval types
	for _, existing := range d.approvals {
		if existing.ApprovalType() == approval.ApprovalType() {
			return fmt.Errorf("approval type %s already recorded", approval.ApprovalType())
		}
	}

	d.approvals = append(d.approvals, approval)

	// Track which approval types we have
	hasTenant := false
	hasSecurity := false
	for _, a := range d.approvals {
		switch a.ApprovalType() {
		case ApprovalTypeTenantAdmin:
			hasTenant = true
		case ApprovalTypeSecurityOfficer:
			hasSecurity = true
		}
	}

	if hasTenant && hasSecurity {
		// both approvals present; keep status in an approvable state until explicit Commit
		d.status = DeploymentStatusApprovedTenant
	} else if hasTenant {
		d.status = DeploymentStatusApprovedTenant
	} else if hasSecurity {
		d.status = DeploymentStatusApprovedSecurity
	}

	return nil
}

// Commit marks the deployment as committed.
func (d *DeploymentRecord) Commit(committedBy string, block string) error {
	// Require both tenant and security approval
	if !d.IsFullyApproved() {
		return fmt.Errorf("both tenant and security approvals are required before commit")
	}

	now := time.Now().UTC()
	d.status = DeploymentStatusCommitted
	d.committedBy = committedBy
	d.committedAt = &now
	d.committedBlock = block
	return nil
}

// EmergencyHalt transitions any active state to HALTED.
func (d *DeploymentRecord) EmergencyHalt() error {
	switch d.status {
	case DeploymentStatusSubmitted, DeploymentStatusScanning, DeploymentStatusPendingApproval,
		DeploymentStatusApprovedTenant, DeploymentStatusApprovedSecurity, DeploymentStatusCommitted:
		d.status = DeploymentStatusHalted
		return nil
	case DeploymentStatusHalted:
		return fmt.Errorf("deployment is already halted")
	default:
		return fmt.Errorf("cannot halt deployment in status %s", d.status)
	}
}

// EmergencyResume transitions HALTED back to PENDING_APPROVAL.
func (d *DeploymentRecord) EmergencyResume() error {
	if d.status != DeploymentStatusHalted {
		return fmt.Errorf("deployment must be HALTED to resume, current status: %s", d.status)
	}
	d.status = DeploymentStatusPendingApproval
	return nil
}

// Rollback transitions to ROLLING_BACK after validating target version and channel.
func (d *DeploymentRecord) Rollback(targetVersion, channelID string) error {
	if d.channelID != channelID {
		return fmt.Errorf("channel mismatch: deployment on %s, rollback requested for %s", d.channelID, channelID)
	}
	if d.version == targetVersion {
		return fmt.Errorf("rollback target version must differ from current version")
	}
	if d.status != DeploymentStatusCommitted && d.status != DeploymentStatusHalted {
		return fmt.Errorf("deployment must be COMMITTED or HALTED to rollback, current status: %s", d.status)
	}
	d.status = DeploymentStatusRollingBack
	return nil
}

// IsFullyApproved checks if both required approvals are present.
func (d *DeploymentRecord) IsFullyApproved() bool {
	hasTenant := false
	hasSecurity := false
	for _, a := range d.approvals {
		switch a.ApprovalType() {
		case ApprovalTypeTenantAdmin:
			hasTenant = true
		case ApprovalTypeSecurityOfficer:
			hasSecurity = true
		}
	}
	return hasTenant && hasSecurity
}

// ReconstructDeploymentRecord restores a deployment from persistence without validation.
func ReconstructDeploymentRecord(id, chaincodeID, version, sequence string, status DeploymentStatus, packageChecksum []byte, committedBlock, tenantID, channelID string, submittedAt time.Time, committedAt *time.Time, committedBy, packageID string, definitionHash []byte, approvals []Approval) *DeploymentRecord {
	return &DeploymentRecord{
		id:              id,
		chaincodeID:     chaincodeID,
		version:         version,
		sequence:        sequence,
		status:          status,
		packageChecksum: packageChecksum,
		committedBlock:  committedBlock,
		tenantID:        tenantID,
		channelID:       channelID,
		submittedAt:     submittedAt,
		committedAt:     committedAt,
		committedBy:     committedBy,
		packageID:       packageID,
		definitionHash:  definitionHash,
		approvals:       approvals,
	}
}
