package framework

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	oraclev1 "github.com/sovereign-baas-kernel/gen/go/control/oracle/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// PayloadBuilder constructs standardized OraclePayload protobuf messages
// from ExternalRecords. All adapters use this builder to ensure consistent
// attestation, sequencing, and formatting before injection into the Data Plane.
type PayloadBuilder struct {
	// SourceID is the globally unique identifier for this adapter instance.
	SourceID string

	// SequenceGenerator provides monotonic sequence numbers.
	SequenceGenerator SequenceGenerator

	// SigningKey is the HMAC key used to sign payloads.
	SigningKey []byte
}

// SequenceGenerator provides monotonic sequence numbers per source-channel pair.
type SequenceGenerator interface {
	Next(sourceID, channelID string) (uint64, error)
}

// Build creates an OraclePayload from an ExternalRecord.
func (pb *PayloadBuilder) Build(record ExternalRecord, channelID string) (*oraclev1.OraclePayload, error) {
	seq, err := pb.SequenceGenerator.Next(pb.SourceID, channelID)
	if err != nil {
		return nil, fmt.Errorf("sequence generation failed: %w", err)
	}

	// Normalize payload into a canonical JSON representation
	normalized, err := pb.normalize(record.Payload)
	if err != nil {
		return nil, fmt.Errorf("payload normalization failed: %w", err)
	}

	// Compute attestation hash: SHA-256(source_id + sequence + timestamp + payload)
	ts := time.Now().UTC()
	hash := pb.computeHash(pb.SourceID, seq, ts, normalized)

	// Sign the hash with the adapter's HMAC key
	signature := pb.sign(hash)

	return &oraclev1.OraclePayload{
		SourceId:    pb.SourceID,
		Sequence:    int64(seq),
		PayloadType: record.RecordType,
		Payload:     normalized,
		Signature:   signature,
		Timestamp:   timestamppb.New(ts),
		CorrelationId: pb.correlationID(record),
	}, nil
}

// normalize ensures the payload is in canonical JSON form (sorted keys, compact encoding).
func (pb *PayloadBuilder) normalize(payload []byte) ([]byte, error) {
	var data interface{}
	if err := json.Unmarshal(payload, &data); err != nil {
		// If not valid JSON, wrap as a base64 string in a JSON object
		data = map[string]interface{}{
			"_raw_base64": payload,
		}
	}
	return json.Marshal(data)
}

// computeHash calculates the attestation hash for integrity verification.
func (pb *PayloadBuilder) computeHash(sourceID string, seq uint64, ts time.Time, payload []byte) []byte {
	h := sha256.New()
	h.Write([]byte(sourceID))
	h.Write([]byte(fmt.Sprintf("%d", seq)))
	h.Write([]byte(ts.Format(time.RFC3339Nano)))
	h.Write(payload)
	return h.Sum(nil)
}

// sign computes the HMAC-SHA256 signature of the hash.
func (pb *PayloadBuilder) sign(hash []byte) []byte {
	if len(pb.SigningKey) == 0 {
		return nil
	}
	mac := hmac.New(sha256.New, pb.SigningKey)
	mac.Write(hash)
	return mac.Sum(nil)
}

// correlationID generates a deterministic correlation ID from record metadata.
func (pb *PayloadBuilder) correlationID(record ExternalRecord) string {
	return fmt.Sprintf("%s-%s-%s-%d",
		pb.SourceID,
		record.RecordType,
		record.RecordID,
		time.Now().UnixNano(),
	)
}

// VerifySignature validates that a payload's signature was produced by this builder.
func (pb *PayloadBuilder) VerifySignature(payload *oraclev1.OraclePayload) error {
	if len(pb.SigningKey) == 0 || len(payload.Signature) == 0 {
		return nil // No signing configured
	}

	hash := pb.computeHash(payload.SourceId, uint64(payload.Sequence), payload.Timestamp.AsTime(), payload.Payload)
	expected := pb.sign(hash)

	if !hmac.Equal(payload.Signature, expected) {
		return fmt.Errorf("signature verification failed for source %s seq %d", payload.SourceId, payload.Sequence)
	}
	return nil
}

// HexHash returns a hex-encoded string of the payload attestation hash.
func (pb *PayloadBuilder) HexHash(payload *oraclev1.OraclePayload) string {
	hash := pb.computeHash(payload.SourceId, uint64(payload.Sequence), payload.Timestamp.AsTime(), payload.Payload)
	return hex.EncodeToString(hash)
}
