package domain

import (
	"fmt"
	"time"
)

// ApprovalType classifies the kind of approval.
type ApprovalType string

const (
	ApprovalTypeTenantAdmin     ApprovalType = "TENANT_ADMIN"
	ApprovalTypeSecurityOfficer ApprovalType = "SECURITY_OFFICER"
	ApprovalTypeAutoCI          ApprovalType = "AUTO_CI"
	ApprovalTypeBaaSOperator    ApprovalType = "BAAS_OPERATOR"
)

// Approval is a value object representing a single approval.
type Approval struct {
	organization     string
	approverSpiffeID string
	signature        []byte
	approvedAt       time.Time
	approvalType     ApprovalType
	deploymentID     string
}

// NewApproval creates a new approval with validation.
func NewApproval(organization, approverSpiffeID string, signature []byte, approvalType ApprovalType, deploymentID string) (*Approval, error) {
	if organization == "" {
		return nil, fmt.Errorf("organization is required")
	}
	if approverSpiffeID == "" {
		return nil, fmt.Errorf("approver_spiffe_id is required")
	}
	if len(signature) == 0 {
		return nil, fmt.Errorf("signature is required")
	}
	if approvalType == "" {
		return nil, fmt.Errorf("approval_type is required")
	}
	if deploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}

	return &Approval{
		organization:     organization,
		approverSpiffeID: approverSpiffeID,
		signature:        signature,
		approvedAt:       time.Now().UTC(),
		approvalType:     approvalType,
		deploymentID:     deploymentID,
	}, nil
}

// Organization returns the approving organization.
func (a *Approval) Organization() string { return a.organization }

// ApproverSpiffeID returns the approver's SPIFFE ID.
func (a *Approval) ApproverSpiffeID() string { return a.approverSpiffeID }

// Signature returns the approval signature.
func (a *Approval) Signature() []byte { return a.signature }

// ApprovedAt returns the approval timestamp.
func (a *Approval) ApprovedAt() time.Time { return a.approvedAt }

// ApprovalType returns the type of approval.
func (a *Approval) ApprovalType() ApprovalType { return a.approvalType }

// DeploymentID returns the associated deployment ID.
func (a *Approval) DeploymentID() string { return a.deploymentID }

// ReconstructApproval restores an approval from persistence without validation.
func ReconstructApproval(organization, approverSpiffeID string, signature []byte, approvedAt time.Time, approvalType ApprovalType, deploymentID string) *Approval {
	return &Approval{
		organization:     organization,
		approverSpiffeID: approverSpiffeID,
		signature:        signature,
		approvedAt:       approvedAt,
		approvalType:     approvalType,
		deploymentID:     deploymentID,
	}
}
