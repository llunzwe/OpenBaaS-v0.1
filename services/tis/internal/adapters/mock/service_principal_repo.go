package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// ServicePrincipalRepository is an in-memory fake for domain.ServicePrincipalRepository.
type ServicePrincipalRepository struct {
	mu       sync.RWMutex
	principals map[string]*domain.ServicePrincipal
	byTenant map[string][]*domain.ServicePrincipal
	byClient map[string]*domain.ServicePrincipal
}

// NewServicePrincipalRepository creates a new fake service principal repository.
func NewServicePrincipalRepository() *ServicePrincipalRepository {
	return &ServicePrincipalRepository{
		principals: make(map[string]*domain.ServicePrincipal),
		byTenant:   make(map[string][]*domain.ServicePrincipal),
		byClient:   make(map[string]*domain.ServicePrincipal),
	}
}

// Save stores the service principal in memory.
func (r *ServicePrincipalRepository) Save(ctx context.Context, sp *domain.ServicePrincipal) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if sp.ID() == "" {
		sp.SetID(uuid.New().String())
	}
	r.principals[sp.ID()] = sp
	r.byTenant[sp.TenantID()] = append(r.byTenant[sp.TenantID()], sp)
	if sp.ClientID() != "" {
		r.byClient[sp.ClientID()] = sp
	}
	return nil
}

// FindByID retrieves a service principal by its ID.
func (r *ServicePrincipalRepository) FindByID(ctx context.Context, id string) (*domain.ServicePrincipal, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sp, ok := r.principals[id]
	if !ok {
		return nil, fmt.Errorf("service_principal not found: %s", id)
	}
	return sp, nil
}

// FindByClientID retrieves a service principal by its client ID.
func (r *ServicePrincipalRepository) FindByClientID(ctx context.Context, clientID string) (*domain.ServicePrincipal, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sp, ok := r.byClient[clientID]
	if !ok {
		return nil, fmt.Errorf("service_principal not found by client_id: %s", clientID)
	}
	return sp, nil
}

// ListByTenant lists service principals for a tenant.
func (r *ServicePrincipalRepository) ListByTenant(ctx context.Context, tenantID string, activeOnly bool, limit, offset int) ([]*domain.ServicePrincipal, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*domain.ServicePrincipal
	for _, sp := range r.byTenant[tenantID] {
		if activeOnly && !sp.Active() {
			continue
		}
		result = append(result, sp)
	}
	return paginate(result, limit, offset), nil
}

// Revoke marks a service principal as revoked.
func (r *ServicePrincipalRepository) Revoke(ctx context.Context, id string, reason, revokedBy string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	sp, ok := r.principals[id]
	if !ok {
		return fmt.Errorf("service_principal not found: %s", id)
	}
	sp.Revoke(reason, revokedBy)
	return nil
}

var _ domain.ServicePrincipalRepository = (*ServicePrincipalRepository)(nil)
