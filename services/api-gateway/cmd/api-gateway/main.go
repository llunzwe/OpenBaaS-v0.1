package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcadapter "github.com/sovereign-baas-kernel/services/api-gateway/internal/adapters/grpc"
	httpadapter "github.com/sovereign-baas-kernel/services/api-gateway/internal/adapters/http"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/adapters/openapi"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/application"
	"github.com/sovereign-baas-kernel/services/api-gateway/internal/domain"
	"google.golang.org/grpc"
)

// stubGatewayClient satisfies application.GatewayClient with unimplemented errors.
// This is a temporary placeholder until the real Fabric Gateway client is wired.
// See ADR-010 for the full integration plan.
type stubGatewayClient struct{}

func (s *stubGatewayClient) SubmitTransaction(ctx context.Context, tx *domain.TransactionContext) (*application.TransactionResult, error) {
	return nil, fmt.Errorf("SubmitTransaction not yet implemented: Fabric Gateway client required")
}
func (s *stubGatewayClient) QueryTransaction(ctx context.Context, tx *domain.TransactionContext) (*application.QueryResult, error) {
	return nil, fmt.Errorf("QueryTransaction not yet implemented: Fabric Gateway client required")
}
func (s *stubGatewayClient) GetTransactionStatus(ctx context.Context, channelID, txID string) (*application.TransactionStatus, error) {
	return nil, fmt.Errorf("GetTransactionStatus not yet implemented: Fabric Gateway client required")
}
func (s *stubGatewayClient) GetChaincodeMetadata(ctx context.Context, channelID, chaincodeID string) (*domain.ChaincodeMetadata, error) {
	return nil, fmt.Errorf("GetChaincodeMetadata not yet implemented: Fabric Gateway client required")
}

// grpcJWTAdapter adapts the HTTP JWT validator to the gRPC JWTValidator interface.
type grpcJWTAdapter struct {
	validator httpadapter.JWTValidator
}

func (a *grpcJWTAdapter) ValidateToken(ctx context.Context, token string) (*grpcadapter.JWTClaims, error) {
	claims, err := a.validator.ValidateToken(ctx, token)
	if err != nil {
		return nil, err
	}
	return &grpcadapter.JWTClaims{
		TenantID: claims.TenantID,
		Role:     claims.Role,
	}, nil
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	jwtSecret := getEnv("JWT_SECRET", "")
	if jwtSecret == "" {
		if getEnv("APP_ENV", "") != "development" && getEnv("DEV_MODE", "") != "true" {
			log.Fatal("JWT_SECRET is required")
		}
		logger.Warn("JWT_SECRET not set; JWT validation will reject all tokens")
	}

	jwtValidator := httpadapter.NewHMACJWTValidator(jwtSecret)
	grpcJWTValidator := &grpcJWTAdapter{validator: jwtValidator}

	gatewayClient := &stubGatewayClient{}
	restServer, err := httpadapter.NewServer(logger, gatewayClient, httpadapter.WithJWTValidator(jwtValidator))
	if err != nil {
		logger.Error("failed to create REST server", "error", err)
		os.Exit(1)
	}

	httpAddr := getEnv("REST_GATEWAY_ADDR", ":8080")
	srv := &nethttp.Server{
		Addr:         httpAddr,
		Handler:      restServer.Router(),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start REST server
	go func() {
		logger.Info("REST Gateway starting", "addr", httpAddr)
		tlsCert := getEnv("TLS_CERT_FILE", "")
		tlsKey := getEnv("TLS_KEY_FILE", "")
		var err error
		if tlsCert != "" && tlsKey != "" {
			err = srv.ListenAndServeTLS(tlsCert, tlsKey)
		} else {
			logger.Warn("TLS not configured; serving plaintext HTTP")
			err = srv.ListenAndServe()
		}
		if err != nil && err != nethttp.ErrServerClosed {
			logger.Error("REST Gateway failed", "error", err)
			stop()
		}
	}()

	// Create gRPC server with interceptors
	grpcAddr := getEnv("GRPC_GATEWAY_ADDR", ":9090")
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcadapter.AuthUnaryInterceptor(grpcJWTValidator),
			grpcadapter.TenantScopeUnaryInterceptor(),
			grpcadapter.RateLimitUnaryInterceptor(100.0/60.0, 20),
		),
		grpc.ChainStreamInterceptor(
			grpcadapter.AuthStreamInterceptor(grpcJWTValidator),
			grpcadapter.TenantScopeStreamInterceptor(),
			grpcadapter.RateLimitStreamInterceptor(100.0/60.0, 20),
		),
	)

	// Wire stub downstream clients
	fabricClient := application.NewStubFabricClient()
	tenantClient := application.NewStubTenantClient()
	identityClient := application.NewStubIdentityClient(jwtSecret)

	gatewayHandler, err := application.NewGatewayHandler(fabricClient, tenantClient, identityClient, "v0.1.0")
	if err != nil {
		logger.Error("failed to create gateway handler", "error", err)
		os.Exit(1)
	}

	grpcSrv, err := grpcadapter.NewServer(openapi.NewGenerator(), nil, gatewayHandler, grpcJWTValidator)
	if err != nil {
		logger.Error("failed to create gRPC server", "error", err)
		os.Exit(1)
	}
	grpcSrv.Register(grpcServer)

	// Start gRPC server
	go func() {
		logger.Info("gRPC Gateway starting", "addr", grpcAddr)
		lis, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			logger.Error("gRPC listener failed", "error", err)
			stop()
			return
		}
		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("gRPC server failed", "error", err)
			stop()
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	logger.Info("shutting down API Gateway")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("REST shutdown failed", "error", err)
	}

	grpcServer.GracefulStop()

	logger.Info("API Gateway stopped gracefully")
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
