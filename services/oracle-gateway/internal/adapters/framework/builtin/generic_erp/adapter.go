// Package generic_erp provides a stub adapter for generic ERP file-drop integration.
package generic_erp

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// Config holds Generic ERP-specific configuration.
type Config struct {
	Bucket   string `json:"bucket"`
	Prefix   string `json:"prefix"`
	Format   string `json:"format"`
}

// Adapter implements the framework.Plugin interface for Generic ERP.
type Adapter struct {
	config Config
}

// NewAdapter creates a new Generic ERP adapter instance.
func NewAdapter() *Adapter {
	return &Adapter{}
}

// Metadata returns plugin metadata.
func (a *Adapter) Metadata() framework.PluginMetadata {
	return framework.PluginMetadata{
		Name:      "GenericERP",
		Version:   "1.0.0",
		Vendor:    "Generic",
		Category:  domain.CategoryManufacturing,
		Protocols: []domain.ProtocolType{domain.ProtocolFileDrop},
		Standards: []string{"ISO27001", "ISO22301"},
	}
}

// Initialize validates and stores configuration.
func (a *Adapter) Initialize(ctx context.Context, config map[string]interface{}) error {
	if config == nil {
		return fmt.Errorf("generic_erp: nil config")
	}
	if bucket, ok := config["bucket"].(string); ok {
		a.config.Bucket = bucket
	}
	if a.config.Bucket == "" {
		return fmt.Errorf("generic_erp: bucket required")
	}
	slog.WarnContext(ctx, "adapter is a stub", "adapter", "GenericERP")
	return nil
}

// Shutdown performs graceful teardown.
func (a *Adapter) Shutdown(ctx context.Context) error {
	return nil
}

// Health returns the adapter health.
func (a *Adapter) Health() domain.HealthStatus {
	if a.config.Bucket == "" {
		return domain.HealthUnhealthy
	}
	return domain.HealthHealthy
}
