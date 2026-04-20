package mock

import (
	"context"
	"sync"
	"time"
)

// IdempotencyStore is an in-memory fake for domain.IdempotencyStore.
type IdempotencyStore struct {
	mu         sync.RWMutex
	tenants    map[string]string
	identities map[string]string
	expires    map[string]time.Time
}

// NewIdempotencyStore creates a new fake idempotency store.
func NewIdempotencyStore() *IdempotencyStore {
	return &IdempotencyStore{
		tenants:    make(map[string]string),
		identities: make(map[string]string),
		expires:    make(map[string]time.Time),
	}
}

// GetTenantID returns the tenant ID associated with the correlation ID if not expired.
func (s *IdempotencyStore) GetTenantID(_ context.Context, correlationID string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if exp, ok := s.expires[correlationID]; ok && time.Now().Before(exp) {
		return s.tenants[correlationID], nil
	}
	return "", nil
}

// SetTenantID records a correlation ID -> tenant ID mapping with a 24h expiry.
func (s *IdempotencyStore) SetTenantID(_ context.Context, correlationID, tenantID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tenants[correlationID] = tenantID
	s.expires[correlationID] = time.Now().Add(24 * time.Hour)
	return nil
}

// GetIdentityID returns the identity ID associated with the correlation ID if not expired.
func (s *IdempotencyStore) GetIdentityID(_ context.Context, correlationID string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if exp, ok := s.expires[correlationID]; ok && time.Now().Before(exp) {
		return s.identities[correlationID], nil
	}
	return "", nil
}

// SetIdentityID records a correlation ID -> identity ID mapping with a 24h expiry.
func (s *IdempotencyStore) SetIdentityID(_ context.Context, correlationID, identityID, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.identities[correlationID] = identityID
	s.expires[correlationID] = time.Now().Add(24 * time.Hour)
	return nil
}
