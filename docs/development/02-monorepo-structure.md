# Monorepo Structure and Module Boundaries

> **Document Type:** Development Standard  
> **Audience:** AI Development Agents, DevOps Engineers, Build System Maintainers  
> **Document Version:** 2.0

---

## Table of Contents

1. [Repository Layout](#1-repository-layout)
2. [Module Dependency Rules](#2-module-dependency-rules)
3. [Build System](#3-build-system)
4. [Protobuf Contracts](#4-protobuf-contracts)
5. [Testing Strategy](#5-testing-strategy)
6. [CI/CD Pipeline](#6-cicd-pipeline)
7. [Development Workflow](#7-development-workflow)
8. [Cross-References](#8-cross-references)

---

## 1. Repository Layout

The codebase is organized as a single monorepo with strict module boundaries:

```
/sovereign-baas-kernel/
│
├── api/                          # Protobuf definitions — source of truth for all contracts
│   ├── control/                  # Control Plane service APIs
│   │   ├── tis/v1/
│   │   │   ├── service.proto
│   │   │   ├── tenant.proto
│   │   │   └── identity.proto
│   │   ├── factory/v1/
│   │   │   ├── service.proto
│   │   │   └── channel.proto
│   │   ├── clm/v1/
│   │   │   ├── service.proto
│   │   │   └── chaincode.proto
│   │   ├── policy/v1/
│   │   │   ├── service.proto
│   │   │   └── rule.proto
│   │   ├── oracle/v1/
│   │   │   ├── service.proto
│   │   │   └── source.proto
│   │   └── compliance/v1/
│   │       ├── service.proto
│   │       └── report.proto
│   ├── data/                     # Data Plane event streams (consumed by Control Plane)
│   │   └── fabric_events/v1/
│   │       ├── block.proto
│   │       └── transaction.proto
│   └── common/v1/
│       ├── context.proto         # RequestContext, CorrelationID
│       ├── errors.proto          # Standard error definitions
│       └── types.proto           # Shared value objects
│
├── cmd/                          # Executable entry points — one per service
│   ├── tis/
│   │   └── main.go               # Tenant Identity Service
│   ├── network-factory/
│   │   └── main.go               # Network Factory Service
│   ├── clm/
│   │   └── main.go               # Chaincode Lifecycle Manager
│   ├── policy-engine/
│   │   └── main.rs               # Policy & Governance Engine
│   ├── oracle-gateway/
│   │   └── main.rs               # Oracle Gateway
│   ├── compliance/
│   │   └── main.py               # Compliance & Reporting Engine
│   └── bridge/
│       └── main.go               # gRPC/mTLS Inter-Plane Bridge
│
├── internal/                     # PRIVATE implementation — never imported externally
│   ├── control/                  # All Control Plane domain logic
│   │   ├── tis/                  # TIS hexagonal layers
│   │   │   ├── domain/
│   │   │   ├── application/
│   │   │   └── adapters/
│   │   ├── factory/              # Network Factory layers
│   │   ├── clm/                  # Chaincode Lifecycle Manager layers
│   │   ├── policy/               # Policy Engine layers (Rust)
│   │   ├── oracle/               # Oracle Gateway layers (Rust)
│   │   ├── compliance/           # Compliance Engine layers (Python)
│   │   └── shared/               # Cross-cutting concerns for Control Plane only
│   │       ├── audit/            # Audit logging with hash chain verification
│   │       ├── crypto/           # Common cryptographic utilities (hash, sign)
│   │       └── events/           # Internal event bus definitions
│   ├── data/                     # Data Plane adapters
│   │   └── fabric/               # Go/Rust clients for Orderer, Peer, CA
│   └── pkg/                      # Libraries shared between Control and Data internals
│       ├── validators/           # Common input validation
│       └── transformers/         # Type transformation utilities
│
├── pkg/                          # PUBLIC libraries — may be imported by external tools
│   ├── msp/                      # Standard library for parsing/generating MSP tarballs
│   └── attestation/              # Utilities for verifying hash chains in reports
│
├── migrations/                   # PostgreSQL schema definitions, organized by service
│   ├── tis/
│   │   ├── 001_init.sql
│   │   └── 002_hash_chain.sql
│   ├── factory/
│   ├── clm/
│   ├── policy/
│   └── compliance/
│
├── proto/                        # Generated protobuf code (not hand-edited)
│   ├── go/
│   ├── rust/
│   └── python/
│
├── scripts/                      # Operational scripts
│   ├── hsm/                      # HSM ceremony scripts, bootstrapping, key rotation
│   ├── bootstrap/                # Initial platform setup
│   └── rotate/                   # Certificate rotation procedures
│
├── deployments/                  # Infrastructure as Code
│   ├── kubernetes/               # Helm charts
│   │   ├── tis/
│   │   ├── factory/
│   │   ├── clm/
│   │   ├── policy-engine/
│   │   ├── oracle-gateway/
│   │   ├── compliance/
│   │   ├── bridge/
│   │   └── fabric/               # Data Plane components
│   ├── terraform/                # Cloud infrastructure
│   └── docker-compose/           # Local development
│
├── docs/                         # Architecture Decision Records (ADRs), RFCs
│   ├── architecture/
│   ├── control-plane/
│   ├── data-plane/
│   └── development/
│
├── Makefile                      # Top-level build orchestration
├── buf.yaml                      # Protobuf lint and generation config
├── go.work                       # Go workspace definition
├── Cargo.toml                    # Rust workspace definition
└── pyproject.toml                # Python project configuration
```

---

## 2. Module Dependency Rules

These rules are enforced by build tooling and CI checks:

### 2.1 Enforced Rules

| # | Rule | Enforcement | Violation Consequence |
|---|------|-------------|----------------------|
| R1 | `internal/control/*` must not import from `internal/data/*` | Build-time import check + CI lint | Build failure |
| R2 | `cmd/*` may import from `internal/*` and `pkg/*` | Standard module visibility | None (natural) |
| R3 | `pkg/*` must be self-contained | Build-time import check | Build failure |
| R4 | `pkg/*` must not depend on `internal/*` | Build-time import check | Build failure |
| R5 | Protobuf definitions in `api/` are the source of truth | CI lint check (buf) | CI failure |
| R6 | Generated code in `proto/` must not be hand-edited | CI check | CI failure |
| R7 | Services communicate only via `api/` protobuf contracts | Code review + static analysis | PR rejection |
| R8 | `migrations/` must be immutable after merge | CI check | CI failure |
| R9 | Cross-service code belongs in `internal/control/shared/` | Code review | PR rejection |

### 2.2 Allowed Dependencies

```
cmd/tis/ ──────┐
cmd/factory/ ──┤
cmd/clm/ ──────┤──→ internal/control/* ──→ api/* ──→ proto/*
cmd/policy/ ───┤         ↓
cmd/oracle/ ───┤    internal/control/shared/
cmd/compliance/┤         ↑
cmd/bridge/ ───┘    internal/pkg/* ←── pkg/*

internal/data/* ──→ api/* ──→ proto/*
internal/data/* ──→ pkg/*
```

---

## 3. Build System

### 3.1 Build Configuration by Service

| Service | Language | Build Command | Container Base | Static Binary |
|---------|----------|--------------|----------------|---------------|
| TIS | Go 1.22+ | `go build ./cmd/tis` | `scratch` | `CGO_ENABLED=0` |
| Network Factory | Go 1.22+ | `go build ./cmd/network-factory` | `scratch` | `CGO_ENABLED=0` |
| CLM | Go 1.22+ | `go build ./cmd/clm` | `scratch` | `CGO_ENABLED=0` |
| Policy Engine | Rust 1.75+ | `cargo build --release --target x86_64-unknown-linux-musl` | `scratch` | MUSL static link |
| Oracle Gateway | Rust 1.75+ | `cargo build --release --target x86_64-unknown-linux-musl` | `scratch` | MUSL static link |
| Compliance Engine | Python 3.12+ | `poetry build` + Dockerfile | `python:3.12-slim-bookworm` | N/A (interpreter) |
| Bridge | Go 1.22+ | `go build ./cmd/bridge` | `scratch` | `CGO_ENABLED=0` |

### 3.2 Makefile Targets

```makefile
# Build all services
make build-all

# Build specific service
make build-tis
make build-policy-engine

# Run tests
make test              # All unit tests
make test-integration  # Integration tests (requires test DB)
make test-e2e          # End-to-end tests (requires full stack)

# Generate protobuf
make proto-generate    # Generate Go, Rust, Python from api/

# Database migrations
make migrate-up        # Apply all pending migrations
make migrate-down N=1  # Rollback N migrations
make migrate-status    # Show migration status

# Containers
make container-build   # Build all container images
make container-push    # Push to registry

# Local development
make dev-up            # docker-compose up (local dev stack)
make dev-down          # docker-compose down
make dev-logs          # Tail all service logs

# Lint and format
make lint              # Run all linters
make fmt               # Format all code
make vet               # Run security scanners
```

### 3.3 Protobuf Generation Pipeline

```
api/control/tis/v1/*.proto
        |
        v
    [buf generate]
        |
        +--→ proto/go/control/tis/v1/*.pb.go
        +--→ proto/rust/control/tis/v1/*.rs
        +--→ proto/python/control/tis/v1/*_pb2.py
```

**Configuration:** `buf.yaml` defines lint rules and generation plugins:
- Go: `protoc-gen-go` + `protoc-gen-go-grpc`
- Rust: `protoc-gen-tonic` + `protoc-gen-prost`
- Python: `grpcio-tools`

---

## 4. Protobuf Contracts

### 4.1 Service API Contracts

| Contract | Path | Purpose | Initiator | Responder |
|----------|------|---------|-----------|-----------|
| `tis/v1/service.proto` | `api/control/tis/v1/` | Tenant and identity management | Web Console, other CP services | TIS |
| `factory/v1/service.proto` | `api/control/factory/v1/` | Channel provisioning and updates | Tenant Admin, TIS events | Network Factory |
| `clm/v1/service.proto` | `api/control/clm/v1/` | Chaincode packaging and lifecycle | Tenant Developer, Security | CLM |
| `policy/v1/service.proto` | `api/control/policy/v1/` | Transaction pre-screen evaluation | API Gateway | Policy Engine |
| `oracle/v1/service.proto` | `api/control/oracle/v1/` | External data injection requests | External Systems, Chaincode | Oracle Gateway |
| `compliance/v1/service.proto` | `api/control/compliance/v1/` | Report generation and attestation | Regulator Portal, Tenant Admin | Compliance Engine |
| `bridge/v1/proxy.proto` | `api/control/bridge/v1/` | Fabric admin call forwarding | CP services | gRPC Bridge |

### 4.2 Common Message Patterns

Every service request includes a `RequestContext`:

```protobuf
// api/common/v1/context.proto

message RequestContext {
    string correlation_id = 1;       // UUID v7 for end-to-end tracing
    string spiffe_id = 2;            // Caller identity: spiffe://baas.zw/{ns}/{svc}
    google.protobuf.Timestamp timestamp = 3;
    string tenant_id = 4;            // Optional tenant scope
}

// Standardized error detail
message ErrorDetail {
    string code = 1;                 // Machine-readable error code
    string message = 2;              // Human-readable description
    string target = 3;               // Which field or resource
    map<string, string> metadata = 4; // Additional context
}
```

### 4.3 Naming Conventions

| Element | Convention | Example |
|---------|-----------|---------|
| Service name | PascalCase | `TenantIdentityService` |
| RPC method | PascalCase verb + noun | `CreateTenant`, `GetIdentity` |
| Message | PascalCase | `CreateTenantRequest`, `TenantRecord` |
| Field | snake_case | `msp_id`, `created_at` |
| Enum | PascalCase type + PascalCase value | `TenantStatus_ACTIVE` |
| Package | lowercase with version | `control.tis.v1` |

---

## 5. Testing Strategy

### 5.1 Test Organization

```
service/
├── domain/
│   ├── tenant.go
│   └── tenant_test.go              # Unit tests: pure logic
├── application/
│   ├── handler.go
│   └── handler_test.go             # Integration tests: with fakes
├── adapters/
│   ├── postgresql/
│   │   ├── repository.go
│   │   └── repository_test.go      # Adapter tests: with real DB
│   └── grpc/
│       ├── server.go
│       └── server_test.go          # Adapter tests: with test server
└── test/
    └── fakes/                      # Shared fakes
        ├── fake_tenant_repository.go
        └── fake_audit_logger.go
```

### 5.2 Test Database Setup

Integration and adapter tests use **testcontainers**:

```go
// Spin up PostgreSQL for tests
postgresC, err := postgres.Run(ctx, "postgres:16-alpine",
    postgres.WithDatabase("test"),
    postgres.WithUsername("test"),
    postgres.WithPassword("test"),
)
```

---

## 6. CI/CD Pipeline

### 6.1 Pipeline Stages

```
[Commit Push]
     |
     v
[Lint] ──→ go vet, golangci-lint, cargo clippy, ruff, buf lint
     |
     v
[Unit Tests] ──→ domain + application tests (fast, parallel)
     |
     v
[Build] ──→ compile all services + container images
     |
     v
[Integration Tests] ──→ adapter tests with testcontainers
     |
     v
[Contract Tests] ──→ protobuf compatibility (buf breaking)
     |
     v
[Security Scan] ──→ govulncheck, cargo audit, bandit, trivy
     |
     v
[Merge to Main]
     |
     v
[Build Release Containers] ──→ multi-arch (amd64, arm64)
     |
     v
[Deploy to Staging]
     |
     v
[E2E Tests]
     |
     v
[Deploy to Production] ──→ manual approval gate
```

### 6.2 Branch Strategy

| Branch | Purpose | Protection |
|--------|---------|------------|
| `main` | Production code | Require PR + 2 approvals + all checks pass |
| `release/*` | Release candidates | Require PR + QA sign-off |
| `feature/*` | Feature development | Require PR + 1 approval |
| `hotfix/*` | Emergency fixes | Require PR + 1 approval + post-merge review |

---

## 7. Development Workflow

### 7.1 Starting a New Service

1. Create directory under `internal/control/{service}/`
2. Define domain layer: aggregates, value objects, events
3. Define ports: repository and service interfaces
4. Implement application layer: handlers and orchestrators
5. Implement adapters: PostgreSQL, gRPC, external services
6. Create `cmd/{service}/main.go` entry point
7. Add protobuf definitions in `api/control/{service}/v1/`
8. Add database migrations in `migrations/{service}/`
9. Add Helm chart in `deployments/kubernetes/{service}/`
10. Add tests at all layers

### 7.2 Local Development Stack

```yaml
# docker-compose.dev.yaml
version: '3.8'
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: baas
      POSTGRES_USER: dev
      POSTGRES_PASSWORD: dev
    ports:
      - "5432:5432"

  nats:
    image: nats:2-alpine
    ports:
      - "4222:4222"
      - "8222:8222"
    command: "-js"

  vault:
    image: hashicorp/vault:1.15
    cap_add:
      - IPC_LOCK
    environment:
      VAULT_DEV_ROOT_TOKEN_ID: dev-token
    ports:
      - "8200:8200"

  # Services mounted from source for hot reload
  tis:
    build:
      context: .
      dockerfile: ./cmd/tis/Dockerfile.dev
    volumes:
      - ./internal/control/tis:/app/internal/control/tis
    depends_on:
      - postgres
      - nats
      - vault
```

### 7.3 Adding a New Protobuf Contract

1. Define `.proto` file in `api/control/{service}/v1/`
2. Run `make proto-generate`
3. Commit generated code in `proto/`
4. Implement gRPC server adapter in service
5. Add contract tests

### 7.4 Versioning Strategy

**Protobuf Schema Versioning:**
- Use `buf` with `breaking` change detection in CI
- Maintain `v1` until a breaking change requires `v2`
- Breaking changes include: removing fields, changing field types, renaming services
- Additive changes (new fields, new methods) are backward-compatible and do not require version bumps

**Database Migration Versioning:**
- Follow the **expand-contract pattern** for backward-compatible changes
- **Expand:** Add new columns/tables without removing old ones
- **Migrate:** Dual-write to old and new schema during deployment
- **Contract:** Remove old columns/tables in a subsequent release after all services migrate
- Migrations in `migrations/` are immutable after merge to `main`

---

## 8. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Hexagonal Architecture | [01-hexagonal-architecture.md](01-hexagonal-architecture.md) | Architecture pattern applied in this structure |
| Inter-Plane Communication | [03-inter-plane-communication.md](03-inter-plane-communication.md) | How services communicate via protobuf |
| PostgreSQL Immutable Design | [04-postgresql-immutable-design.md](04-postgresql-immutable-design.md) | Database schema standards |
| Deployment Boundaries | [05-deployment-boundaries.md](05-deployment-boundaries.md) | How monorepo maps to Kubernetes |
