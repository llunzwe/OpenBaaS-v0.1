package health

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// PostgreSQLChecker checks PostgreSQL health via Ping and optional replication lag.
type PostgreSQLChecker struct {
	db         *sql.DB
	name       string
	checkLag   bool
	maxLagSecs int
}

// NewPostgreSQLChecker creates a PostgreSQL health checker.
func NewPostgreSQLChecker(db *sql.DB, name string) *PostgreSQLChecker {
	if db == nil {
		panic("health: db is nil")
	}
	return &PostgreSQLChecker{
		db:   db,
		name: name,
	}
}

// WithReplicationLag enables replication lag checking with the given maximum allowed seconds.
func (c *PostgreSQLChecker) WithReplicationLag(maxLagSecs int) *PostgreSQLChecker {
	c.checkLag = true
	c.maxLagSecs = maxLagSecs
	return c
}

// Check implements the Checker interface.
func (c *PostgreSQLChecker) Check(ctx context.Context) HealthStatus {
	start := time.Now()
	status := HealthStatus{
		Component: c.name,
		Timestamp: time.Now().UTC(),
	}

	// 1. Ping check
	if err := c.db.PingContext(ctx); err != nil {
		status.Healthy = false
		status.Message = fmt.Sprintf("ping failed: %v", err)
		status.LatencyMs = time.Since(start).Milliseconds()
		return status
	}

	// 2. Optional replication lag check
	if c.checkLag {
		lag, err := c.queryReplicationLag(ctx)
		if err != nil {
			status.Healthy = false
			status.Message = fmt.Sprintf("replication lag query failed: %v", err)
			status.LatencyMs = time.Since(start).Milliseconds()
			return status
		}
		if lag > c.maxLagSecs {
			status.Healthy = false
			status.Message = fmt.Sprintf("replication lag %ds exceeds max %ds", lag, c.maxLagSecs)
			status.LatencyMs = time.Since(start).Milliseconds()
			return status
		}
		status.Message = fmt.Sprintf("healthy, replication lag %ds", lag)
	} else {
		status.Message = "healthy"
	}

	status.Healthy = true
	status.LatencyMs = time.Since(start).Milliseconds()
	return status
}

// queryReplicationLag attempts to read pg_stat_wal_receiver or pg_stat_replication.
// Returns 0 when replication is not configured or the view is unavailable.
func (c *PostgreSQLChecker) queryReplicationLag(ctx context.Context) (int, error) {
	// First, check if this is a primary (not in recovery)
	var inRecovery bool
	if err := c.db.QueryRowContext(ctx, `SELECT pg_is_in_recovery()`).Scan(&inRecovery); err != nil {
		return 0, fmt.Errorf("check recovery status: %w", err)
	}
	if !inRecovery {
		// Primary node has no replication lag from its own perspective
		return 0, nil
	}

	// Standby: measure actual lag
	var lagSeconds float64
	err := c.db.QueryRowContext(ctx, `
		SELECT COALESCE(EXTRACT(EPOCH FROM (now() - pg_last_xact_replay_timestamp())), 0)
	`).Scan(&lagSeconds)
	if err != nil {
		return 0, fmt.Errorf("query replication lag: %w", err)
	}
	return int(lagSeconds), nil
}

// Ensure interface compliance.
var _ Checker = (*PostgreSQLChecker)(nil)
