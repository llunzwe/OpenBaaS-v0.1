package domain

import (
	"testing"
	"time"
)

func TestOraclePayload_ComputeHash(t *testing.T) {
	tests := []struct {
		name    string
		payload OraclePayload
		wantLen int
	}{
		{
			name:    "empty payload",
			payload: OraclePayload{ID: "1", Timestamp: time.Now()},
			wantLen: 64,
		},
		{
			name: "with metadata",
			payload: OraclePayload{
				ID:       "2",
				RawData:  []byte("data"),
				Metadata: map[string]string{"key": "value"},
				Timestamp: time.Now(),
			},
			wantLen: 64,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash := tt.payload.ComputeHash()
			if len(hash) != tt.wantLen {
				t.Errorf("hash length = %d, want %d", len(hash), tt.wantLen)
			}
		})
	}
}
