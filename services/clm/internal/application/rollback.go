package application

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// RollbackChaincodeCommand encapsulates the inputs for rolling back chaincode.
type RollbackChaincodeCommand struct {
	DeploymentID  string
	TargetVersion string
	ChannelID     string
	Actor         string
}

// RollbackChaincodeHandler orchestrates chaincode rollback.
type RollbackChaincodeHandler struct {
	deployments domain.DeploymentRepository
	audit       domain.AuditLogger
}

// NewRollbackChaincodeHandler constructs the handler with its dependencies.
func NewRollbackChaincodeHandler(
	deployments domain.DeploymentRepository,
	audit domain.AuditLogger,
) *RollbackChaincodeHandler {
	return &RollbackChaincodeHandler{
		deployments: deployments,
		audit:       audit,
	}
}

// Handle executes the rollback chaincode use case.
func (h *RollbackChaincodeHandler) Handle(ctx context.Context, cmd RollbackChaincodeCommand) (*domain.DeploymentRecord, error) {
	if cmd.DeploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}
	if cmd.TargetVersion == "" {
		return nil, fmt.Errorf("target_version is required")
	}
	if cmd.ChannelID == "" {
		return nil, fmt.Errorf("channel_id is required")
	}

	// 1. Find deployment
	deployment, err := h.deployments.FindByID(ctx, cmd.DeploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment lookup failed: %w", err)
	}

	// 2. Rollback
	if err := deployment.Rollback(cmd.TargetVersion, cmd.ChannelID); err != nil {
		return nil, fmt.Errorf("rollback failed: %w", err)
	}

	// 3. Persist
	if err := h.deployments.Save(ctx, deployment); err != nil {
		return nil, fmt.Errorf("deployment persistence failed: %w", err)
	}

	// 4. Audit
	actor := cmd.Actor
	if actor == "" {
		actor = "system"
	}
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    deployment.ID(),
		Action:      "CHAINCODE_ROLLBACK",
		Actor:       actor,
		PayloadHash: deployment.PackageChecksum(),
	}); err != nil {
		slog.Default().Warn("audit log failed", "error", err, "deployment_id", deployment.ID())
	}

	return deployment, nil
}
