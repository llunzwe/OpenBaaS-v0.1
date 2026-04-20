package domain

import (
	"fmt"
	"time"
)

// ApiKey represents an API key for programmatic access.
type ApiKey struct {
	id          string
	tenantID    string
	identityID  string
	name        string
	description string
	keyPrefix   string
	keyHash     []byte
	scopes      []string
	expiresAt   *time.Time
	lastUsedAt  *time.Time
	active      bool
	usageCount  int64
	ipAllowlist string
	createdAt   time.Time
	createdBy   string
	revokedAt   *time.Time
	revokedBy   string
	revokeReason string
}

// NewApiKey creates a new API key.
func NewApiKey(tenantID, identityID, name, description string, scopes []string, expiresAt *time.Time, ipAllowlist, createdBy string) (*ApiKey, error) {
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	now := time.Now().UTC()
	return &ApiKey{
		tenantID:    tenantID,
		identityID:  identityID,
		name:        name,
		description: description,
		scopes:      scopes,
		expiresAt:   expiresAt,
		ipAllowlist: ipAllowlist,
		active:      true,
		createdAt:   now,
		createdBy:   createdBy,
	}, nil
}

func (a *ApiKey) ID() string                { return a.id }
func (a *ApiKey) TenantID() string          { return a.tenantID }
func (a *ApiKey) IdentityID() string        { return a.identityID }
func (a *ApiKey) Name() string              { return a.name }
func (a *ApiKey) Description() string       { return a.description }
func (a *ApiKey) KeyPrefix() string         { return a.keyPrefix }
func (a *ApiKey) KeyHash() []byte           { return a.keyHash }
func (a *ApiKey) Scopes() []string          { return a.scopes }
func (a *ApiKey) ExpiresAt() *time.Time     { return a.expiresAt }
func (a *ApiKey) LastUsedAt() *time.Time    { return a.lastUsedAt }
func (a *ApiKey) Active() bool              { return a.active }
func (a *ApiKey) UsageCount() int64         { return a.usageCount }
func (a *ApiKey) IpAllowlist() string       { return a.ipAllowlist }
func (a *ApiKey) CreatedAt() time.Time      { return a.createdAt }
func (a *ApiKey) CreatedBy() string         { return a.createdBy }
func (a *ApiKey) RevokedAt() *time.Time     { return a.revokedAt }
func (a *ApiKey) RevokedBy() string         { return a.revokedBy }
func (a *ApiKey) RevokeReason() string      { return a.revokeReason }

func (a *ApiKey) SetID(id string)                  { a.id = id }
func (a *ApiKey) SetKeyPrefix(prefix string)       { a.keyPrefix = prefix }
func (a *ApiKey) SetKeyHash(hash []byte)           { a.keyHash = hash }
func (a *ApiKey) SetActive(active bool)            { a.active = active }

func (a *ApiKey) Revoke(reason, revokedBy string) {
	a.active = false
	now := time.Now().UTC()
	a.revokedAt = &now
	a.revokeReason = reason
	a.revokedBy = revokedBy
}

// ReconstructApiKey restores an API key from persistence.
func ReconstructApiKey(id, tenantID, identityID, name, description, keyPrefix string, keyHash []byte, scopes []string, expiresAt, lastUsedAt, revokedAt *time.Time, active bool, usageCount int64, ipAllowlist string, createdAt time.Time, createdBy, revokedBy, revokeReason string) *ApiKey {
	return &ApiKey{
		id:           id,
		tenantID:     tenantID,
		identityID:   identityID,
		name:         name,
		description:  description,
		keyPrefix:    keyPrefix,
		keyHash:      keyHash,
		scopes:       scopes,
		expiresAt:    expiresAt,
		lastUsedAt:   lastUsedAt,
		active:       active,
		usageCount:   usageCount,
		ipAllowlist:  ipAllowlist,
		createdAt:    createdAt,
		createdBy:    createdBy,
		revokedAt:    revokedAt,
		revokedBy:    revokedBy,
		revokeReason: revokeReason,
	}
}
