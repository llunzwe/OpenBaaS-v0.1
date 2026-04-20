package domain

import (
	"time"
)

// RESTGatewayRoute defines an HTTP route mapping for the REST Gateway.
type RESTGatewayRoute struct {
	TenantID     string
	ChannelID    string
	ChaincodeID  string
	Function     string
	HTTPMethod   string
	HTTPPath     string
	RateLimit    RateLimitBucket
	CreatedAt    time.Time
}

// RateLimitBucket defines token-bucket parameters.
type RateLimitBucket struct {
	Burst      int
	RefillRate float64 // per second
}

// ChaincodeMetadata holds introspection data for a deployed chaincode.
type ChaincodeMetadata struct {
	ChannelID     string
	ChaincodeID   string
	Version       string
	Functions     []ChaincodeFunction
	Events        []ChaincodeEventSchema
	LastUpdatedAt time.Time
}

// ChaincodeFunction describes a single chaincode function.
type ChaincodeFunction struct {
	Name           string
	Description    string
	Parameters     []FunctionParameter
	ReturnType     string
	IsQuery        bool
}

// FunctionParameter describes a single function parameter.
type FunctionParameter struct {
	Name        string
	Type        string
	Description string
	Required    bool
}

// ChaincodeEventSchema describes an event emitted by chaincode.
type ChaincodeEventSchema struct {
	Name        string
	Description string
	PayloadType string
}

// WebhookSubscription represents a tenant-registered webhook for async notifications.
type WebhookSubscription struct {
	ID        string
	TenantID  string
	ChannelID string
	ChaincodeID string
	URL       string
	EventTypes []string
	SecretHash []byte
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsSubscribedTo returns true if the webhook is subscribed to the given event type.
func (w *WebhookSubscription) IsSubscribedTo(eventType string) bool {
	for _, et := range w.EventTypes {
		if et == eventType {
			return true
		}
	}
	return false
}

// WebhookEvent represents a single webhook notification to be dispatched.
type WebhookEvent struct {
	ID          string
	URL         string
	EventType   string
	Payload     []byte
	Secret      string
	Headers     map[string]string
	TenantID    string
	ChannelID   string
	ChaincodeID string
	CreatedAt   time.Time
}

// TransactionContext holds the normalized context for a REST transaction.
type TransactionContext struct {
	CorrelationID   string
	TenantID        string
	IdentityID      string
	ChannelID       string
	ChaincodeID     string
	Function        string
	JSONArgs        []string
	WebhookURL      string
	IdempotencyKey  string
	TimeoutSeconds  uint32
}

// OpenAPISpec represents a simplified OpenAPI 3.0 specification.
type OpenAPISpec struct {
	OpenAPIVersion  string                 `json:"openapi"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	Version         string                 `json:"version"`
	Paths           []OpenAPIPath          `json:"paths"`
	Schemas         []OpenAPISchema        `json:"schemas"`
	SecuritySchemes map[string]interface{} `json:"securitySchemes,omitempty"`
}

// OpenAPIPath describes a single API path.
type OpenAPIPath struct {
	Path              string           `json:"path"`
	Method            string           `json:"method"`
	Summary           string           `json:"summary"`
	OperationID       string           `json:"operationId"`
	RequestSchemaRef  string           `json:"requestSchemaRef,omitempty"`
	ResponseSchemaRef string           `json:"responseSchemaRef,omitempty"`
	Parameters        []OpenAPIParameter `json:"parameters,omitempty"`
}

// OpenAPIParameter describes a single path/query/header parameter.
type OpenAPIParameter struct {
	Name        string `json:"name"`
	InLocation  string `json:"in"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description,omitempty"`
}

// OpenAPISchema describes a JSON Schema component.
type OpenAPISchema struct {
	Name       string                 `json:"name"`
	JSONSchema map[string]interface{} `json:"json_schema"`
}
