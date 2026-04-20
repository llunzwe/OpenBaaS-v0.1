package framework

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"
)

// Retry executes the given function with exponential backoff retry logic.
// It respects context cancellation and applies jitter to prevent thundering herd.
func Retry(ctx context.Context, cfg RetryConfig, fn func() error) error {
	if !cfg.Enabled {
		return fn()
	}

	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 3
	}
	if cfg.InitialInterval <= 0 {
		cfg.InitialInterval = 1.0
	}
	if cfg.MaxInterval <= 0 {
		cfg.MaxInterval = 60.0
	}
	if cfg.Multiplier <= 0 {
		cfg.Multiplier = 2.0
	}

	retryableCodes := make(map[int]struct{})
	for _, code := range cfg.RetryableStatusCodes {
		retryableCodes[code] = struct{}{}
	}
	if len(retryableCodes) == 0 {
		// Default retryable HTTP status codes
		for _, code := range []int{408, 429, 500, 502, 503, 504} {
			retryableCodes[code] = struct{}{}
		}
	}

	var lastErr error
	interval := cfg.InitialInterval

	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if error is retryable
		if !isRetryable(err, retryableCodes) {
			return fmt.Errorf("non-retryable error on attempt %d: %w", attempt, err)
		}

		if attempt >= cfg.MaxAttempts {
			break
		}

		// Calculate backoff with jitter
		backoff := interval + (interval * rand.Float64()) // 0-100% jitter
		backoff = math.Min(backoff, cfg.MaxInterval)

		timer := time.NewTimer(time.Duration(backoff * float64(time.Second)))
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("context cancelled during retry backoff: %w", ctx.Err())
		case <-timer.C:
		}

		interval = math.Min(interval*cfg.Multiplier, cfg.MaxInterval)
	}

	return fmt.Errorf("exhausted %d retry attempts: %w", cfg.MaxAttempts, lastErr)
}

// RetryableError is an error that implements the IsRetryable method.
type RetryableError interface {
	IsRetryable() bool
	StatusCode() int
}

// isRetryable determines whether an error should be retried.
func isRetryable(err error, retryableCodes map[int]struct{}) bool {
	if re, ok := err.(RetryableError); ok {
		if !re.IsRetryable() {
			return false
		}
		_, retryable := retryableCodes[re.StatusCode()]
		return retryable
	}
	// Default: all errors are retryable unless explicitly marked non-retryable
	return true
}

// NonRetryableError wraps an error to indicate it should not be retried.
type NonRetryableError struct {
	Cause error
}

func (e *NonRetryableError) Error() string {
	return fmt.Sprintf("non-retryable: %v", e.Cause)
}

func (e *NonRetryableError) Unwrap() error {
	return e.Cause
}
