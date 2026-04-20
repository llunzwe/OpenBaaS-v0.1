// Package health provides an enterprise-grade health check framework for Go services.
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/sovereign-baas-kernel/shared/go/pkg/observability"
)

var (
	healthCheckLatency  = observability.NewHistogram("", "", "health_check_latency_seconds", "Latency of health checks in seconds.")
	healthCheckFailures = observability.NewCounter("", "", "health_check_failures_total", "Total number of health check failures.")
)

// Checker is the interface implemented by all health check components.
type Checker interface {
	Check(ctx context.Context) HealthStatus
}

// HealthStatus represents the result of a single health check.
type HealthStatus struct {
	Healthy   bool      `json:"healthy"`
	Component string    `json:"component"`
	Message   string    `json:"message"`
	LatencyMs int64     `json:"latency_ms"`
	Timestamp time.Time `json:"timestamp"`
}

// AggregateChecker runs multiple checkers and computes overall health.
type AggregateChecker struct {
	checkers []Checker
}

// NewAggregateChecker creates an aggregate checker from the provided checkers.
func NewAggregateChecker(checkers ...Checker) *AggregateChecker {
	for i, c := range checkers {
		if c == nil {
			panic(fmt.Sprintf("health: checker at index %d is nil", i))
		}
	}
	return &AggregateChecker{checkers: checkers}
}

// Check runs all checkers concurrently and returns an overall HealthStatus.
// The aggregate is healthy only when every sub-checker reports healthy.
func (ac *AggregateChecker) Check(ctx context.Context) HealthStatus {
	ctx, span := observability.Tracer("health").Start(ctx, "AggregateChecker.Check")
	defer span.End()

	start := time.Now()
	if len(ac.checkers) == 0 {
		return HealthStatus{
			Healthy:   true,
			Component: "aggregate",
			Message:   "no checks configured",
			Timestamp: time.Now().UTC(),
		}
	}

	results := make([]HealthStatus, len(ac.checkers))
	var wg sync.WaitGroup
	wg.Add(len(ac.checkers))

	for i, c := range ac.checkers {
		go func(idx int, checker Checker) {
			defer wg.Done()
			start := time.Now()
			status := checker.Check(ctx)
			status.LatencyMs = time.Since(start).Milliseconds()
			results[idx] = status
		}(i, c)
	}

	wg.Wait()

	overall := HealthStatus{
		Component: "aggregate",
		Timestamp: time.Now().UTC(),
	}

	allHealthy := true
	for _, r := range results {
		if !r.Healthy {
			allHealthy = false
			break
		}
	}
	overall.Healthy = allHealthy

	if allHealthy {
		overall.Message = "all systems operational"
	} else {
		overall.Message = "one or more health checks failed"
		healthCheckFailures.Inc()
	}

	latency := time.Since(start)
	overall.LatencyMs = latency.Milliseconds()
	healthCheckLatency.Observe(latency.Seconds())

	return overall
}

// Results returns the individual results from the last Check call.
// Note: this requires storing state. For simplicity, Check returns only aggregate.
// Use CheckWithDetails to get both aggregate and details.
func (ac *AggregateChecker) CheckWithDetails(ctx context.Context) (HealthStatus, []HealthStatus) {
	ctx, span := observability.Tracer("health").Start(ctx, "AggregateChecker.CheckWithDetails")
	defer span.End()

	start := time.Now()
	if len(ac.checkers) == 0 {
		return HealthStatus{
			Healthy:   true,
			Component: "aggregate",
			Message:   "no checks configured",
			Timestamp: time.Now().UTC(),
		}, nil
	}

	results := make([]HealthStatus, len(ac.checkers))
	var wg sync.WaitGroup
	wg.Add(len(ac.checkers))

	for i, c := range ac.checkers {
		go func(idx int, checker Checker) {
			defer wg.Done()
			start := time.Now()
			status := checker.Check(ctx)
			status.LatencyMs = time.Since(start).Milliseconds()
			results[idx] = status
		}(i, c)
	}

	wg.Wait()

	overall := HealthStatus{
		Component: "aggregate",
		Timestamp: time.Now().UTC(),
	}

	allHealthy := true
	for _, r := range results {
		if !r.Healthy {
			allHealthy = false
			break
		}
	}
	overall.Healthy = allHealthy

	if allHealthy {
		overall.Message = "all systems operational"
	} else {
		overall.Message = "one or more health checks failed"
		healthCheckFailures.Inc()
	}

	latency := time.Since(start)
	overall.LatencyMs = latency.Milliseconds()
	healthCheckLatency.Observe(latency.Seconds())

	return overall, results
}

// HealthHandler exposes HTTP endpoints for liveness (/healthz) and readiness (/readyz).
type HealthHandler struct {
	liveness  Checker
	readiness Checker
}

