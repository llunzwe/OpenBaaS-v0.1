package http

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/application"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
)

// WebhookRepository persists webhook subscriptions.
type WebhookRepository interface {
	Save(ctx context.Context, sub *domain.WebhookSubscription) error
	GetByTenant(ctx context.Context, tenantID string) ([]*domain.WebhookSubscription, error)
}

// requestIDKey is the context key for the request ID.
type requestIDKey struct{}

func requestIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return id
	}
	return ""
}

// Server is the REST Gateway HTTP server.
type Server struct {
	router       *chi.Mux
	handler      *application.RESTHandler
	logger       *slog.Logger
	jwtValidator JWTValidator
	corsOrigins  map[string]struct{}
	webhooks     WebhookRepository
	rateLimiter  *rateLimiter
}

// ServerOption configures the Server.
type ServerOption func(*Server)

// WithJWTValidator sets the JWT validator.
func WithJWTValidator(v JWTValidator) ServerOption {
	return func(s *Server) { s.jwtValidator = v }
}

// WithCORSOrigins sets the allowed CORS origins.
func WithCORSOrigins(origins []string) ServerOption {
	return func(s *Server) {
		s.corsOrigins = make(map[string]struct{}, len(origins))
		for _, o := range origins {
			s.corsOrigins[o] = struct{}{}
		}
	}
}

// WithWebhookRepository sets the webhook repository.
func WithWebhookRepository(repo WebhookRepository) ServerOption {
	return func(s *Server) { s.webhooks = repo }
}

// NewServer creates a new REST Gateway HTTP server.
// A non-nil gatewayClient MUST be provided; the server cannot function without it.
func NewServer(logger *slog.Logger, gatewayClient application.GatewayClient, opts ...ServerOption) (*Server, error) {
	if logger == nil {
		return nil, fmt.Errorf("logger is required")
	}
	if gatewayClient == nil {
		return nil, fmt.Errorf("gatewayClient is required")
	}

	handler, err := application.NewRESTHandler(gatewayClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create REST handler: %w", err)
	}

	s := &Server{
		router:      chi.NewRouter(),
		handler:     handler,
		logger:      logger,
		rateLimiter: newRateLimiter(100.0/60.0, 20),
	}

	for _, opt := range opts {
		opt(s)
	}

	s.setupRoutes()
	return s, nil
}

// Router returns the HTTP router.
func (s *Server) Router() *chi.Mux {
	return s.router
}

// mapErrorToPublic maps internal errors to sanitized public responses and logs the original.
func (s *Server) mapErrorToPublic(err error) (code string, message string, status int) {
	s.logger.Error("internal error", "error", err)
	if err == nil {
		return "", "", 0
	}
	return "INTERNAL_ERROR", "internal error", http.StatusInternalServerError
}

// writeJSON writes a JSON response with the given status code.
func (s *Server) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		s.logger.Error("failed to encode JSON response", "error", err)
	}
}

// writeError writes a standardized error response.
func (s *Server) writeError(w http.ResponseWriter, ctx context.Context, status int, code, message string) {
	errMap := map[string]interface{}{
		"code":    code,
		"message": message,
		"status":  status,
	}
	if reqID := requestIDFromContext(ctx); reqID != "" {
		errMap["request_id"] = reqID
	}
	s.writeJSON(w, status, map[string]interface{}{"error": errMap})
}

func validateWebhookURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL")
	}
	if u.Scheme != "https" {
		return fmt.Errorf("URL scheme must be https")
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("URL must have a host")
	}
	if strings.EqualFold(host, "localhost") {
		return fmt.Errorf("localhost is not allowed")
	}
	if host == "::1" {
		return fmt.Errorf("IPv6 loopback is not allowed")
	}
	ip, err := netip.ParseAddr(host)
	if err == nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			return fmt.Errorf("private or loopback addresses are not allowed")
		}
	}
	return nil
}

func (s *Server) isAllowedOrigin(origin string) bool {
	if origin == "" {
		return false
	}
	_, ok := s.corsOrigins[origin]
	return ok
}
