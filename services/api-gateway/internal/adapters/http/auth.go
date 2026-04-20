package http

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTValidator validates JWT tokens for the REST Gateway.
type JWTValidator interface {
	ValidateToken(ctx context.Context, tokenString string) (*JWTClaims, error)
}

// JWTClaims represents the expected claims in a tenant JWT.
type JWTClaims struct {
	TenantID string `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// HMACJWTValidator validates HMAC-Signed JWTs using a shared secret.
// In production, this should be replaced with JWKS-based validation (RSA/ECDSA).
type HMACJWTValidator struct {
	secret []byte
}

// NewHMACJWTValidator creates a new HMAC JWT validator.
func NewHMACJWTValidator(secret string) *HMACJWTValidator {
	return &HMACJWTValidator{secret: []byte(secret)}
}

// ValidateToken parses and validates a JWT string.
func (v *HMACJWTValidator) ValidateToken(_ context.Context, tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return v.secret, nil
	}, jwt.WithValidMethods([]string{"HS256", "HS384", "HS512"}))
	if err != nil {
		return nil, fmt.Errorf("jwt validation failed: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid jwt token")
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		return nil, fmt.Errorf("invalid jwt claims structure")
	}

	// Enforce expiry check explicitly
	if claims.ExpiresAt != nil && claims.ExpiresAt.Time.Before(time.Now().UTC()) {
		return nil, fmt.Errorf("jwt token expired")
	}

	return claims, nil
}

type jwtClaimsKey struct{}
