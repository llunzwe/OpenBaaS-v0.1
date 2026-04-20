package framework

import (
	"context"
	"testing"
	"time"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

type fakePlugin struct {
	health domain.HealthStatus
}

func (f *fakePlugin) Metadata() PluginMetadata { return PluginMetadata{} }
func (f *fakePlugin) Initialize(ctx context.Context, config map[string]interface{}) error {
	return nil
}
func (f *fakePlugin) Shutdown(ctx context.Context) error { return nil }
func (f *fakePlugin) Health() domain.HealthStatus        { return f.health }

func TestLifecycleManager_StateTransitions(t *testing.T) {
	p := &fakePlugin{health: domain.HealthHealthy}
	lm := NewLifecycleManager(p, LifecycleHooks{}, 5*time.Second)

	if lm.State() != LifecycleState(domain.StatusRegistered) {
		t.Fatalf("initial state = %s, want REGISTERED", lm.State())
	}

	ctx := context.Background()
	if err := lm.Initialize(ctx); err != nil {
		t.Fatalf("initialize error: %v", err)
	}
	if lm.State() != LifecycleState(domain.StatusRegistered) {
		t.Fatalf("post-init state = %s, want REGISTERED", lm.State())
	}

	if err := lm.Start(ctx); err != nil {
		t.Fatalf("start error: %v", err)
	}
	if lm.State() != LifecycleState(domain.StatusRunning) {
		t.Fatalf("post-start state = %s, want RUNNING", lm.State())
	}

	if err := lm.Pause(ctx); err != nil {
		t.Fatalf("pause error: %v", err)
	}
	if lm.State() != LifecycleState(domain.StatusDegraded) {
		t.Fatalf("post-pause state = %s, want DEGRADED", lm.State())
	}

	if err := lm.Resume(ctx); err != nil {
		t.Fatalf("resume error: %v", err)
	}
	if lm.State() != LifecycleState(domain.StatusRunning) {
		t.Fatalf("post-resume state = %s, want RUNNING", lm.State())
	}

	if err := lm.Stop(ctx); err != nil {
		t.Fatalf("stop error: %v", err)
	}
	if lm.State() != LifecycleState(domain.StatusStopped) {
		t.Fatalf("post-stop state = %s, want STOPPED", lm.State())
	}
}

func TestLifecycleManager_CircuitBreaker(t *testing.T) {
	p := &fakePlugin{health: domain.HealthHealthy}
	lm := NewLifecycleManager(p, LifecycleHooks{}, 5*time.Second)

	for i := 0; i < 5; i++ {
		lm.RecordFailure()
	}
	if lm.Health() != domain.HealthDegraded {
		t.Errorf("health = %s, want DEGRADED after threshold", lm.Health())
	}
	lm.RecordSuccess()
	if lm.Health() != domain.HealthHealthy {
		t.Errorf("health = %s, want HEALTHY after success", lm.Health())
	}
}
