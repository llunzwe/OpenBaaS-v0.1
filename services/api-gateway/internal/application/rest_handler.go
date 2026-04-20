package application

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
)

// GatewayClient is the interface to the underlying gRPC API Gateway.
// In production, this is implemented by a gRPC client to the APIGatewayService.
type GatewayClient interface {
	SubmitTransaction(ctx context.Context, tx *domain.TransactionContext) (*TransactionResult, error)
	QueryTransaction(ctx context.Context, tx *domain.TransactionContext) (*QueryResult, error)
	GetTransactionStatus(ctx context.Context, channelID, txID string) (*TransactionStatus, error)
	GetChaincodeMetadata(ctx context.Context, channelID, chaincodeID string) (*domain.ChaincodeMetadata, error)
}

// TransactionResult holds the result of a submitted transaction.
type TransactionResult struct {
	TransactionID string
	Status        string
	WebhookSecret string
	SubmittedAt   time.Time
}

// QueryResult holds the result of a chaincode query.
type QueryResult struct {
	JSONResponse string
	PeerMSPID    string
	LatencyMS    uint64
	CacheHit     bool
}

// TransactionStatus holds the status of a transaction.
type TransactionStatus struct {
	TransactionID     string
	Status            string
	ValidationCode    string
	BlockNumber       uint64
	BlockHash         string
	JSONResponsePayload string
	CommittedAt       time.Time
}

// RESTHandler orchestrates REST-to-gRPC translation.
type RESTHandler struct {
	gatewayClient GatewayClient
}

// NewRESTHandler creates a new REST handler.
func NewRESTHandler(gatewayClient GatewayClient) (*RESTHandler, error) {
	if gatewayClient == nil {
		return nil, fmt.Errorf("gatewayClient is required")
	}
	return &RESTHandler{gatewayClient: gatewayClient}, nil
}

// SubmitTransaction translates a REST transaction request to gRPC and submits it.
func (h *RESTHandler) SubmitTransaction(ctx context.Context, txCtx *domain.TransactionContext) (*TransactionResult, error) {
	if h.gatewayClient == nil {
		return nil, fmt.Errorf("gateway client not initialized")
	}

	result, err := h.gatewayClient.SubmitTransaction(ctx, txCtx)
	if err != nil {
		return nil, fmt.Errorf("transaction submission failed: %w", err)
	}

	return result, nil
}

// QueryTransaction executes a read-only chaincode query via REST.
func (h *RESTHandler) QueryTransaction(ctx context.Context, txCtx *domain.TransactionContext) (*QueryResult, error) {
	if h.gatewayClient == nil {
		return nil, fmt.Errorf("gateway client not initialized")
	}

	result, err := h.gatewayClient.QueryTransaction(ctx, txCtx)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return result, nil
}

// GetTransactionStatus polls for transaction completion status.
func (h *RESTHandler) GetTransactionStatus(ctx context.Context, channelID, txID string) (*TransactionStatus, error) {
	if h.gatewayClient == nil {
		return nil, fmt.Errorf("gateway client not initialized")
	}

	status, err := h.gatewayClient.GetTransactionStatus(ctx, channelID, txID)
	if err != nil {
		return nil, fmt.Errorf("status query failed: %w", err)
	}

	return status, nil
}

// GenerateOpenAPISpec creates an OpenAPI 3.0 specification from chaincode metadata.
func (h *RESTHandler) GenerateOpenAPISpec(ctx context.Context, channelID, chaincodeID string) (*OpenAPISpec, error) {
	if h.gatewayClient == nil {
		return nil, fmt.Errorf("gateway client not initialized")
	}

	meta, err := h.gatewayClient.GetChaincodeMetadata(ctx, channelID, chaincodeID)
	if err != nil {
		return nil, fmt.Errorf("metadata retrieval failed: %w", err)
	}

	spec := &OpenAPISpec{
		OpenAPIVersion: "3.0.3",
		Title:          fmt.Sprintf("%s Chaincode API", chaincodeID),
		Description:    fmt.Sprintf("Auto-generated REST API for %s on channel %s", chaincodeID, channelID),
		Version:        meta.Version,
		Paths:          make([]OpenAPIPath, 0, len(meta.Functions)),
		Schemas:        make([]OpenAPISchema, 0, len(meta.Functions)*2),
	}

	for _, fn := range meta.Functions {
		path := OpenAPIPath{
			Path:        fmt.Sprintf("/v1/{tenant}/channels/%s/chaincodes/%s/%s", channelID, chaincodeID, fn.Name),
			Method:      "POST",
			Summary:     fn.Description,
			OperationID: fmt.Sprintf("%s_%s", chaincodeID, fn.Name),
		}

		if fn.IsQuery {
			path.Method = "GET"
			path.Path = fmt.Sprintf("/v1/{tenant}/channels/%s/chaincodes/%s/%s/query", channelID, chaincodeID, fn.Name)
		}

		spec.Paths = append(spec.Paths, path)
	}

	return spec, nil
}

// OpenAPISpec is a simplified OpenAPI 3.0 representation.
type OpenAPISpec struct {
	OpenAPIVersion string        `json:"openapi"`
	Title          string        `json:"title"`
	Description    string        `json:"description"`
	Version        string        `json:"version"`
	Paths          []OpenAPIPath `json:"paths"`
	Schemas        []OpenAPISchema `json:"schemas"`
}

// OpenAPIPath describes a single API path.
type OpenAPIPath struct {
	Path        string `json:"path"`
	Method      string `json:"method"`
	Summary     string `json:"summary"`
	OperationID string `json:"operationId"`
}

// OpenAPISchema describes a JSON Schema.
type OpenAPISchema struct {
	Name       string          `json:"name"`
	JSONSchema json.RawMessage `json:"json_schema"`
}

func computeWebhookSignature(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, crypto.DeriveWebhookKey(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
