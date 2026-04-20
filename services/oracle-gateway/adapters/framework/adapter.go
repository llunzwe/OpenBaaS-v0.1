// Package framework provides an enterprise-grade plugin architecture for
// Local Systems Integration Adapters. It enables any industrial business
// application in Zimbabwe to integrate with the Sovereign BaaS platform
// through standardized interfaces, configuration-driven loading, and
// built-in resilience patterns.
//
// Design Principles (ISO/IEC 25010 aligned):
//   - Modularity: Each adapter is an independent deployable unit.
//   - Reliability: Circuit breakers, retries, and dead-letter queues.
//   - Maintainability: Interface-based design with clear separation.
//   - Security: Built-in authentication hooks and payload validation.
//   - Observability: Prometheus metrics, structured logging, health checks.
package framework

import (
	"context"
	"fmt"
	"time"
)

// Adapter is the core interface that every Local Systems Integration Adapter
// must implement. It follows the Plugin pattern (GoF) for dynamic loading.
type Adapter interface {
	// Name returns the unique adapter identifier (e.g., "ecocash", "zimra").
	Name() string

	// Version returns the semantic version of the adapter (e.g., "1.2.3").
	Version() string

	// Init initializes the adapter with its configuration. Called once at startup.
	Init(ctx context.Context, config AdapterConfig) error

	// Start begins adapter operation (polling, listening, etc.).
	Start(ctx context.Context) error

	// Stop gracefully shuts down the adapter.
	Stop(ctx context.Context) error

	// Health returns the current health status of the adapter.
	Health(ctx context.Context) HealthStatus

	// Capabilities returns the set of features this adapter supports.
	Capabilities() AdapterCapabilities
}

// Poller is implemented by adapters that fetch data from external systems
// on a periodic basis (e.g., polling a REST API every 30 seconds).
type Poller interface {
	Adapter

	// PollInterval returns the duration between poll cycles.
	PollInterval() time.Duration

	// Fetch retrieves raw records from the external system.
	// The framework handles retries, circuit breaking, and DLQ on error.
	Fetch(ctx context.Context) ([]ExternalRecord, error)
}

// WebhookReceiver is implemented by adapters that receive push notifications
// from external systems via HTTP webhooks.
type WebhookReceiver interface {
	Adapter

	// ValidateSignature verifies the cryptographic signature of an incoming
	// webhook request (HMAC-SHA256, ECDSA, or RSA).
	ValidateSignature(ctx context.Context, payload []byte, signature []byte, secret []byte) error

	// ParsePayload converts the raw webhook body into structured ExternalRecords.
	ParsePayload(ctx context.Context, body []byte) ([]ExternalRecord, error)
}

// StreamConsumer is implemented by adapters that consume from message queues
// or streaming platforms (Kafka, NATS, MQTT, etc.).
type StreamConsumer interface {
	Adapter

	// Subscribe establishes the subscription to the external stream.
	Subscribe(ctx context.Context, handler StreamMessageHandler) error
}

// StreamMessageHandler processes messages from a streaming source.
type StreamMessageHandler func(ctx context.Context, msg StreamMessage) error

// StreamMessage represents a message from an external streaming source.
type StreamMessage struct {
	Topic     string
	Key       []byte
	Value     []byte
	Timestamp time.Time
	Headers   map[string]string
}

// ExternalRecord is the standardized representation of data fetched from any
// external system. All adapters must normalize their data into this format.
type ExternalRecord struct {
	// SourceID uniquely identifies the external system that produced this record.
	SourceID string

	// RecordID is the unique identifier assigned by the external system.
	RecordID string

	// RecordType classifies the record (e.g., "transaction", "declaration",
	// "claim", "certificate").
	RecordType string

	// Payload contains the raw data as JSON bytes.
	Payload []byte

	// Timestamp is when the record was created in the external system.
	Timestamp time.Time

	// Signature is the cryptographic signature from the external system (if any).
	Signature []byte

	// Metadata holds adapter-specific annotations.
	Metadata map[string]string
}

