// Package http provides the Operations Dashboard HTTP server.
//
// Serves a single-pane HTML dashboard for Zimbabwean SRE teams.
// No JavaScript frameworks — pure server-rendered HTML with auto-refresh.
//
// ISO/IEC 20000: Service management — operational visibility
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/sovereign-baas-kernel/services/ops-dashboard/internal/application"
)

// Server is the ops dashboard HTTP server.
type Server struct {
	mux        *http.ServeMux
	aggregator *application.HealthAggregator
	logger     *slog.Logger
}

// NewServer creates a new dashboard server.
func NewServer(aggregator *application.HealthAggregator, logger *slog.Logger) *Server {
	s := &Server{
		mux:        http.NewServeMux(),
		aggregator: aggregator,
		logger:     logger,
	}
	s.setupRoutes()
	return s
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) setupRoutes() {
	s.mux.HandleFunc("/", s.withSecurityHeaders(s.handleDashboard))
	s.mux.HandleFunc("/healthz", s.withSecurityHeaders(s.handleHealthz))
	s.mux.HandleFunc("/api/health", s.withSecurityHeaders(s.handleAPIHealth))
	s.mux.HandleFunc("/api/tenants", s.withSecurityHeaders(s.handleAPITenants))
	s.mux.HandleFunc("/api/actions", s.withSecurityHeaders(s.handleAPIActions))
}

func (s *Server) withSecurityHeaders(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("panic recovered", "error", rec, "path", r.URL.Path)
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"internal server error"}`))
			}
		}()
		next(w, r)
	}
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data, err := s.aggregator.Aggregate(r.Context())
	if err != nil {
		s.logger.Error("dashboard aggregation failed", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := dashboardTemplate.Execute(w, data); err != nil {
		s.logger.Error("template execution failed", "error", err)
	}
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func (s *Server) handleAPIHealth(w http.ResponseWriter, r *http.Request) {
	data, err := s.aggregator.Aggregate(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "AGGREGATION_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, data.PlatformHealth)
}

func (s *Server) handleAPITenants(w http.ResponseWriter, r *http.Request) {
	data, err := s.aggregator.Aggregate(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "AGGREGATION_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, data.Tenants)
}

func (s *Server) handleAPIActions(w http.ResponseWriter, r *http.Request) {
	data, err := s.aggregator.Aggregate(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "AGGREGATION_FAILED", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, data.Actions)
}

// Run starts the HTTP server.
func (s *Server) Run(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:           addr,
		Handler:        s.mux,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MiB
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	s.logger.Info("ops dashboard starting", "addr", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server failed: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		_, _ = w.Write([]byte(`{"error":"failed to encode response"}`))
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]interface{}{
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
			"status":  status,
		},
	})
}

var dashboardTemplate = template.Must(template.New("dashboard").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>Sovereign BaaS — Operations Dashboard</title>
<meta http-equiv="refresh" content="30">
<style>
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;margin:0;padding:1rem;background:#f5f6fa;color:#2f3640}
h1{margin:0 0 1rem;font-size:1.5rem}
.status{display:inline-block;padding:.4rem 1rem;border-radius:.25rem;font-weight:600;text-transform:uppercase;font-size:.875rem}
.green{background:#2ecc71;color:#fff}.yellow{background:#f1c40f;color:#000}.red{background:#e74c3c;color:#fff}
table{border-collapse:collapse;width:100%;background:#fff;border-radius:.5rem;overflow:hidden;margin-bottom:1rem;box-shadow:0 1px 3px rgba(0,0,0,.1)}
th,td{padding:.75rem;text-align:left;border-bottom:1px solid #ecf0f1;font-size:.875rem}
th{background:#34495e;color:#fff;font-weight:600}
tr:hover{background:#f8f9fa}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:1rem;margin-bottom:1rem}
.card{background:#fff;border-radius:.5rem;padding:1rem;box-shadow:0 1px 3px rgba(0,0,0,.1)}
.card h2{margin:0 0 .5rem;font-size:1.1rem}
.actions{list-style:none;padding:0;margin:0}
.actions li{padding:.5rem 0;border-bottom:1px solid #ecf0f1;font-size:.875rem}
.actions li:last-child{border-bottom:none}
.severity-critical{color:#e74c3c;font-weight:700}
.severity-warning{color:#f39c12;font-weight:600}
.severity-info{color:#3498db}
footer{margin-top:2rem;font-size:.75rem;color:#7f8c8d}
</style>
</head>
<body>
<h1>🇿🇼 Sovereign BaaS — Operations Dashboard</h1>

<div class="grid">
<div class="card">
<h2>Platform Health</h2>
<span class="status {{.PlatformHealth.Level}}">{{.PlatformHealth.Level}}</span>
<p style="margin-top:.5rem;font-size:.875rem;color:#7f8c8d">Last updated: {{.PlatformHealth.LastUpdated.Format "15:04:05"}}</p>
</div>
<div class="card">
<h2>Services</h2>
<table>
<tr><th>Service</th><th>Status</th><th>Latency</th></tr>
{{range .PlatformHealth.Services}}
<tr>
<td>{{.Name}}</td>
<td>{{if .Healthy}}<span class="status green">UP</span>{{else}}<span class="status red">DOWN</span>{{end}}</td>
<td>{{.LatencyMs}}ms</td>
</tr>
{{end}}
</table>
</div>
</div>

<div class="grid">
<div class="card">
<h2>Tenants ({{len .Tenants}})</h2>
<table>
<tr><th>Tenant</th><th>Channels</th><th>Cert Days</th></tr>
{{range .Tenants}}
<tr>
<td>{{.LegalName}}</td>
<td>{{.ChannelCount}}</td>
<td>{{if le .CertDaysLeft 7}}<span class="severity-critical">{{.CertDaysLeft}}</span>{{else if le .CertDaysLeft 30}}<span class="severity-warning">{{.CertDaysLeft}}</span>{{else}}{{.CertDaysLeft}}{{end}}</td>
</tr>
{{end}}
</table>
</div>
<div class="card">
<h2>Action Items ({{len .Actions}})</h2>
<ul class="actions">
{{range .Actions}}
<li class="severity-{{.Severity}}">[{{.Category}}] {{.Message}}</li>
{{else}}
<li>No action items 🎉</li>
{{end}}
</ul>
</div>
</div>

<footer>Generated at {{.GeneratedAt.Format "2006-01-02 15:04:05 UTC"}} — Auto-refresh every 30 seconds</footer>
</body>
</html>
`))
