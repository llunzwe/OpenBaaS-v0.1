package application

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// InstallChaincodeCommand encapsulates the inputs for installing chaincode.
type InstallChaincodeCommand struct {
	PackageID   string
	TargetPeers []string
	Actor       string
}

// InstallChaincodeHandler orchestrates chaincode installation.
type InstallChaincodeHandler struct {
	packages    domain.PackageRepository
	deployments domain.DeploymentRepository
	audit       domain.AuditLogger
	events      domain.EventPublisher
}

// NewInstallChaincodeHandler constructs the handler with its dependencies.
func NewInstallChaincodeHandler(
	packages domain.PackageRepository,
	deployments domain.DeploymentRepository,
	audit domain.AuditLogger,
	events domain.EventPublisher,
) *InstallChaincodeHandler {
	return &InstallChaincodeHandler{
		packages:    packages,
		deployments: deployments,
		audit:       audit,
		events:      events,
	}
}

// Handle executes the install chaincode use case.
func (h *InstallChaincodeHandler) Handle(ctx context.Context, cmd InstallChaincodeCommand) (*domain.DeploymentRecord, error) {
	if cmd.PackageID == "" {
		return nil, fmt.Errorf("package_id is required")
	}
	if len(cmd.TargetPeers) == 0 {
		return nil, fmt.Errorf("at least one target peer is required")
	}

	// 1. Find package
	pkg, err := h.packages.FindByID(ctx, cmd.PackageID)
	if err != nil {
		return nil, fmt.Errorf("package lookup failed: %w", err)
	}

	// 2. Create deployment record
	deployment, err := domain.NewDeploymentRecord(
		pkg.ChaincodeID(),
		pkg.Version(),
		"1", // initial sequence
		pkg.TenantID(),
		pkg.ChannelID(),
		cmd.PackageID,
		pkg.Checksum(),
	)
	if err != nil {
		return nil, fmt.Errorf("deployment creation failed: %w", err)
	}

	// 3. Transition to scanning (simulates install step)
	if err := deployment.TransitionToScanning(); err != nil {
		return nil, fmt.Errorf("deployment state transition failed: %w", err)
	}

	// 4. Persist
	if err := h.deployments.Save(ctx, deployment); err != nil {
		return nil, fmt.Errorf("deployment persistence failed: %w", err)
	}

	// 5. Audit
	actor := cmd.Actor
	if actor == "" {
		actor = "system"
	}
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    deployment.ID(),
		Action:      "CHAINCODE_INSTALLED",
		Actor:       actor,
		PayloadHash: pkg.Checksum(),
	}); err != nil {
		slog.Default().Warn("audit log failed", "error", err, "deployment_id", deployment.ID())
	}

	return deployment, nil
}
