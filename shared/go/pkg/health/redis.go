package health

import (
	"context"
	"fmt"
	"time"
)

// RedisPinger is the minimal interface required to health-check Redis.
type RedisPinger interface {
	Ping(ctx context.Context) error
}

// RedisChecker checks Redis health via Ping.
type RedisChecker struct {
	client RedisPinger
	name   string
}

// NewRedisChecker creates a Redis health checker from a pinger implementation.
func NewRedisChecker(client RedisPinger, name string) *RedisChecker {
	if client == nil {
		panic("health: redis client is nil")
	}
	return &RedisChecker{client: client, name: name}
}

// Check implements the Checker interface.
func (c *RedisChecker) Check(ctx context.Context) HealthStatus {
	start := time.Now()
	status := HealthStatus{
		Component: c.name,
		Timestamp: time.Now().UTC(),
	}

	if err := c.client.Ping(ctx); err != nil {
		status.Healthy = false
		status.Message = fmt.Sprintf("ping failed: %v", err)
		status.LatencyMs = time.Since(start).Milliseconds()
		return status
	}

	status.Healthy = true
	status.Message = "healthy"
	status.LatencyMs = time.Since(start).Milliseconds()
	return status
}

// Ensure interface compliance.
var _ Checker = (*RedisChecker)(nil)
