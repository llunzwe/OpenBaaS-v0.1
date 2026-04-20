package mock

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/sovereign-baas-kernel/services/clm/internal/domain"
)

// PackageRepository is an in-memory fake for domain.PackageRepository.
type PackageRepository struct {
	mu          sync.RWMutex
	packages    map[string]*domain.ChaincodePackage
	byChaincode map[string][]*domain.ChaincodePackage
}

// NewPackageRepository creates a new fake package repository.
func NewPackageRepository() *PackageRepository {
	return &PackageRepository{
		packages:    make(map[string]*domain.ChaincodePackage),
		byChaincode: make(map[string][]*domain.ChaincodePackage),
	}
}

// Save stores the package in memory.
func (r *PackageRepository) Save(ctx context.Context, pkg *domain.ChaincodePackage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if pkg.ID() == "" {
		pkg.SetID(uuid.New().String())
	}
	r.packages[pkg.ID()] = pkg
	r.byChaincode[pkg.ChaincodeID()] = append(r.byChaincode[pkg.ChaincodeID()], pkg)
	return nil
}

// FindByID retrieves a package by its ID.
func (r *PackageRepository) FindByID(ctx context.Context, id string) (*domain.ChaincodePackage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pkg, ok := r.packages[id]
	if !ok {
		return nil, fmt.Errorf("package not found: %s", id)
	}
	return pkg, nil
}

// FindByChaincodeID retrieves packages by chaincode ID.
func (r *PackageRepository) FindByChaincodeID(ctx context.Context, chaincodeID string) ([]*domain.ChaincodePackage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	pkgs, ok := r.byChaincode[chaincodeID]
	if !ok {
		return []*domain.ChaincodePackage{}, nil
	}
	result := make([]*domain.ChaincodePackage, len(pkgs))
	copy(result, pkgs)
	return result, nil
}
