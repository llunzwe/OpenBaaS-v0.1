package application

import (
	"context"
	"fmt"

	"github.com/sovereign-baas-kernel/services/network-factory/internal/domain"
)

// GetProvisioningStatusHandler handles provisioning status retrieval.
type GetProvisioningStatusHandler struct {
	tasks domain.ProvisioningTaskRepository
}

// NewGetProvisioningStatusHandler constructs the handler.
func NewGetProvisioningStatusHandler(tasks domain.ProvisioningTaskRepository) *GetProvisioningStatusHandler {
	return &GetProvisioningStatusHandler{tasks: tasks}
}

// Handle executes the query.
func (h *GetProvisioningStatusHandler) Handle(ctx context.Context, taskID string) (*domain.ProvisioningTask, error) {
	if taskID == "" {
		return nil, fmt.Errorf("task_id is required")
	}
	return h.tasks.FindByID(ctx, taskID)
}
