package application

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"github.com/sovereign-baas-kernel/services/oracle-gateway/internal/domain"
)

type mockStage struct {
	name     string
	stageType domain.PipelineStageType
	fail     bool
}

func (m *mockStage) Name() string                     { return m.name }
func (m *mockStage) Type() domain.PipelineStageType   { return m.stageType }
func (m *mockStage) Execute(ctx context.Context, payload domain.OraclePayload) (domain.OraclePayload, error) {
	if m.fail {
		return payload, errors.New("stage failed")
	}
	return payload, nil
}

func TestPipelineEngine_Execute_Success(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	engine := NewPipelineEngine(logger, 10)
	stages := []PipelineStage{
		&mockStage{name: "extract", stageType: domain.StageExtract},
		&mockStage{name: "validate", stageType: domain.StageValidate},
	}
	pipe := domain.Pipeline{ID: "default", Name: "default-pipe"}
	if err := engine.RegisterPipeline(pipe, stages); err != nil {
		t.Fatalf("register: %v", err)
	}

	ctx := context.Background()
	payload := domain.OraclePayload{ID: "p1"}
	result, err := engine.Execute(ctx, "default", payload)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.ID != "p1" {
		t.Errorf("result id = %q, want p1", result.ID)
	}
}

func TestPipelineEngine_Execute_Failure(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	engine := NewPipelineEngine(logger, 10)
	stages := []PipelineStage{
		&mockStage{name: "extract", stageType: domain.StageExtract},
		&mockStage{name: "bad", stageType: domain.StageValidate, fail: true},
	}
	pipe := domain.Pipeline{ID: "default", Name: "default-pipe"}
	if err := engine.RegisterPipeline(pipe, stages); err != nil {
		t.Fatalf("register: %v", err)
	}

	ctx := context.Background()
	payload := domain.OraclePayload{ID: "p2"}
	_, err := engine.Execute(ctx, "default", payload)
	if err == nil {
		t.Fatal("expected error from failing stage")
	}
	select {
	case rec := <-engine.DLQ():
		if rec.Payload.ID != "p2" {
			t.Errorf("dlq payload id = %q, want p2", rec.Payload.ID)
		}
	default:
		t.Fatal("expected dlq record")
	}
}
