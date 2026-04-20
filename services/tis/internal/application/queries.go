package application

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

// ---------------------------------------------------------------------------
// GetTenant
// ---------------------------------------------------------------------------

// GetTenantQuery retrieves a tenant by ID or MSP identifier.
type GetTenantQuery struct {
	TenantID      string
	MSPIdentifier domain.MSPIdentifier
}

// GetTenantHandler handles tenant retrieval.
type GetTenantHandler struct {
	tenants domain.TenantRepository
}

// NewGetTenantHandler constructs the handler.
func NewGetTenantHandler(tenants domain.TenantRepository) *GetTenantHandler {
	return &GetTenantHandler{tenants: tenants}
}

// Handle executes the query.
func (h *GetTenantHandler) Handle(ctx context.Context, q GetTenantQuery) (*domain.Tenant, error) {
	if q.MSPIdentifier != "" {
		return h.tenants.FindByMSPID(ctx, q.MSPIdentifier)
	}
	return h.tenants.FindByID(ctx, q.TenantID)
}

// ---------------------------------------------------------------------------
// ListTenants
// ---------------------------------------------------------------------------

// ListTenantsQuery retrieves tenants with optional filtering.
type ListTenantsQuery struct {
	Status *domain.TenantStatus
	Limit  int
	Offset int
}

// ListTenantsHandler handles tenant listing.
type ListTenantsHandler struct {
	tenants domain.TenantRepository
}

// NewListTenantsHandler constructs the handler.
func NewListTenantsHandler(tenants domain.TenantRepository) *ListTenantsHandler {
	return &ListTenantsHandler{tenants: tenants}
}

// Handle executes the query.
func (h *ListTenantsHandler) Handle(ctx context.Context, q ListTenantsQuery) ([]*domain.Tenant, error) {
	// TODO: add status filter and pagination to repository interface
	// For now, return all tenants (inefficient but functional for small datasets)
	return h.tenants.ListAll(ctx, q.Status, q.Limit, q.Offset)
}

// ---------------------------------------------------------------------------
// GetIdentity
// ---------------------------------------------------------------------------

// GetIdentityQuery retrieves an identity by ID.
type GetIdentityQuery struct {
	IdentityID string
}

// GetIdentityHandler handles identity retrieval.
type GetIdentityHandler struct {
	identities domain.IdentityRepository
}

// NewGetIdentityHandler constructs the handler.
func NewGetIdentityHandler(identities domain.IdentityRepository) *GetIdentityHandler {
	return &GetIdentityHandler{identities: identities}
}

// Handle executes the query.
func (h *GetIdentityHandler) Handle(ctx context.Context, q GetIdentityQuery) (*domain.Identity, error) {
	return h.identities.FindByID(ctx, q.IdentityID)
}

// ---------------------------------------------------------------------------
// ListIdentities
// ---------------------------------------------------------------------------

// ListIdentitiesQuery retrieves identities for a tenant.
type ListIdentitiesQuery struct {
	TenantID string
	Status   *domain.IdentityStatus
}

// ListIdentitiesHandler handles identity listing.
type ListIdentitiesHandler struct {
	identities domain.IdentityRepository
}

// NewListIdentitiesHandler constructs the handler.
func NewListIdentitiesHandler(identities domain.IdentityRepository) *ListIdentitiesHandler {
	return &ListIdentitiesHandler{identities: identities}
}

// Handle executes the query.
func (h *ListIdentitiesHandler) Handle(ctx context.Context, q ListIdentitiesQuery) ([]*domain.Identity, error) {
	return h.identities.ListByTenant(ctx, q.TenantID, q.Status)
}

// ---------------------------------------------------------------------------
// GetMSPTarball
// ---------------------------------------------------------------------------

// GetMSPTarballQuery retrieves the MSP bundle for a tenant.
type GetMSPTarballQuery struct {
	TenantID string
}

// GetMSPTarballHandler handles MSP bundle assembly.
type GetMSPTarballHandler struct {
	tenants domain.TenantRepository
}

// NewGetMSPTarballHandler constructs the handler.
func NewGetMSPTarballHandler(tenants domain.TenantRepository) *GetMSPTarballHandler {
	return &GetMSPTarballHandler{tenants: tenants}
}

