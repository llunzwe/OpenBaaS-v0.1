package application

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// SubmitPackageCommand encapsulates the inputs for submitting a chaincode package.
type SubmitPackageCommand struct {
	ChaincodeID    string
	Version        string
	PackageTarball []byte
	Language       string
	ChannelID      string
	PackageType    domain.PackageType
	TenantID       string
	SubmittedBy    string
	CorrelationID  string
}

// SubmitPackageHandler orchestrates chaincode package submission.
type SubmitPackageHandler struct {
	packages    domain.PackageRepository
	audit       domain.AuditLogger
	events      domain.EventPublisher
	idempotency domain.IdempotencyStore
}

// NewSubmitPackageHandler constructs the handler with its dependencies.
func NewSubmitPackageHandler(
	packages domain.PackageRepository,
	audit domain.AuditLogger,
	events domain.EventPublisher,
	idempotency domain.IdempotencyStore,
) *SubmitPackageHandler {
	return &SubmitPackageHandler{
		packages:    packages,
		audit:       audit,
		events:      events,
		idempotency: idempotency,
	}
}

// Handle executes the submit package use case.
func (h *SubmitPackageHandler) Handle(ctx context.Context, cmd SubmitPackageCommand) (*domain.ChaincodePackage, error) {
	// 0. Idempotency check
	if cmd.CorrelationID != "" {
		existingID, err := h.idempotency.GetPackageID(ctx, cmd.CorrelationID)
		if err != nil {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if existingID != "" {
			pkg, err := h.packages.FindByID(ctx, existingID)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch idempotent package: %w", err)
			}
			return pkg, nil
		}
	}

	// 1. Compute checksum
	checksum := computeChecksum(cmd.PackageTarball)

	// 2. Create domain aggregate
	pkg, err := domain.NewChaincodePackage(
		cmd.ChaincodeID,
		cmd.Version,
		cmd.PackageType,
		checksum,
		int64(len(cmd.PackageTarball)),
		cmd.Language,
		cmd.ChannelID,
		cmd.TenantID,
		cmd.SubmittedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("package creation failed: %w", err)
	}

	// 3. Validate checksum
	if err := pkg.ValidateChecksum(cmd.PackageTarball); err != nil {
		return nil, fmt.Errorf("checksum validation failed: %w", err)
	}

	pkg.SetPackageBytesHash(checksum)

	// 4. Persist
	if err := h.packages.Save(ctx, pkg); err != nil {
		return nil, fmt.Errorf("package persistence failed: %w", err)
	}

	// 5. Record idempotency
	if cmd.CorrelationID != "" {
		if err := h.idempotency.SetPackageID(ctx, cmd.CorrelationID, pkg.ID()); err != nil {
			slog.Default().Warn("idempotency store failed", "error", err, "package_id", pkg.ID())
		}
	}

	// 6. Audit
	actor := cmd.SubmittedBy
	if actor == "" {
		actor = "system"
	}
	if err := h.audit.LogEvent(ctx, domain.AuditEvent{
		EntityID:    pkg.ID(),
		Action:      "PACKAGE_SUBMITTED",
		Actor:       actor,
		PayloadHash: computeChecksum([]byte(cmd.ChaincodeID + "@" + cmd.Version)),
	}); err != nil {
		logger := slog.Default()
		logger.Warn("audit log failed", "error", err, "package_id", pkg.ID())
	}

	// 7. Publish domain event
	if err := h.events.PublishPackageSubmitted(ctx, domain.PackageSubmittedEvent{
		PackageID:   pkg.ID(),
		ChaincodeID: pkg.ChaincodeID(),
		Version:     pkg.Version(),
		TenantID:    pkg.TenantID(),
	}); err != nil {
		logger := slog.Default()
		logger.Warn("event publish failed", "error", err, "package_id", pkg.ID())
	}

	return pkg, nil
}

func computeChecksum(data []byte) []byte {
	h := sha256.New()
	_, _ = h.Write(data)
	return h.Sum(nil)
}
