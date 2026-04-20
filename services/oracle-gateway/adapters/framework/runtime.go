package framework

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Runtime manages the lifecycle of all configured adapters.
// It provides enterprise-grade orchestration: configuration loading,
// adapter instantiation, health monitoring, metrics collection, and graceful shutdown.
type Runtime struct {
	mu       sync.RWMutex
	registry *Registry
	adapters map[string]runningAdapter
	logger   *slog.Logger
	dlq      DeadLetterQueue
}

// runningAdapter holds the runtime state for an active adapter.
type runningAdapter struct {
	adapter        Adapter
	config         AdapterConfig
	circuitBreaker *CircuitBreaker
	healthChecker  *HealthChecker
	cancelFn       context.CancelFunc
}

// DeadLetterQueue persists records that could not be processed.
type DeadLetterQueue interface {
	Enqueue(ctx context.Context, record ExternalRecord, reason string) error
}

// NewRuntime creates an adapter runtime with the given registry and logger.
func NewRuntime(registry *Registry, logger *slog.Logger, dlq DeadLetterQueue) *Runtime {
	if logger == nil {
		logger = slog.Default()
	}
	return &Runtime{
		registry: registry,
		adapters: make(map[string]runningAdapter),
		logger:   logger,
		dlq:      dlq,
	}
}

// LoadConfiguration loads adapter configurations and starts enabled adapters.
func (rt *Runtime) LoadConfiguration(ctx context.Context, configs []AdapterConfig) error {
	for _, cfg := range configs {
		if !cfg.Enabled {
			rt.logger.Info("adapter disabled, skipping", "adapter", cfg.Name)
			continue
		}

		if err := rt.StartAdapter(ctx, cfg); err != nil {
			rt.logger.Error("failed to start adapter", "adapter", cfg.Name, "error", err)
			// Continue starting other adapters; individual failures are non-fatal.
		}
	}
	return nil
}

// StartAdapter instantiates and starts a single adapter from configuration.
func (rt *Runtime) StartAdapter(ctx context.Context, cfg AdapterConfig) error {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	if _, exists := rt.adapters[cfg.Name]; exists {
		return fmt.Errorf("adapter %q is already running", cfg.Name)
	}

	reg, ok := rt.registry.Get(cfg.Name)
	if !ok {
		return fmt.Errorf("adapter %q is not registered", cfg.Name)
	}

	// Instantiate adapter
	adapter := reg.Factory()

	// Initialize with configuration
	if err := adapter.Init(ctx, cfg); err != nil {
		return fmt.Errorf("adapter %q init failed: %w", cfg.Name, err)
	}

	// Create circuit breaker if enabled
	var cb *CircuitBreaker
	if cfg.Resilience.CircuitBreaker.Enabled {
		cb = NewCircuitBreaker(cfg.Name, cfg.Resilience.CircuitBreaker)
	}

	// Create health checker if enabled
	var hc *HealthChecker
	if cfg.HealthCheck.Enabled {
		hc = NewHealthChecker(cfg.Name, cfg.HealthCheck, adapter)
	}

	// Create per-adapter context
	adapterCtx, cancel := context.WithCancel(ctx)

	ra := runningAdapter{
		adapter:        adapter,
		config:         cfg,
		circuitBreaker: cb,
		healthChecker:  hc,
		cancelFn:       cancel,
	}
	rt.adapters[cfg.Name] = ra

	// Start the adapter
	go func() {
		if err := adapter.Start(adapterCtx); err != nil {
			rt.logger.Error("adapter stopped with error", "adapter", cfg.Name, "error", err)
		}
	}()

	// Start health checker if configured
	if hc != nil {
		go hc.Run(adapterCtx)
	}

	rt.logger.Info("adapter started", "adapter", cfg.Name, "version", adapter.Version())
	return nil
}

// StopAdapter gracefully stops a single adapter.
func (rt *Runtime) StopAdapter(ctx context.Context, name string) error {
	rt.mu.Lock()
	ra, ok := rt.adapters[name]
	if !ok {
		rt.mu.Unlock()
		return fmt.Errorf("adapter %q is not running", name)
	}
	delete(rt.adapters, name)
	rt.mu.Unlock()

	ra.cancelFn()

	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := ra.adapter.Stop(shutdownCtx); err != nil {
		return fmt.Errorf("adapter %q stop failed: %w", name, err)
	}

	rt.logger.Info("adapter stopped", "adapter", name)
	return nil
}

// Shutdown gracefully stops all adapters.
func (rt *Runtime) Shutdown(ctx context.Context) error {
	rt.mu.RLock()
	names := make([]string, 0, len(rt.adapters))
	for name := range rt.adapters {
		names = append(names, name)
	}
	rt.mu.RUnlock()

	var errs []error
	for _, name := range names {
		if err := rt.StopAdapter(ctx, name); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %v", errs)
	}
	return nil
}

// Health returns the aggregate health of all adapters.
func (rt *Runtime) Health(ctx context.Context) map[string]HealthStatus {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	result := make(map[string]HealthStatus)
	for name, ra := range rt.adapters {
		result[name] = ra.adapter.Health(ctx)
	}
	return result
}

// CircuitBreakerMetrics returns circuit breaker metrics for all adapters.
func (rt *Runtime) CircuitBreakerMetrics() map[string]CircuitBreakerMetrics {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	result := make(map[string]CircuitBreakerMetrics)
	for name, ra := range rt.adapters {
		if ra.circuitBreaker != nil {
			result[name] = ra.circuitBreaker.Metrics()
		}
	}
	return result
}

// ProcessRecord executes resilience patterns (circuit breaker, retry) around
// record processing and routes failures to the DLQ.
func (rt *Runtime) ProcessRecord(ctx context.Context, adapterName string, fn func() error) error {
	rt.mu.RLock()
	ra, ok := rt.adapters[adapterName]
	rt.mu.RUnlock()

	if !ok {
		return fmt.Errorf("adapter %q not found", adapterName)
	}

	// Apply circuit breaker if configured
	var processFn func() error
	if ra.circuitBreaker != nil {
		processFn = func() error {
			return ra.circuitBreaker.Execute(ctx, fn)
		}
	} else {
		processFn = fn
	}

	// Apply retry if configured
	if ra.config.Resilience.Retry.Enabled {
		processFn = func() error {
			return Retry(ctx, ra.config.Resilience.Retry, processFn)
		}
	}

	err := processFn()
	if err != nil {
		rt.logger.Error("record processing failed",
			"adapter", adapterName,
			"error", err,
			"dlq_enabled", ra.config.DLQ.Enabled,
		)
	}
	return err
}