// Handle executes the query, returning a Fabric-compatible MSP tarball.
func (h *GetMSPTarballHandler) Handle(ctx context.Context, q GetMSPTarballQuery) ([]byte, error) {
	tenant, err := h.tenants.FindByID(ctx, q.TenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant lookup failed: %w", err)
	}

	return buildMSPTarball(tenant)
}

// buildMSPTarball assembles a Fabric-compatible MSP tar.gz archive.
func buildMSPTarball(tenant *domain.Tenant) ([]byte, error) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	files := []struct {
		name string
		data []byte
	}{
		{"msp/cacerts/ca.crt", []byte(tenant.RootCert())},
		{"msp/intermediatecerts/intermediate.crt", []byte(tenant.IntermediateCert())},
		{"msp/tlscacerts/tls-ca.crt", []byte(tenant.RootCert())},
		{"msp/config.yaml", []byte(mspConfigYAML(tenant.MSPID()))},
	}

	for _, f := range files {
		header := &tar.Header{
			Name: f.name,
			Mode: 0644,
			Size: int64(len(f.data)),
		}
		if err := tw.WriteHeader(header); err != nil {
			return nil, fmt.Errorf("tar header: %w", err)
		}
		if _, err := tw.Write(f.data); err != nil {
			return nil, fmt.Errorf("tar write: %w", err)
		}
	}

	if err := tw.Close(); err != nil {
		return nil, fmt.Errorf("tar close: %w", err)
	}
	if err := gw.Close(); err != nil {
		return nil, fmt.Errorf("gzip close: %w", err)
	}
	return buf.Bytes(), nil
}

func mspConfigYAML(mspID domain.MSPIdentifier) string {
	_ = mspID
	return `NodeOUs:
  Enable: true
  ClientOUIdentifier:
    Certificate: cacerts/ca.crt
    OrganizationalUnitIdentifier: client
  PeerOUIdentifier:
    Certificate: cacerts/ca.crt
    OrganizationalUnitIdentifier: peer
  AdminOUIdentifier:
    Certificate: cacerts/ca.crt
    OrganizationalUnitIdentifier: admin
  OrdererOUIdentifier:
    Certificate: cacerts/ca.crt
    OrganizationalUnitIdentifier: orderer
`
}

// ---------------------------------------------------------------------------
// GetCRL
// ---------------------------------------------------------------------------

// GetCRLQuery retrieves the Certificate Revocation List for a tenant.
type GetCRLQuery struct {
	TenantID string
}

// GetCRLHandler handles CRL retrieval with caching.
type GetCRLHandler struct {
	tenants   domain.TenantRepository
	authority domain.CryptographicAuthority
	cache     domain.CRLCache
}

// NewGetCRLHandler constructs the handler.
func NewGetCRLHandler(tenants domain.TenantRepository, authority domain.CryptographicAuthority, cache domain.CRLCache) *GetCRLHandler {
	return &GetCRLHandler{tenants: tenants, authority: authority, cache: cache}
}

// Handle executes the query, using the cache when valid.
func (h *GetCRLHandler) Handle(ctx context.Context, q GetCRLQuery) ([]byte, error) {
	tenant, err := h.tenants.FindByID(ctx, q.TenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant lookup failed: %w", err)
	}
	mspID := string(tenant.MSPID())

	// Check cache first
	if h.cache != nil {
		if valid, _ := h.cache.IsCacheValid(ctx, mspID); valid {
			entry, err := h.cache.GetCachedCRL(ctx, mspID)
			if err == nil && entry != nil {
				return entry.CRLDER, nil
			}
		}
	}

	// Generate fresh CRL
	crlDER, err := h.authority.GenerateCRL(ctx, tenant.MSPID())
	if err != nil {
		return nil, fmt.Errorf("crl generation failed: %w", err)
	}

	// Store in cache
	if h.cache != nil {
		now := time.Now().UTC()
		_ = h.cache.StoreCRL(ctx, &domain.CRLCacheEntry{
			MSPID:       mspID,
			CRLDER:      crlDER,
			GeneratedAt: now,
			ExpiresAt:   now.Add(domain.CRLMinCacheDuration),
			CachedAt:    now,
		})
	}

	return crlDER, nil
}
