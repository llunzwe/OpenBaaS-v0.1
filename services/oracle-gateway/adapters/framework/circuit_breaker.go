package framework

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// CircuitBreakerState represents the three possible circuit breaker states.
type CircuitBreakerState int

const (
	StateClosed    CircuitBreakerState = iota // Normal operation
	StateOpen                                  // Failing, reject requests
	StateHalfOpen                              // Testing if recovered
)

func (s CircuitBreakerState) String() string {
	switch s {
	case StateClosed:
		return "CLOSED"
	case StateOpen:
		return "OPEN"
	case StateHalfOpen:
		return "HALF_OPEN"
	default:
		return "UNKNOWN"
	}
}

// CircuitBreaker implements the standard circuit breaker pattern per
// ISO/IEC 25010 reliability requirements. It prevents cascading failures
// by rejecting requests when the failure rate exceeds the threshold.
type CircuitBreaker struct {
	mu sync.RWMutex

	name             string
	state            CircuitBreakerState
	failureThreshold int
	successThreshold int
	timeout          time.Duration
	halfOpenMaxCalls int

	failures    int
	successes   int
	lastFailure time.Time
	lastStateChange time.Time
}

// NewCircuitBreaker creates a circuit breaker with the given configuration.
func NewCircuitBreaker(name string, cfg CircuitBreakerConfig) *CircuitBreaker {
	if cfg.FailureThreshold <= 0 {
		cfg.FailureThreshold = 5
	}
	if cfg.SuccessThreshold <= 0 {
		cfg.SuccessThreshold = 3
	}
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 30
	}
	if cfg.HalfOpenMaxCalls <= 0 {
		cfg.HalfOpenMaxCalls = 3
	}

	return &CircuitBreaker{
		name:             name,
		state:            StateClosed,
		failureThreshold: cfg.FailureThreshold,
		successThreshold: cfg.SuccessThreshold,
		timeout:          time.Duration(cfg.TimeoutSeconds) * time.Second,
		halfOpenMaxCalls: cfg.HalfOpenMaxCalls,
	}
}

// State returns the current circuit breaker state (thread-safe).
func (cb *CircuitBreaker) State() CircuitBreakerState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// Execute runs the given function if the circuit allows it.
// If the circuit is OPEN, it returns ErrCircuitOpen immediately.
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	if err := cb.canExecute(); err != nil {
		return err
	}

	err := fn()
	cb.recordResult(err)
	return err
}

// canExecute checks whether a request should be allowed through.
func (cb *CircuitBreaker) canExecute() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		return nil

	case StateOpen:
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.transitionTo(StateHalfOpen)
			return nil
		}
		return fmt.Errorf("circuit breaker %q is OPEN (last failure: %v ago): %w",
			cb.name, time.Since(cb.lastFailure), ErrCircuitOpen)

	case StateHalfOpen:
		if cb.failures+cb.successes >= cb.halfOpenMaxCalls {
			return fmt.Errorf("circuit breaker %q is HALF_OPEN and at max calls: %w",
				cb.name, ErrCircuitOpen)
		}
		return nil

	default:
		return fmt.Errorf("circuit breaker %q is in unknown state: %w",
			cb.name, ErrCircuitOpen)
	}
}

// recordResult updates the circuit breaker state based on the operation result.
func (cb *CircuitBreaker) recordResult(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err == nil {
		cb.onSuccess()
	} else {
		cb.onFailure()
	}
}

func (cb *CircuitBreaker) onSuccess() {
	switch cb.state {
	case StateClosed:
		cb.failures = 0

	case StateHalfOpen:
		cb.successes++
		if cb.successes >= cb.successThreshold {
			cb.transitionTo(StateClosed)
		}
	}
}

func (cb *CircuitBreaker) onFailure() {
	cb.lastFailure = time.Now()

	switch cb.state {
	case StateClosed:
		cb.failures++
		if cb.failures >= cb.failureThreshold {
			cb.transitionTo(StateOpen)
		}

	case StateHalfOpen:
		cb.transitionTo(StateOpen)
	}
}

func (cb *CircuitBreaker) transitionTo(newState CircuitBreakerState) {
	cb.state = newState
	cb.lastStateChange = time.Now()
	cb.failures = 0
	cb.successes = 0
}

// Metrics returns current circuit breaker metrics for observability.
func (cb *CircuitBreaker) Metrics() CircuitBreakerMetrics {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	return CircuitBreakerMetrics{
		Name:            cb.name,
		State:           cb.state.String(),
		Failures:        cb.failures,
		Successes:       cb.successes,
		LastFailure:     cb.lastFailure,
		LastStateChange: cb.lastStateChange,
	}
}

// CircuitBreakerMetrics holds observable metrics for a circuit breaker.
type CircuitBreakerMetrics struct {
	Name            string
	State           string
	Failures        int
	Successes       int
	LastFailure     time.Time
	LastStateChange time.Time
}

// ErrCircuitOpen is returned when the circuit breaker is in OPEN state.
var ErrCircuitOpen = errors.New("circuit breaker is open")