// AdapterConfig holds the runtime configuration for an adapter.
type AdapterConfig struct {
	// Name is the adapter identifier.
	Name string `yaml:"name" json:"name"`

	// Type is the adapter type: "poller", "webhook", "stream".
	Type string `yaml:"type" json:"type"`

	// Version constraint for the adapter binary.
	Version string `yaml:"version" json:"version"`

	// Enabled controls whether the adapter is active.
	Enabled bool `yaml:"enabled" json:"enabled"`

	// Endpoint configuration for the external system.
	Endpoint EndpointConfig `yaml:"endpoint" json:"endpoint"`

	// Auth configuration for authenticating with the external system.
	Auth AuthConfig `yaml:"auth" json:"auth"`

	// Resilience configuration (circuit breaker, retry, timeout).
	Resilience ResilienceConfig `yaml:"resilience" json:"resilience"`

	// HealthCheck configuration.
	HealthCheck HealthCheckConfig `yaml:"health_check" json:"health_check"`

	// RateLimit configuration for outgoing requests.
	RateLimit RateLimitConfig `yaml:"rate_limit" json:"rate_limit"`

	// Schema validation configuration.
	SchemaValidation SchemaValidationConfig `yaml:"schema_validation" json:"schema_validation"`

	// DLQ (Dead Letter Queue) configuration for failed records.
	DLQ DLQConfig `yaml:"dlq" json:"dlq"`

	// Raw holds adapter-specific configuration as a map.
	Raw map[string]interface{} `yaml:"raw" json:"raw"`
}

// EndpointConfig describes how to reach the external system.
type EndpointConfig struct {
	URL            string            `yaml:"url" json:"url"`
	Method         string            `yaml:"method,omitempty" json:"method,omitempty"`
	Headers        map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	TimeoutSeconds int               `yaml:"timeout_seconds" json:"timeout_seconds"`
	TLS            TLSConfig         `yaml:"tls,omitempty" json:"tls,omitempty"`
}

// TLSConfig holds mutual-TLS configuration.
type TLSConfig struct {
	Enabled            bool   `yaml:"enabled" json:"enabled"`
	CACertPath         string `yaml:"ca_cert_path,omitempty" json:"ca_cert_path,omitempty"`
	ClientCertPath     string `yaml:"client_cert_path,omitempty" json:"client_cert_path,omitempty"`
	ClientKeyPath      string `yaml:"client_key_path,omitempty" json:"client_key_path,omitempty"`
	InsecureSkipVerify bool   `yaml:"insecure_skip_verify,omitempty" json:"insecure_skip_verify,omitempty"`
}

// AuthConfig holds authentication parameters.
type AuthConfig struct {
	// Type is one of: "none", "api_key", "basic", "bearer", "hmac", "mtls".
	Type string `yaml:"type" json:"type"`

	// APIKey configuration (when Type == "api_key").
	APIKey APIKeyAuth `yaml:"api_key,omitempty" json:"api_key,omitempty"`

	// Basic configuration (when Type == "basic").
	Basic BasicAuth `yaml:"basic,omitempty" json:"basic,omitempty"`

	// Bearer configuration (when Type == "bearer").
	Bearer BearerAuth `yaml:"bearer,omitempty" json:"bearer,omitempty"`

	// HMAC configuration (when Type == "hmac").
	HMAC HMACAuth `yaml:"hmac,omitempty" json:"hmac,omitempty"`
}

// APIKeyAuth configures API-key authentication.
type APIKeyAuth struct {
	HeaderName string `yaml:"header_name" json:"header_name"`
	Key        string `yaml:"key" json:"key"`
}

// BasicAuth configures HTTP Basic authentication.
type BasicAuth struct {
	Username string `yaml:"username" json:"username"`
	Password string `yaml:"password" json:"password"`
}

// BearerAuth configures Bearer token authentication.
type BearerAuth struct {
	Token  string `yaml:"token" json:"token"`
	Source string `yaml:"source" json:"source"` // "static", "vault", "oauth"
}

// HMACAuth configures HMAC-SHA256 request signing.
type HMACAuth struct {
	Secret     string `yaml:"secret" json:"secret"`
	HeaderName string `yaml:"header_name" json:"header_name"`
	Algorithm  string `yaml:"algorithm" json:"algorithm"` // "sha256", "sha512"
}

// ResilienceConfig configures fault-tolerance patterns.
type ResilienceConfig struct {
	// CircuitBreaker configuration.
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker" json:"circuit_breaker"`

	// Retry configuration.
	Retry RetryConfig `yaml:"retry" json:"retry"`

	// TimeoutSeconds for a single operation attempt.
	TimeoutSeconds int `yaml:"timeout_seconds" json:"timeout_seconds"`
}

