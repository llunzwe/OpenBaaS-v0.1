package application

import (
	"context"
	"fmt"

	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// ---------------------------------------------------------------------------
// GetDeployment
// ---------------------------------------------------------------------------

// GetDeploymentQuery retrieves a deployment by ID.
type GetDeploymentQuery struct {
	DeploymentID string
}

// GetDeploymentHandler handles deployment retrieval.
type GetDeploymentHandler struct {
	deployments domain.DeploymentRepository
}

// NewGetDeploymentHandler constructs the handler.
func NewGetDeploymentHandler(deployments domain.DeploymentRepository) *GetDeploymentHandler {
	return &GetDeploymentHandler{deployments: deployments}
}

// Handle executes the query.
func (h *GetDeploymentHandler) Handle(ctx context.Context, q GetDeploymentQuery) (*domain.DeploymentRecord, error) {
	if q.DeploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}
	return h.deployments.FindByID(ctx, q.DeploymentID)
}

// ---------------------------------------------------------------------------
// ListDeployments
// ---------------------------------------------------------------------------

// ListDeploymentsQuery retrieves deployments with optional filtering.
type ListDeploymentsQuery struct {
	ChannelID   string
	ChaincodeID string
	Status      *domain.DeploymentStatus
	Limit       int
	Offset      int
}

// ListDeploymentsHandler handles deployment listing.
type ListDeploymentsHandler struct {
	deployments domain.DeploymentRepository
}

// NewListDeploymentsHandler constructs the handler.
func NewListDeploymentsHandler(deployments domain.DeploymentRepository) *ListDeploymentsHandler {
	return &ListDeploymentsHandler{deployments: deployments}
}

// Handle executes the query.
func (h *ListDeploymentsHandler) Handle(ctx context.Context, q ListDeploymentsQuery) ([]*domain.DeploymentRecord, error) {
	if q.ChaincodeID != "" {
		return h.deployments.ListByChaincode(ctx, q.ChaincodeID, q.Status, q.Limit, q.Offset)
	}
	if q.ChannelID != "" {
		return h.deployments.ListByChannel(ctx, q.ChannelID, q.Status, q.Limit, q.Offset)
	}
	return nil, fmt.Errorf("channel_id or chaincode_id is required")
}
