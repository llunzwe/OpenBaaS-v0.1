package domain

import (
	"fmt"
	"time"
)

// MfaEnrollment represents an MFA enrollment for an identity.
type MfaEnrollment struct {
	id           string
	identityID   string
	enrollType   string
	credentialID []byte
	name         string
	active       bool
	verified     bool
	enrolledAt   time.Time
	lastUsedAt   *time.Time
	metadata     map[string]string
	createdAt    time.Time
}

// NewMfaEnrollment creates a new MFA enrollment.
func NewMfaEnrollment(identityID, enrollType, name string, metadata map[string]string) (*MfaEnrollment, error) {
	if identityID == "" {
		return nil, fmt.Errorf("identity_id is required")
	}
	if enrollType == "" {
		return nil, fmt.Errorf("type is required")
	}
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	now := time.Now().UTC()
	return &MfaEnrollment{
		identityID: identityID,
		enrollType: enrollType,
		name:       name,
		active:     true,
		verified:   false,
		enrolledAt: now,
		createdAt:  now,
		metadata:   metadata,
	}, nil
}

func (m *MfaEnrollment) ID() string            { return m.id }
func (m *MfaEnrollment) IdentityID() string    { return m.identityID }
func (m *MfaEnrollment) Type() string          { return m.enrollType }
func (m *MfaEnrollment) CredentialID() []byte  { return m.credentialID }
func (m *MfaEnrollment) Name() string          { return m.name }
func (m *MfaEnrollment) Active() bool          { return m.active }
func (m *MfaEnrollment) Verified() bool        { return m.verified }
func (m *MfaEnrollment) EnrolledAt() time.Time { return m.enrolledAt }
func (m *MfaEnrollment) LastUsedAt() *time.Time { return m.lastUsedAt }
func (m *MfaEnrollment) Metadata() map[string]string { return m.metadata }
func (m *MfaEnrollment) CreatedAt() time.Time  { return m.createdAt }

func (m *MfaEnrollment) SetID(id string)                { m.id = id }
func (m *MfaEnrollment) SetCredentialID(id []byte)      { m.credentialID = id }
func (m *MfaEnrollment) SetVerified(v bool)             { m.verified = v }
func (m *MfaEnrollment) SetLastUsedAt(t time.Time)      { m.lastUsedAt = &t }

func (m *MfaEnrollment) Revoke() {
	m.active = false
}

// ReconstructMfaEnrollment restores an MFA enrollment from persistence.
func ReconstructMfaEnrollment(id, identityID, enrollType string, credentialID []byte, name string, active, verified bool, enrolledAt time.Time, lastUsedAt *time.Time, metadata map[string]string, createdAt time.Time) *MfaEnrollment {
	return &MfaEnrollment{
		id:           id,
		identityID:   identityID,
		enrollType:   enrollType,
		credentialID: credentialID,
		name:         name,
		active:       active,
		verified:     verified,
		enrolledAt:   enrolledAt,
		lastUsedAt:   lastUsedAt,
		metadata:     metadata,
		createdAt:    createdAt,
	}
}
