// Package domain provides types for the Operations Dashboard.
//
// The Ops Dashboard is a single-pane view for Zimbabwean SRE teams.
// It displays platform health, tenant status, regulatory alerts, site status,
// and actionable items — all server-rendered HTML with no JavaScript framework.
//
// ISO/IEC 20000: Service management — operational visibility
package domain

import "time"

// HealthLevel represents the overall platform health.
type HealthLevel string

const (
	HealthGreen  HealthLevel = "green"
	HealthYellow HealthLevel = "yellow"
	HealthRed    HealthLevel = "red"
)

// PlatformHealth aggregates health across all services.
type PlatformHealth struct {
	Level       HealthLevel
	Services    []ServiceHealth
	LastUpdated time.Time
}

// ServiceHealth represents a single service's health status.
type ServiceHealth struct {
	Name        string
	Healthy     bool
	Status      string
	LatencyMs   int64
	LastCheck   time.Time
	Replicas    int
	ReadyReplicas int
}

// TenantStatus provides a summary view of tenant health.
type TenantStatus struct {
	TenantID     string
	LegalName    string
	Healthy      bool
	ChannelCount int
	CertDaysLeft int
	LastTxAt     *time.Time
}

// SiteStatus represents a physical deployment site's health.
type SiteStatus struct {
	ID            string
	Name          string
	Region        string
	Healthy       bool
	ActiveNodes   int
	TotalNodes    int
	NetworkLatencyMs int64
}

// ActionItem represents an explicit action the SRE team must take.
type ActionItem struct {
	ID       string
	Severity string   // critical, warning, info
	Category string   // certificate, sanctions, performance, availability
	Message  string
	DueBy    *time.Time
	URL      string   // deep link to relevant dashboard section
}

// DashboardData is the top-level data structure for rendering the dashboard.
type DashboardData struct {
	PlatformHealth PlatformHealth
	Tenants        []TenantStatus
	Alerts         []AlertSummary
	Sites          []SiteStatus
	Actions        []ActionItem
	GeneratedAt    time.Time
}

// AlertSummary is a lightweight alert representation for the dashboard.
type AlertSummary struct {
	ID       string
	Type     string
	Severity string
	Message  string
	TenantID string
	CreatedAt time.Time
}

// CertWarning represents a certificate expiry warning for the dashboard.
type CertWarning struct {
	MSPID      string
	DaysLeft   int
	ExpiryDate time.Time
}
