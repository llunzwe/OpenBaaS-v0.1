package domain

import "context"

// ChannelRepository is the persistence port for Channel aggregates.
type ChannelRepository interface {
	Save(ctx context.Context, channel *Channel) error
	FindByID(ctx context.Context, id string) (*Channel, error)
	FindByChannelID(ctx context.Context, channelID string) (*Channel, error)
	ListByTenant(ctx context.Context, tenantID string, status *ChannelStatus, limit, offset int) ([]*Channel, error)
	UpdateStatus(ctx context.Context, id string, status ChannelStatus, reason string) error
}

// ProvisioningTaskRepository is the persistence port for provisioning tasks.
type ProvisioningTaskRepository interface {
	Save(ctx context.Context, task *ProvisioningTask) error
	FindByID(ctx context.Context, id string) (*ProvisioningTask, error)
	ListByChannel(ctx context.Context, channelID string, limit, offset int) ([]*ProvisioningTask, error)
}

// IdempotencyStore is the port for deduplicating requests by correlation ID.
type IdempotencyStore interface {
	GetChannelID(ctx context.Context, correlationID string) (string, error)
	SetChannelID(ctx context.Context, correlationID, channelID string) error
}

// AuditLogger is the port for immutable audit logging.
type AuditLogger interface {
	LogEvent(ctx context.Context, event AuditEvent) error
}

// EventPublisher is the port for publishing domain events.
type EventPublisher interface {
	PublishChannelCreated(ctx context.Context, event ChannelCreatedEvent) error
	PublishPeerAdded(ctx context.Context, event PeerAddedEvent) error
	PublishOrdererAdded(ctx context.Context, event OrdererAddedEvent) error
}

// AuditEvent represents an auditable action within Network Factory.
type AuditEvent struct {
	EntityID    string
	Action      string
	Actor       string
	PayloadHash []byte
}

// ChannelCreatedEvent is emitted when a channel is created.
type ChannelCreatedEvent struct {
	ChannelID      string
	ConsortiumName string
	MemberMSPIDs   []string
	TenantID       string
}

// PeerAddedEvent is emitted when a peer is added.
type PeerAddedEvent struct {
	ChannelID string
	MSPID     string
	Host      string
	Port      int32
}

// OrdererAddedEvent is emitted when an orderer is added.
type OrdererAddedEvent struct {
	ChannelID string
	MSPID     string
	Host      string
	Port      int32
}
