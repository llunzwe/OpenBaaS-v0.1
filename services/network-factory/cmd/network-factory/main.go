package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	nfgrpc "github.com/sovereign-baas-kernel/services/network-factory/internal/adapters/grpc"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/adapters/mock"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/application"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	var (
		channels    = mock.NewChannelRepository()
		tasks       = mock.NewProvisioningTaskRepository()
		events      = mock.NewEventPublisher()
		audit       = mock.NewAuditLogger()
		idempotency = mock.NewIdempotencyStore()
	)

	createChannel := application.NewCreateChannelHandler(channels, tasks, events, audit, idempotency)
	getChannel := application.NewGetChannelHandler(channels)
	listChannels := application.NewListChannelsHandler(channels)
	updateChannelStatus := application.NewUpdateChannelStatusHandler(channels, audit)
	addPeer := application.NewAddPeerHandler(channels, tasks)
	removePeer := application.NewRemovePeerHandler(channels, tasks)
	listPeers := application.NewListPeersHandler(channels)
	addOrderer := application.NewAddOrdererHandler(channels, tasks)
	listOrderers := application.NewListOrderersHandler(channels)
	getConnectionProfile := application.NewGetConnectionProfileHandler(channels)
	getProvisioningStatus := application.NewGetProvisioningStatusHandler(tasks)

	grpcAddr := getEnv("GRPC_ADDR", ":50051")
	grpcServer, lis, err := nfgrpc.NewServer(
		createChannel, getChannel, listChannels, updateChannelStatus,
		addPeer, removePeer, listPeers, addOrderer, listOrderers,
		getConnectionProfile, getProvisioningStatus, logger,
	).StartListener(grpcAddr)
	if err != nil {
		logger.Error("failed to start grpc listener", "error", err)
		os.Exit(1)
	}

	go func() {
		logger.Info("gRPC server listening", "addr", grpcAddr)
		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("grpc server error", "error", err)
		}
	}()

	httpAddr := getEnv("HTTP_ADDR", ":8080")
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	httpServer := &http.Server{Addr: httpAddr, Handler: mux}
	go func() {
		logger.Info("HTTP server listening", "addr", httpAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "error", err)
		}
	}()

	<-stop
	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
	grpcServer.GracefulStop()
	logger.Info("shutdown complete")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
