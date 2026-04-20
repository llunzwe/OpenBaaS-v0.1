// Package zimra provides a stub adapter for ZIMRA tax authority webhooks.
package zimra

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// Config holds ZIMRA-specific configuration.
type Config struct {
	WebhookSecret string `json:"webhook_secret"`
	AllowedIPs    []string `json:"allowed_ips"`
}

// Adapter implements the framework.Plugin interface for ZIMRA.
type Adapter struct {
	config Config
}

// NewAdapter creates a new ZIMRA adapter instance.
func NewAdapter() *Adapter {
	return &Adapter{}
}

// Metadata returns plugin metadata.
func (a *Adapter) Metadata() framework.PluginMetadata {
	return framework.PluginMetadata{
		Name:      "ZIMRA",
		Version:   "1.0.0",
		Vendor:    "ZIMRA",
		Category:  domain.CategoryGovernment,
		Protocols: []domain.ProtocolType{domain.ProtocolWebhook},
		Standards: []string{"ISO27001", "ISO20000"},
	}
}

// Initialize validates and stores configuration.
func (a *Adapter) Initialize(ctx context.Context, config map[string]interface{}) error {
	if config == nil {
		return fmt.Errorf("zimra: nil config")
	}
	if secret, ok := config["webhook_secret"].(string); ok {
		a.config.WebhookSecret = secret
	}
	slog.WarnContext(ctx, "adapter is a stub", "adapter", "ZIMRA")
	return nil
}

// Shutdown performs graceful teardown.
func (a *Adapter) Shutdown(ctx context.Context) error {
	return nil
}

// Health returns the adapter health.
func (a *Adapter) Health() domain.HealthStatus {
	if a.config.WebhookSecret == "" {
		return domain.HealthUnhealthy
	}
	return domain.HealthHealthy
}
