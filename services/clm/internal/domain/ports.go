package domain

import (
	"context"
)

// PackageRepository is the persistence port for ChaincodePackage aggregates.
type PackageRepository interface {
	Save(ctx context.Context, pkg *ChaincodePackage) error
	FindByID(ctx context.Context, id string) (*ChaincodePackage, error)
	FindByChaincodeID(ctx context.Context, chaincodeID string) ([]*ChaincodePackage, error)
}

// DeploymentRepository is the persistence port for DeploymentRecord aggregates.
type DeploymentRepository interface {
	Save(ctx context.Context, deployment *DeploymentRecord) error
	FindByID(ctx context.Context, id string) (*DeploymentRecord, error)
	ListByChannel(ctx context.Context, channelID string, status *DeploymentStatus, limit, offset int) ([]*DeploymentRecord, error)
	ListByChaincode(ctx context.Context, chaincodeID string, status *DeploymentStatus, limit, offset int) ([]*DeploymentRecord, error)
	UpdateStatus(ctx context.Context, id string, status DeploymentStatus, actor string) error
}

// AuditLogger is the port for immutable audit logging.
type AuditLogger interface {
	LogEvent(ctx context.Context, event AuditEvent) error
}

// EventPublisher is the port for publishing domain events.
type EventPublisher interface {
	PublishPackageSubmitted(ctx context.Context, event PackageSubmittedEvent) error
	PublishDeploymentCommitted(ctx context.Context, event DeploymentCommittedEvent) error
	PublishEmergencyHalt(ctx context.Context, event EmergencyHaltEvent) error
}

// IdempotencyStore is the port for deduplicating requests by correlation ID.
type IdempotencyStore interface {
	GetPackageID(ctx context.Context, correlationID string) (string, error)
	SetPackageID(ctx context.Context, correlationID, packageID string) error
	GetDeploymentID(ctx context.Context, correlationID string) (string, error)
	SetDeploymentID(ctx context.Context, correlationID, deploymentID string) error
}

// AuditEvent represents an auditable action within CLM.
type AuditEvent struct {
	EntityID    string
	Action      string
	Actor       string
	PayloadHash []byte
}

// PackageSubmittedEvent is emitted when a package is submitted.
type PackageSubmittedEvent struct {
	PackageID   string
	ChaincodeID string
	Version     string
	TenantID    string
}

// DeploymentCommittedEvent is emitted when a deployment is committed.
type DeploymentCommittedEvent struct {
	DeploymentID string
	ChaincodeID  string
	Version      string
	ChannelID    string
	TenantID     string
}

// EmergencyHaltEvent is emitted when an emergency halt occurs.
type EmergencyHaltEvent struct {
	DeploymentID string
	ChaincodeID  string
	Reason       string
	ChannelID    string
}
