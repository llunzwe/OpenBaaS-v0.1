package domain

import (
	"fmt"
	"time"
)

// ProvisioningStatus represents the state of a provisioning task.
type ProvisioningStatus string

const (
	ProvisioningStatusPending    ProvisioningStatus = "PENDING"
	ProvisioningStatusInProgress ProvisioningStatus = "IN_PROGRESS"
	ProvisioningStatusCompleted  ProvisioningStatus = "COMPLETED"
	ProvisioningStatusFailed     ProvisioningStatus = "FAILED"
	ProvisioningStatusRetrying   ProvisioningStatus = "RETRYING"
)

// ProvisioningTask represents a channel provisioning operation.
type ProvisioningTask struct {
	id              string
	channelID       string
	operationType   string
	status          ProvisioningStatus
	idempotencyKey  string
	errorMessage    string
	retryCount      int
	startedAt       time.Time
	completedAt     *time.Time
	lastRetryAt     *time.Time
}

// NewProvisioningTask creates a new provisioning task.
func NewProvisioningTask(channelID, operationType, idempotencyKey string) (*ProvisioningTask, error) {
	if channelID == "" {
		return nil, fmt.Errorf("channel_id is required")
	}
	if operationType == "" {
		return nil, fmt.Errorf("operation_type is required")
	}
	now := time.Now().UTC()
	return &ProvisioningTask{
		channelID:      channelID,
		operationType:  operationType,
		status:         ProvisioningStatusPending,
		idempotencyKey: idempotencyKey,
		startedAt:      now,
	}, nil
}

func (t *ProvisioningTask) ID() string              { return t.id }
func (t *ProvisioningTask) ChannelID() string       { return t.channelID }
func (t *ProvisioningTask) OperationType() string   { return t.operationType }
func (t *ProvisioningTask) Status() ProvisioningStatus { return t.status }
func (t *ProvisioningTask) IdempotencyKey() string  { return t.idempotencyKey }
func (t *ProvisioningTask) ErrorMessage() string    { return t.errorMessage }
func (t *ProvisioningTask) RetryCount() int         { return t.retryCount }
func (t *ProvisioningTask) StartedAt() time.Time    { return t.startedAt }
func (t *ProvisioningTask) CompletedAt() *time.Time { return t.completedAt }
func (t *ProvisioningTask) LastRetryAt() *time.Time { return t.lastRetryAt }

func (t *ProvisioningTask) SetID(id string) { t.id = id }

func (t *ProvisioningTask) Start() {
	t.status = ProvisioningStatusInProgress
}

func (t *ProvisioningTask) Complete() {
	t.status = ProvisioningStatusCompleted
	now := time.Now().UTC()
	t.completedAt = &now
}

func (t *ProvisioningTask) Fail(msg string) {
	t.status = ProvisioningStatusFailed
	t.errorMessage = msg
	now := time.Now().UTC()
	t.completedAt = &now
}

func (t *ProvisioningTask) Retry() {
	t.status = ProvisioningStatusRetrying
	t.retryCount++
	now := time.Now().UTC()
	t.lastRetryAt = &now
}

// ReconstructProvisioningTask restores a provisioning task from persistence without validation.
func ReconstructProvisioningTask(id, channelID, operationType string, status ProvisioningStatus, idempotencyKey, errorMessage string, retryCount int, startedAt time.Time, completedAt, lastRetryAt *time.Time) *ProvisioningTask {
	return &ProvisioningTask{
		id: id, channelID: channelID, operationType: operationType,
		status: status, idempotencyKey: idempotencyKey,
		errorMessage: errorMessage, retryCount: retryCount,
		startedAt: startedAt, completedAt: completedAt, lastRetryAt: lastRetryAt,
	}
}
