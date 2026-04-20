package domain

import (
	"testing"
	"time"
)

func TestPipelineStage_Ordering(t *testing.T) {
	tests := []struct {
		name   string
		stages []PipelineStage
		want   []int
	}{
		{
			name: "ordered stages",
			stages: []PipelineStage{
				{Type: StageExtract, Name: "extract", Order: 0},
				{Type: StageValidate, Name: "validate", Order: 1},
				{Type: StageTransform, Name: "transform", Order: 2},
			},
			want: []int{0, 1, 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i, s := range tt.stages {
				if s.Order != tt.want[i] {
					t.Errorf("stage %d order = %d, want %d", i, s.Order, tt.want[i])
				}
			}
		})
	}
}

func TestAuditRecord_Creation(t *testing.T) {
	ar := AuditRecord{
		RecordID:  "rec-1",
		Timestamp: time.Now(),
		Actor:     "system",
		Action:    "TRANSFORM",
		Resource:  "payload-1",
		Outcome:   "SUCCESS",
		Details:   map[string]string{"stage": "validate"},
	}
	if ar.Actor != "system" {
		t.Errorf("actor = %q, want %q", ar.Actor, "system")
	}
}
