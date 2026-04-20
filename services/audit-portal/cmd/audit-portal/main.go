package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"github.com/sovereign-baas-kernel/services/audit-portal/internal/adapters/postgresql"
	"github.com/sovereign-baas-kernel/services/audit-portal/internal/adapters/webhook"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// PostgreSQL connection for dead-letter persistence
	databaseURL := os.Getenv("DATABASE_URL")
	var dlqRepo *postgresql.DeadLetterRepository
	if databaseURL != "" {
		db, err := sql.Open("postgres", databaseURL)
		if err != nil {
			logger.Error("failed to open database", "error", err)
			os.Exit(1)
		}
		defer db.Close()
		if err := db.Ping(); err != nil {
			logger.Error("failed to ping database", "error", err)
			os.Exit(1)
		}
		dlqRepo = postgresql.NewDeadLetterRepository(db)
	} else {
		logger.Warn("DATABASE_URL not set; dead letter persistence disabled")
	}

	dispatcher := webhook.NewDispatcher(100, 5, logger)
	if dlqRepo != nil {
		dispatcher.SetDeadLetterRepository(dlqRepo)
	}
	dispatcher.Start(ctx)

	withSec := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered", "error", rec, "path", r.URL.Path)
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"error":"internal server error"}`))
				}
			}()
			next(w, r)
		}
	}

	certFile := os.Getenv("TLS_CERT_FILE")
	keyFile := os.Getenv("TLS_KEY_FILE")
	if certFile == "" || keyFile == "" {
		logger.Warn("TLS_CERT_FILE and/or TLS_KEY_FILE not set; starting without TLS")
	}

	apiKey := os.Getenv("AUDIT_PORTAL_API_KEY")
	if apiKey == "" {
		logger.Warn("AUDIT_PORTAL_API_KEY not set; API key authentication disabled")
	}

	withAPIKey := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
				next(w, r)
				return
			}
			if apiKey != "" && r.Header.Get("X-API-Key") != apiKey {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			next(w, r)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", withSec(withAPIKey(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy"}`))
	})))
	mux.HandleFunc("/readyz", withSec(withAPIKey(func(w http.ResponseWriter, r *http.Request) {
		// TODO: check downstream dependencies (PostgreSQL audit log, NATS)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})))
	mux.HandleFunc("/", withSec(withAPIKey(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!DOCTYPE html><html><head><title>Audit Portal</title></head>
<body><h1>Regulatory Audit Portal</h1>
<p>Status: <span style="color:green">Operational</span></p></body></html>`))
	})))

	srv := &http.Server{
		Addr:           ":8080",
		Handler:        mux,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   30 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MiB
	}

	go func() {
		logger.Info("audit portal starting", "addr", srv.Addr)
		var err error
		if certFile != "" && keyFile != "" {
			err = srv.ListenAndServeTLS(certFile, keyFile)
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			logger.Error("audit portal failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("audit portal shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "error", err)
	}
}
