package application

import (
	"context"
	"testing"
	"time"

	"github.com/sovereign-baas-kernel/services/audit-portal/internal/domain"
)

// mockTenantRepository is a test double for TenantRepository.
type mockTenantRepository struct {
	overviews []domain.TenantOverview
	err       error
}

func (m *mockTenantRepository) GetTenantOverviews(ctx context.Context) ([]domain.TenantOverview, error) {
	return m.overviews, m.err
}

func (m *mockTenantRepository) GetTenantOverview(ctx context.Context, tenantID string) (*domain.TenantOverview, error) {
	for _, o := range m.overviews {
		if o.TenantID == tenantID {
			return &o, nil
		}
	}
	return nil, nil
}

// mockAlertRepository is a test double for AlertRepository.
type mockAlertRepository struct {
	alerts []domain.SanctionsAlert
	err    error
}

func (m *mockAlertRepository) GetOpenAlerts(ctx context.Context) ([]domain.SanctionsAlert, error) {
	return m.alerts, m.err
}

func (m *mockAlertRepository) GetAlert(ctx context.Context, alertID string) (*domain.SanctionsAlert, error) {
	for _, a := range m.alerts {
		if a.ID == alertID {
			return &a, nil
		}
	}
	return nil, nil
}

// mockCertRepository is a test double for CertRepository.
type mockCertRepository struct {
	timeline []domain.CertificateTimeline
	err      error
}

func (m *mockCertRepository) GetCertificateTimeline(ctx context.Context) ([]domain.CertificateTimeline, error) {
	return m.timeline, m.err
}

func TestTenantOverviewHandler_ListTenants(t *testing.T) {
	mock := &mockTenantRepository{
		overviews: []domain.TenantOverview{
			{TenantID: "t1", LegalName: "Bank A", Status: "active"},
			{TenantID: "t2", LegalName: "Bank B", Status: "suspended"},
		},
	}

	handler := NewTenantOverviewHandler(mock)
	ctx := context.Background()

	result, err := handler.ListTenants(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 tenants, got %d", len(result))
	}
	if result[0].LegalName != "Bank A" {
		t.Errorf("expected Bank A, got %s", result[0].LegalName)
	}
}

func TestTenantOverviewHandler_GetTenant(t *testing.T) {
	mock := &mockTenantRepository{
		overviews: []domain.TenantOverview{
			{TenantID: "t1", LegalName: "Bank A", Status: "active"},
		},
	}

	handler := NewTenantOverviewHandler(mock)
	ctx := context.Background()

	result, err := handler.GetTenant(ctx, "t1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected tenant, got nil")
	}
	if result.LegalName != "Bank A" {
		t.Errorf("expected Bank A, got %s", result.LegalName)
	}
}

func TestSanctionsAlertHandler_ListAlerts(t *testing.T) {
	mock := &mockAlertRepository{
		alerts: []domain.SanctionsAlert{
			{ID: "a1", TenantID: "t1", MatchedIdentifier: "ABC123", Status: "open"},
			{ID: "a2", TenantID: "t2", MatchedIdentifier: "DEF456", Status: "under_review"},
		},
	}

	handler := NewSanctionsAlertHandler(mock)
	ctx := context.Background()

	result, err := handler.ListAlerts(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 alerts, got %d", len(result))
	}
}

func TestCertificateTimelineHandler_GetTimeline(t *testing.T) {
	now := time.Now().UTC()
	mock := &mockCertRepository{
		timeline: []domain.CertificateTimeline{
			{MSPID: "Org1MSP", IdentityID: "i1", CertType: "admin", ExpiryDate: now.Add(30 * 24 * time.Hour), DaysRemaining: 30, Status: "warning"},
			{MSPID: "Org2MSP", IdentityID: "i2", CertType: "peer", ExpiryDate: now.Add(7 * 24 * time.Hour), DaysRemaining: 7, Status: "critical"},
		},
	}

	handler := NewCertificateTimelineHandler(mock)
	ctx := context.Background()

	result, err := handler.GetTimeline(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 timeline entries, got %d", len(result))
	}
}

func TestGenerateDigest(t *testing.T) {
	now := time.Now().UTC()
	tenants := &mockTenantRepository{
		overviews: []domain.TenantOverview{
			{TenantID: "t1", LegalName: "Bank A", ActiveChannels: 2},
		},
	}
	alerts := &mockAlertRepository{
		alerts: []domain.SanctionsAlert{
			{ID: "a1", Status: "open"},
			{ID: "a2", Status: "open"},
		},
	}
	certs := &mockCertRepository{
		timeline: []domain.CertificateTimeline{
			{MSPID: "Org1MSP", Status: "warning", AutoRenewal: true},
			{MSPID: "Org2MSP", Status: "critical", AutoRenewal: false},
			{MSPID: "Org3MSP", Status: "expired", AutoRenewal: false},
		},
	}

	ctx := context.Background()
	digest, err := GenerateDigest(ctx, tenants, alerts, certs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(digest.TenantSummary) != 1 {
		t.Fatalf("expected 1 tenant summary, got %d", len(digest.TenantSummary))
	}
	if digest.AlertSummary.NewSanctionsMatches != 2 {
		t.Errorf("expected 2 new sanctions matches, got %d", digest.AlertSummary.NewSanctionsMatches)
	}
	if digest.AlertSummary.OpenAlerts != 2 {
		t.Errorf("expected 2 open alerts, got %d", digest.AlertSummary.OpenAlerts)
	}
	if digest.CertSummary.TotalCertificates != 3 {
		t.Errorf("expected 3 total certificates, got %d", digest.CertSummary.TotalCertificates)
	}
	if digest.CertSummary.Expiring30Days != 1 {
		t.Errorf("expected 1 expiring in 30 days, got %d", digest.CertSummary.Expiring30Days)
	}
	if digest.CertSummary.Expiring7Days != 1 {
		t.Errorf("expected 1 expiring in 7 days, got %d", digest.CertSummary.Expiring7Days)
	}
	if digest.CertSummary.Expired != 1 {
		t.Errorf("expected 1 expired, got %d", digest.CertSummary.Expired)
	}
	if digest.CertSummary.AutoRenewalEnabled != 1 {
		t.Errorf("expected 1 auto-renewal enabled, got %d", digest.CertSummary.AutoRenewalEnabled)
	}
	if digest.CertSummary.ManualRenewalRequired != 2 {
		t.Errorf("expected 2 manual renewal required, got %d", digest.CertSummary.ManualRenewalRequired)
	}
}
