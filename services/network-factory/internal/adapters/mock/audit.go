package mock

import (
	"context"

	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// AuditLogger is a no-op mock.
type AuditLogger struct{}

// NewAuditLogger creates a new mock audit logger.
func NewAuditLogger() *AuditLogger { return &AuditLogger{} }

// LogEvent logs an event (no-op).
func (a *AuditLogger) LogEvent(ctx context.Context, event domain.AuditEvent) error { return nil }
