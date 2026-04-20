package framework

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// LifecycleState mirrors domain.AdapterStatus for local use.
type LifecycleState domain.AdapterStatus

// LifecycleHooks are user-defined callbacks invoked during state transitions.
type LifecycleHooks struct {
	OnInit   func(ctx context.Context) error
	OnStart  func(ctx context.Context) error
	OnPause  func(ctx context.Context) error
	OnResume func(ctx context.Context) error
	OnStop   func(ctx context.Context) error
	OnFail   func(ctx context.Context, err error) error
}

// CircuitBreaker provides fail-fast protection for unstable adapters.
type CircuitBreaker struct {
	mu              sync.Mutex
	failures        int
	lastFailureTime time.Time
	threshold       int
	resetTimeout    time.Duration
	state           string // closed, open, half-open
}

// LifecycleManager orchestrates the adapter state machine with automatic recovery.
type LifecycleManager struct {
	mu           sync.RWMutex
	state        LifecycleState
	plugin       Plugin
	hooks        LifecycleHooks
	drainTimeout time.Duration
	cb           CircuitBreaker
	failCount    int
}

// NewLifecycleManager constructs a manager for the given plugin.
func NewLifecycleManager(plugin Plugin, hooks LifecycleHooks, drainTimeout time.Duration) *LifecycleManager {
	return &LifecycleManager{
		plugin:       plugin,
		hooks:        hooks,
		drainTimeout: drainTimeout,
		cb: CircuitBreaker{
			threshold:    5,
			resetTimeout: 30 * time.Second,
			state:        "closed",
		},
		state: LifecycleState(domain.StatusRegistered),
	}
}

// State returns the current lifecycle state safely.
func (lm *LifecycleManager) State() LifecycleState {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	return lm.state
}

// Initialize transitions REGISTERED -> INITIALIZING -> REGISTERED (or FAILED).
func (lm *LifecycleManager) Initialize(ctx context.Context) error {
	lm.mu.Lock()
	lm.state = LifecycleState(domain.StatusInitializing)
	lm.mu.Unlock()

	if lm.hooks.OnInit != nil {
		if err := lm.hooks.OnInit(ctx); err != nil {
			lm.transition(domain.StatusFailed)
			return fmt.Errorf("init hook: %w", err)
		}
	}
	if err := lm.plugin.Initialize(ctx, nil); err != nil {
		lm.transition(domain.StatusFailed)
		return fmt.Errorf("plugin init: %w", err)
	}
	lm.transition(domain.StatusRegistered)
	return nil
}

// Start transitions REGISTERED -> RUNNING (or FAILED).
func (lm *LifecycleManager) Start(ctx context.Context) error {
	if lm.State() != LifecycleState(domain.StatusRegistered) && lm.State() != LifecycleState(domain.StatusStopped) {
		return fmt.Errorf("cannot start from state %s", lm.State())
	}
	if lm.hooks.OnStart != nil {
		if err := lm.hooks.OnStart(ctx); err != nil {
			lm.transition(domain.StatusFailed)
			return fmt.Errorf("start hook: %w", err)
		}
	}
	lm.transition(domain.StatusRunning)
	return nil
}

// Stop transitions any state -> STOPPING -> STOPPED.
func (lm *LifecycleManager) Stop(ctx context.Context) error {
	lm.transition(domain.StatusStopping)

	drainCtx, cancel := context.WithTimeout(ctx, lm.drainTimeout)
	defer cancel()

	if lm.hooks.OnStop != nil {
		_ = lm.hooks.OnStop(drainCtx) // best-effort
	}
	_ = lm.plugin.Shutdown(drainCtx)
	lm.transition(domain.StatusStopped)
	return nil
}

// Pause transitions RUNNING -> DEGRADED.
func (lm *LifecycleManager) Pause(ctx context.Context) error {
	if lm.State() != LifecycleState(domain.StatusRunning) {
		return fmt.Errorf("cannot pause from state %s", lm.State())
	}
	if lm.hooks.OnPause != nil {
		if err := lm.hooks.OnPause(ctx); err != nil {
			return err
		}
	}
	lm.transition(domain.StatusDegraded)
	return nil
}

// Resume transitions DEGRADED -> RUNNING.
func (lm *LifecycleManager) Resume(ctx context.Context) error {
	if lm.State() != LifecycleState(domain.StatusDegraded) {
		return fmt.Errorf("cannot resume from state %s", lm.State())
	}
	if lm.hooks.OnResume != nil {
		if err := lm.hooks.OnResume(ctx); err != nil {
			return err
		}
	}
	lm.transition(domain.StatusRunning)
	return nil
}

// Health aggregates plugin health with circuit-breaker state.
func (lm *LifecycleManager) Health() domain.HealthStatus {
	lm.cb.mu.Lock()
	if lm.cb.state == "open" {
		lm.cb.mu.Unlock()
		return domain.HealthDegraded
	}
	lm.cb.mu.Unlock()
	return lm.plugin.Health()
}

// RecordFailure increments failure counters and may open the circuit breaker.
func (lm *LifecycleManager) RecordFailure() {
	lm.cb.mu.Lock()
	defer lm.cb.mu.Unlock()
	lm.cb.failures++
	lm.cb.lastFailureTime = time.Now()
	if lm.cb.failures >= lm.cb.threshold {
		lm.cb.state = "open"
	}
}

// RecordSuccess resets the circuit breaker on success.
func (lm *LifecycleManager) RecordSuccess() {
	lm.cb.mu.Lock()
	defer lm.cb.mu.Unlock()
	lm.cb.failures = 0
	lm.cb.state = "closed"
}

func (lm *LifecycleManager) transition(s domain.AdapterStatus) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.state = LifecycleState(s)
}
