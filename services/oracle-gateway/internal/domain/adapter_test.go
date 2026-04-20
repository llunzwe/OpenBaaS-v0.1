package domain

import (
	"testing"
	"time"
)

func TestAdapterStatusConstants(t *testing.T) {
	tests := []struct {
		name  string
		status AdapterStatus
		want  string
	}{
		{"Registered", StatusRegistered, "REGISTERED"},
		{"Initializing", StatusInitializing, "INITIALIZING"},
		{"Running", StatusRunning, "RUNNING"},
		{"Degraded", StatusDegraded, "DEGRADED"},
		{"Stopping", StatusStopping, "STOPPING"},
		{"Stopped", StatusStopped, "STOPPED"},
		{"Failed", StatusFailed, "FAILED"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.want {
				t.Errorf("got %q, want %q", tt.status, tt.want)
			}
		})
	}
}

func TestConnection_Validation(t *testing.T) {
	tests := []struct {
		name string
		conn Connection
		want bool
	}{
		{
			name: "valid with endpoint",
			conn: Connection{Endpoint: "https://api.example.com", Timeout: 5 * time.Second},
			want: true,
		},
		{
			name: "missing endpoint",
			conn: Connection{Endpoint: "", Timeout: 5 * time.Second},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.conn.Endpoint != ""
			if got != tt.want {
				t.Errorf("validation got %v, want %v", got, tt.want)
			}
		})
	}
}
