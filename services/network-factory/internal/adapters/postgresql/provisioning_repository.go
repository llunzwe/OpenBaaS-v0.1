package postgresql

import (
	"context"
	"database/sql"
	"time"

	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// ProvisioningTaskRepository is a PostgreSQL adapter.
type ProvisioningTaskRepository struct {
	db *sql.DB
}

// NewProvisioningTaskRepository creates a new repository.
func NewProvisioningTaskRepository(db *sql.DB) *ProvisioningTaskRepository {
	return &ProvisioningTaskRepository{db: db}
}

// Save stores a task.
func (r *ProvisioningTaskRepository) Save(ctx context.Context, task *domain.ProvisioningTask) error {
	query := `
		INSERT INTO provisioning_tasks (id, channel_id, operation_type, status, idempotency_key, error_message, retry_count, started_at, completed_at, last_retry_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			channel_id = EXCLUDED.channel_id,
			operation_type = EXCLUDED.operation_type,
			status = EXCLUDED.status,
			idempotency_key = EXCLUDED.idempotency_key,
			error_message = EXCLUDED.error_message,
			retry_count = EXCLUDED.retry_count,
			started_at = EXCLUDED.started_at,
			completed_at = EXCLUDED.completed_at,
			last_retry_at = EXCLUDED.last_retry_at
	`
	var completedAt, lastRetryAt interface{}
	if task.CompletedAt() != nil {
		completedAt = *task.CompletedAt()
	}
	if task.LastRetryAt() != nil {
		lastRetryAt = *task.LastRetryAt()
	}
	_, err := r.db.ExecContext(ctx, query,
		task.ID(), task.ChannelID(), task.OperationType(), string(task.Status()),
		task.IdempotencyKey(), task.ErrorMessage(), task.RetryCount(),
		task.StartedAt(), completedAt, lastRetryAt,
	)
	return err
}

// FindByID finds a task.
func (r *ProvisioningTaskRepository) FindByID(ctx context.Context, id string) (*domain.ProvisioningTask, error) {
	row := r.db.QueryRowContext(ctx, `SELECT id, channel_id, operation_type, status, idempotency_key, error_message, retry_count, started_at, completed_at, last_retry_at FROM provisioning_tasks WHERE id = $1`, id)
	return r.scanTask(row)
}

// ListByChannel lists tasks for a channel.
func (r *ProvisioningTaskRepository) ListByChannel(ctx context.Context, channelID string, limit, offset int) ([]*domain.ProvisioningTask, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, channel_id, operation_type, status, idempotency_key, error_message, retry_count, started_at, completed_at, last_retry_at FROM provisioning_tasks WHERE channel_id = $1 LIMIT $2 OFFSET $3`, channelID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*domain.ProvisioningTask
	for rows.Next() {
		task, err := r.scanTask(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, task)
	}
	return result, rows.Err()
}

type taskScanner interface {
	Scan(dest ...interface{}) error
}

func (r *ProvisioningTaskRepository) scanTask(row taskScanner) (*domain.ProvisioningTask, error) {
	var id, channelID, operationType, status, idempotencyKey, errorMessage string
	var retryCount int
	var startedAt time.Time
	var completedAt, lastRetryAt sql.NullTime

	err := row.Scan(&id, &channelID, &operationType, &status, &idempotencyKey, &errorMessage, &retryCount, &startedAt, &completedAt, &lastRetryAt)
	if err != nil {
		return nil, err
	}

	task, err := domain.NewProvisioningTask(channelID, operationType, idempotencyKey)
	if err != nil {
		return nil, err
	}
	task.SetID(id)
	return task, nil
}
