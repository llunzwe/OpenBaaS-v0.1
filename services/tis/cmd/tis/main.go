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
	auditadapter "github.com/sovereign-baas-kernel/services/tis/internal/adapters/audit"
	tishttp "github.com/sovereign-baas-kernel/services/tis/internal/adapters/http"
	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/grpc"
	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/tis/internal/adapters/postgresql"
	"github.com/sovereign-baas-kernel/services/tis/internal/application"
	"github.com/sovereign-baas-kernel/shared/go/pkg/audit"
	"github.com/sovereign-baas-kernel/shared/go/pkg/health"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Configuration (in production, use env vars / Vault)
	databaseURL := getEnv("DATABASE_URL", "")
	if databaseURL == "" {
		logger.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	grpcAddr := getEnv("GRPC_LISTEN_ADDR", ":50051")
	httpAddr := getEnv("HTTP_LISTEN_ADDR", ":8080")

	// Infrastructure: PostgreSQL connection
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
	logger.Info("Connected to PostgreSQL")

	// Adapters (wired to ports)
	tenantRepo := postgresql.NewTenantRepository(db)
	identityRepo := postgresql.NewIdentityRepository(db)
	crlRepo := postgresql.NewCRLRepository(db)
	idempotencyStore := postgresql.NewIdempotencyStore(db)
	cryptoAuth := mock.NewCryptographicAuthority()
	sharedAuditLogger := audit.NewPostgreSQLLogger(db)
	auditLogger := auditadapter.NewAdapter(sharedAuditLogger)
	eventPublisher := mock.NewEventPublisher()

	// Command handlers
	createTenantHandler := application.NewCreateTenantHandler(tenantRepo, cryptoAuth, auditLogger, eventPublisher, idempotencyStore)
	enrollIdentityHandler := application.NewEnrollIdentityHandler(tenantRepo, identityRepo, cryptoAuth, auditLogger, eventPublisher, idempotencyStore)
	revokeIdentityHandler := application.NewRevokeIdentityHandler(identityRepo, cryptoAuth, auditLogger, eventPublisher)

	// Query handlers
	getTenantHandler := application.NewGetTenantHandler(tenantRepo)
	listTenantsHandler := application.NewListTenantsHandler(tenantRepo)
	getIdentityHandler := application.NewGetIdentityHandler(identityRepo)
	listIdentitiesHandler := application.NewListIdentitiesHandler(identityRepo)
	getMSPTarballHandler := application.NewGetMSPTarballHandler(tenantRepo)
	getCRLHandler := application.NewGetCRLHandler(tenantRepo, cryptoAuth, crlRepo)

	// Certificate lifecycle handlers
	certLifecycleHandler := application.NewCertificateLifecycleHandler()

	// gRPC server
	server := grpc.NewServer(
		createTenantHandler, enrollIdentityHandler, revokeIdentityHandler,
		getTenantHandler, listTenantsHandler, getIdentityHandler, listIdentitiesHandler,
		getMSPTarballHandler, getCRLHandler,
		logger,
	)
	gs, lis, err := server.StartListener(grpcAddr, nil)
	if err != nil {
		logger.Error("failed to start gRPC server", "error", err)
		os.Exit(1)
	}
	defer lis.Close()

	logger.Info("TIS gRPC server listening", "addr", grpcAddr)

	// HTTP server (health + dashboard)
	postgresChecker := health.NewPostgreSQLChecker(db, "postgres")
	readiness := health.NewAggregateChecker(postgresChecker)
	healthHandler := health.NewHealthHandler(health.NewAlwaysHealthy(), readiness)

	certDashboardHandler := tishttp.NewCertDashboardHandler(db, certLifecycleHandler)

	mux := http.NewServeMux()
	healthHandler.Mount(mux)
	mux.Handle("/certs", certDashboardHandler)

	httpServer := &http.Server{
		Addr:         httpAddr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		logger.Info("TIS HTTP server listening", "addr", httpAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error", "error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down TIS server...")
	gs.GracefulStop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown error", "error", err)
	}
	logger.Info("TIS server stopped")
}

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}
