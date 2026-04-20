// Package mohcc provides a stub adapter for Ministry of Health and Child Care claims.
package mohcc

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// Config holds MOHCC-specific configuration.
type Config struct {
	Endpoint string `json:"endpoint"`
	BearerToken string `json:"bearer_token"`
}

// Adapter implements the framework.Plugin interface for MOHCC.
type Adapter struct {
	config Config
}

// NewAdapter creates a new MOHCC adapter instance.
func NewAdapter() *Adapter {
	return &Adapter{}
}

// Metadata returns plugin metadata.
func (a *Adapter) Metadata() framework.PluginMetadata {
	return framework.PluginMetadata{
		Name:      "MOHCC",
		Version:   "1.0.0",
		Vendor:    "Ministry of Health and Child Care",
		Category:  domain.CategoryHealthcare,
		Protocols: []domain.ProtocolType{domain.ProtocolHTTPPoll, domain.ProtocolWebhook},
		Standards: []string{"ISO27001", "HIPAA"},
	}
}

// Initialize validates and stores configuration.
func (a *Adapter) Initialize(ctx context.Context, config map[string]interface{}) error {
	if config == nil {
		return fmt.Errorf("mohcc: nil config")
	}
	if ep, ok := config["endpoint"].(string); ok {
		a.config.Endpoint = ep
	}
	if a.config.Endpoint == "" {
		return fmt.Errorf("mohcc: endpoint required")
	}
	slog.WarnContext(ctx, "adapter is a stub", "adapter", "MOHCC")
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
