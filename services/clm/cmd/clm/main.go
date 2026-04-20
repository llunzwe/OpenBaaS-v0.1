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
	clmaudit "github.com/sovereign-baas-kernel/services/clm/internal/adapters/audit"
	clmhttp "github.com/sovereign-baas-kernel/services/clm/internal/adapters/http"
	"github.com/sovereign-baas-kernel/services/clm/internal/adapters/grpc"
	"github.com/sovereign-baas-kernel/services/clm/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/clm/internal/adapters/postgresql"
	"github.com/sovereign-baas-kernel/services/clm/internal/application"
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
	packageRepo := postgresql.NewPackageRepository(db)
	deploymentRepo := postgresql.NewDeploymentRepository(db)
	idempotencyStore := mock.NewIdempotencyStore()
	sharedAuditLogger := audit.NewPostgreSQLLogger(db)
	auditLogger := clmaudit.NewAdapter(sharedAuditLogger)
	eventPublisher := mock.NewEventPublisher()

	// Command handlers
	submitPackageHandler := application.NewSubmitPackageHandler(packageRepo, auditLogger, eventPublisher, idempotencyStore)
	installChaincodeHandler := application.NewInstallChaincodeHandler(packageRepo, deploymentRepo, auditLogger, eventPublisher)
	approveChaincodeHandler := application.NewApproveChaincodeHandler(deploymentRepo, auditLogger, eventPublisher)
	commitChaincodeHandler := application.NewCommitChaincodeHandler(deploymentRepo, auditLogger, eventPublisher)

	// Query handlers
	getDeploymentHandler := application.NewGetDeploymentHandler(deploymentRepo)
	listDeploymentsHandler := application.NewListDeploymentsHandler(deploymentRepo)

	// Lifecycle handlers
	emergencyHaltHandler := application.NewEmergencyHaltHandler(deploymentRepo, auditLogger, eventPublisher)
	emergencyResumeHandler := application.NewEmergencyResumeHandler(deploymentRepo, auditLogger)
	rollbackChaincodeHandler := application.NewRollbackChaincodeHandler(deploymentRepo, auditLogger)

	// gRPC server
	server := grpc.NewServer(
		submitPackageHandler, installChaincodeHandler, approveChaincodeHandler, commitChaincodeHandler,
		getDeploymentHandler, listDeploymentsHandler,
		emergencyHaltHandler, emergencyResumeHandler, rollbackChaincodeHandler,
		logger,
	)
	gs, lis, err := server.StartListener(grpcAddr, nil)
	if err != nil {
		logger.Error("failed to start gRPC server", "error", err)
		os.Exit(1)
	}
	defer lis.Close()

	logger.Info("CLM gRPC server listening", "addr", grpcAddr)

	// HTTP server (health)
	postgresChecker := health.NewPostgreSQLChecker(db, "postgres")
	readiness := health.NewAggregateChecker(postgresChecker)
	healthHandler := health.NewHealthHandler(health.NewAlwaysHealthy(), readiness)

	mux := clmhttp.NewServerMux(healthHandler)

	httpServer := &http.Server{
		Addr:         httpAddr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		logger.Info("CLM HTTP server listening", "addr", httpAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error", "error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down CLM server...")
	gs.GracefulStop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown error", "error", err)
	}
	logger.Info("CLM server stopped")
}

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}
