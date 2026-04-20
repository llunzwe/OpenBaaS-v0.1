package domain

import (
	"fmt"
	"time"
)

// IdentityAttribute represents a custom attribute attached to an identity.
type IdentityAttribute struct {
	id             string
	identityID     string
	attributeKey   string
	attributeValue string
	issuedBy       string
	issuedAt       time.Time
	expiresAt      *time.Time
	active         bool
}

// NewIdentityAttribute creates a new identity attribute.
func NewIdentityAttribute(identityID, key, value, issuedBy string, expiresAt *time.Time) (*IdentityAttribute, error) {
	if identityID == "" {
		return nil, fmt.Errorf("identity_id is required")
	}
	if key == "" {
		return nil, fmt.Errorf("attribute_key is required")
	}
	if value == "" {
		return nil, fmt.Errorf("attribute_value is required")
	}
	now := time.Now().UTC()
	return &IdentityAttribute{
		identityID:     identityID,
		attributeKey:   key,
		attributeValue: value,
		issuedBy:       issuedBy,
		issuedAt:       now,
		expiresAt:      expiresAt,
		active:         true,
	}, nil
}

func (a *IdentityAttribute) ID() string             { return a.id }
func (a *IdentityAttribute) IdentityID() string     { return a.identityID }
func (a *IdentityAttribute) AttributeKey() string   { return a.attributeKey }
func (a *IdentityAttribute) AttributeValue() string { return a.attributeValue }
func (a *IdentityAttribute) IssuedBy() string       { return a.issuedBy }
func (a *IdentityAttribute) IssuedAt() time.Time    { return a.issuedAt }
func (a *IdentityAttribute) ExpiresAt() *time.Time  { return a.expiresAt }
func (a *IdentityAttribute) Active() bool           { return a.active }

func (a *IdentityAttribute) SetID(id string) { a.id = id }
func (a *IdentityAttribute) Deactivate()     { a.active = false }

// ReconstructIdentityAttribute restores an attribute from persistence.
func ReconstructIdentityAttribute(id, identityID, attributeKey, attributeValue, issuedBy string, issuedAt time.Time, expiresAt *time.Time, active bool) *IdentityAttribute {
	return &IdentityAttribute{
		id:             id,
		identityID:     identityID,
		attributeKey:   attributeKey,
		attributeValue: attributeValue,
		issuedBy:       issuedBy,
		issuedAt:       issuedAt,
		expiresAt:      expiresAt,
		active:         active,
	}
}
