package audit

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
	"github.com/sovereign-baas-kernel/shared/go/pkg/observability"
)

var (
	auditLogLatency  = observability.NewHistogram("", "", "audit_log_latency_seconds", "Latency of audit log operations in seconds.")
	auditLogFailures = observability.NewCounter("", "", "audit_log_failures_total", "Total number of audit log failures.")
)

// Logger is the port interface for immutable audit logging.
type Logger interface {
	LogEvent(ctx context.Context, event Event) error
}

// Event represents a single auditable action.
type Event struct {
	Service     string
	TableName   string
	EntityID    string
	Action      string // INSERT, STATUS_CHANGE, etc.
	Actor       string // SPIFFE ID
	PayloadHash []byte
}

// PostgreSQLLogger implements Logger using a hash-chained PostgreSQL table.
type PostgreSQLLogger struct {
	db *sql.DB
}

// NewPostgreSQLLogger creates a new audit logger.
func NewPostgreSQLLogger(db *sql.DB) *PostgreSQLLogger {
	return &PostgreSQLLogger{db: db}
}

// LogEvent writes an audit record to the shared.audit_log table.
func (l *PostgreSQLLogger) LogEvent(ctx context.Context, event Event) error {
	ctx, span := observability.Tracer("audit").Start(ctx, "PostgreSQLLogger.LogEvent")
	defer span.End()

	start := time.Now()
	_, err := l.db.ExecContext(ctx,
		`INSERT INTO shared.audit_log (service, table_name, entity_id, action, actor, payload_hash, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		event.Service, event.TableName, event.EntityID, event.Action, event.Actor,
		event.PayloadHash, time.Now().UTC(),
	)
	auditLogLatency.Observe(time.Since(start).Seconds())

	if err != nil {
		auditLogFailures.Inc()
		span.RecordError(err)
		return fmt.Errorf("audit log insert failed: %w", err)
	}
	return nil
}

// ComputePayloadHash computes a SHA-256 hash of the event payload for attestation.
func ComputePayloadHash(payload []byte) []byte {
	return crypto.CanonicalHash(string(payload))
}

// InMemoryLogger is a test fake that records events in memory.
type InMemoryLogger struct {
	mu     sync.Mutex
	Events []Event
}

// NewInMemoryLogger creates a fake audit logger for testing.
func NewInMemoryLogger() *InMemoryLogger {
	return &InMemoryLogger{Events: make([]Event, 0)}
}

// LogEvent appends the event to the in-memory slice.
func (l *InMemoryLogger) LogEvent(_ context.Context, event Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Events = append(l.Events, event)
	return nil
}
