package application

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

// PipelineStage is a composable step executed by the PipelineEngine.
type PipelineStage interface {
	Name() string
	Type() domain.PipelineStageType
	Execute(ctx context.Context, payload domain.OraclePayload) (domain.OraclePayload, error)
}

// PipelineEngine orchestrates multi-stage data transformation with DLQ support.
type PipelineEngine struct {
	mu        sync.RWMutex
	pipelines map[string]domain.Pipeline
	stages    map[string][]PipelineStage
	dlq       chan domain.PipelineResult
	logger    *slog.Logger
}

// NewPipelineEngine creates an engine with the specified dead-letter-queue capacity.
func NewPipelineEngine(logger *slog.Logger, dlqSize int) *PipelineEngine {
	return &PipelineEngine{
		pipelines: make(map[string]domain.Pipeline),
		stages:    make(map[string][]PipelineStage),
		dlq:       make(chan domain.PipelineResult, dlqSize),
		logger:    logger,
	}
}

// RegisterPipeline binds a pipeline definition to its runtime stages.
func (e *PipelineEngine) RegisterPipeline(p domain.Pipeline, stages []PipelineStage) error {
	if p.ID == "" {
		return fmt.Errorf("pipeline id required")
	}
	order := map[string]int{"EXTRACT": 1, "VALIDATE": 2, "TRANSFORM": 3, "LOAD": 4}
	sort.Slice(stages, func(i, j int) bool {
		return order[string(stages[i].Type())] < order[string(stages[j].Type())]
	})
	e.mu.Lock()
	defer e.mu.Unlock()
	e.pipelines[p.ID] = p
	e.stages[p.ID] = stages
	return nil
}

// Execute runs a payload through every stage of the named pipeline.
func (e *PipelineEngine) Execute(ctx context.Context, pipelineID string, payload domain.OraclePayload) (domain.OraclePayload, error) {
	e.mu.RLock()
	stages, ok := e.stages[pipelineID]
	e.mu.RUnlock()
	if !ok {
		return payload, fmt.Errorf("pipeline %q not found", pipelineID)
	}

	var auditTrail []domain.AuditRecord
	current := payload
	for _, stage := range stages {
		start := time.Now()
		next, err := stage.Execute(ctx, current)
		duration := time.Since(start)
		record := domain.AuditRecord{
			RecordID:  fmt.Sprintf("%s-%s-%d", pipelineID, stage.Name(), time.Now().UnixNano()),
			Timestamp: time.Now(),
			Actor:     "pipeline_engine",
			Action:    string(stage.Type()),
			Resource:  payload.ID,
			Outcome:   "SUCCESS",
			Details:   map[string]string{"duration_ms": fmt.Sprintf("%d", duration.Milliseconds())},
		}
		if err != nil {
			record.Outcome = "FAILURE"
			record.Details["error"] = err.Error()
			auditTrail = append(auditTrail, record)
			result := domain.PipelineResult{
				Payload:    current,
				Success:    false,
				Stage:      stage.Type(),
				Errors:     []error{err},
				AuditTrail: auditTrail,
			}
			e.sendToDLQ(result)
			return current, fmt.Errorf("stage %s failed: %w", stage.Name(), err)
		}
		auditTrail = append(auditTrail, record)
		current = next
	}
	return current, nil
}

// DLQ exposes the dead-letter queue channel for external consumers.
func (e *PipelineEngine) DLQ() <-chan domain.PipelineResult {
	return e.dlq
}

func (e *PipelineEngine) sendToDLQ(result domain.PipelineResult) {
	select {
	case e.dlq <- result:
	default:
		e.logger.Warn("dlq overflow; dropping failed record", slog.String("payload_id", result.Payload.ID))
	}
}
