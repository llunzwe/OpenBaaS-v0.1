package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	httpadapter "github.com/sovereign-baas-kernel/services/ops-dashboard/internal/adapters/http"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// TODO: wire real Prometheus and PostgreSQL clients for operational metrics
	// For now, the dashboard runs with stub data but includes readiness checks.
	server := httpadapter.NewServer(nil, logger)

	go func() {
		if err := server.Run(ctx, ":8080"); err != nil {
			logger.Error("server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("ops dashboard shutting down")
}
