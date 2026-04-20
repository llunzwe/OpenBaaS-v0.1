# API Gateway

> **Component:** Control Plane — Tenant Entry Point  
> **Language:** Go  
> **Critical Path:** **YES** — every transaction flows through the Gateway  
> **Architecture:** Hexagonal (Ports and Adapters)  
> **Document Version:** 1.0

---

## Table of Contents

1. [Purpose and Positioning](#1-purpose-and-positioning)
2. [Domain Model](#2-domain-model)
3. [Responsibilities](#3-responsibilities)
4. [Input Interfaces](#4-input-interfaces)
5. [Output Interfaces](#5-output-interfaces)
6. [Controls and Guarantees](#6-controls-and-guarantees)
7. [Policy Engine Integration](#7-policy-engine-integration)
8. [Hexagonal Architecture](#8-hexagonal-architecture)
9. [Scaling Strategy](#9-scaling-strategy)
10. [Operational Characteristics](#10-operational-characteristics)
11. [API Reference](#11-api-reference)
12. [Security Considerations](#12-security-considerations)
13. [Cross-References](#13-cross-references)

---

## 1. Purpose and Positioning

The API Gateway is the **primary enforcement point** for all tenant-facing and external-consumer-facing traffic. Without it, the Policy Engine is a library, not a service. The Gateway is the **sole entry point** for all authenticated traffic into the BaaS platform.

**Position in Architecture:** The Gateway receives every transaction envelope, validates JWT/SPIFFE identity, forwards to the Policy Engine for evaluation, caches the `ALLOW/DENY` decision (to prevent re-evaluation on retries), and routes `ALLOW` transactions to the Data Plane via the Bridge. A `DENY` response is translated to gRPC `PermissionDenied` with the exact violation reason from the Policy Engine.

---

## 2. Domain Model

### 2.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **TenantRoute** | A binding between a tenant, a set of API paths, and backend services. | Hostname-based (`ecocash.baas.zw`), path prefix, rate limit bucket |
| **PolicyCacheEntry** | Cached result of a Policy Engine evaluation. | Key: `(tenant_id, tx_hash, policy_version)`; TTL: 1 hour; eviction on PolicySetUpdated |
| **ConnectionProfile** | Tenant-specific SDK configuration returned after authentication. | Endpoints, TLS certs, channel capabilities, MSP bundle reference |

### 2.2 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `GatewayRoute` | URL path + HTTP method + target service mapping | Unique per `(tenant, path, method)` |
| `RateLimitBucket` | Token-bucket parameters per tenant/endpoint | Burst: configurable; refill rate: configurable |
| `APIToken` | JWT or mTLS-bound access credential | ECDSA P-384 signed; max 24h validity |

---

## 3. Responsibilities

- **Authentication middleware**: JWT validation, SPIFFE ID extraction from mTLS client certificates
- **Request validation**: JSON Schema validation before Policy Engine submission
- **Policy caching**: Cache `ALLOW/DENY` decisions to prevent redundant Policy Engine evaluations on retries
- **Rate limiting**: Per-tenant, per-endpoint, per-identity throttling with token-bucket algorithm
- **Load balancing**: Cross-region routing (Rackzar ↔ TelOne) with health-aware selection
- **Protocol translation**: REST-to-gRPC for external consumers; gRPC-to-Fabric for Data Plane submission
- **DENY response translation**: Convert Policy Engine `DENY` verdicts to gRPC `PermissionDenied` with exact `ViolationCode` and human-readable justification
- **API versioning**: URL-based versioning (`/v1/`, `/v2/`) with graceful deprecation

### API Gateway Responsibilities (Extended)

- **WAF (Web Application Firewall) integration**: OWASP Top 10 protection at the edge
- **GraphQL federation** (optional future capability): Unified query layer across tenant channels
- **Request/response transformation**: Legacy SOAP/ISO 20022 to modern REST/gRPC translation
- **Connection profile distribution**: Secure delivery of Fabric SDK connection profiles to tenant developers

---

## 4. Input Interfaces

| Input | Source | Description | Validation |
|-------|--------|-------------|------------|
| **REST API Request** | Tenant Client / Mobile App | JSON payload with JWT or mTLS | JWT signature, expiry, tenant scope; schema validation |
| **gRPC API Request** | Tenant SDK | Protobuf envelope with SPIFFE identity | mTLS certificate validation, SPIFFE ID extraction |
| **WebSocket Subscription** | Tenant Dashboard | Real-time block events, notifications | Same as REST; subscription authorization per channel |
| **Admin Configuration** | BaaS Provider Ops | Route definitions, rate limits, WAF rules | Admin SPIFFE ID, change approval workflow |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Policy Evaluation Request** | Policy Engine | Transaction context for admission decision | gRPC `EvaluateTransactionRequest` |
| **Data Plane Submission** | Bridge | Endorsed transaction envelope for ordering | gRPC via Bridge |
| **Connection Profile** | Tenant SDK | Endpoint and credential package | Encrypted JSON (Fabric SDK compatible) |
| **Cache Invalidation** | Redis Cluster | Policy set version change notification | NATS `PolicySetUpdated` event |
| **Audit Log** | Compliance Engine | Every request with decision and latency | Structured JSON + hash-chained row |

---

## 6. Controls and Guarantees

### 6.1 Decision Caching
To prevent re-evaluation on retries and reduce Policy Engine load:
- Cache key: `SHA-256(tenant_id + tx_hash + policy_set_version)`
- TTL: 1 hour for `ALLOW`; 5 minutes for `DENY` (policies may change)
- Invalidation: On `PolicySetUpdated` event from NATS, evict all entries for affected tenant
- Hit rate target: > 80% for idempotent queries

### 6.2 Rate Limiting Tiers

| Tier | Scope | Burst | Refill Rate |
|------|-------|-------|-------------|
| **Platform** | All tenants combined | 100,000 req/s | 50,000 req/s |
| **Tenant** | Per MSP | 10,000 req/s | 5,000 req/s |
| **Identity** | Per enrollment ID | 1,000 req/s | 100 req/s |
| **Endpoint** | Per `(tenant, path, method)` | 500 req/s | 100 req/s |

### 6.3 Circuit Breaker
If Policy Engine degrades:
1. Open circuit after 50 consecutive errors or P99 > 100ms for > 30 seconds
2. Return `UNAVAILABLE` with retry-after header
3. Half-open after 30 seconds; probe with synthetic health check
4. Close circuit on successful probe

### 6.4 Request Timeout Budget

| Phase | Timeout | Retry Policy |
|-------|---------|--------------|
| JWT/SPIFFE validation | 50ms | None |
| JSON Schema validation | 20ms | None |
| Rate limit check | 10ms | None |
| Policy Engine evaluation | 100ms | 1 retry (idempotent) |
| Data Plane submission | 5s | 2 retries with backoff |

---

## 7. Policy Engine Integration

### 7.1 Gateway as Policy Enforcement Point

The Gateway is the **enforcement point** for Policy Engine decisions. The contract is:

```
[External Request]
       |
       v
[Gateway] → Extract SPIFFE ID / JWT claims
       |
       v
[Gateway] → Build TransactionContext
       |
       v
[Gateway] → Check cache for (tx_hash, policy_version)
       |      HIT → Return cached decision
       |      MISS → Forward to Policy Engine
       |
       v
[Policy Engine] → EvaluateTransaction(TransactionContext)
       |
       +-- ALLOW
       |       |
       |       v
       |   [Gateway] Cache decision (TTL 1h)
       |       |
       |       v
       |   [Gateway] Forward to Bridge → Data Plane
       |
       +-- DENY
               |
               v
           [Gateway] Cache decision (TTL 5m)
               |
               v
           [Gateway] Return gRPC PermissionDenied
               with ViolationCode and human-readable reason
```

### 7.2 Cache Warming on Policy Update

When `PolicySetUpdated` is received:
1. Evict all cache entries for the affected tenant
2. Optionally warm cache with synthetic "ping" evaluations for hot paths
3. Log cache invalidation metrics

---

## 8. Hexagonal Architecture

### 8.1 Layer Structure

| Layer | Components | Technology | Visibility |
|-------|-----------|------------|------------|
| **Domain** | `TenantRoute`, `PolicyCacheEntry`, `RateLimitBucket`, `APIToken` | Pure Go | No external dependencies |
| **Ports** | `PolicyEngineClient`, `CacheStore`, `RouteRepository`, `AuditLogger`, `BridgeClient` | Go interfaces | Declared in domain |
| **Application** | `RequestHandler`, `AuthenticationMiddleware`, `RateLimitMiddleware`, `CacheManager` | Go | Orchestrates domain |
| **Adapters** | gRPC Policy Engine client, Redis cache, PostgreSQL route repo, NATS listener, REST/gRPC server | Redis, PostgreSQL, NATS, gRPC | Depends on domain |

### 8.2 Port Definitions

```go
// PolicyEngineClient — forwards transactions for evaluation
type PolicyEngineClient interface {
    EvaluateTransaction(ctx context.Context, tx *TransactionContext) (*PolicyDecision, error)
}

// CacheStore — hot cache for policy decisions
type CacheStore interface {
    Get(ctx context.Context, key string) (*PolicyDecision, error)
    Set(ctx context.Context, key string, decision *PolicyDecision, ttl time.Duration) error
    InvalidateTenant(ctx context.Context, tenantID string) error
}

// RouteRepository — tenant route configuration
type RouteRepository interface {
    FindRoute(ctx context.Context, tenantID, path, method string) (*TenantRoute, error)
    SaveRoute(ctx context.Context, route *TenantRoute) error
}
```

---

## 9. Scaling Strategy

### 9.1 Horizontal Scaling

The Gateway is **stateless** and scales horizontally:
- Kubernetes HPA based on CPU (target: 70%) and request queue depth
- Minimum 3 replicas across zones; maximum 20 replicas
- Redis Cluster for shared policy decision cache

### 9.2 Redis Cluster Caching

- Hot policy decisions cached in Redis (sub-millisecond vs 10ms DB)
- Write-through cache invalidation via NATS `PolicySetUpdated` events
- Cache hit rate target: > 80% for transaction evaluation lookups

### 9.3 Read Replicas

PostgreSQL read replicas for route configuration and tenant metadata lookups:
- Eventual consistency acceptable (route changes are infrequent)
- Route config cached in-memory at Gateway startup with 5-minute refresh

---

## 10. Operational Characteristics

| Characteristic | Value | Rationale |
|---------------|-------|-----------|
| **Critical path** | Yes — all transactions | Must not be a bottleneck |
| **Availability target** | 99.99% | Entry point for all tenant traffic |
| **Latency SLA (auth)** | P99 < 50ms | JWT validation + SPIFFE extraction |
| **Latency SLA (end-to-end)** | P99 < 200ms | Including Policy Engine + Bridge |
| **Throughput target** | 50,000 req/s | Single replica; scales horizontally |
| **Cache hit rate** | > 80% | Reduces Policy Engine load |
| **Language** | Go 1.22+ | Efficient HTTP/2 and gRPC handling |

---

## 11. API Reference

### 11.1 REST Endpoints (External Consumers)

```
POST /v1/{tenant}/transactions/submit
Authorization: Bearer <JWT>
Content-Type: application/json
X-Request-ID: <correlation-id>

{
    "channel": "ecocash-channel",
    "chaincode": "payments",
    "function": "transfer",
    "args": ["accountA", "accountB", "1000"]
}
```

### 11.2 gRPC Service Definition

```protobuf
// api/control/gateway/v1/service.proto

service APIGatewayService {
    // Transaction submission
    rpc SubmitTransaction(SubmitTransactionRequest) returns (SubmitTransactionResponse);
    rpc QueryTransaction(QueryTransactionRequest) returns (QueryTransactionResponse);

    // Connection profile
    rpc GetConnectionProfile(GetConnectionProfileRequest) returns (GetConnectionProfileResponse);

    // Real-time events
    rpc SubscribeBlocks(SubscribeBlocksRequest) returns (stream SubscribeBlocksResponse);

    // Admin
    rpc RegisterRoute(RegisterRouteRequest) returns (RegisterRouteResponse);
    rpc UpdateRateLimit(UpdateRateLimitRequest) returns (UpdateRateLimitResponse);
}
```

---

## 12. Security Considerations

### 12.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Identity spoofing** | Spoofing | mTLS with ECDSA P-384; JWT signed with platform key; SPIFFE ID validation |
| **Policy cache poisoning** | Tampering | Cache keys include policy_version; invalidation on PolicySetUpdated |
| **Rate limit bypass** | Elevation of Privilege | Enforced in Gateway adapter, not client-side; distributed Redis counters |
| **DDoS / resource exhaustion** | Denial of Service | WAF + rate limiting + HPA auto-scaling + circuit breaker |
| **Credential leakage** | Information Disclosure | JWTs short-lived (24h); no sensitive data in URL paths |

### 12.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| JWT signing key | HashiCorp Vault | 90 days |
| Redis auth password | Kubernetes Secret + Vault | 90 days |
| TLS server certificate | cert-manager | Auto-renew 30 days before expiry |
| Tenant API keys | Vault KV v2 | On revocation or 365 days |

### 12.3 Audit Requirements

Every Gateway request logs:
- `correlation_id`, `spiffe_id`, `tenant_id`, `method`, `path`
- Policy decision (`ALLOW`/`DENY`), `violation_code` (if denied), `latency_ms`
- Cache hit/miss status
- Retention: 7 years in hash-chained PostgreSQL table (`gateway.audit_log`)

---

## 13. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| Policy Engine | [04-policy-governance-engine.md](04-policy-governance-engine.md) | Primary downstream service; decision consumer |
| Bridge | [../development/03-inter-plane-communication.md](../development/03-inter-plane-communication.md) | Data Plane submission path |
| Deployment Boundaries | [../development/05-deployment-boundaries.md](../development/05-deployment-boundaries.md) | Infrastructure topology and network policies |
| Disaster Recovery | [../development/06-disaster-recovery.md](../development/06-disaster-recovery.md) | DR procedures for Gateway layer |
