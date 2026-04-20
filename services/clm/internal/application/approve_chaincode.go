package application

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// ApproveChaincodeCommand encapsulates the inputs for approving a deployment.
type ApproveChaincodeCommand struct {
	DeploymentID      string
	ApprovalType      domain.ApprovalType
	ApprovalSignature []byte
	Organization      string
	ApproverSpiffeID  string
	Actor             string
}

// ApproveChaincodeHandler orchestrates chaincode approval.
type ApproveChaincodeHandler struct {
	deployments domain.DeploymentRepository
	audit       domain.AuditLogger
	events      domain.EventPublisher
}

// NewApproveChaincodeHandler constructs the handler with its dependencies.
func NewApproveChaincodeHandler(
	deployments domain.DeploymentRepository,
	audit domain.AuditLogger,
	events domain.EventPublisher,
) *ApproveChaincodeHandler {
	return &ApproveChaincodeHandler{
		deployments: deployments,
		audit:       audit,
		events:      events,
	}
}

// Handle executes the approve chaincode use case.
func (h *ApproveChaincodeHandler) Handle(ctx context.Context, cmd ApproveChaincodeCommand) (*domain.DeploymentRecord, error) {
	if cmd.DeploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}
	if len(cmd.ApprovalSignature) == 0 {
		return nil, fmt.Errorf("approval_signature is required")
	}
	if cmd.Organization == "" {
		return nil, fmt.Errorf("organization is required")
	}
	if cmd.ApproverSpiffeID == "" {
		return nil, fmt.Errorf("approver_spiffe_id is required")
	}

	// 1. Find deployment
	deployment, err := h.deployments.FindByID(ctx, cmd.DeploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment lookup failed: %w", err)
	}

	// 2. Ensure deployment is in an approvable state
	if deployment.Status() == domain.DeploymentStatusSubmitted {
		if err := deployment.TransitionToPendingApproval(); err != nil {
			return nil, fmt.Errorf("state transition failed: %w", err)
		}
	}

	// 3. Create approval
	approval, err := domain.NewApproval(
		cmd.Organization,
		cmd.ApproverSpiffeID,
		cmd.ApprovalSignature,
		cmd.ApprovalType,
		cmd.DeploymentID,
	)
	if err != nil {
		return nil, fmt.Errorf("approval creation failed: %w", err)
	}

	// 4. Add approval to deployment
	if err := deployment.AddApproval(*approval); err != nil {
		return nil, fmt.Errorf("approval recording failed: %w", err)
	}

	// 5. Persist
	if err := h.deployments.Save(ctx, deployment); err != nil {
		return nil, fmt.Errorf("deployment persistence failed: %w", err)
	}

	// 6. Audit
	actor := cmd.Actor
	if actor == "" {
		actor = cmd.ApproverSpiffeID
	}
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    deployment.ID(),
		Action:      "DEPLOYMENT_APPROVED",
		Actor:       actor,
		PayloadHash: cmd.ApprovalSignature,
	}); err != nil {
		slog.Default().Warn("audit log failed", "error", err, "deployment_id", deployment.ID())
	}

	return deployment, nil
}
