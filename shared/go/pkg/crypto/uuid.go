package crypto

import (
	"fmt"

	"github.com/google/uuid"
)

// NewUUIDv7 generates a time-ordered UUID v7 for correlation IDs.
func NewUUIDv7() (string, error) {
	u, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("generate uuid v7: %w", err)
	}
	return u.String(), nil
}

// MustUUIDv7 panics if UUID generation fails.
func MustUUIDv7() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id
}
