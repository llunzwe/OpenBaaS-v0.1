package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// ApiKeyRepository is an in-memory fake for domain.ApiKeyRepository.
type ApiKeyRepository struct {
	mu      sync.RWMutex
	keys    map[string]*domain.ApiKey
	byTenant map[string][]*domain.ApiKey
}

// NewApiKeyRepository creates a new fake API key repository.
func NewApiKeyRepository() *ApiKeyRepository {
	return &ApiKeyRepository{
		keys:     make(map[string]*domain.ApiKey),
		byTenant: make(map[string][]*domain.ApiKey),
	}
}

// Save stores the API key in memory.
func (r *ApiKeyRepository) Save(ctx context.Context, key *domain.ApiKey) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if key.ID() == "" {
		key.SetID(uuid.New().String())
	}
	r.keys[key.ID()] = key
	r.byTenant[key.TenantID()] = append(r.byTenant[key.TenantID()], key)
	return nil
}

// FindByID retrieves an API key by its ID.
func (r *ApiKeyRepository) FindByID(ctx context.Context, id string) (*domain.ApiKey, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	key, ok := r.keys[id]
	if !ok {
		return nil, fmt.Errorf("api_key not found: %s", id)
	}
	return key, nil
}

// ListByTenant lists API keys for a tenant.
func (r *ApiKeyRepository) ListByTenant(ctx context.Context, tenantID string, identityID string, activeOnly bool, limit, offset int) ([]*domain.ApiKey, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*domain.ApiKey
	for _, key := range r.byTenant[tenantID] {
		if identityID != "" && key.IdentityID() != identityID {
			continue
		}
		if activeOnly && !key.Active() {
			continue
		}
		result = append(result, key)
	}
	return paginate(result, limit, offset), nil
}

// Revoke marks an API key as revoked.
func (r *ApiKeyRepository) Revoke(ctx context.Context, id string, reason, revokedBy string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key, ok := r.keys[id]
	if !ok {
		return fmt.Errorf("api_key not found: %s", id)
	}
	key.Revoke(reason, revokedBy)
	return nil
}

var _ domain.ApiKeyRepository = (*ApiKeyRepository)(nil)
