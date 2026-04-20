package archive

import (
	"testing"
)

func TestComputeChecksum(t *testing.T) {
	data := []byte("test data for checksum")
	sum := ComputeChecksum(data)
	if sum == "" {
		t.Fatal("expected non-empty checksum")
	}
	if len(sum) != 64 {
		t.Fatalf("expected 64-char hex checksum, got %d", len(sum))
	}
	if !VerifyChecksum(data, sum) {
		t.Fatal("checksum verification failed")
	}
	if VerifyChecksum([]byte("different data"), sum) {
		t.Fatal("checksum should not match different data")
	}
}
