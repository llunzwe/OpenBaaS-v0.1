package mock

import (
	"context"
	"sync"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// AuditLogger is an in-memory fake for domain.AuditLogger.
type AuditLogger struct {
	mu     sync.RWMutex
	Events []domain.AuditEvent
}

// NewAuditLogger creates a fake audit logger.
func NewAuditLogger() *AuditLogger {
	return &AuditLogger{Events: make([]domain.AuditEvent, 0)}
}

// LogEvent records the audit event in memory.
func (l *AuditLogger) LogEvent(_ context.Context, event domain.AuditEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Events = append(l.Events, event)
	return nil
}

// Ensure interface compliance.
var _ domain.AuditLogger = (*AuditLogger)(nil)
