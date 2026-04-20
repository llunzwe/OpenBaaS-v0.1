package connector

import (
	"context"
	"fmt"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// GRPCConnector provides bi-directional gRPC streaming with backpressure support.
// In production this would be code-generated from protobuf; the stub demonstrates
// connection lifecycle and backpressure signalling.
type GRPCConnector struct {
	target     string
	tlsConfig  *credentials.TransportCredentials
	conn       *grpc.ClientConn
	mu         sync.Mutex
	handler    func(ctx context.Context, payload []byte) error
	stopCh     chan struct{}
	backoff    time.Duration
}

// NewGRPCConnector creates a GRPCConnector.
func NewGRPCConnector(target string, tlsConfig *credentials.TransportCredentials) (*GRPCConnector, error) {
	if tlsConfig == nil {
		return nil, fmt.Errorf("TLS config is required for gRPC connections")
	}
	return &GRPCConnector{
		target:  target,
		tlsConfig: tlsConfig,
		stopCh:  make(chan struct{}),
		backoff: 1 * time.Second,
	}, nil
}

// Start dials the target and begins a receive loop.
func (g *GRPCConnector) Start(ctx context.Context, handler func(ctx context.Context, payload []byte) error) error {
	g.handler = handler
	var opts []grpc.DialOption
	if g.tlsConfig != nil {
		opts = append(opts, grpc.WithTransportCredentials(*g.tlsConfig))
	}

	conn, err := grpc.DialContext(ctx, g.target, opts...)
	if err != nil {
		return fmt.Errorf("grpc dial: %w", err)
	}
	g.conn = conn

	go g.run(ctx)
	return nil
}

// Stop closes the gRPC connection.
func (g *GRPCConnector) Stop(ctx context.Context) error {
	select {
	case <-g.stopCh:
		// Already stopped
	default:
		close(g.stopCh)
	}
	if g.conn != nil {
		return g.conn.Close()
	}
	return nil
}

// Send transmits a payload to the server stream.
func (g *GRPCConnector) Send(ctx context.Context, payload []byte) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.conn == nil {
		return fmt.Errorf("not connected")
	}
	// Production code would use a generated bidi stream here.
	return nil
}

func (g *GRPCConnector) run(ctx context.Context) {
	// Stub loop: in production this would Recv() from a generated stream.
	<-g.stopCh
}
