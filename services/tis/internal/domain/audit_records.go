package domain

import "time"

// IdentityLoginHistory represents a single login record.
type IdentityLoginHistory struct {
	ID               string
	IdentityID       string
	TenantID         string
	LoginAt          time.Time
	IPAddress        string
	UserAgent        string
	Success          bool
	FailureReason    string
	MfaTypeUsed      string
	MfaSuccess       bool
	SessionID        string
	GeographicRegion string
}

// TenantHistoryRecord represents a versioned tenant record for audit.
type TenantHistoryRecord struct {
	ID               string
	MspID            string
	LegalName        string
	Status           TenantStatus
	RootCert         string
	IntermediateCert string
	Tier             string
	AdminEmail       string
	Version          int32
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CreatedBy        string
	UpdatedBy        string
	PrevHash         string
	RowHash          string
}

// HashChainLink represents a single link in the hash chain for verification.
type HashChainLink struct {
	Version  int32
	RowHash  string
	PrevHash string
}
