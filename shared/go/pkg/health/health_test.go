package health_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sovereign-baas-kernel/shared/go/pkg/health"
)

// --- Fakes ---

type staticChecker struct {
	name   string
	healthy bool
	msg    string
}

func (c *staticChecker) Check(_ context.Context) health.HealthStatus {
	return health.HealthStatus{
		Healthy:   c.healthy,
		Component: c.name,
		Message:   c.msg,
		Timestamp: time.Now().UTC(),
	}
}

type latencyChecker struct {
	name    string
	healthy bool
	delay   time.Duration
}

func (c *latencyChecker) Check(ctx context.Context) health.HealthStatus {
	select {
	case <-time.After(c.delay):
		return health.HealthStatus{
			Healthy:   c.healthy,
			Component: c.name,
			Message:   "completed",
			Timestamp: time.Now().UTC(),
		}
	case <-ctx.Done():
		return health.HealthStatus{
			Healthy:   false,
			Component: c.name,
			Message:   "context cancelled",
			Timestamp: time.Now().UTC(),
		}
	}
}

type redisFake struct {
	err error
}

func (r *redisFake) Ping(_ context.Context) error {
	return r.err
}

type grpcFake struct {
	state int
}

func (g *grpcFake) GetState() int {
	return g.state
}

// --- Tests ---

func TestAlwaysHealthy(t *testing.T) {
	checker := health.NewAlwaysHealthy()
	status := checker.Check(context.Background())

	if !status.Healthy {
		t.Errorf("expected healthy, got unhealthy")
	}
	if status.Component != "process" {
		t.Errorf("expected component 'process', got %s", status.Component)
	}
}

func TestSimpleChecker(t *testing.T) {
	t.Run("healthy function", func(t *testing.T) {
		checker := health.NewSimpleChecker("simple", func(_ context.Context) error {
			return nil
		})
		status := checker.Check(context.Background())
		if !status.Healthy {
			t.Errorf("expected healthy")
		}
		if status.Message != "healthy" {
			t.Errorf("expected message 'healthy', got %s", status.Message)
		}
	})

	t.Run("unhealthy function", func(t *testing.T) {
		checker := health.NewSimpleChecker("simple", func(_ context.Context) error {
			return errors.New("boom")
		})
		status := checker.Check(context.Background())
		if status.Healthy {
			t.Errorf("expected unhealthy")
		}
		if status.Message == "" {
			t.Error("expected non-empty error message")
		}
	})
}

func TestAggregateChecker(t *testing.T) {
	t.Run("all healthy", func(t *testing.T) {
		ac := health.NewAggregateChecker(
			&staticChecker{name: "a", healthy: true, msg: "ok"},
			&staticChecker{name: "b", healthy: true, msg: "ok"},
		)
		status := ac.Check(context.Background())
		if !status.Healthy {
			t.Errorf("expected aggregate healthy")
		}
		if status.Message != "all systems operational" {
			t.Errorf("unexpected message: %s", status.Message)
		}
	})

	t.Run("one unhealthy", func(t *testing.T) {
		ac := health.NewAggregateChecker(
			&staticChecker{name: "a", healthy: true, msg: "ok"},
			&staticChecker{name: "b", healthy: false, msg: "fail"},
		)
		status := ac.Check(context.Background())
		if status.Healthy {
			t.Errorf("expected aggregate unhealthy")
		}
		if status.Message != "one or more health checks failed" {
			t.Errorf("unexpected message: %s", status.Message)
		}
	})

	t.Run("empty checkers", func(t *testing.T) {
		ac := health.NewAggregateChecker()
		status := ac.Check(context.Background())
		if !status.Healthy {
			t.Errorf("expected healthy when no checkers")
		}
	})

	t.Run("concurrent execution", func(t *testing.T) {
		ac := health.NewAggregateChecker(
			&latencyChecker{name: "slow1", healthy: true, delay: 50 * time.Millisecond},
			&latencyChecker{name: "slow2", healthy: true, delay: 50 * time.Millisecond},
		)
		start := time.Now()
		status := ac.Check(context.Background())
		elapsed := time.Since(start)

		if !status.Healthy {
			t.Errorf("expected healthy")
		}
		// Should complete in < 100ms if truly concurrent
		if elapsed > 90*time.Millisecond {
			t.Errorf("aggregate check took too long (%v), expected concurrent execution", elapsed)
		}
	})

	t.Run("details", func(t *testing.T) {
		ac := health.NewAggregateChecker(
			&staticChecker{name: "a", healthy: true, msg: "ok"},
			&staticChecker{name: "b", healthy: false, msg: "fail"},
		)
		agg, details := ac.CheckWithDetails(context.Background())
		if agg.Healthy {
			t.Errorf("expected aggregate unhealthy")
		}
		if len(details) != 2 {
			t.Errorf("expected 2 details, got %d", len(details))
		}
	})
}

