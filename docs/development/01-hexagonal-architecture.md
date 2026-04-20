# Hexagonal Architecture Pattern (Ports and Adapters)

> **Document Type:** Development Standard  
> **Audience:** AI Development Agents, Software Engineers, Architecture Review Board  
> **Applies To:** All Control Plane Services  
> **Document Version:** 2.0

---

## Table of Contents

1. [Overview](#1-overview)
2. [Why Hexagonal Architecture?](#2-why-hexagonal-architecture)
3. [The Five Layers](#3-the-five-layers)
4. [The Dependency Rule](#4-the-dependency-rule)
5. [Layer Specifications](#5-layer-specifications)
6. [Cross-Cutting Concerns](#6-cross-cutting-concerns)
7. [Testing Strategy](#7-testing-strategy)
8. [Language-Specific Implementation](#8-language-specific-implementation)
9. [Anti-Patterns](#9-anti-patterns)
10. [Cross-References](#10-cross-references)

---

## 1. Overview

Every module within the Control Plane is designed using **Hexagonal Architecture** (Ports and Adapters) to achieve three fundamental objectives:

1. **Testability** — The core business logic can be validated entirely with in-memory substitutes, without requiring a running database, message queue, or blockchain network
2. **Substitutability** — Infrastructure components can be replaced without rewriting domain logic. PostgreSQL can replace another relational store; Vault can replace a different HSM; NATS can replace Kafka
3. **Auditability** — The domain layer contains only business rules and state transitions, making it straightforward for security auditors to verify what the system does without wading through framework-specific code

---

## 2. Why Hexagonal Architecture?

| Concern | Without Hexagonal | With Hexagonal |
|---------|------------------|----------------|
| **Unit testing** | Requires database, message queue, Fabric network running | Pure domain logic; in-memory fakes |
| **Database migration** | Business logic scattered in SQL and ORM | Change only the adapter |
| **Protocol change** | Rewrite service APIs | Change only the gRPC/REST adapter |
| **Security audit** | Review framework code mixed with business logic | Review pure domain layer |
| **Technology substitution** | Rewrite large portions | Swap adapter implementation |

---

## 3. The Five Layers

| Layer | Responsibility | Visibility Rule |
|-------|---------------|-----------------|
| **Domain** | Business entities, value objects, domain events, and the invariants that govern them | Pure logic; no external dependencies; no awareness of databases, networks, or frameworks |
| **Ports** | Interfaces that define what the domain needs from the outside world | Declared in the domain layer; implemented by adapters |
| **Application** | Orchestrates domain objects to fulfill use cases; translates commands into domain events | May use domain objects and ports; no direct database or network calls |
| **Adapters** | Concrete implementations of ports using specific technologies (PostgreSQL, gRPC, Vault, NATS) | Depend on the domain; never imported by the domain |
| **Infrastructure** | Dependency injection, configuration loading, process startup, health endpoints | Wires adapters to ports; contains no business logic |

### Visual Representation

```
                    +---------------------------+
                    |    Infrastructure Layer   |
                    |  (wiring, DI, main, config) |
                    +---------------------------+
                                |
                    +---------------------------+
                    |     Adapter Layer         |
                    |  (PostgreSQL, gRPC, Vault, |
                    |   NATS, Harbor, etc.)      |
                    +---------------------------+
                                |
                    +---------------------------+
                    |     Port Layer            |
                    |  (interfaces defined by    |
                    |   the domain)              |
                    +---------------------------+
                                |
                    +---------------------------+
                    |    Application Layer      |
                    |  (handlers, orchestrators,|
                    |   workflows)               |
                    +---------------------------+
                                |
                    +---------------------------+
                    |     Domain Layer          |
                    |  (entities, value objects, |
                    |   events, invariants)      |
                    +---------------------------+
```

---

## 4. The Dependency Rule

**Dependencies flow inward only.**

```
Infrastructure → Adapters → Application → Domain
     ↑                                        |
     └────────────────────────────────────────┘
              (Ports provide the path back)
```

| Dependency Direction | Allowed? | Example |
|---------------------|----------|---------|
| Infrastructure → Adapters | Yes | Main function creates PostgreSQL adapter |
| Adapters → Application | No | Adapter depends on domain only |
| Application → Domain | Yes | Handler creates domain aggregates |
| Domain → Application | No | Domain knows nothing of handlers |
| Adapters → Domain | Yes | Adapter implements domain port |
| Domain → Adapters | **NO** | Domain never imports adapter code |
| Any layer → Infrastructure | Only top layer | Only `main` imports infrastructure |

---

## 5. Layer Specifications

### 5.1 Domain Layer

**What belongs:**
- Aggregate roots and entities
- Value objects (immutable, validated at construction)
- Domain events (immutable records of significant occurrences)
- Domain services (stateless operations that don't fit in an entity)
- Invariants (business rules enforced within aggregates)

**What does NOT belong:**
- Database imports
- HTTP/gRPC imports
- Framework-specific annotations
- Configuration reads
- Logging (except as pure data structures)

**Example (Go):**
```go
package domain

// Pure domain - no external imports
type Tenant struct {
    id        TenantID
    mspID     MSPIdentifier
    status    TenantStatus
    identities []Identity
}

func (t *Tenant) EnrollIdentity(enrollmentID string, role Role) (*Identity, error) {
    if t.status != StatusActive {
        return nil, ErrTenantNotActive
    }
    if !role.IsValid() {
        return nil, ErrInvalidRole
    }
    // ... domain logic only
}
```

**Example (Rust):**
```rust
mod domain {
    pub struct Tenant {
        id: TenantId,
        msp_id: MspIdentifier,
        status: TenantStatus,
    }

    impl Tenant {
        pub fn enroll_identity(&self, enrollment_id: &str, role: Role) 
            -> Result<Identity, DomainError> {
            if self.status != TenantStatus::Active {
                return Err(DomainError::TenantNotActive);
            }
            // ... domain logic only - no external dependencies
        }
    }
}
```

### 5.2 Ports Layer

**What belongs:**
- Repository interfaces (save, find, list)
- Service interfaces (sign, verify, scan)
- Client interfaces (send, receive, query)
- DTOs for port boundaries

**Defined in the domain package.** Implemented by adapters.

**Example (Go):**
```go
package domain

// Port defined in domain package
type TenantRepository interface {
    Save(ctx context.Context, tenant *Tenant) error
    FindByID(ctx context.Context, id TenantID) (*Tenant, error)
    FindByMSPID(ctx context.Context, mspID MSPIdentifier) (*Tenant, error)
}
```

**Example (Rust):**
```rust
#[async_trait]
pub trait TenantRepository: Send + Sync {
    async fn save(&self, tenant: &Tenant) -> Result<(), RepositoryError>;
    async fn find_by_id(&self, id: &TenantId) -> Result<Option<Tenant>, RepositoryError>;
    async fn find_by_msp_id(&self, msp_id: &MspIdentifier) -> Result<Option<Tenant>, RepositoryError>;
}
```

### 5.3 Application Layer

**What belongs:**
- Command handlers (one per use case)
- Query handlers (for read operations)
- Orchestrators (multi-step workflows)
- DTOs for API boundaries
- Input validation (syntactic only; business validation is in domain)

**What does NOT belong:**
- Raw SQL queries
- HTTP response construction
- Direct message queue calls
- Business rules (delegate to domain)

**Example (Go):**
```go
package application

import "domain"

type CreateTenantHandler struct {
    tenants    domain.TenantRepository  // Port, not implementation
    authority  domain.CryptographicAuthority
    audit      domain.AuditLogger
}

func (h *CreateTenantHandler) Handle(ctx context.Context, cmd CreateTenantCommand) (*TenantDTO, error) {
    // Syntactic validation
    if cmd.LegalEntityName == "" {
        return nil, ErrInvalidInput
    }
    
    // Delegate to domain
    tenant, err := domain.NewTenant(cmd.LegalEntityName, cmd.Tier)
    if err != nil {
        return nil, err
    }
    
    // Use ports (interfaces, not implementations)
    if err := h.tenants.Save(ctx, tenant); err != nil {
        return nil, err
    }
    
    h.audit.LogEvent(ctx, domain.TenantCreatedEvent{TenantID: tenant.ID()})
    
    return toDTO(tenant), nil
}
```

### 5.4 Adapter Layer

**What belongs:**
- Repository implementations (PostgreSQL, in-memory for tests)
- Client implementations (gRPC, HTTP, message queue)
- External service integrations (Vault, Harbor, Fabric SDK)
- Protocol translation (protobuf ↔ domain, SQL ↔ domain)

**Rules:**
- Import the domain package
- Never imported by the domain package
- Handle all infrastructure concerns (connection pooling, retries, timeouts)
- Translate between domain types and infrastructure types

**Example (Go):**
```go
package adapters

import (
    "database/sql"
    "domain"
)

type PostgreSQLTenantRepository struct {
    db *sql.DB
}

func NewPostgreSQLTenantRepository(db *sql.DB) *PostgreSQLTenantRepository {
    return &PostgreSQLTenantRepository{db: db}
}

// Implements domain.TenantRepository
func (r *PostgreSQLTenantRepository) Save(ctx context.Context, tenant *domain.Tenant) error {
    // SQL implementation details hidden from domain
    _, err := r.db.ExecContext(ctx,
        "INSERT INTO tis.tenants (id, msp_id, status) VALUES ($1, $2, $3)",
        tenant.ID(), tenant.MSPID(), tenant.Status(),
    )
    return err
}
```

### 5.5 Infrastructure Layer

**What belongs:**
- `main()` function or entry point
- Dependency injection wiring
- Configuration loading (environment variables, config files)
- Health check endpoints
- Metrics exposition (Prometheus)
- Signal handling (graceful shutdown)

**Example (Go):**
```go
package main

import (
    "adapters"
    "application"
    "domain"
    "database/sql"
    "log"
)

func main() {
    // Configuration
    cfg := loadConfig()
    
    // Infrastructure setup
    db, err := sql.Open("postgres", cfg.DatabaseURL)
    if err != nil {
        log.Fatal(err)
    }
    
    // Wire adapters to ports
    tenantRepo := adapters.NewPostgreSQLTenantRepository(db)
    cryptoAuth := adapters.NewVaultPKIAdapter(cfg.VaultAddr)
    auditLogger := adapters.NewPostgreSQLAuditLogger(db)
    
    // Wire application layer
    createTenantHandler := application.NewCreateTenantHandler(tenantRepo, cryptoAuth, auditLogger)
    
    // Wire infrastructure (gRPC server)
    server := NewGRPCServer(createTenantHandler /* ... */)
    server.Start(cfg.ListenAddr)
}
```

---

## 6. Cross-Cutting Concerns

### 6.1 Correlation ID Propagation
Every request carries a correlation ID (UUID v7) that is propagated through all layers:

```
[gRPC Request] → Correlation ID extracted from metadata
                        |
                        v
                [Application] Pass through context
                        |
                        v
                [Domain] Available in events
                        |
                        v
                [Adapters] Included in all:
                        - SQL queries (comment hint)
                        - NATS messages (header)
                        - gRPC calls (metadata)
                        - Audit logs (field)
```

### 6.2 Structured Logging
All layers emit structured JSON logs:

| Layer | What to Log | What NOT to Log |
|-------|-------------|-----------------|
| **Domain** | State transitions, invariant violations, domain events | Nothing (pure logic) |
| **Application** | Handler entry/exit, use case outcomes, timing | Secrets, full payloads |
| **Adapters** | Connection events, retries, translation errors | Private keys, passwords |
| **Infrastructure** | Startup, configuration, health, shutdown | — |

### 6.3 Error Handling

| Layer | Responsibility | Pattern |
|-------|---------------|---------|
| **Domain** | Define domain errors (business rule violations) | Custom error types |
| **Application** | Wrap domain errors; add context | `fmt.Errorf("enrolling identity: %w", err)` |
| **Adapters** | Translate infrastructure errors to domain errors | Map `sql.ErrNoRows` to `domain.ErrNotFound` |
| **Infrastructure** | Map errors to gRPC status codes | `domain.ErrNotFound` → `codes.NotFound` |

---

## 7. Testing Strategy

### 7.1 Testing Pyramid

| Test Type | Scope | Dependencies | Speed | Count |
|-----------|-------|-------------|-------|-------|
| **Unit Tests** | Domain logic, individual functions | None (pure logic) | Millions/second | Most |
| **Integration Tests** | Application layer with in-memory ports | In-memory repository fakes | Thousands/second | Many |
| **Adapter Tests** | Individual adapter implementations | Real database/messaging instances | Hundreds/second | Some |
| **Contract Tests** | gRPC/protobuf contracts between services | Generated test clients | Dozens/second | Few |
| **E2E Tests** | Full request through all layers | Complete system deployment | Minutes/scenario | Very few |

### 7.2 In-Memory Test Repository Pattern

```go
// test/fakes/in_memory_tenant_repository.go
package fakes

type InMemoryTenantRepository struct {
    tenants map[domain.TenantID]*domain.Tenant
}

func NewInMemoryTenantRepository() *InMemoryTenantRepository {
    return &InMemoryTenantRepository{tenants: make(map[domain.TenantID]*domain.Tenant)}
}

func (r *InMemoryTenantRepository) Save(_ context.Context, tenant *domain.Tenant) error {
    r.tenants[tenant.ID()] = tenant
    return nil
}

func (r *InMemoryTenantRepository) FindByID(_ context.Context, id domain.TenantID) (*domain.Tenant, error) {
    return r.tenants[id], nil
}

// Usage in tests:
func TestCreateTenant(t *testing.T) {
    repo := fakes.NewInMemoryTenantRepository()
    handler := application.NewCreateTenantHandler(repo /* ... */)
    // Test without any database running
}
```

### 7.3 Test Directory Structure

```
service/
├── domain/              # Domain tests (pure logic)
│   └── *_test.go
├── application/         # Application tests (with fakes)
│   └── *_test.go
├── adapters/
│   ├── postgresql/      # Adapter tests (with real DB)
│   │   └── *_test.go
│   └── grpc/            # Adapter tests (with test server)
│       └── *_test.go
├── test/
│   └── fakes/           # Shared test fakes
└── e2e/                 # End-to-end tests
    └── *_test.go
```

---

## 8. Language-Specific Implementation

### 8.1 Go Services (TIS, Network Factory, CLM, Bridge)

| Pattern | Implementation |
|---------|---------------|
| Interfaces | Go interfaces (implicit satisfaction) |
| Dependency injection | Manual wiring in `main()` or Wire code generation |
| Async operations | `context.Context` propagation |
| Error handling | Custom error types; `fmt.Errorf("%w")` wrapping |
| Testing | Standard `testing` package; table-driven tests |
| HTTP/gRPC | Standard library + generated protobuf code |

### 8.2 Rust Services (Policy Engine, Oracle Gateway)

| Pattern | Implementation |
|---------|---------------|
| Interfaces | Traits (`#[async_trait]`) |
| Dependency injection | Manual construction; Arc<dyn Trait> for shared state |
| Async operations | Tokio runtime; async/await |
| Error handling | `thiserror` crate; custom error enums |
| Testing | Standard test modules; `tokio::test` |
| HTTP/gRPC | Axum (HTTP), Tonic (gRPC) |

### 8.3 Python Service (Compliance Engine)

| Pattern | Implementation |
|---------|---------------|
| Interfaces | Protocol classes (PEP 544) or abstract base classes |
| Dependency injection | Manual wiring; dataclasses for config |
| Async operations | `asyncio`; `asyncpg` for PostgreSQL |
| Error handling | Custom exception hierarchy |
| Testing | `pytest`; fixtures for dependencies |
| HTTP/gRPC | FastAPI (HTTP), grpcio (gRPC) |

---

## 9. Migration Guide

### 9.1 Refactoring an Existing Service into Hexagonal Architecture

If a service was not originally built using hexagonal architecture, migrate incrementally:

1. **Identify domain logic** — Extract pure business rules from handlers and repositories into a `domain/` package
2. **Define ports** — Create interfaces for all external dependencies (database, message queue, external APIs)
3. **Move infrastructure code** — Relocate SQL queries, HTTP handlers, and gRPC servers to `adapters/`
4. **Introduce application layer** — Create command/query handlers that orchestrate domain objects through ports
5. **Wire dependencies** — Use constructor injection in `main.go` to wire adapters to ports
6. **Add tests** — Start with domain unit tests (no dependencies), then application integration tests with fakes

**Anti-Corruption Layer:** If integrating with a legacy non-hexagonal module, create an adapter that translates between the legacy module's API and your domain ports. Do not let legacy types leak into the domain.

## 10. Anti-Patterns

### 10.1 Forbidden Patterns

| Anti-Pattern | Problem | Solution |
|-------------|---------|----------|
| **Domain imports adapter** | Couples business logic to infrastructure | Domain defines ports; adapter imports domain |
| **SQL in application layer** | Business logic leaks into queries | SQL belongs in repository adapter only |
| **gRPC types in domain** | Domain coupled to protocol | Translate at adapter boundary |
| **Framework annotations in domain** | Domain coupled to framework | Keep domain pure |
| **Business logic in handlers** | Logic scattered; untestable | Delegate to domain aggregates |
| **Adapters calling adapters** | Hidden dependencies; circular references | Only application layer orchestrates |
| **Skipping application layer** | Infrastructure calls domain directly | Always go through application handlers |

### 9.2 Common Mistakes

```go
// WRONG: Domain imports adapter
package domain
import "adapters/postgresql"  // NEVER do this

// WRONG: Business logic in handler
func (h *Handler) Handle(cmd Command) {
    if cmd.Name == "" { /* validation OK */ }
    
    // Business logic should be in domain
    if cmd.Tier == "premium" && cmd.Peers > 10 {
        return error  // This is a business rule - belongs in domain
    }
}

// WRONG: gRPC types in domain
package domain
type Tenant struct {
    ID string
    // pb.TenantStatus - NEVER use protobuf types in domain
}

// CORRECT: Pure domain with ports
type Tenant struct {
    id     TenantID
    status TenantStatus  // domain-defined enum
}

// CORRECT: Translation in adapter
func toDomain(pbTenant *pb.Tenant) *domain.Tenant {
    return domain.NewTenant(
        domain.TenantID(pbTenant.Id),
        domain.TenantStatusFromString(pbTenant.Status),
    )
}
```

---

## 10. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Architecture foundation |
| Monorepo Structure | [02-monorepo-structure.md](02-monorepo-structure.md) | Directory layout and module boundaries |
| Inter-Plane Communication | [03-inter-plane-communication.md](03-inter-plane-communication.md) | How adapters communicate across planes |
| PostgreSQL Immutable Design | [04-postgresql-immutable-design.md](04-postgresql-immutable-design.md) | Hash-chained table implementation for adapters |
| Deployment Boundaries | [05-deployment-boundaries.md](05-deployment-boundaries.md) | How hexagonal layers map to containers |
