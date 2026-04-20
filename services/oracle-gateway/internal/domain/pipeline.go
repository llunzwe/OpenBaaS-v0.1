package domain

import "time"

// PipelineStageType defines the kind of processing stage.
type PipelineStageType string

// Pipeline stage constants representing the enterprise data flow.
const (
	StageExtract   PipelineStageType = "EXTRACT"
	StageValidate  PipelineStageType = "VALIDATE"
	StageTransform PipelineStageType = "TRANSFORM"
	StageEnrich    PipelineStageType = "ENRICH"
	StageAttest    PipelineStageType = "ATTEST"
	StageRoute     PipelineStageType = "ROUTE"
)

// Pipeline is an entity comprising an ordered set of stages.
type Pipeline struct {
	ID        string
	Name      string
	Stages    []PipelineStage
	CreatedAt time.Time
}

// PipelineStage represents a single composable step within a pipeline.
type PipelineStage struct {
	Type   PipelineStageType
	Name   string
	Config map[string]interface{}
	Order  int
}

// PipelineResult captures the outcome of executing a pipeline.
type PipelineResult struct {
	Payload    OraclePayload
	Success    bool
	Stage      PipelineStageType
	Errors     []error
	AuditTrail []AuditRecord
}

// AuditRecord is a compliance log entry.
type AuditRecord struct {
	RecordID  string
	Timestamp time.Time
	Actor     string
	Action    string
	Resource  string
	Outcome   string
	Details   map[string]string
}
