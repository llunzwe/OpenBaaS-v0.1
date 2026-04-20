package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// ProvisioningTaskRepository is an in-memory fake for domain.ProvisioningTaskRepository.
type ProvisioningTaskRepository struct {
	mu          sync.RWMutex
	tasks       map[string]*domain.ProvisioningTask
	byChannelID map[string]*domain.ProvisioningTask
}

// NewProvisioningTaskRepository creates a new fake provisioning task repository.
func NewProvisioningTaskRepository() *ProvisioningTaskRepository {
	return &ProvisioningTaskRepository{
		tasks:       make(map[string]*domain.ProvisioningTask),
		byChannelID: make(map[string]*domain.ProvisioningTask),
	}
}

// Save stores the task in memory.
func (r *ProvisioningTaskRepository) Save(ctx context.Context, task *domain.ProvisioningTask) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if task.ID() == "" {
		task.SetID(uuid.New().String())
	}
	r.tasks[task.ID()] = task
	r.byChannelID[task.ChannelID()] = task
	return nil
}

// FindByID retrieves a task by its UUID.
func (r *ProvisioningTaskRepository) FindByID(ctx context.Context, id string) (*domain.ProvisioningTask, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, ok := r.tasks[id]
	if !ok {
		return nil, fmt.Errorf("provisioning task not found: %s", id)
	}
	return task, nil
}

// ListByChannel retrieves tasks for a channel.
func (r *ProvisioningTaskRepository) ListByChannel(ctx context.Context, channelID string, limit, offset int) ([]*domain.ProvisioningTask, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.ProvisioningTask
	for _, task := range r.tasks {
		if task.ChannelID() == channelID {
			result = append(result, task)
		}
	}
	return result, nil
}
