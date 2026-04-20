// Package application provides use-case handlers for the Audit Portal.
//
// All handlers are read-only. The Audit Portal has no write path to platform data.
// It queries existing PostgreSQL tables via RLS-policed views.
package application

import (
	"context"
	"fmt"
	"time"

	"github.com/sovereign-baas-kernel/services/audit-portal/internal/domain"
)

// TenantRepository provides read-only tenant data for regulatory oversight.
type TenantRepository interface {
	GetTenantOverviews(ctx context.Context) ([]domain.TenantOverview, error)
	GetTenantOverview(ctx context.Context, tenantID string) (*domain.TenantOverview, error)
}

// AlertRepository provides sanctions alert data.
type AlertRepository interface {
	GetOpenAlerts(ctx context.Context) ([]domain.SanctionsAlert, error)
	GetAlert(ctx context.Context, alertID string) (*domain.SanctionsAlert, error)
}

// CertRepository provides certificate timeline data.
type CertRepository interface {
	GetCertificateTimeline(ctx context.Context) ([]domain.CertificateTimeline, error)
}

// DigestRepository provides daily digest data.
type DigestRepository interface {
	GetLatestDigest(ctx context.Context) (*domain.DailyDigest, error)
	GetDigest(ctx context.Context, date time.Time) (*domain.DailyDigest, error)
}

// TenantOverviewHandler serves auditor tenant oversight queries.
type TenantOverviewHandler struct {
	tenants TenantRepository
	logger  interface{}
}

// NewTenantOverviewHandler creates a new handler.
func NewTenantOverviewHandler(tenants TenantRepository) *TenantOverviewHandler {
	return &TenantOverviewHandler{tenants: tenants}
}

// ListTenants returns all tenant overviews.
func (h *TenantOverviewHandler) ListTenants(ctx context.Context) ([]domain.TenantOverview, error) {
	return h.tenants.GetTenantOverviews(ctx)
}

// GetTenant returns a single tenant overview.
func (h *TenantOverviewHandler) GetTenant(ctx context.Context, tenantID string) (*domain.TenantOverview, error) {
	return h.tenants.GetTenantOverview(ctx, tenantID)
}

// SanctionsAlertHandler serves sanctions alert queries.
type SanctionsAlertHandler struct {
	alerts AlertRepository
}

// NewSanctionsAlertHandler creates a new handler.
func NewSanctionsAlertHandler(alerts AlertRepository) *SanctionsAlertHandler {
	return &SanctionsAlertHandler{alerts: alerts}
}

// ListAlerts returns all open sanctions alerts.
func (h *SanctionsAlertHandler) ListAlerts(ctx context.Context) ([]domain.SanctionsAlert, error) {
	return h.alerts.GetOpenAlerts(ctx)
}

// GetAlert returns a single alert.
func (h *SanctionsAlertHandler) GetAlert(ctx context.Context, alertID string) (*domain.SanctionsAlert, error) {
	return h.alerts.GetAlert(ctx, alertID)
}

// CertificateTimelineHandler serves certificate health queries.
type CertificateTimelineHandler struct {
	certs CertRepository
}

// NewCertificateTimelineHandler creates a new handler.
func NewCertificateTimelineHandler(certs CertRepository) *CertificateTimelineHandler {
	return &CertificateTimelineHandler{certs: certs}
}

// GetTimeline returns the full certificate timeline.
func (h *CertificateTimelineHandler) GetTimeline(ctx context.Context) ([]domain.CertificateTimeline, error) {
	return h.certs.GetCertificateTimeline(ctx)
}

// DigestHandler serves daily digest queries.
type DigestHandler struct {
	digests DigestRepository
}

// NewDigestHandler creates a new handler.
func NewDigestHandler(digests DigestRepository) *DigestHandler {
	return &DigestHandler{digests: digests}
}

// GetLatestDigest returns the most recent daily digest.
func (h *DigestHandler) GetLatestDigest(ctx context.Context) (*domain.DailyDigest, error) {
	return h.digests.GetLatestDigest(ctx)
}

// GetDigest returns a digest for a specific date.
func (h *DigestHandler) GetDigest(ctx context.Context, date time.Time) (*domain.DailyDigest, error) {
	return h.digests.GetDigest(ctx, date)
}

// GenerateDigest pre-computes a daily digest. Called by Kubernetes CronJob.
func GenerateDigest(
	ctx context.Context,
	tenants TenantRepository,
	alerts AlertRepository,
	certs CertRepository,
) (*domain.DailyDigest, error) {
	tenantList, err := tenants.GetTenantOverviews(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch tenants: %w", err)
	}

	alertList, err := alerts.GetOpenAlerts(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch alerts: %w", err)
	}

	certList, err := certs.GetCertificateTimeline(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch certs: %w", err)
	}

	now := time.Now().UTC()
	digest := &domain.DailyDigest{
		DigestDate:  now.Truncate(24 * time.Hour),
		GeneratedAt: now,
	}

	// Build tenant summary
	for _, t := range tenantList {
		digest.TenantSummary = append(digest.TenantSummary, domain.TenantSummaryItem{
			TenantID:   t.TenantID,
			LegalName:  t.LegalName,
			ChannelCount: t.ActiveChannels,
		})
	}

	// Build alert summary
	digest.AlertSummary.NewSanctionsMatches = len(alertList)
	for _, a := range alertList {
		if a.Status == "open" {
			digest.AlertSummary.OpenAlerts++
		}
	}

	// Build cert summary
	digest.CertSummary.TotalCertificates = len(certList)
	for _, c := range certList {
		switch c.Status {
		case "warning":
			digest.CertSummary.Expiring30Days++
		case "critical":
			digest.CertSummary.Expiring7Days++
		case "expired":
			digest.CertSummary.Expired++
		}
		if c.AutoRenewal {
			digest.CertSummary.AutoRenewalEnabled++
		} else {
			digest.CertSummary.ManualRenewalRequired++
		}
	}

	return digest, nil
}
