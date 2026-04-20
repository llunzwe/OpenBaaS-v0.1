package http

import "github.com/go-chi/chi/v5"

func (s *Server) setupRoutes() {
	// Middleware
	s.router.Use(s.recoveryMiddleware)
	s.router.Use(s.loggingMiddleware)
	s.router.Use(s.corsMiddleware)

	// Health check
	s.router.Get("/healthz", s.handleHealthz)
	s.router.Get("/readyz", s.handleReadyz)

	// REST API routes
	s.router.Route("/v1", func(r chi.Router) {
		r.Use(s.authMiddleware)
		r.Use(s.tenantScopeMiddleware)
		r.Use(s.rateLimitMiddleware)

		// Transaction submission
		r.Post("/{tenant}/channels/{channel}/chaincodes/{chaincode}/{function}", s.handleSubmitTransaction)

		// Query
		r.Get("/{tenant}/channels/{channel}/chaincodes/{chaincode}/{function}/query", s.handleQueryTransaction)

		// Transaction status
		r.Get("/{tenant}/channels/{channel}/transactions/{tx_id}/status", s.handleTransactionStatus)

		// OpenAPI spec
		r.Get("/{tenant}/channels/{channel}/chaincodes/{chaincode}/openapi", s.handleOpenAPI)

		// Webhooks
		r.Post("/{tenant}/webhooks", s.handleRegisterWebhook)
		r.Get("/{tenant}/webhooks", s.handleListWebhooks)
	})
}
