package application

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// PluginFactory creates a new Plugin instance by type name.
type PluginFactory func() framework.Plugin

// MetricsCollector defines the interface for observability metrics.
type MetricsCollector interface {
	IncCounter(name string, labels map[string]string)
	RecordHistogram(name string, value float64, labels map[string]string)
}

// Registry manages adapter plugin lifecycle and health aggregation.
type Registry struct {
	mu        sync.RWMutex
	adapters  map[string]*framework.LifecycleManager
	factories map[string]PluginFactory
	health    map[string]domain.HealthStatus
	metrics   MetricsCollector
	logger    *slog.Logger
}

// NewRegistry creates an empty registry.
func NewRegistry(logger *slog.Logger, metrics MetricsCollector) *Registry {
	return &Registry{
		adapters:  make(map[string]*framework.LifecycleManager),
		factories: make(map[string]PluginFactory),
		health:    make(map[string]domain.HealthStatus),
		metrics:   metrics,
		logger:    logger,
	}
}

// RegisterFactory binds a type name to a factory function.
func (r *Registry) RegisterFactory(name string, factory PluginFactory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[name] = factory
}

// Register inserts an adapter into the registry and wraps it with lifecycle management.
func (r *Registry) Register(id string, plugin framework.Plugin, hooks framework.LifecycleHooks) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.adapters[id]; exists {
		return fmt.Errorf("adapter %q already registered", id)
	}
	lm := framework.NewLifecycleManager(plugin, hooks, 30*time.Second)
	r.adapters[id] = lm
	r.health[id] = domain.HealthHealthy
	r.metrics.IncCounter("adapter_registered", map[string]string{"id": id})
	r.logger.Info("adapter registered", slog.String("id", id), slog.String("name", plugin.Metadata().Name))
	return nil
}

// Load instantiates adapters from a Config and initialises them.
func (r *Registry) Load(ctx context.Context, cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("nil config")
	}
	for _, ac := range cfg.Adapters {
		factory, ok := r.factories[ac.Type]
		if !ok {
			return fmt.Errorf("unknown adapter type %q", ac.Type)
		}
		plugin := factory()
		if err := r.Register(ac.ID, plugin, framework.LifecycleHooks{}); err != nil {
			return err
		}
		if err := plugin.Initialize(ctx, ac.Config); err != nil {
			return fmt.Errorf("init adapter %q: %w", ac.ID, err)
		}
	}
	return nil
}

// StartAll transitions every registered adapter to RUNNING.
func (r *Registry) StartAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, lm := range r.adapters {
		if err := lm.Initialize(ctx); err != nil {
			r.logger.Error("adapter init failed", slog.String("id", id), slog.Any("err", err))
			continue
		}
		if err := lm.Start(ctx); err != nil {
			r.logger.Error("adapter start failed", slog.String("id", id), slog.Any("err", err))
			continue
		}
		r.logger.Info("adapter started", slog.String("id", id))
	}
	return nil
}

// StopAll gracefully stops every adapter.
func (r *Registry) StopAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, lm := range r.adapters {
		if err := lm.Stop(ctx); err != nil {
			r.logger.Error("adapter stop failed", slog.String("id", id), slog.Any("err", err))
		}
	}
	return nil
}

// Health returns a snapshot of all adapter health statuses.
func (r *Registry) Health() map[string]domain.HealthStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]domain.HealthStatus, len(r.adapters))
	for id, lm := range r.adapters {
		out[id] = lm.Health()
	}
	return out
}

// Get retrieves a lifecycle manager by ID.
func (r *Registry) Get(id string) (*framework.LifecycleManager, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	lm, ok := r.adapters[id]
	return lm, ok
}
