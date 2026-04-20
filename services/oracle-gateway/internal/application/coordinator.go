package application

import (
	"context"
	"log/slog"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// Coordinator orchestrates adapter output through transformation pipelines to the Oracle Gateway.
type Coordinator struct {
	registry *Registry
	engine   *PipelineEngine
	logger   *slog.Logger
}

// NewCoordinator creates a coordinator.
func NewCoordinator(registry *Registry, engine *PipelineEngine, logger *slog.Logger) *Coordinator {
	return &Coordinator{
		registry: registry,
		engine:   engine,
		logger:   logger,
	}
}

// Start begins background coordination tasks (e.g. DLQ consumer).
func (c *Coordinator) Start(ctx context.Context) error {
	c.logger.Info("coordinator started")
	go c.dlqConsumer(ctx)
	return nil
}

// Stop signals shutdown.
func (c *Coordinator) Stop(ctx context.Context) error {
	c.logger.Info("coordinator stopped")
	return nil
}

// HandleAdapterOutput routes an adapter payload through the default pipeline.
func (c *Coordinator) HandleAdapterOutput(ctx context.Context, adapterID string, payload domain.OraclePayload) (domain.OraclePayload, error) {
	c.logger.Info("handling adapter output",
		slog.String("adapter_id", adapterID),
		slog.String("payload_id", payload.ID),
	)
	// Default pipeline ID convention: "default"
	result, err := c.engine.Execute(ctx, "default", payload)
	if err != nil {
		c.logger.Error("pipeline execution failed", slog.String("adapter_id", adapterID), slog.Any("err", err))
		return result, err
	}
	return result, nil
}

func (c *Coordinator) dlqConsumer(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case rec, ok := <-c.engine.DLQ():
			if !ok {
				return
			}
			c.logger.Warn("dlq record received",
				slog.String("payload_id", rec.Payload.ID),
				slog.String("stage", string(rec.Stage)),
			)
		}
	}
}
