package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"time"
)

// OraclePayload is an immutable value object produced by an adapter.
type OraclePayload struct {
	ID              string
	AdapterID       string
	SourceSystem    string
	Timestamp       time.Time
	RawData         []byte
	AttestationHash string
	Metadata        map[string]string
}

// ComputeHash calculates a deterministic SHA-256 hash over all immutable fields.
func (p OraclePayload) ComputeHash() string {
	h := sha256.New()
	h.Write([]byte(p.ID))
	h.Write([]byte(p.AdapterID))
	h.Write([]byte(p.SourceSystem))
	h.Write([]byte(p.Timestamp.UTC().Format(time.RFC3339Nano)))
	h.Write(p.RawData)
	// Sort keys for deterministic ordering
	keys := make([]string, 0, len(p.Metadata))
	for k := range p.Metadata {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte(p.Metadata[k]))
	}
	return hex.EncodeToString(h.Sum(nil))
}
