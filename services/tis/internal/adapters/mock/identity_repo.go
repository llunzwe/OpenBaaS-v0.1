package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// IdentityRepository is an in-memory fake for domain.IdentityRepository.
type IdentityRepository struct {
	mu         sync.RWMutex
	identities map[string]*domain.Identity
	bySerial   map[string]*domain.Identity
	byEnroll   map[string]*domain.Identity
}

// NewIdentityRepository creates a new fake identity repository.
func NewIdentityRepository() *IdentityRepository {
	return &IdentityRepository{
		identities: make(map[string]*domain.Identity),
		bySerial:   make(map[string]*domain.Identity),
		byEnroll:   make(map[string]*domain.Identity),
	}
}

// Save stores the identity in memory.
func (r *IdentityRepository) Save(ctx context.Context, identity *domain.Identity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if identity.ID() == "" {
		identity.SetID(uuid.New().String())
	}
	r.identities[identity.ID()] = identity
	if identity.CertificateSerial() != "" {
		r.bySerial[identity.CertificateSerial()] = identity
	}
	r.byEnroll[identity.EnrollmentID()] = identity
	return nil
}

// Update stores the updated identity in memory.
func (r *IdentityRepository) Update(ctx context.Context, identity *domain.Identity) error {
	return r.Save(ctx, identity)
}

// FindByID retrieves an identity by its ID.
func (r *IdentityRepository) FindByID(ctx context.Context, id string) (*domain.Identity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	identity, ok := r.identities[id]
	if !ok {
		return nil, fmt.Errorf("identity not found: %s", id)
	}
	return identity, nil
}

// FindBySerialNumber retrieves an identity by certificate serial number.
func (r *IdentityRepository) FindBySerialNumber(ctx context.Context, serial string) (*domain.Identity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	identity, ok := r.bySerial[serial]
	if !ok {
		return nil, fmt.Errorf("identity not found by serial: %s", serial)
	}
	return identity, nil
}

// FindByEnrollmentID retrieves an identity by enrollment ID within a tenant.
func (r *IdentityRepository) FindByEnrollmentID(ctx context.Context, tenantID string, enrollmentID string) (*domain.Identity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	identity, ok := r.byEnroll[enrollmentID]
	if !ok || identity.TenantID() != tenantID {
		return nil, fmt.Errorf("identity not found: tenant=%s enrollment=%s", tenantID, enrollmentID)
	}
	return identity, nil
}

// ListByTenant lists identities for a tenant, optionally filtered by status.
func (r *IdentityRepository) ListByTenant(ctx context.Context, tenantID string, status *domain.IdentityStatus) ([]*domain.Identity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*domain.Identity
	for _, id := range r.identities {
		if id.TenantID() == tenantID {
			if status == nil || id.Status() == *status {
				result = append(result, id)
			}
		}
	}
	return result, nil
}
