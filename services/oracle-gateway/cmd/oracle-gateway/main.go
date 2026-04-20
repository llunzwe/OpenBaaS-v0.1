// Command oracle-gateway is the entry point for the Oracle Gateway service.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework/builtin/ecocash"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework/builtin/generic_erp"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework/builtin/mohcc"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework/builtin/nrb"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework/builtin/ussd"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework/builtin/zimra"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/adapters/framework/builtin/zimsec"
	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/application"
)

type noopMetrics struct{}

func (n *noopMetrics) IncCounter(name string, labels map[string]string) {}
func (n *noopMetrics) RecordHistogram(name string, value float64, labels map[string]string) {}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	registry := application.NewRegistry(logger, &noopMetrics{})
	engine := application.NewPipelineEngine(logger, 100)
	coordinator := application.NewCoordinator(registry, engine, logger)

	// Register built-in adapter factories.
	registry.RegisterFactory("ecocash", func() framework.Plugin { return ecocash.NewAdapter() })
	registry.RegisterFactory("zimra", func() framework.Plugin { return zimra.NewAdapter() })
	registry.RegisterFactory("nrb", func() framework.Plugin { return nrb.NewAdapter() })
	registry.RegisterFactory("mohcc", func() framework.Plugin { return mohcc.NewAdapter() })
	registry.RegisterFactory("zimsec", func() framework.Plugin { return zimsec.NewAdapter() })
	registry.RegisterFactory("generic_erp", func() framework.Plugin { return generic_erp.NewAdapter() })
	registry.RegisterFactory("ussd", func() framework.Plugin { return ussd.NewAdapter() })

	// Attempt to load configuration file.
	if cfg, err := application.LoadConfig("oracle-gateway.json"); err == nil {
		logger.Info("loading configuration from file")
		if err := registry.Load(ctx, cfg); err != nil {
			logger.Error("failed to load config", slog.Any("err", err))
			os.Exit(1)
		}
	} else {
		logger.Info("no configuration file found, using built-in defaults")
		// Register defaults manually.
		defaults := map[string]framework.Plugin{
			"ecocash":     ecocash.NewAdapter(),
			"zimra":       zimra.NewAdapter(),
			"nrb":         nrb.NewAdapter(),
			"mohcc":       mohcc.NewAdapter(),
			"zimsec":      zimsec.NewAdapter(),
			"generic_erp": generic_erp.NewAdapter(),
			"ussd":        ussd.NewAdapter(),
		}
		for id, plugin := range defaults {
			if err := registry.Register(id, plugin, framework.LifecycleHooks{}); err != nil {
				logger.Error("failed to register adapter", slog.String("id", id), slog.Any("err", err))
				os.Exit(1)
			}
		}
	}

	if err := registry.StartAll(ctx); err != nil {
		logger.Error("failed to start adapters", slog.Any("err", err))
		os.Exit(1)
	}

	if err := coordinator.Start(ctx); err != nil {
		logger.Error("failed to start coordinator", slog.Any("err", err))
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		health := registry.Health()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","adapters":%d}`, len(health))
	})

	srv := &http.Server{
		Addr:           ":8080",
		Handler:        mux,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   30 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MiB
	}

	go func() {
		logger.Info("starting health/metrics server", slog.String("addr", ":8080"))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", slog.Any("err", err))
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	<-sigCh

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	logger.Info("shutting down gracefully")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", slog.Any("err", err))
	}
	if err := coordinator.Stop(shutdownCtx); err != nil {
		logger.Error("coordinator stop error", slog.Any("err", err))
	}
	if err := registry.StopAll(shutdownCtx); err != nil {
		logger.Error("registry stop error", slog.Any("err", err))
	}
	logger.Info("shutdown complete")
}
