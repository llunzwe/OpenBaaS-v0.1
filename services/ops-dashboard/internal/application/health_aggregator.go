// Package application provides use-case handlers for the Operations Dashboard.
package application

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/sovereign-baas-kernel/services/ops-dashboard/internal/domain"
)

// MetricsClient queries Prometheus for service metrics.
type MetricsClient interface {
	QueryUp(ctx context.Context, job string) (bool, int64, error)
	QueryBlockHeight(ctx context.Context, channel string) (uint64, error)
}

// StatusRepository queries PostgreSQL for tenant and certificate status.
type StatusRepository interface {
	GetTenantStatuses(ctx context.Context) ([]domain.TenantStatus, error)
	GetCertificateWarnings(ctx context.Context) ([]domain.CertWarning, error)
}

// HealthAggregator computes overall platform health from multiple sources.
type HealthAggregator struct {
	metrics MetricsClient
	status  StatusRepository
	logger  *slog.Logger
}



// NewHealthAggregator creates a new aggregator.
func NewHealthAggregator(metrics MetricsClient, status StatusRepository, logger *slog.Logger) *HealthAggregator {
	return &HealthAggregator{metrics: metrics, status: status, logger: logger}
}

// Aggregate collects health data from all sources.
func (a *HealthAggregator) Aggregate(ctx context.Context) (*domain.DashboardData, error) {
	data := &domain.DashboardData{GeneratedAt: time.Now().UTC()}

	// Aggregate service health
	jobs := []string{"tis", "api-gateway", "bridge", "policy-engine", "oracle-gateway", "compliance"}
	for _, job := range jobs {
		up, latency, err := a.metrics.QueryUp(ctx, job)
		if err != nil {
			a.logger.Warn("metrics query failed", "job", job, "error", err)
		}
		data.PlatformHealth.Services = append(data.PlatformHealth.Services, domain.ServiceHealth{
			Name:      job,
			Healthy:   up,
			Status:    map[bool]string{true: "up", false: "down"}[up],
			LatencyMs: latency,
			LastCheck: time.Now().UTC(),
		})
	}

	data.PlatformHealth.Level = a.computeOverallHealth(data.PlatformHealth.Services)
	data.PlatformHealth.LastUpdated = time.Now().UTC()

	// Tenant statuses
	tenants, err := a.status.GetTenantStatuses(ctx)
	if err != nil {
		a.logger.Error("tenant status query failed", "error", err)
	} else {
		data.Tenants = tenants
	}

	// Action items
	data.Actions = a.generateActionItems(ctx, data)

	return data, nil
}

func (a *HealthAggregator) computeOverallHealth(services []domain.ServiceHealth) domain.HealthLevel {
	downCount := 0
	for _, s := range services {
		if !s.Healthy {
			downCount++
		}
	}
	switch {
	case downCount == 0:
		return domain.HealthGreen
	case downCount <= 2:
		return domain.HealthYellow
	default:
		return domain.HealthRed
	}
}

func (a *HealthAggregator) generateActionItems(ctx context.Context, data *domain.DashboardData) []domain.ActionItem {
	var items []domain.ActionItem

	// Service down actions
	for _, svc := range data.PlatformHealth.Services {
		if !svc.Healthy {
			items = append(items, domain.ActionItem{
				ID:       fmt.Sprintf("svc-down-%s", svc.Name),
				Severity: "critical",
				Category: "availability",
				Message:  fmt.Sprintf("Service %s is down", svc.Name),
			})
		}
	}

	// Certificate expiry actions
	certWarnings, err := a.status.GetCertificateWarnings(ctx)
	if err == nil {
		for _, cw := range certWarnings {
			if cw.DaysLeft < 7 {
				items = append(items, domain.ActionItem{
					ID:       fmt.Sprintf("cert-%s", cw.MSPID),
					Severity: "critical",
					Category: "certificate",
					Message:  fmt.Sprintf("Certificate for %s expires in %d days", cw.MSPID, cw.DaysLeft),
					DueBy:    &cw.ExpiryDate,
				})
			} else if cw.DaysLeft < 30 {
				items = append(items, domain.ActionItem{
					ID:       fmt.Sprintf("cert-%s", cw.MSPID),
					Severity: "warning",
					Category: "certificate",
					Message:  fmt.Sprintf("Certificate for %s expires in %d days", cw.MSPID, cw.DaysLeft),
					DueBy:    &cw.ExpiryDate,
				})
			}
		}
	}

	return items
}