func TestRedisChecker(t *testing.T) {
	t.Run("healthy redis", func(t *testing.T) {
		checker := health.NewRedisChecker(&redisFake{err: nil}, "redis-main")
		status := checker.Check(context.Background())
		if !status.Healthy {
			t.Errorf("expected healthy")
		}
	})

	t.Run("unhealthy redis", func(t *testing.T) {
		checker := health.NewRedisChecker(&redisFake{err: errors.New("connection refused")}, "redis-main")
		status := checker.Check(context.Background())
		if status.Healthy {
			t.Errorf("expected unhealthy")
		}
		if status.Message == "" {
			t.Error("expected error message")
		}
	})
}

func TestGRPCChecker(t *testing.T) {
	t.Run("ready", func(t *testing.T) {
		checker := health.NewGRPCChecker(&grpcFake{state: 2}, "grpc-service")
		status := checker.Check(context.Background())
		if !status.Healthy {
			t.Errorf("expected healthy when state is READY(2)")
		}
	})

	t.Run("not ready", func(t *testing.T) {
		checker := health.NewGRPCChecker(&grpcFake{state: 3}, "grpc-service")
		status := checker.Check(context.Background())
		if status.Healthy {
			t.Errorf("expected unhealthy when state is TRANSIENT_FAILURE(3)")
		}
	})

	t.Run("nil client", func(t *testing.T) {
		checker := health.NewGRPCChecker(nil, "grpc-service")
		status := checker.Check(context.Background())
		if status.Healthy {
			t.Errorf("expected unhealthy for nil client")
		}
	})
}

func TestHealthHandler(t *testing.T) {
	live := health.NewAlwaysHealthy()
	ready := health.NewAggregateChecker(
		&staticChecker{name: "db", healthy: true, msg: "ok"},
	)
	handler := health.NewHealthHandler(live, ready)

	t.Run("healthz returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rec := httptest.NewRecorder()
		handler.Healthz(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
		if rec.Body.String() == "" {
			t.Error("expected non-empty body")
		}
	})

	t.Run("readyz returns 200 when ready", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		rec := httptest.NewRecorder()
		handler.Readyz(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("readyz returns 503 when not ready", func(t *testing.T) {
		unready := health.NewAggregateChecker(
			&staticChecker{name: "db", healthy: false, msg: "down"},
		)
		h := health.NewHealthHandler(live, unready)
		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		rec := httptest.NewRecorder()
		h.Readyz(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("expected 503, got %d", rec.Code)
		}
	})
}

func TestMountRoutes(t *testing.T) {
	mux := http.NewServeMux()
	ready := health.NewAggregateChecker(&staticChecker{name: "db", healthy: true, msg: "ok"})
	health.MountRoutes(mux, ready)

	server := httptest.NewServer(mux)
	defer server.Close()

	resp, err := http.Get(server.URL + "/healthz")
	if err != nil {
		t.Fatalf("healthz request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for healthz, got %d", resp.StatusCode)
	}

	resp, err = http.Get(server.URL + "/readyz")
	if err != nil {
		t.Fatalf("readyz request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for readyz, got %d", resp.StatusCode)
	}
}
