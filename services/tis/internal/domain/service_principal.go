package domain

import (
	"fmt"
	"time"
)

// ServicePrincipal represents a machine identity.
type ServicePrincipal struct {
	id               string
	tenantID         string
	name             string
	description      string
	clientID         string
	clientSecretHash []byte
	roles            []string
	scopes           []string
	active           bool
	createdAt        time.Time
	expiresAt        *time.Time
	createdBy        string
	attributes       map[string]string
	revokedAt        *time.Time
	revokedBy        string
	revokeReason     string
}

// NewServicePrincipal creates a new service principal.
func NewServicePrincipal(tenantID, name, description string, roles, scopes []string, expiresAt *time.Time, createdBy string, attributes map[string]string) (*ServicePrincipal, error) {
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	now := time.Now().UTC()
	return &ServicePrincipal{
		tenantID:    tenantID,
		name:        name,
		description: description,
		roles:       roles,
		scopes:      scopes,
		expiresAt:   expiresAt,
		active:      true,
		createdAt:   now,
		createdBy:   createdBy,
		attributes:  attributes,
	}, nil
}

func (s *ServicePrincipal) ID() string               { return s.id }
func (s *ServicePrincipal) TenantID() string         { return s.tenantID }
func (s *ServicePrincipal) Name() string             { return s.name }
func (s *ServicePrincipal) Description() string      { return s.description }
func (s *ServicePrincipal) ClientID() string         { return s.clientID }
func (s *ServicePrincipal) ClientSecretHash() []byte { return s.clientSecretHash }
func (s *ServicePrincipal) Roles() []string          { return s.roles }
func (s *ServicePrincipal) Scopes() []string         { return s.scopes }
func (s *ServicePrincipal) Active() bool             { return s.active }
func (s *ServicePrincipal) CreatedAt() time.Time     { return s.createdAt }
func (s *ServicePrincipal) ExpiresAt() *time.Time    { return s.expiresAt }
func (s *ServicePrincipal) CreatedBy() string        { return s.createdBy }
func (s *ServicePrincipal) Attributes() map[string]string { return s.attributes }
func (s *ServicePrincipal) RevokedAt() *time.Time    { return s.revokedAt }
func (s *ServicePrincipal) RevokedBy() string        { return s.revokedBy }
func (s *ServicePrincipal) RevokeReason() string     { return s.revokeReason }

func (s *ServicePrincipal) SetID(id string)                  { s.id = id }
func (s *ServicePrincipal) SetClientID(clientID string)      { s.clientID = clientID }
func (s *ServicePrincipal) SetClientSecretHash(hash []byte)  { s.clientSecretHash = hash }
func (s *ServicePrincipal) SetActive(active bool)            { s.active = active }

func (s *ServicePrincipal) Revoke(reason, revokedBy string) {
	s.active = false
	now := time.Now().UTC()
	s.revokedAt = &now
	s.revokeReason = reason
	s.revokedBy = revokedBy
}

// ReconstructServicePrincipal restores a service principal from persistence.
func ReconstructServicePrincipal(id, tenantID, name, description, clientID string, clientSecretHash []byte, roles, scopes []string, active bool, createdAt time.Time, expiresAt *time.Time, createdBy string, attributes map[string]string, revokedAt *time.Time, revokedBy, revokeReason string) *ServicePrincipal {
	return &ServicePrincipal{
		id:               id,
		tenantID:         tenantID,
		name:             name,
		description:      description,
		clientID:         clientID,
		clientSecretHash: clientSecretHash,
		roles:            roles,
		scopes:           scopes,
		active:           active,
		createdAt:        createdAt,
		expiresAt:        expiresAt,
		createdBy:        createdBy,
		attributes:       attributes,
		revokedAt:        revokedAt,
		revokedBy:        revokedBy,
		revokeReason:     revokeReason,
	}
}
