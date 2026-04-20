package health

import (
	"context"
	"fmt"
	"time"
)

// GRPCStateReader is the minimal interface required to inspect gRPC connectivity.
type GRPCStateReader interface {
	GetState() int
}

// GRPCChecker checks gRPC service health via connection state.
type GRPCChecker struct {
	client GRPCStateReader
	name   string
}

// NewGRPCChecker creates a gRPC health checker.
func NewGRPCChecker(client GRPCStateReader, name string) *GRPCChecker {
	return &GRPCChecker{client: client, name: name}
}

// Check implements the Checker interface.
func (c *GRPCChecker) Check(ctx context.Context) HealthStatus {
	start := time.Now()
	status := HealthStatus{
		Component: c.name,
		Timestamp: time.Now().UTC(),
	}

	if c.client == nil {
		status.Healthy = false
		status.Message = "client is nil"
		status.LatencyMs = time.Since(start).Milliseconds()
		return status
	}

	state := c.client.GetState()
	// grpc.ConnectivityState values: 0=IDLE, 1=CONNECTING, 2=READY, 3=TRANSIENT_FAILURE, 4=SHUTDOWN
	if state == 2 { // READY
		status.Healthy = true
		status.Message = "connection ready"
	} else {
		status.Healthy = false
		status.Message = fmt.Sprintf("connection not ready (state: %d)", state)
	}

	status.LatencyMs = time.Since(start).Milliseconds()
	return status
}

// Ensure interface compliance.
var _ Checker = (*GRPCChecker)(nil)
