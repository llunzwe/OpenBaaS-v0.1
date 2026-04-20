// Package domain contains core enterprise domain types for the Oracle Gateway.
package domain

import "time"

// AdapterCategory classifies the industry vertical of an adapter.
type AdapterCategory string

// Industry vertical constants.
const (
	CategoryFinancial     AdapterCategory = "FINANCIAL"
	CategoryGovernment    AdapterCategory = "GOVERNMENT"
	CategoryHealthcare    AdapterCategory = "HEALTHCARE"
	CategoryEducation     AdapterCategory = "EDUCATION"
	CategoryTelecom       AdapterCategory = "TELECOM"
	CategoryManufacturing AdapterCategory = "MANUFACTURING"
	CategoryAgriculture   AdapterCategory = "AGRICULTURE"
	CategoryMining        AdapterCategory = "MINING"
	CategoryCustom        AdapterCategory = "CUSTOM"
)

// ProtocolType represents the transport protocol used by an adapter.
type ProtocolType string

// Supported protocol constants.
const (
	ProtocolHTTPPoll     ProtocolType = "HTTP_POLL"
	ProtocolWebhook      ProtocolType = "WEBHOOK"
	ProtocolSFTP         ProtocolType = "SFTP"
	ProtocolGRPC         ProtocolType = "GRPC"
	ProtocolMessageQueue ProtocolType = "MESSAGE_QUEUE"
	ProtocolFileDrop     ProtocolType = "FILE_DROP"
)

// HealthStatus indicates the runtime health of a component.
type HealthStatus string

// Health status constants.
const (
	HealthHealthy   HealthStatus = "HEALTHY"
	HealthDegraded  HealthStatus = "DEGRADED"
	HealthUnhealthy HealthStatus = "UNHEALTHY"
)

// AdapterStatus represents the lifecycle state of an adapter.
type AdapterStatus string

// Adapter lifecycle state constants.
const (
	StatusRegistered   AdapterStatus = "REGISTERED"
	StatusInitializing AdapterStatus = "INITIALIZING"
	StatusRunning      AdapterStatus = "RUNNING"
	StatusDegraded     AdapterStatus = "DEGRADED"
	StatusStopping     AdapterStatus = "STOPPING"
	StatusStopped      AdapterStatus = "STOPPED"
	StatusFailed       AdapterStatus = "FAILED"
)

// Adapter is the aggregate root representing an external system integration.
type Adapter struct {
	ID        string
	Name      string
	Category  AdapterCategory
	Protocols []ProtocolType
	Standards []string
	Connection Connection
	Status    AdapterStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Connection is a value object describing endpoint configuration.
type Connection struct {
	Endpoint    string
	AuthType    string
	Timeout     time.Duration
	RetryPolicy RetryPolicy
	Headers     map[string]string
	TLSConfig   *TLSConfig
}

// RetryPolicy defines resiliency parameters.
type RetryPolicy struct {
	MaxRetries int
	Backoff    time.Duration
}

// TLSConfig holds mutual-TLS parameters.
type TLSConfig struct {
	CertFile string
	KeyFile  string
	CAFile   string
}
