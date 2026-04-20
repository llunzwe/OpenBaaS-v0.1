package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

// webhookSalt is loaded once from the WEBHOOK_SALT environment variable.
// In production, this must be set to a cryptographically random value of at least 32 bytes.
var webhookSalt []byte

func init() {
	salt := os.Getenv("WEBHOOK_SALT")
	if salt == "" {
		panic("WEBHOOK_SALT environment variable is required")
	}
	webhookSalt = []byte(salt)
}

// DeriveWebhookKey uses HMAC-SHA256 with a platform salt to derive a 32-byte key
// from a tenant-provided secret. This mitigates weak secrets by ensuring the effective
// key space is determined by the platform salt, not the tenant secret.
func DeriveWebhookKey(secret string) []byte {
	mac := hmac.New(sha256.New, webhookSalt)
	if _, err := mac.Write([]byte(secret)); err != nil {
		panic(fmt.Errorf("hmac.Write: %w", err))
	}
	return mac.Sum(nil)
}

// GenerateWebhookSecret generates a cryptographically random secret for webhook HMAC verification.
func GenerateWebhookSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto/rand.Read failed: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// GenerateWebhookID generates a unique webhook identifier using crypto/rand.
func GenerateWebhookID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto/rand.Read failed: %w", err)
	}
	return "wh-" + hex.EncodeToString(b), nil
}

// CanonicalHash computes a SHA-256 hash over a canonical string representation.
// Fields are concatenated in order with no separators (caller must ensure canonicalization).
func CanonicalHash(fields ...string) []byte {
	h := sha256.New()
	for _, f := range fields {
		if _, err := h.Write([]byte(f)); err != nil {
			panic(fmt.Errorf("sha256.Write: %w", err))
		}
	}
	return h.Sum(nil)
}

// CanonicalHashHex is the hex-encoded version of CanonicalHash.
func CanonicalHashHex(fields ...string) string {
	return hex.EncodeToString(CanonicalHash(fields...))
}

// BuildCanonicalPayload builds a canonical payload string for PostgreSQL hash chains.
// It follows the exact same logic as the database triggers:
// - NULL values become empty strings
// - Byte arrays are hex-encoded
// - All fields are concatenated with no delimiter
// Returns an error if an unsupported type is encountered.
func BuildCanonicalPayload(fields ...any) (string, error) {
	var b strings.Builder
	for _, f := range fields {
		switch v := f.(type) {
		case string:
			b.WriteString(v)
		case int, int32, int64:
			b.WriteString(fmt.Sprintf("%d", v))
		case bool:
			b.WriteString(fmt.Sprintf("%t", v))
		case []byte:
			b.WriteString(hex.EncodeToString(v))
		case nil:
			// write nothing
		default:
			return "", fmt.Errorf("unsupported type in canonical payload: %T", v)
		}
	}
	return b.String(), nil
}
