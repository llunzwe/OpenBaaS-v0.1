package framework

import (
	"context"
	"log/slog"
	"time"
)

// HealthChecker performs periodic health checks on an adapter.
type HealthChecker struct {
	name     string
	config   HealthCheckConfig
	adapter  Adapter
	logger   *slog.Logger
	failures int
}

// NewHealthChecker creates a health checker for the given adapter.
func NewHealthChecker(name string, config HealthCheckConfig, adapter Adapter) *HealthChecker {
	if config.IntervalSeconds <= 0 {
		config.IntervalSeconds = 30
	}
	if config.TimeoutSeconds <= 0 {
		config.TimeoutSeconds = 10
	}
	if config.FailureThreshold <= 0 {
		config.FailureThreshold = 3
	}
	return &HealthChecker{
		name:    name,
		config:  config,
		adapter: adapter,
		logger:  slog.Default(),
	}
}

// Run executes health checks in a loop until the context is cancelled.
func (hc *HealthChecker) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(hc.config.IntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hc.check(ctx)
		}
	}
}

func (hc *HealthChecker) check(ctx context.Context) {
	checkCtx, cancel := context.WithTimeout(ctx, time.Duration(hc.config.TimeoutSeconds)*time.Second)
	defer cancel()

	status := hc.adapter.Health(checkCtx)
	if status == HealthStatusHealthy {
		hc.failures = 0
	} else {
		hc.failures++
		hc.logger.Warn("adapter health check failed",
			"adapter", hc.name,
			"status", status,
			"consecutive_failures", hc.failures,
		)
	}

	if hc.failures >= hc.config.FailureThreshold {
		hc.logger.Error("adapter health check threshold exceeded",
			"adapter", hc.name,
			"failures", hc.failures,
			"threshold", hc.config.FailureThreshold,
		)
	}
}
