// Package domain provides aggregate roots and value objects for the Audit Portal.
//
// The Audit Portal serves regulatory auditors with read-only access
// to platform health, tenant activity, sanctions alerts, and certificate timelines.
// All data is derived from existing platform tables — no separate write path.
//
// ISO/IEC 27001: Segregation of duties — AUDITOR role is read-only
package domain

import "time"

// TenantOverview provides a high-level view of a single tenant for regulatory supervision.
type TenantOverview struct {
	TenantID           string
	LegalName          string
	Status             string    // active, suspended, onboarding
	TransactionVolume7d uint64
	TransactionVolume30d uint64
	ActiveChannels     int
	CertificateExpiry  time.Time
	DaysUntilCertExpiry int
	CreatedAt          time.Time
	LastActivityAt     time.Time
}

// SanctionsAlert represents a potential sanctions match detected by the Compliance Engine.
type SanctionsAlert struct {
	ID              string
	TenantID        string
	TransactionID   string
	MatchedIdentifier string
	SanctionsList   string
	ConfidenceScore float64  // 0.0–1.0
	Status          string   // open, under_review, dismissed, confirmed
	CreatedAt       time.Time
	ReviewedAt      *time.Time
	ReviewedBy      string
}

// CertificateTimeline tracks certificate expiry for all MSP identities.
type CertificateTimeline struct {
	MSPID          string
	IdentityID     string
	CertType       string   // admin, peer, orderer, client
	ExpiryDate     time.Time
	DaysRemaining  int
	AutoRenewal    bool
	LastRenewedAt  *time.Time
	Status         string   // healthy, warning, critical, expired
}

// DailyDigest aggregates platform activity for regulatory daily reporting.
type DailyDigest struct {
	DigestDate       time.Time
	TenantSummary    []TenantSummaryItem
	AlertSummary     AlertSummary
	CertSummary      CertSummary
	CheckpointHash   []byte
	GeneratedAt      time.Time
}

// TenantSummaryItem is a single tenant's daily aggregated data.
type TenantSummaryItem struct {
	TenantID           string
	LegalName          string
	TransactionCount   uint64
	TransactionVolume  uint64  // in ZWL cents
	ChannelCount       int
	WebhookCount       int
}

// AlertSummary aggregates sanctions and policy alerts.
type AlertSummary struct {
	NewSanctionsMatches   int
	OpenAlerts            int
	DismissedToday        int
	ConfirmedToday        int
	PolicyViolations      int
}

// CertSummary aggregates certificate health.
type CertSummary struct {
	TotalCertificates     int
	Expiring30Days        int
	Expiring7Days         int
	Expired               int
	AutoRenewalEnabled    int
	ManualRenewalRequired int
}

// AuditWebhookEvent types for push notifications.
const (
	EventTenantOnboarded   = "tenant_onboarded"
	EventPolicyViolation   = "policy_violation"
	EventLargeTransaction  = "large_transaction"
	EventSanctionsMatch    = "sanctions_match"
	EventCertExpiring      = "cert_expiring"
	EventMirrorLag         = "mirror_lag"
)
