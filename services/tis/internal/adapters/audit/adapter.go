package audit

import (
	"context"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
	sharedaudit "github.com/sovereign-baas-kernel/shared/go/pkg/audit"
)

// Adapter wraps the shared audit.Logger to implement domain.AuditLogger.
type Adapter struct {
	inner   sharedaudit.Logger
	service string
}

// NewAdapter creates a domain-compatible audit logger.
func NewAdapter(inner sharedaudit.Logger) *Adapter {
	return &Adapter{inner: inner, service: "tis"}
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
	case "TENANT_CREATED", "TENANT_STATUS_CHANGED":
		return "tis.tenants"
	case "IDENTITY_ENROLLED":
		return "tis.identities"
	case "IDENTITY_REVOKED":
		return "tis.revocations"
	default:
		return "tis.unknown"
	}
}
