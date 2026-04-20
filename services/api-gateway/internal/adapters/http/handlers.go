package http

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/crypto"
)

// handleSubmitTransaction handles POST /v1/{tenant}/channels/{channel}/chaincodes/{chaincode}/{function}
func (s *Server) handleSubmitTransaction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	tenantID := chi.URLParam(r, "tenant")
	channelID := chi.URLParam(r, "channel")
	chaincodeID := chi.URLParam(r, "chaincode")
	function := chi.URLParam(r, "function")

	var reqBody struct {
		Args           []string `json:"args"`
		WebhookURL     string   `json:"webhook_url,omitempty"`
		IdempotencyKey string   `json:"idempotency_key,omitempty"`
		TimeoutSeconds uint32   `json:"timeout_seconds,omitempty"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&reqBody); err != nil {
		s.writeError(w, ctx, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse JSON body")
		return
	}
	defer r.Body.Close()

	txCtx := &domain.TransactionContext{
		CorrelationID:  requestIDFromContext(ctx),
		TenantID:       tenantID,
		ChannelID:      channelID,
		ChaincodeID:    chaincodeID,
		Function:       function,
		JSONArgs:       reqBody.Args,
		WebhookURL:     reqBody.WebhookURL,
		IdempotencyKey: reqBody.IdempotencyKey,
		TimeoutSeconds: reqBody.TimeoutSeconds,
	}

	result, err := s.handler.SubmitTransaction(ctx, txCtx)
	if err != nil {
		code, message, status := s.mapErrorToPublic(err)
		s.writeError(w, ctx, status, code, message)
		return
	}

	resp := map[string]interface{}{
		"transaction_id": result.TransactionID,
		"status":         result.Status,
		"submitted_at":   result.SubmittedAt.Format(time.RFC3339),
		"channel_id":     channelID,
		"chaincode_id":   chaincodeID,
		"function":       function,
	}

	if result.WebhookSecret != "" {
		resp["webhook_secret"] = result.WebhookSecret
	}

	s.writeJSON(w, http.StatusAccepted, resp)
}

// handleQueryTransaction handles GET /v1/{tenant}/channels/{channel}/chaincodes/{chaincode}/{function}/query
func (s *Server) handleQueryTransaction(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	tenantID := chi.URLParam(r, "tenant")
	channelID := chi.URLParam(r, "channel")
	chaincodeID := chi.URLParam(r, "chaincode")
	function := chi.URLParam(r, "function")

	// Parse query parameters as JSON args with basic validation
	var args []string
	for key, values := range r.URL.Query() {
		if strings.HasPrefix(key, "arg") && len(values) > 0 {
			arg := strings.TrimSpace(values[0])
			// Reject potentially dangerous input patterns
			if strings.Contains(arg, "\x00") {
				s.writeError(w, ctx, http.StatusBadRequest, "INVALID_ARGUMENT", "null byte in query argument")
				return
			}
			if len(arg) > 4096 {
				s.writeError(w, ctx, http.StatusBadRequest, "INVALID_ARGUMENT", "query argument exceeds 4096 characters")
				return
			}
			args = append(args, arg)
		}
	}

	txCtx := &domain.TransactionContext{
		CorrelationID: requestIDFromContext(ctx),
		TenantID:      tenantID,
		ChannelID:     channelID,
		ChaincodeID:   chaincodeID,
		Function:      function,
		JSONArgs:      args,
	}

	result, err := s.handler.QueryTransaction(ctx, txCtx)
	if err != nil {
		code, message, status := s.mapErrorToPublic(err)
		s.writeError(w, ctx, status, code, message)
		return
	}

	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"response":    result.JSONResponse,
		"peer_msp_id": result.PeerMSPID,
		"latency_ms":  result.LatencyMS,
		"cache_hit":   result.CacheHit,
	})
}

// handleTransactionStatus handles GET /v1/{tenant}/channels/{channel}/transactions/{tx_id}/status
func (s *Server) handleTransactionStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	channelID := chi.URLParam(r, "channel")
	txID := chi.URLParam(r, "tx_id")

	txStatus, err := s.handler.GetTransactionStatus(ctx, channelID, txID)
	if err != nil {
		code, message, status := s.mapErrorToPublic(err)
		s.writeError(w, ctx, status, code, message)
		return
	}

	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"transaction_id":     txStatus.TransactionID,
		"status":             txStatus.Status,
		"validation_code":    txStatus.ValidationCode,
		"block_number":       txStatus.BlockNumber,
		"block_hash":         txStatus.BlockHash,
		"response_payload":   txStatus.JSONResponsePayload,
		"committed_at":       txStatus.CommittedAt.Format(time.RFC3339),
	})
}

// handleOpenAPI handles GET /v1/{tenant}/channels/{channel}/chaincodes/{chaincode}/openapi
func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	channelID := chi.URLParam(r, "channel")
	chaincodeID := chi.URLParam(r, "chaincode")

	spec, err := s.handler.GenerateOpenAPISpec(ctx, channelID, chaincodeID)
	if err != nil {
		code, message, status := s.mapErrorToPublic(err)
		s.writeError(w, ctx, status, code, message)
		return
	}

	s.writeJSON(w, http.StatusOK, spec)
}

// handleRegisterWebhook handles POST /v1/{tenant}/webhooks
func (s *Server) handleRegisterWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenantID := chi.URLParam(r, "tenant")
	if tenantID == "" {
		s.writeError(w, ctx, http.StatusBadRequest, "INVALID_REQUEST", "tenant is required")
		return
	}

	var reqBody struct {
		ChannelID   string   `json:"channel_id"`
		ChaincodeID string   `json:"chaincode_id"`
		URL         string   `json:"url"`
		EventTypes  []string `json:"event_types"`
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&reqBody); err != nil {
		s.writeError(w, ctx, http.StatusBadRequest, "INVALID_REQUEST", "Failed to parse JSON body")
		return
	}
	defer r.Body.Close()

	if err := validateWebhookURL(reqBody.URL); err != nil {
		s.writeError(w, ctx, http.StatusBadRequest, "INVALID_WEBHOOK_URL", err.Error())
		return
	}

	if s.webhooks == nil {
		s.writeError(w, ctx, http.StatusServiceUnavailable, "NOT_CONFIGURED", "webhook repository not configured")
		return
	}

	secret, err := crypto.GenerateWebhookSecret()
	if err != nil {
		s.writeError(w, ctx, http.StatusInternalServerError, "SECRET_GENERATION_FAILED", "failed to generate webhook secret")
		return
	}
	webhookID, err := crypto.GenerateWebhookID()
	if err != nil {
		s.writeError(w, ctx, http.StatusInternalServerError, "ID_GENERATION_FAILED", "failed to generate webhook ID")
		return
	}

	now := time.Now().UTC()
	sub := &domain.WebhookSubscription{
		ID:          webhookID,
		TenantID:    tenantID,
		ChannelID:   reqBody.ChannelID,
		ChaincodeID: reqBody.ChaincodeID,
		URL:         reqBody.URL,
		EventTypes:  reqBody.EventTypes,
		SecretHash:  crypto.CanonicalHash(secret),
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.webhooks.Save(ctx, sub); err != nil {
		code, message, status := s.mapErrorToPublic(err)
		s.writeError(w, ctx, status, code, message)
		return
	}

	s.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"webhook_id":  webhookID,
		"url":         reqBody.URL,
		"secret_hash": sub.SecretHash,
		"created_at":  now.Format(time.RFC3339),
		"secret":      secret, // Returned once at creation; tenant must store it securely
	})
}

// handleListWebhooks handles GET /v1/{tenant}/webhooks
func (s *Server) handleListWebhooks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenantID := chi.URLParam(r, "tenant")
	if tenantID == "" {
		s.writeError(w, ctx, http.StatusBadRequest, "INVALID_REQUEST", "tenant is required")
		return
	}

	if s.webhooks == nil {
		s.writeError(w, ctx, http.StatusServiceUnavailable, "NOT_CONFIGURED", "webhook repository not configured")
		return
	}

	subs, err := s.webhooks.GetByTenant(ctx, tenantID)
	if err != nil {
		code, message, status := s.mapErrorToPublic(err)
		s.writeError(w, ctx, status, code, message)
		return
	}

	// Redact secret hashes in list view
	results := make([]map[string]interface{}, 0, len(subs))
	for _, sub := range subs {
		results = append(results, map[string]interface{}{
			"webhook_id":   sub.ID,
			"channel_id":   sub.ChannelID,
			"chaincode_id": sub.ChaincodeID,
			"url":          sub.URL,
			"event_types":  sub.EventTypes,
			"active":       sub.Active,
			"created_at":   sub.CreatedAt.Format(time.RFC3339),
		})
	}

	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"webhooks": results,
	})
}

// handleHealthz handles GET /healthz
func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

// handleReadyz handles GET /readyz
func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	// In production, check downstream dependencies (gRPC gateway, database, etc.)
	ready := true
	// TODO: add dependency health checks
	if !ready {
		s.writeError(w, r.Context(), http.StatusServiceUnavailable, "NOT_READY", "downstream dependency unavailable")
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
