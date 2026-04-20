package health

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

// NATSChecker checks NATS connection health.
type NATSChecker struct {
	conn *nats.Conn
	name string
}

// NewNATSChecker creates a NATS health checker.
func NewNATSChecker(conn *nats.Conn, name string) *NATSChecker {
	return &NATSChecker{conn: conn, name: name}
}

// Check implements the Checker interface.
func (c *NATSChecker) Check(ctx context.Context) HealthStatus {
	start := time.Now()
	status := HealthStatus{
		Component: c.name,
		Timestamp: time.Now().UTC(),
	}

	if c.conn == nil {
		status.Healthy = false
		status.Message = "connection is nil"
		status.LatencyMs = time.Since(start).Milliseconds()
		return status
	}

	if !c.conn.IsConnected() {
		status.Healthy = false
		status.Message = fmt.Sprintf("not connected (status: %s)", c.conn.Status().String())
		status.LatencyMs = time.Since(start).Milliseconds()
		return status
	}

	status.Healthy = true
	status.Message = fmt.Sprintf("connected (status: %s)", c.conn.Status().String())
	status.LatencyMs = time.Since(start).Milliseconds()
	return status
}

// Ensure interface compliance.
var _ Checker = (*NATSChecker)(nil)
