package application

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// CommitChaincodeCommand encapsulates the inputs for committing a deployment.
type CommitChaincodeCommand struct {
	DeploymentID string
	CommittedBy  string
	BlockNumber  string
}

// CommitChaincodeHandler orchestrates chaincode commit.
type CommitChaincodeHandler struct {
	deployments domain.DeploymentRepository
	audit       domain.AuditLogger
	events      domain.EventPublisher
}

// NewCommitChaincodeHandler constructs the handler with its dependencies.
func NewCommitChaincodeHandler(
	deployments domain.DeploymentRepository,
	audit domain.AuditLogger,
	events domain.EventPublisher,
) *CommitChaincodeHandler {
	return &CommitChaincodeHandler{
		deployments: deployments,
		audit:       audit,
		events:      events,
	}
}

// Handle executes the commit chaincode use case.
func (h *CommitChaincodeHandler) Handle(ctx context.Context, cmd CommitChaincodeCommand) (*domain.DeploymentRecord, error) {
	if cmd.DeploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}

	// 1. Find deployment
	deployment, err := h.deployments.FindByID(ctx, cmd.DeploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment lookup failed: %w", err)
	}

	// 2. Commit
	if err := deployment.Commit(cmd.CommittedBy, cmd.BlockNumber); err != nil {
		return nil, fmt.Errorf("commit failed: %w", err)
	}

	// 3. Persist
	if err := h.deployments.Save(ctx, deployment); err != nil {
		return nil, fmt.Errorf("deployment persistence failed: %w", err)
	}

	// 4. Audit
	actor := cmd.CommittedBy
	if actor == "" {
		actor = "system"
	}
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    deployment.ID(),
		Action:      "CHAINCODE_COMMITTED",
		Actor:       actor,
		PayloadHash: deployment.PackageChecksum(),
	}); err != nil {
		slog.Default().Warn("audit log failed", "error", err, "deployment_id", deployment.ID())
	}

	// 5. Publish domain event
	if err := h.events.PublishDeploymentCommitted(ctx, domain.DeploymentCommittedEvent{
		DeploymentID: deployment.ID(),
		ChaincodeID:  deployment.ChaincodeID(),
		Version:      deployment.Version(),
		ChannelID:    deployment.ChannelID(),
		TenantID:     deployment.TenantID(),
	}); err != nil {
		slog.Default().Warn("event publish failed", "error", err, "deployment_id", deployment.ID())
	}

	return deployment, nil
}
