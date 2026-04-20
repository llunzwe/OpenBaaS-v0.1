package audit

import (
	"context"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
	sharedaudit "github.com/sovereign-baas-kernel/shared/go/pkg/audit"
)

// Adapter wraps the shared audit.Logger to implement domain.AuditLogger.
type Adapter struct {
	inner   sharedaudit.Logger
	service string
}

// NewAdapter creates a domain-compatible audit logger.
func NewAdapter(inner sharedaudit.Logger) *Adapter {
	return &Adapter{inner: inner, service: "clm"}
}

// LogEvent implements domain.AuditLogger by converting domain.AuditEvent to shared audit.Event.
func (a *Adapter) LogEvent(ctx context.Context, event domain.AuditEvent) error {
	return a.inner.LogEvent(ctx, sharedaudit.Event{
		Service:     a.service,
		TableName:   inferTableName(event.Action),
		EntityID:    event.EntityID,
		Action:      event.Action,
		Actor:       event.Actor,
		PayloadHash: event.PayloadHash,
	})
}

func inferTableName(action string) string {
	switch action {
	case "PACKAGE_SUBMITTED":
		return "clm.packages"
	case "CHAINCODE_INSTALLED", "DEPLOYMENT_APPROVED", "CHAINCODE_COMMITTED",
		"EMERGENCY_HALT", "EMERGENCY_RESUME", "CHAINCODE_ROLLBACK":
		return "clm.deployments"
	default:
		return "clm.unknown"
	}
}
