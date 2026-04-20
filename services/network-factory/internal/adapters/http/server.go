package http

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/sovereign-baas-kernel/shared/go/pkg/health"
)

// Server exposes health endpoints.
type Server struct {
	handler *health.HealthHandler
	addr    string
}

// NewServer creates an HTTP server with health checks.
func NewServer(addr string, db *sql.DB) *Server {
	liveness := health.NewAggregateChecker()
	readiness := health.NewAggregateChecker(health.NewPostgreSQLChecker(db, "postgres"))
	h := health.NewHealthHandler(liveness, readiness)
	return &Server{handler: h, addr: addr}
}

// Start listens and serves HTTP requests.
func (s *Server) Start() error {
	mux := http.NewServeMux()
	s.handler.Mount(mux)
	slog.Default().Info("http server starting", "addr", s.addr)
	return http.ListenAndServe(s.addr, mux)
}
