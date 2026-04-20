// Package framework provides the enterprise plugin architecture for adapter integration.
package framework

import (
	"context"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// Plugin is the core extension interface that every local-system adapter must implement.
type Plugin interface {
	// Metadata returns descriptive and compliance metadata for the plugin.
	Metadata() PluginMetadata
	// Initialize prepares the plugin with runtime configuration.
	Initialize(ctx context.Context, config map[string]interface{}) error
	// Shutdown performs a graceful teardown.
	Shutdown(ctx context.Context) error
	// Health returns the current health status.
	Health() domain.HealthStatus
}

// PluginMetadata describes a plugin's identity, category, protocols, and compliance standards.
type PluginMetadata struct {
	Name     string
	Version  string
	Vendor   string
	Category domain.AdapterCategory
	Protocols []domain.ProtocolType
	Standards []string // e.g. ISO27001, ISO20000, ISO22301, PCI_DSS, HIPAA, GDPR
}
