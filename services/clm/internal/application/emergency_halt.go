package application

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// EmergencyHaltCommand encapsulates the inputs for emergency halt.
type EmergencyHaltCommand struct {
	DeploymentID string
	ChaincodeID  string
	Reason       string
	ChannelID    string
	Actor        string
}

// EmergencyHaltHandler orchestrates emergency halt.
type EmergencyHaltHandler struct {
	deployments domain.DeploymentRepository
	audit       domain.AuditLogger
	events      domain.EventPublisher
}

// NewEmergencyHaltHandler constructs the handler with its dependencies.
func NewEmergencyHaltHandler(
	deployments domain.DeploymentRepository,
	audit domain.AuditLogger,
	events domain.EventPublisher,
) *EmergencyHaltHandler {
	return &EmergencyHaltHandler{
		deployments: deployments,
		audit:       audit,
		events:      events,
	}
}

// Handle executes the emergency halt use case.
func (h *EmergencyHaltHandler) Handle(ctx context.Context, cmd EmergencyHaltCommand) (*domain.DeploymentRecord, error) {
	if cmd.DeploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}
	if cmd.Reason == "" {
		return nil, fmt.Errorf("reason is required")
	}

	// 1. Find deployment
	deployment, err := h.deployments.FindByID(ctx, cmd.DeploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment lookup failed: %w", err)
	}

	// 2. Halt
	if err := deployment.EmergencyHalt(); err != nil {
		return nil, fmt.Errorf("emergency halt failed: %w", err)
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
		EntityID: deployment.ID(),
		Action:   "EMERGENCY_HALT",
		Actor:    actor,
		PayloadHash: []byte(cmd.Reason),
	}); err != nil {
		slog.Default().Warn("audit log failed", "error", err, "deployment_id", deployment.ID())
	}

	// 5. Publish domain event
	if err := h.events.PublishEmergencyHalt(ctx, domain.EmergencyHaltEvent{
		DeploymentID: deployment.ID(),
		ChaincodeID:  deployment.ChaincodeID(),
		Reason:       cmd.Reason,
		ChannelID:    deployment.ChannelID(),
	}); err != nil {
		slog.Default().Warn("event publish failed", "error", err, "deployment_id", deployment.ID())
	}

	return deployment, nil
}

// EmergencyResumeCommand encapsulates the inputs for emergency resume.
type EmergencyResumeCommand struct {
	DeploymentID string
	Actor        string
}

// EmergencyResumeHandler orchestrates emergency resume.
type EmergencyResumeHandler struct {
	deployments domain.DeploymentRepository
	audit       domain.AuditLogger
}

// NewEmergencyResumeHandler constructs the handler with its dependencies.
func NewEmergencyResumeHandler(
	deployments domain.DeploymentRepository,
	audit domain.AuditLogger,
) *EmergencyResumeHandler {
	return &EmergencyResumeHandler{
		deployments: deployments,
		audit:       audit,
	}
}

// Handle executes the emergency resume use case.
func (h *EmergencyResumeHandler) Handle(ctx context.Context, cmd EmergencyResumeCommand) (*domain.DeploymentRecord, error) {
	if cmd.DeploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}

	// 1. Find deployment
	deployment, err := h.deployments.FindByID(ctx, cmd.DeploymentID)
	if err != nil {
		return nil, fmt.Errorf("deployment lookup failed: %w", err)
	}

	// 2. Resume
	if err := deployment.EmergencyResume(); err != nil {
		return nil, fmt.Errorf("emergency resume failed: %w", err)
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
		Action:      "EMERGENCY_RESUME",
		Actor:       actor,
		PayloadHash: deployment.PackageChecksum(),
	}); err != nil {
		slog.Default().Warn("audit log failed", "error", err, "deployment_id", deployment.ID())
	}

	return deployment, nil
}