// CircuitBreakerConfig follows the standard 3-state pattern (CLOSED, OPEN, HALF_OPEN).
type CircuitBreakerConfig struct {
	Enabled                bool  `yaml:"enabled" json:"enabled"`
	FailureThreshold       int   `yaml:"failure_threshold" json:"failure_threshold"`
	SuccessThreshold       int   `yaml:"success_threshold" json:"success_threshold"`
	TimeoutSeconds         int   `yaml:"timeout_seconds" json:"timeout_seconds"`
	HalfOpenMaxCalls       int   `yaml:"half_open_max_calls" json:"half_open_max_calls"`
}

// RetryConfig configures exponential backoff retries.
type RetryConfig struct {
	Enabled          bool    `yaml:"enabled" json:"enabled"`
	MaxAttempts      int     `yaml:"max_attempts" json:"max_attempts"`
	InitialInterval  float64 `yaml:"initial_interval_seconds" json:"initial_interval_seconds"`
	MaxInterval      float64 `yaml:"max_interval_seconds" json:"max_interval_seconds"`
	Multiplier       float64 `yaml:"multiplier" json:"multiplier"`
	RetryableStatusCodes []int `yaml:"retryable_status_codes,omitempty" json:"retryable_status_codes,omitempty"`
}

// HealthCheckConfig configures adapter health probes.
type HealthCheckConfig struct {
	Enabled          bool `yaml:"enabled" json:"enabled"`
	IntervalSeconds  int  `yaml:"interval_seconds" json:"interval_seconds"`
	TimeoutSeconds   int  `yaml:"timeout_seconds" json:"timeout_seconds"`
	FailureThreshold int  `yaml:"failure_threshold" json:"failure_threshold"`
}

// RateLimitConfig configures outgoing request throttling.
type RateLimitConfig struct {
	Enabled    bool    `yaml:"enabled" json:"enabled"`
	RPS        float64 `yaml:"rps" json:"rps"`
	Burst      int     `yaml:"burst" json:"burst"`
}

// SchemaValidationConfig configures JSON Schema validation.
type SchemaValidationConfig struct {
	Enabled    bool   `yaml:"enabled" json:"enabled"`
	SchemaPath string `yaml:"schema_path,omitempty" json:"schema_path,omitempty"`
}

// DLQConfig configures the Dead Letter Queue for unprocessable records.
type DLQConfig struct {
	Enabled           bool   `yaml:"enabled" json:"enabled"`
	MaxRetries        int    `yaml:"max_retries" json:"max_retries"`
	NATSSubject       string `yaml:"nats_subject" json:"nats_subject"`
	RetentionHours    int    `yaml:"retention_hours" json:"retention_hours"`
}

// AdapterCapabilities describes what an adapter can do.
type AdapterCapabilities struct {
	SupportsPolling     bool `json:"supports_polling"`
	SupportsWebhook     bool `json:"supports_webhook"`
	SupportsStreaming   bool `json:"supports_streaming"`
	SupportsBidirectional bool `json:"supports_bidirectional"`
}

// HealthStatus represents the health of an adapter.
type HealthStatus string

const (
	HealthStatusHealthy     HealthStatus = "HEALTHY"
	HealthStatusDegraded    HealthStatus = "DEGRADED"
	HealthStatusUnhealthy   HealthStatus = "UNHEALTHY"
	HealthStatusUnknown     HealthStatus = "UNKNOWN"
)

// AdapterRegistration is used by adapter authors to register their implementations.
type AdapterRegistration struct {
	Name         string
	Version      string
	Factory      func() Adapter
	Capabilities AdapterCapabilities
}

// Registry maintains the set of available adapters.
type Registry struct {
	adapters map[string]AdapterRegistration
}

// NewRegistry creates an empty adapter registry.
func NewRegistry() *Registry {
	return &Registry{
		adapters: make(map[string]AdapterRegistration),
	}
}

// Register adds an adapter to the registry.
func (r *Registry) Register(reg AdapterRegistration) error {
	if reg.Name == "" {
		return fmt.Errorf("adapter name cannot be empty")
	}
	if reg.Factory == nil {
		return fmt.Errorf("adapter factory cannot be nil")
	}
	r.adapters[reg.Name] = reg
	return nil
}

// Get retrieves an adapter registration by name.
func (r *Registry) Get(name string) (AdapterRegistration, bool) {
	reg, ok := r.adapters[name]
	return reg, ok
}

// List returns all registered adapter names.
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.adapters))
	for name := range r.adapters {
		names = append(names, name)
	}
	return names
}
