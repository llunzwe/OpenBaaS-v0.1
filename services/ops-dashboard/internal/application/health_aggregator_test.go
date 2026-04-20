package application

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/sovereign-baas-kernel/services/ops-dashboard/internal/domain"
)

// mockMetricsClient is a test double for MetricsClient.
type mockMetricsClient struct {
	upMap        map[string]bool
	latencyMap   map[string]int64
	blockHeights map[string]uint64
}

func (m *mockMetricsClient) QueryUp(ctx context.Context, job string) (bool, int64, error) {
	return m.upMap[job], m.latencyMap[job], nil
}

func (m *mockMetricsClient) QueryBlockHeight(ctx context.Context, channel string) (uint64, error) {
	return m.blockHeights[channel], nil
}

// mockStatusRepository is a test double for StatusRepository.
type mockStatusRepository struct {
	statuses []domain.TenantStatus
	warnings []domain.CertWarning
	err      error
}

func (m *mockStatusRepository) GetTenantStatuses(ctx context.Context) ([]domain.TenantStatus, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.statuses, nil
}

func (m *mockStatusRepository) GetCertificateWarnings(ctx context.Context) ([]domain.CertWarning, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.warnings, nil
}

func TestHealthAggregator_Aggregate(t *testing.T) {
	metrics := &mockMetricsClient{
		upMap: map[string]bool{
			"tis":           true,
			"api-gateway":   true,
			"bridge":        true,
			"policy-engine": false,
			"oracle-gateway": true,
			"compliance":    true,
		},
		latencyMap: map[string]int64{
			"tis":           15,
			"api-gateway":   25,
			"bridge":        30,
			"policy-engine": 0,
			"oracle-gateway": 20,
			"compliance":    40,
		},
	}
	status := &mockStatusRepository{
		statuses: []domain.TenantStatus{
			{TenantID: "t1", LegalName: "Bank A", Healthy: true, ChannelCount: 2},
			{TenantID: "t2", LegalName: "Bank B", Healthy: false, ChannelCount: 1},
		},
		warnings: []domain.CertWarning{
			{MSPID: "Org1MSP", DaysLeft: 5, ExpiryDate: time.Now().UTC().Add(5 * 24 * time.Hour)},
			{MSPID: "Org2MSP", DaysLeft: 20, ExpiryDate: time.Now().UTC().Add(20 * 24 * time.Hour)},
		},
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	aggregator := NewHealthAggregator(metrics, status, logger)
	ctx := context.Background()

	data, err := aggregator.Aggregate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if data.PlatformHealth.Level != domain.HealthYellow {
		t.Errorf("expected health level yellow, got %s", data.PlatformHealth.Level)
	}

	if len(data.PlatformHealth.Services) != 6 {
		t.Fatalf("expected 6 services, got %d", len(data.PlatformHealth.Services))
	}

	downFound := false
	for _, svc := range data.PlatformHealth.Services {
		if svc.Name == "policy-engine" && !svc.Healthy {
			downFound = true
		}
	}
	if !downFound {
		t.Error("expected policy-engine to be reported as down")
	}

	if len(data.Tenants) != 2 {
		t.Fatalf("expected 2 tenants, got %d", len(data.Tenants))
	}

	if len(data.Actions) < 2 {
		t.Fatalf("expected at least 2 actions, got %d", len(data.Actions))
	}
}

func TestHealthAggregator_computeOverallHealth(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	aggregator := NewHealthAggregator(nil, nil, logger)

	tests := []struct {
		name     string
		services []domain.ServiceHealth
		expected domain.HealthLevel
	}{
		{
			name:     "all healthy",
			services: []domain.ServiceHealth{{Healthy: true}, {Healthy: true}, {Healthy: true}},
			expected: domain.HealthGreen,
		},
		{
			name:     "one down",
			services: []domain.ServiceHealth{{Healthy: true}, {Healthy: false}, {Healthy: true}},
			expected: domain.HealthYellow,
		},
		{
			name:     "two down",
			services: []domain.ServiceHealth{{Healthy: true}, {Healthy: false}, {Healthy: false}},
			expected: domain.HealthYellow,
		},
		{
			name:     "three down",
			services: []domain.ServiceHealth{{Healthy: false}, {Healthy: false}, {Healthy: false}, {Healthy: true}},
			expected: domain.HealthRed,
		},
		{
			name:     "all down",
			services: []domain.ServiceHealth{{Healthy: false}, {Healthy: false}},
			expected: domain.HealthRed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := aggregator.computeOverallHealth(tt.services)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestHealthAggregator_generateActionItems(t *testing.T) {
	metrics := &mockMetricsClient{
		upMap:      map[string]bool{"tis": false},
		latencyMap: map[string]int64{"tis": 0},
	}
	status := &mockStatusRepository{
		warnings: []domain.CertWarning{
			{MSPID: "Org1MSP", DaysLeft: 3, ExpiryDate: time.Now().UTC().Add(3 * 24 * time.Hour)},
			{MSPID: "Org2MSP", DaysLeft: 15, ExpiryDate: time.Now().UTC().Add(15 * 24 * time.Hour)},
			{MSPID: "Org3MSP", DaysLeft: 45, ExpiryDate: time.Now().UTC().Add(45 * 24 * time.Hour)},
		},
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	aggregator := NewHealthAggregator(metrics, status, logger)
	ctx := context.Background()

	data := &domain.DashboardData{
		PlatformHealth: domain.PlatformHealth{
			Services: []domain.ServiceHealth{
				{Name: "tis", Healthy: false},
				{Name: "api-gateway", Healthy: true},
			},
		},
	}

	actions := aggregator.generateActionItems(ctx, data)

	// Should have 1 service down + 2 cert warnings (< 7 and < 30)
	if len(actions) != 3 {
		t.Fatalf("expected 3 action items, got %d", len(actions))
	}

	criticalCount := 0
	warningCount := 0
	for _, a := range actions {
		if a.Severity == "critical" {
			criticalCount++
		}
		if a.Severity == "warning" {
			warningCount++
		}
	}

	if criticalCount != 2 {
		t.Errorf("expected 2 critical actions, got %d", criticalCount)
	}
	if warningCount != 1 {
		t.Errorf("expected 1 warning action, got %d", warningCount)
	}
}

func TestHealthAggregator_Aggregate_WithErrors(t *testing.T) {
	metrics := &mockMetricsClient{
		upMap:      map[string]bool{},
		latencyMap: map[string]int64{},
	}
	status := &mockStatusRepository{
		err: errors.New("database connection failed"),
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	aggregator := NewHealthAggregator(metrics, status, logger)
	ctx := context.Background()

	data, err := aggregator.Aggregate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should still return data even when tenant query fails
	if len(data.Tenants) != 0 {
		t.Errorf("expected 0 tenants on error, got %d", len(data.Tenants))
	}

	// Services should still be populated from metrics
	if len(data.PlatformHealth.Services) != 6 {
		t.Errorf("expected 6 services, got %d", len(data.PlatformHealth.Services))
	}
}
