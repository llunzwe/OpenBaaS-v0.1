package application

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

type noopMetrics struct{}

func (n *noopMetrics) IncCounter(name string, labels map[string]string) {}
func (n *noopMetrics) RecordHistogram(name string, value float64, labels map[string]string) {}

type dummyPlugin struct{}

func (d *dummyPlugin) Metadata() framework.PluginMetadata { return framework.PluginMetadata{Name: "dummy"} }
func (d *dummyPlugin) Initialize(ctx context.Context, config map[string]interface{}) error {
	return nil
}
func (d *dummyPlugin) Shutdown(ctx context.Context) error { return nil }
func (d *dummyPlugin) Health() domain.HealthStatus        { return domain.HealthHealthy }

func TestRegistry_RegisterAndStartStop(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	reg := NewRegistry(logger, &noopMetrics{})
	p := &dummyPlugin{}

	if err := reg.Register("d1", p, framework.LifecycleHooks{}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, ok := reg.Get("d1"); !ok {
		t.Fatal("expected adapter d1 to exist")
	}

	ctx := context.Background()
	if err := reg.StartAll(ctx); err != nil {
		t.Fatalf("start all: %v", err)
	}
	if h := reg.Health(); h["d1"] != domain.HealthHealthy {
		t.Errorf("health = %s, want HEALTHY", h["d1"])
	}
	if err := reg.StopAll(ctx); err != nil {
		t.Fatalf("stop all: %v", err)
	}
}

func TestRegistry_LoadConfig(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	reg := NewRegistry(logger, &noopMetrics{})
	reg.RegisterFactory("dummy", func() framework.Plugin { return &dummyPlugin{} })

	cfg := &Config{
		Adapters: []AdapterConfig{
			{ID: "d2", Type: "dummy", Config: map[string]interface{}{"key": "val"}},
		},
	}
	ctx := context.Background()
	if err := reg.Load(ctx, cfg); err != nil {
		t.Fatalf("load: %v", err)
	}
	if _, ok := reg.Get("d2"); !ok {
		t.Fatal("expected adapter d2 to exist after load")
	}
}
