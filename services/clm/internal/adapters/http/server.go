package http

import (
	"net/http"

	"github.com/sovereign-baas-kernel/shared/go/pkg/health"
)

// NewServerMux creates an HTTP mux with health endpoints mounted.
func NewServerMux(healthHandler *health.HealthHandler) *http.ServeMux {
	mux := http.NewServeMux()
	if healthHandler != nil {
		healthHandler.Mount(mux)
	}
	return mux
}
