// Package ecocash provides a stub adapter for EcoCash mobile money integration.
package ecocash

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// Config holds EcoCash-specific configuration.
type Config struct {
	Endpoint string `json:"endpoint"`
	APIKey   string `json:"api_key"`
	Interval int    `json:"interval_seconds"`
}

// Adapter implements the framework.Plugin interface for EcoCash.
type Adapter struct {
	config Config
}

// NewAdapter creates a new EcoCash adapter instance.
func NewAdapter() *Adapter {
	return &Adapter{}
}

// Metadata returns plugin metadata.
func (a *Adapter) Metadata() framework.PluginMetadata {
	return framework.PluginMetadata{
		Name:      "EcoCash",
		Version:   "1.0.0",
		Vendor:    "Cassava Smartech",
		Category:  domain.CategoryFinancial,
		Protocols: []domain.ProtocolType{domain.ProtocolHTTPPoll},
		Standards: []string{"ISO27001", "PCI_DSS"},
	}
}

// Initialize validates and stores configuration.
func (a *Adapter) Initialize(ctx context.Context, config map[string]interface{}) error {
	if config == nil {
		return fmt.Errorf("ecocash: nil config")
	}
	if ep, ok := config["endpoint"].(string); ok {
		a.config.Endpoint = ep
	}
	if key, ok := config["api_key"].(string); ok {
		a.config.APIKey = key
	}
	if iv, ok := config["interval_seconds"].(float64); ok {
		a.config.Interval = int(iv)
	}
	if a.config.Endpoint == "" {
		return fmt.Errorf("ecocash: endpoint required")
	}
	slog.WarnContext(ctx, "adapter is a stub", "adapter", "EcoCash")
	return nil
}

// Shutdown performs graceful teardown.
func (a *Adapter) Shutdown(ctx context.Context) error {
	return nil
}

// Health returns the adapter health.
func (a *Adapter) Health() domain.HealthStatus {
	if a.config.Endpoint == "" {
		return domain.HealthUnhealthy
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, a.config.Endpoint, nil)
	if err != nil {
		return domain.HealthUnhealthy
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return domain.HealthUnhealthy
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 500 {
		return domain.HealthHealthy
	}
	return domain.HealthUnhealthy
}
