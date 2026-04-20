package grpc

import (
	"context"
	"net"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// AuthUnaryInterceptor returns a unary interceptor that validates JWT tokens.
func AuthUnaryInterceptor(validator JWTValidator) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if validator == nil {
			return handler(ctx, req)
		}
		claims, err := extractAndValidateJWT(ctx, validator)
		if err != nil {
			return nil, err
		}
		ctx = context.WithValue(ctx, jwtClaimsKey{}, claims)
		return handler(ctx, req)
	}
}

// AuthStreamInterceptor returns a stream interceptor that validates JWT tokens.
func AuthStreamInterceptor(validator JWTValidator) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if validator == nil {
			return handler(srv, ss)
		}
		claims, err := extractAndValidateJWT(ss.Context(), validator)
		if err != nil {
			return err
		}
		ctx := context.WithValue(ss.Context(), jwtClaimsKey{}, claims)
		return handler(srv, &wrappedStream{ServerStream: ss, ctx: ctx})
	}
}

func extractAndValidateJWT(ctx context.Context, validator JWTValidator) (*JWTClaims, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}
	auth := md.Get("authorization")
	if len(auth) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing authorization header")
	}
	token := auth[0]
	if len(token) > 7 && strings.EqualFold(token[:7], "Bearer ") {
		token = token[7:]
	}
	claims, err := validator.ValidateToken(ctx, token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token: "+err.Error())
	}
	return claims, nil
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context { return w.ctx }

type jwtClaimsKey struct{}

// TenantScopeUnaryInterceptor returns a unary interceptor that enforces tenant scoping.
func TenantScopeUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		claims, ok := ctx.Value(jwtClaimsKey{}).(*JWTClaims)
		if !ok || claims == nil {
			return handler(ctx, req)
		}
		tenantID := extractTenantID(req)
		if tenantID != "" && tenantID != claims.TenantID {
			return nil, status.Error(codes.PermissionDenied, "tenant scope mismatch")
		}
		return handler(ctx, req)
	}
}

// TenantScopeStreamInterceptor returns a stream interceptor that enforces tenant scoping.
// For streaming RPCs, tenant validation is performed per-message in the handler.
func TenantScopeStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		return handler(srv, ss)
	}
}

func extractTenantID(req interface{}) string {
	type tenantGetter interface {
		GetTenantId() string
	}
	type contextGetter interface {
		GetContext() tenantGetter
	}
	if r, ok := req.(contextGetter); ok {
		if ctx := r.GetContext(); ctx != nil {
			return ctx.GetTenantId()
		}
	}
	return ""
}

// RateLimitUnaryInterceptor applies token-bucket rate limiting per tenant.
func RateLimitUnaryInterceptor(rate float64, burst int) grpc.UnaryServerInterceptor {
	rl := newGRPCRateLimiter(rate, burst)
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		key := extractRateLimitKey(ctx)
		if !rl.allow(key) {
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}
		return handler(ctx, req)
	}
}

// RateLimitStreamInterceptor applies token-bucket rate limiting per tenant.
func RateLimitStreamInterceptor(rate float64, burst int) grpc.StreamServerInterceptor {
	rl := newGRPCRateLimiter(rate, burst)
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		key := extractRateLimitKey(ss.Context())
		if !rl.allow(key) {
			return status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}
		return handler(srv, ss)
	}
}

func extractRateLimitKey(ctx context.Context) string {
	if claims, ok := ctx.Value(jwtClaimsKey{}).(*JWTClaims); ok && claims != nil && claims.TenantID != "" {
		return claims.TenantID
	}
	if p, ok := peer.FromContext(ctx); ok {
		host, _, err := net.SplitHostPort(p.Addr.String())
		if err == nil {
			return host
		}
		return p.Addr.String()
	}
	return "unknown"
}

type grpcRateLimiter struct {
	mu       sync.RWMutex
	limiters map[string]*grpcBucket
	rate     float64
	burst    int
}

type grpcBucket struct {
	tokens    float64
	lastCheck time.Time
}

func newGRPCRateLimiter(rate float64, burst int) *grpcRateLimiter {
	return &grpcRateLimiter{
		limiters: make(map[string]*grpcBucket),
		rate:     rate,
		burst:    burst,
	}
}

func (rl *grpcRateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, ok := rl.limiters[key]
	if !ok {
		b = &grpcBucket{tokens: float64(rl.burst), lastCheck: now}
		rl.limiters[key] = b
	}

	elapsed := now.Sub(b.lastCheck).Seconds()
	b.tokens += elapsed * rl.rate
	if b.tokens > float64(rl.burst) {
		b.tokens = float64(rl.burst)
	}
	b.lastCheck = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}
