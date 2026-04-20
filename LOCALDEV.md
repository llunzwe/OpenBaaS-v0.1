# Sovereign BaaS Kernel — Local Development Guide

> **Purpose**: Run the entire Control Plane on your laptop without VPS, Kubernetes, or Hyperledger Fabric.

## Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| Go | 1.22+ | TIS, Network Factory, CLM, Bridge, API Gateway |
| Rust | 1.75+ | Policy Engine, Oracle Gateway |
| Python | 3.12+ | Compliance Engine |
| Docker + Compose | Latest | PostgreSQL, NATS, Redis, Vault, MinIO |
| buf | 1.32+ | Protobuf lint and generation |
| golang-migrate | 4.17+ | Database migrations |
| protoc | 3.21+ | Protobuf compiler |
| protoc-gen-go | Latest | Go protobuf plugin |
| protoc-gen-go-grpc | Latest | Go gRPC plugin |
| protoc-gen-tonic | Latest | Rust gRPC plugin |
| protoc-gen-prost | Latest | Rust protobuf plugin |
| Poetry | 2.3+ | Python dependency management |

## Quick Start

### 1. Start Local Infrastructure

```bash
make dev-up
```

This starts:
- **PostgreSQL** on `localhost:5432`
- **NATS JetStream** on `localhost:4222`
- **Redis** on `localhost:6379`
- **Vault** (dev mode) on `localhost:8200`
- **MinIO** on `localhost:9000`

### 2. Generate Protobuf Code

```bash
make proto-generate
```

### 3. Run Database Migrations

```bash
make migrate-all-up
```

Or per-service:
```bash
cd services/tis && make migrate-up
cd services/network-factory && make migrate-up
# ... etc
```

### 4. Build All Services

```bash
make build-all
```

Or build individually:
```bash
cd services/tis && make build
cd services/policy-engine && make build
```

### 5. Run Tests

```bash
make test-all
```

## Service Architecture

Each service is a **standalone module** with strict hexagonal architecture:

```
services/{service}/
├── cmd/{service}/main.go          # Entry point (Go)
│   OR src/main.rs                 # Entry point (Rust)
│   OR src/compliance/main.py      # Entry point (Python)
├── internal/
│   ├── domain/                    # Business logic (no external deps)
│   ├── application/               # Use case handlers
│   └── adapters/                  # PostgreSQL, gRPC, NATS, Vault
├── migrations/                    # Service-specific DB migrations
└── Makefile                       # Standalone build commands
```

## Communication Between Services

- **Synchronous**: gRPC via generated protobuf clients
- **Asynchronous**: NATS JetStream events
- **No direct imports** between service `internal/` packages

## Mock Bridge Strategy

Since Fabric is not available locally, services that need Data Plane access use a **mock Bridge adapter**:

```go
// Real adapter (production)
type BridgeFabricClient struct{}

// Mock adapter (local dev)
type MockFabricClient struct {
    Log []MockCall
}
```

The mock logs every call and returns deterministic responses so the full Control Plane can be developed and tested without Fabric.

## Environment Variables

Copy `.env.example` to `.env` and configure:

```bash
# Database
DATABASE_URL=postgres://dev:dev@localhost:5432/baas?sslmode=disable

# Messaging
NATS_URL=nats://localhost:4222

# Cache
REDIS_URL=redis://localhost:6379

# Secrets
VAULT_ADDR=http://localhost:8200
VAULT_TOKEN=dev-token

# Observability
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4317
LOG_LEVEL=debug
```

## Troubleshooting

### Port conflicts
If ports 5432, 4222, 6379, 8200, or 9000 are in use, modify `deployments/docker-compose/dev-infra.yaml`.

### buf not found
Ensure `$HOME/go/bin` is in your PATH:
```bash
export PATH="$PATH:$HOME/go/bin:$HOME/.cargo/bin"
```

### Database connection refused
Ensure PostgreSQL is running:
```bash
docker compose -f deployments/docker-compose/dev-infra.yaml ps
```

## Next Steps

1. Review the protobuf contracts in `api/`
2. Study the TIS implementation in `services/tis/`
3. Run `cd services/tis && make test` to verify your setup
