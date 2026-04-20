package main

import "time"

// Role definitions for agricultural provenance
type Role string

const (
	RoleFarmer     Role = "farmer"
	RoleProcessor  Role = "processor"
	RoleExporter   Role = "exporter"
	RoleRegulator  Role = "regulator"
	RoleCertifier  Role = "certifier"
)

// BatchStage represents the lifecycle stage of an agricultural batch
type BatchStage string

const (
	StageHarvested   BatchStage = "harvested"
	StageProcessed   BatchStage = "processed"
	StageCertified   BatchStage = "certified"
	StageExported    BatchStage = "exported"
)

// AgriculturalBatch represents a farm-to-export batch record
type AgriculturalBatch struct {
	BatchID       string            `json:"batchId"`
	ProductType   string            `json:"productType"`   // coffee, tea, tobacco
	FarmID        string            `json:"farmId"`
	FarmName      string            `json:"farmName"`
	QuantityKg    float64           `json:"quantityKg"`
	CurrentStage  BatchStage        `json:"currentStage"`
	Certifications []Certification  `json:"certifications"`
	History       []StageRecord     `json:"history"`
	TenantID      string            `json:"tenantId"`
	CreatedAt     time.Time         `json:"createdAt"`
	UpdatedAt     time.Time         `json:"updatedAt"`
}

// StageRecord captures a stage transition
type StageRecord struct {
	Stage     BatchStage `json:"stage"`
	Actor     string     `json:"actor"`
	Role      Role       `json:"role"`
	Timestamp time.Time  `json:"timestamp"`
	Notes     string     `json:"notes"`
}

// Certification captures quality or regulatory certifications
type Certification struct {
	Type      string    `json:"type"`
	Issuer    string    `json:"issuer"`
	ValidFrom time.Time `json:"validFrom"`
	ValidTo   time.Time `json:"validTo"`
	Document  string    `json:"document"`
}
