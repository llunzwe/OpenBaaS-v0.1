// Bridge is the gRPC/mTLS boundary service between the Control Plane and
// Data Plane (Hyperledger Fabric).
//
// It exposes:
//   - gRPC on :50052  (BridgeProxy, BridgeDeliver, BridgeEndorser,
//                      BridgeBroadcast, BridgeQuery, BridgeSnapshot)
//   - HTTP on :8080   (healthz, readyz, and legacy checkpoint endpoints)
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
	bridgegrpc "github.com/sovereign-baas-kernel/services/bridge/internal/adapters/grpc"
	httphandler "github.com/sovereign-baas-kernel/services/bridge/internal/adapters/http"
	"github.com/sovereign-baas-kernel/services/bridge/internal/adapters/orderer"
	"github.com/sovereign-baas-kernel/services/bridge/internal/adapters/postgresql"
	"github.com/sovereign-baas-kernel/services/bridge/internal/application"
	"github.com/sovereign-baas-kernel/services/bridge/internal/domain"
	"github.com/sovereign-baas-kernel/shared/go/pkg/health"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	// -------------------------------------------------------------------------
	// Application handlers (stubs — Fabric SDK integration out of scope)
	// -------------------------------------------------------------------------
	proxyHandler := application.NewProxyHandler(logger)
	deliverHandler := application.NewDeliverHandler(logger)
	broadcastHandler := application.NewBroadcastHandler(logger)
	queryHandler := application.NewQueryHandler(logger)
	snapshotHandler := application.NewSnapshotHandler(logger)
	endorserHandler := application.NewEndorserHandler(logger)

	// -------------------------------------------------------------------------
	// gRPC server
	// -------------------------------------------------------------------------
	grpcServer := bridgegrpc.NewServer(
		proxyHandler,
		deliverHandler,
		broadcastHandler,
		queryHandler,
		snapshotHandler,
		endorserHandler,
		logger,
	)

	grpcAddr := envOr("BRIDGE_GRPC_ADDR", ":50052")
	gs, lis, err := grpcServer.StartListener(grpcAddr, nil) // mTLS config can be injected here
	if err != nil {
		logger.Error("failed to start gRPC server", "error", err)
		os.Exit(1)
	}
	defer gs.Stop()
	logger.Info("gRPC server listening", "addr", grpcAddr)

	// -------------------------------------------------------------------------
	// HTTP server (health + legacy checkpoint endpoints)
	// -------------------------------------------------------------------------
	mux := http.NewServeMux()

	// Health probes
	readiness := health.NewAggregateChecker()
	healthHandler := health.NewHealthHandler(health.NewAlwaysHealthy(), readiness)
	healthHandler.Mount(mux)

	// Optional: checkpoint HTTP endpoints if DB is available
	if db := maybeOpenDB(logger); db != nil {
		defer db.Close()
		repo := postgresql.NewCheckpointRepository(db)
		checkpointHandler := httphandler.NewCheckpointHandler(repo)
		checkpointHandler.RegisterRoutes(mux)
		logger.Info("checkpoint HTTP endpoints registered")
	}

	httpAddr := envOr("BRIDGE_HTTP_ADDR", ":8080")
	httpServer := &http.Server{
		Addr:         httpAddr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error", "error", err)
		}
	}()
	logger.Info("HTTP server listening", "addr", httpAddr)

	// -------------------------------------------------------------------------
	// Optional: background checkpoint emitter
	// -------------------------------------------------------------------------
	if db := maybeOpenDB(logger); db != nil {
		defer db.Close()
		repo := postgresql.NewCheckpointRepository(db)
		fetcher := orderer.NewBlockFetcher()
		emitter := application.NewCheckpointEmitter(
			fetcher,
			repo,
			&noopPublisher{},
			&noopSigner{},
			logger,
			[]string{"system-channel"},
		)
		go emitter.Start(context.Background())
		logger.Info("checkpoint emitter started")
	}

	// -------------------------------------------------------------------------
	// Graceful shutdown
	// -------------------------------------------------------------------------
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP shutdown error", "error", err)
	}
	gs.GracefulStop()
	_ = lis.Close()

	logger.Info("shutdown complete")
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func maybeOpenDB(logger *slog.Logger) *sql.DB {
	dsn := os.Getenv("BRIDGE_DATABASE_URL")
	if dsn == "" {
		return nil
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.Warn("failed to open database", "error", err)
		return nil
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		logger.Warn("database ping failed", "error", err)
		_ = db.Close()
		return nil
	}
	return db
}

type noopPublisher struct{}

func (n *noopPublisher) PublishCheckpointEmitted(ctx context.Context, cp *domain.Checkpoint) error {
	return nil
}

type noopSigner struct{}

func (n *noopSigner) Sign(data []byte) ([]byte, error) { return []byte("noop-sig"), nil }
func (n *noopSigner) MSPID() string                    { return "noop-msp" }
