package application_test

import (
	"testing"
	"time"

	"github.com/sovereign-baas-kernel/services/tis/internal/application"
	"github.com/sovereign-baas-kernel/services/tis/internal/domain"
)

func TestCertificateLifecycleHandler_CheckExpiry(t *testing.T) {
	handler := application.NewCertificateLifecycleHandler()

	tests := []struct {
		name        string
		cert        *domain.Certificate
		wantDays    int
		wantGrace   bool
		wantErr     bool
		errContains string
	}{
		{
			name: "healthy cert far from expiry",
			cert: &domain.Certificate{
				SerialNumber: "123",
				PEM:          "pem",
				NotAfter:     time.Now().Add(120 * 24 * time.Hour),
				IdentityType: domain.IdentityTypeUser,
			},
			wantDays:  120,
			wantGrace: false,
			wantErr:   false,
		},
		{
			name: "cert within grace period",
			cert: &domain.Certificate{
				SerialNumber: "456",
				PEM:          "pem",
				NotAfter:     time.Now().Add(30 * 24 * time.Hour),
				IdentityType: domain.IdentityTypeUser,
			},
			wantDays:  30,
			wantGrace: true,
			wantErr:   false,
		},
		{
			name: "expired cert",
			cert: &domain.Certificate{
				SerialNumber: "789",
				PEM:          "pem",
				NotAfter:     time.Now().Add(-5 * 24 * time.Hour),
				IdentityType: domain.IdentityTypeService,
			},
			wantDays:  -5,
			wantGrace: true,
			wantErr:   false,
		},
		{
			name:        "nil cert",
			cert:        nil,
			wantErr:     true,
			errContains: "nil",
		},
		{
			name: "missing expiry",
			cert: &domain.Certificate{
				SerialNumber: "000",
				PEM:          "pem",
				IdentityType: domain.IdentityTypeUser,
			},
			wantErr:     true,
			errContains: "no expiry",
		},
		{
			name: "service cert short grace period",
			cert: &domain.Certificate{
				SerialNumber: "s1",
				PEM:          "pem",
				NotAfter:     time.Now().Add(10 * 24 * time.Hour),
				IdentityType: domain.IdentityTypeService,
			},
			wantDays:  10,
			wantGrace: true,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			days, grace, err := handler.CheckExpiry(tt.cert)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("expected error containing %q, got %v", tt.errContains, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			// Allow +/- 1 day due to timing
			if days < tt.wantDays-1 || days > tt.wantDays+1 {
				t.Errorf("expected days around %d, got %d", tt.wantDays, days)
			}
			if grace != tt.wantGrace {
				t.Errorf("expected grace=%v, got %v", tt.wantGrace, grace)
			}
		})
	}
}

func TestCertificateLifecycleHandler_ValidateGracePeriod(t *testing.T) {
	handler := application.NewCertificateLifecycleHandler()

	t.Run("within grace period", func(t *testing.T) {
		cert := &domain.Certificate{
			NotAfter:     time.Now().Add(30 * 24 * time.Hour),
			IdentityType: domain.IdentityTypeUser,
		}
		if err := handler.ValidateGracePeriod(cert); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("outside grace period", func(t *testing.T) {
		cert := &domain.Certificate{
			NotAfter:     time.Now().Add(120 * 24 * time.Hour),
			IdentityType: domain.IdentityTypeUser,
		}
		if err := handler.ValidateGracePeriod(cert); err == nil {
			t.Error("expected error for cert outside grace period")
		}
	})

	t.Run("nil cert", func(t *testing.T) {
		if err := handler.ValidateGracePeriod(nil); err == nil {
			t.Error("expected error for nil cert")
		}
	})
}

func TestCertificateLifecycleHandler_ShouldWarn(t *testing.T) {
	handler := application.NewCertificateLifecycleHandler()

	tests := []struct {
		name      string
		notAfter  time.Time
		wantWarn  bool
		wantLevel string
	}{
		{
			name:      "no warning",
			notAfter:  time.Now().Add(100 * 24 * time.Hour),
			wantWarn:  false,
			wantLevel: "",
		},
		{
			name:      "90 day warning",
			notAfter:  time.Now().Add(85 * 24 * time.Hour),
			wantWarn:  true,
			wantLevel: "info",
		},
		{
			name:      "60 day warning",
			notAfter:  time.Now().Add(55 * 24 * time.Hour),
			wantWarn:  true,
			wantLevel: "warning",
		},
		{
			name:      "30 day warning",
			notAfter:  time.Now().Add(25 * 24 * time.Hour),
			wantWarn:  true,
			wantLevel: "critical",
		},
		{
			name:      "expired",
			notAfter:  time.Now().Add(-1 * 24 * time.Hour),
			wantWarn:  true,
			wantLevel: "critical",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cert := &domain.Certificate{NotAfter: tt.notAfter}
			warn, level := handler.ShouldWarn(cert)
			if warn != tt.wantWarn {
				t.Errorf("expected warn=%v, got %v", tt.wantWarn, warn)
			}
			if level != tt.wantLevel {
				t.Errorf("expected level=%q, got %q", tt.wantLevel, level)
			}
		})
	}
}
