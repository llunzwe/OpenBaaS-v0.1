package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// DeploymentRepository is an in-memory fake for domain.DeploymentRepository.
type DeploymentRepository struct {
	mu          sync.RWMutex
	deployments map[string]*domain.DeploymentRecord
	byChannel   map[string][]*domain.DeploymentRecord
	byChaincode map[string][]*domain.DeploymentRecord
}

// NewDeploymentRepository creates a new fake deployment repository.
func NewDeploymentRepository() *DeploymentRepository {
	return &DeploymentRepository{
		deployments: make(map[string]*domain.DeploymentRecord),
		byChannel:   make(map[string][]*domain.DeploymentRecord),
		byChaincode: make(map[string][]*domain.DeploymentRecord),
	}
}

// Save stores the deployment in memory.
func (r *DeploymentRepository) Save(ctx context.Context, deployment *domain.DeploymentRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if deployment.ID() == "" {
		deployment.SetID(uuid.New().String())
	}
	r.deployments[deployment.ID()] = deployment
	r.byChannel[deployment.ChannelID()] = append(r.byChannel[deployment.ChannelID()], deployment)
	r.byChaincode[deployment.ChaincodeID()] = append(r.byChaincode[deployment.ChaincodeID()], deployment)
	return nil
}

// FindByID retrieves a deployment by its ID.
func (r *DeploymentRepository) FindByID(ctx context.Context, id string) (*domain.DeploymentRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	deployment, ok := r.deployments[id]
	if !ok {
		return nil, fmt.Errorf("deployment not found: %s", id)
	}
	return deployment, nil
}

// ListByChannel returns deployments for a channel with optional filtering.
func (r *DeploymentRepository) ListByChannel(ctx context.Context, channelID string, status *domain.DeploymentStatus, limit, offset int) ([]*domain.DeploymentRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.filterDeployments(r.byChannel[channelID], status, limit, offset)
}

// ListByChaincode returns deployments for a chaincode with optional filtering.
func (r *DeploymentRepository) ListByChaincode(ctx context.Context, chaincodeID string, status *domain.DeploymentStatus, limit, offset int) ([]*domain.DeploymentRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.filterDeployments(r.byChaincode[chaincodeID], status, limit, offset)
}

// UpdateStatus updates the status of a deployment.
func (r *DeploymentRepository) UpdateStatus(ctx context.Context, id string, status domain.DeploymentStatus, actor string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.deployments[id]
	if !ok {
		return fmt.Errorf("deployment not found: %s", id)
	}
	return nil
}

func (r *DeploymentRepository) filterDeployments(source []*domain.DeploymentRecord, status *domain.DeploymentStatus, limit, offset int) ([]*domain.DeploymentRecord, error) {
	var result []*domain.DeploymentRecord
	for _, d := range source {
		if status != nil && d.Status() != *status {
			continue
		}
		result = append(result, d)
	}
	if offset > len(result) {
		return []*domain.DeploymentRecord{}, nil
	}
	result = result[offset:]
	if limit > 0 && limit < len(result) {
		result = result[:limit]
	}
	return result, nil
}
