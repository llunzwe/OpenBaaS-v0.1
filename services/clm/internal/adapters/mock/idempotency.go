package mock

import (
	"context"
	"sync"
	"time"
)

// IdempotencyStore is an in-memory fake for domain.IdempotencyStore.
type IdempotencyStore struct {
	mu          sync.RWMutex
	packages    map[string]string
	deployments map[string]string
	expires     map[string]time.Time
}

// NewIdempotencyStore creates a new fake idempotency store.
func NewIdempotencyStore() *IdempotencyStore {
	return &IdempotencyStore{
		packages:    make(map[string]string),
		deployments: make(map[string]string),
		expires:     make(map[string]time.Time),
	}
}

// GetPackageID returns the package ID associated with the correlation ID if not expired.
func (s *IdempotencyStore) GetPackageID(_ context.Context, correlationID string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if exp, ok := s.expires[correlationID]; ok && time.Now().Before(exp) {
		return s.packages[correlationID], nil
	}
	return "", nil
}

// SetPackageID records a correlation ID -> package ID mapping with a 24h expiry.
func (s *IdempotencyStore) SetPackageID(_ context.Context, correlationID, packageID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packages[correlationID] = packageID
	s.expires[correlationID] = time.Now().Add(24 * time.Hour)
	return nil
}

// GetDeploymentID returns the deployment ID associated with the correlation ID if not expired.
func (s *IdempotencyStore) GetDeploymentID(_ context.Context, correlationID string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if exp, ok := s.expires[correlationID]; ok && time.Now().Before(exp) {
		return s.deployments[correlationID], nil
	}
	return "", nil
}

// SetDeploymentID records a correlation ID -> deployment ID mapping with a 24h expiry.
func (s *IdempotencyStore) SetDeploymentID(_ context.Context, correlationID, deploymentID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deployments[correlationID] = deploymentID
	s.expires[correlationID] = time.Now().Add(24 * time.Hour)
	return nil
}