// NewHealthHandler constructs a handler with the given liveness and readiness checkers.
func NewHealthHandler(liveness, readiness Checker) *HealthHandler {
	if liveness == nil {
		panic("health: liveness checker is nil")
	}
	if readiness == nil {
		panic("health: readiness checker is nil")
	}
	return &HealthHandler{liveness: liveness, readiness: readiness}
}

// Healthz writes the liveness probe response.
func (h *HealthHandler) Healthz(w http.ResponseWriter, r *http.Request) {
	status := h.liveness.Check(r.Context())
	writeHealthStatus(w, status)
}

// Readyz writes the readiness probe response.
func (h *HealthHandler) Readyz(w http.ResponseWriter, r *http.Request) {
	status := h.readiness.Check(r.Context())
	writeHealthStatus(w, status)
}

// Mount registers the health endpoints on the provided ServeMux at the standard paths.
func (h *HealthHandler) Mount(mux *http.ServeMux) {
	if mux == nil {
		panic("health: mux is nil")
	}
	mux.HandleFunc("/healthz", h.Healthz)
	mux.HandleFunc("/readyz", h.Readyz)
}

func writeHealthStatus(w http.ResponseWriter, status HealthStatus) {
	code := http.StatusOK
	if !status.Healthy {
		code = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(status); err != nil {
		slog.Error("failed to encode health status", "error", err)
	}
}

// AlwaysHealthy is a convenience checker that always reports healthy.
// Useful as a default liveness probe.
type AlwaysHealthy struct{}

// NewAlwaysHealthy creates a no-op healthy checker.
func NewAlwaysHealthy() *AlwaysHealthy {
	return &AlwaysHealthy{}
}

// Check implements Checker.
func (a *AlwaysHealthy) Check(_ context.Context) HealthStatus {
	return HealthStatus{
		Healthy:   true,
		Component: "process",
		Message:   "process is running",
		Timestamp: time.Now().UTC(),
	}
}

// Ensure interface compliance.
var _ Checker = (*AlwaysHealthy)(nil)
var _ Checker = (*AggregateChecker)(nil)

// Handler is an alias for HealthHandler to allow flexible naming.
type Handler = HealthHandler

// MountRoutes is a helper that mounts health endpoints on a mux using an aggregate checker.
func MountRoutes(mux *http.ServeMux, readinessChecker Checker) {
	h := NewHealthHandler(NewAlwaysHealthy(), readinessChecker)
	h.Mount(mux)
}

// Response is the JSON envelope used when returning detailed health results.
type Response struct {
	Status  HealthStatus   `json:"status"`
	Checks  []HealthStatus `json:"checks,omitempty"`
	Version string         `json:"version,omitempty"`
}

// WriteDetailedResponse writes a detailed JSON health response.
func WriteDetailedResponse(w http.ResponseWriter, aggregate HealthStatus, checks []HealthStatus, version string) {
	code := http.StatusOK
	if !aggregate.Healthy {
		code = http.StatusServiceUnavailable
	}

	resp := Response{
		Status:  aggregate,
		Checks:  checks,
		Version: version,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode detailed health response", "error", err)
	}
}

// ReadyzHandler returns an http.HandlerFunc for the readiness probe.
func ReadyzHandler(checker Checker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := checker.Check(r.Context())
		writeHealthStatus(w, status)
	}
}

// HealthzHandler returns an http.HandlerFunc for the liveness probe.
func HealthzHandler(checker Checker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := checker.Check(r.Context())
		writeHealthStatus(w, status)
	}
}

// SimpleChecker adapts a simple check function to the Checker interface.
type SimpleChecker struct {
	name string
	fn   func(ctx context.Context) error
}

// NewSimpleChecker wraps a function as a Checker.
func NewSimpleChecker(name string, fn func(ctx context.Context) error) *SimpleChecker {
	if fn == nil {
		panic("health: check function is nil")
	}
	return &SimpleChecker{name: name, fn: fn}
}

// Check implements Checker.
func (c *SimpleChecker) Check(ctx context.Context) HealthStatus {
	ctx, span := observability.Tracer("health").Start(ctx, "SimpleChecker.Check")
	defer span.End()

	start := time.Now()
	err := c.fn(ctx)
	latency := time.Since(start)
	healthCheckLatency.Observe(latency.Seconds())

	status := HealthStatus{
		Component: c.name,
		LatencyMs: latency.Milliseconds(),
		Timestamp: time.Now().UTC(),
	}

	if err != nil {
		healthCheckFailures.Inc()
		span.RecordError(err)
		status.Healthy = false
		status.Message = fmt.Sprintf("unhealthy: %v", err)
	} else {
		status.Healthy = true
		status.Message = "healthy"
	}
	return status
}

// Ensure interface compliance.
var _ Checker = (*SimpleChecker)(nil)
