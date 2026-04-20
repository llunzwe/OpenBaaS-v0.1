# Policy & Governance Engine

> **Component:** Control Plane — Admission Controller  
> **Language:** Rust  
> **Critical Path:** **YES** — on the hot path of every transaction  
> **Architecture:** Hexagonal (Ports and Adapters)  
> **Document Version:** 2.0

---

## Table of Contents

1. [Purpose and Positioning](#1-purpose-and-positioning)
2. [Domain Model](#2-domain-model)
3. [Responsibilities](#3-responsibilities)
4. [Input Interfaces](#4-input-interfaces)
5. [Output Interfaces](#5-output-interfaces)
6. [Controls and Guarantees](#6-controls-and-guarantees)
7. [Data Managed](#7-data-managed)
8. [Key Processes](#8-key-processees)
9. [Hexagonal Architecture](#9-hexagonal-architecture)
10. [Policy Evaluation Pipeline](#10-policy-evaluation-pipeline)
11. [Operational Characteristics](#11-operational-characteristics)
12. [API Reference](#12-api-reference)
13. [Security Considerations](#13-security-considerations)
14. [Cross-References](#14-cross-references)

---

## 1. Purpose and Positioning

The Policy Engine is the **Admission Controller** for the entire platform. It evaluates every transaction proposal and administrative action against a declarative rule set **before** that action reaches the Data Plane. It enforces business rules that the blockchain itself cannot express natively.

**Why Rust?** The Policy Engine sits on the **hot path of every transaction**. It must sustain high throughput with predictable, low latency. Rust provides:
- **Zero-cost abstractions** — no runtime overhead
- **No garbage collection pauses** — deterministic latency
- **Memory safety** — no use-after-free or buffer overflows
- **Predictable performance** — LLVM optimizations, no JIT warmup

**Position in Architecture:** The Policy Engine receives every transaction envelope from the API Gateway before it is forwarded to the Data Plane. A `DENY` decision blocks the transaction entirely; an `ALLOW` decision permits forward processing.

---

## 2. Domain Model

### 2.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **PolicyRule** | A declarative statement governing a specific dimension of behavior. | Type (rate limit, value threshold, geographic, temporal, sanctions, payload size); priority; activation state |
| **PolicySet** | Collection of all active rules applicable to a tenant or channel. | Versioned and immutable; changes create new generations |
| **TransactionContext** | Normalized extraction of attributes from a transaction proposal. | Identity, channel, chaincode, function, payload metadata, network origin |
| **Decision** | Result of policy evaluation. | Allow/Deny verdict; rule reference; human-readable justification; correlation ID |

### 2.2 Policy Rule Types

| Rule Type | Description | Example |
|-----------|-------------|---------|
| **RateLimit** | Maximum transactions per time window | `max 100 tx/minute per identity` |
| **ValueThreshold** | Maximum value per transaction or cumulative | `max 10,000 ZWL per transaction` |
| **Geographic** | Restrict origins to specific countries/regions | `only from Zimbabwe, South Africa` |
| **Temporal** | Restrict to business hours | `Monday-Friday 08:00-17:00 CAT` |
| **Sanctions** | Block transactions involving sanctioned entities | `block if counterparty on RBZ/OFAC list` |
| **PayloadSize** | Maximum transaction payload | `max 1 MB per envelope` |
| **Counterparty** | Restrict transaction counterparties | `only within same tenant` |
| **Function** | Restrict chaincode function calls | `allow only 'transfer', 'balance'` |

### 2.3 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `RuleID` | Unique rule identifier | UUID v4; immutable |
| `PolicySetVersion` | Monotonic version counter | Increments on every rule change |
| `DecisionResult` | ALLOW or DENY | Binary; no partial allow |
| `ViolationCode` | Machine-readable denial reason | Format: `CATEGORY.SUBCATEGORY.CODE` |

### 2.4 Domain Events

| Event | Publisher | Subscribers | Payload |
|-------|-----------|-------------|---------|
| `PolicySetUpdated` | Policy Engine | API Gateway (cache invalidation) | Tenant ID, new policy set version |
| `TransactionDenied` | Policy Engine | Compliance Engine | Transaction context, violated rule, correlation ID |
| `SanctionsMatch` | Policy Engine | Compliance Officer, RBZ | Matching identifier, rule triggered |
| `EmergencyFreeze` | Policy Engine | All services | Freeze scope, reason, CISO authorization |

---

## 3. Responsibilities

- Evaluate transactions against tenant-specific policies: rate limits, value thresholds, business hours, geographic restrictions, and counterparty sanctions
- Enforce Attribute-Based Access Control (ABAC) using X.509 certificate attributes
- Manage transaction-level and administrative-level policy rules separately
- Provide real-time policy decisions with sub-millisecond latency to the API Gateway
- Maintain an immutable log of all policy decisions (allow/deny) for regulatory dispute resolution

---

## 4. Input Interfaces

| Input | Source | Description | Format |
|-------|--------|-------------|--------|
| **Transaction Envelope** | API Gateway | Signed Fabric transaction proposal awaiting policy evaluation | Fabric `common.Envelope` protobuf |
| **Administrative Action** | Control Plane Services | Channel configuration change, identity revocation, network provisioning | gRPC request with operation metadata |
| **Policy Update** | Tenant Admin / BaaS Governance | New rules, threshold modifications, exception grants | Rego or YAML rule definition |
| **Sanctions List Update** | External Regulatory Feed | RBZ, OFAC, or UN sanctioned entity identifiers | CSV/JSON feed; automated ingestion |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Policy Decision** | API Gateway | ALLOW / DENY with violation code and reason | Protobuf `EvaluateTransactionResponse` |
| **Policy Event Log** | Compliance Engine, PostgreSQL | Structured record of every evaluation | JSON + hash-chained row |
| **Alert** | Operations Team (PagerDuty/SMS) | Real-time notification of critical violations | PagerDuty event API |
| **Rule Update Acknowledgment** | Requesting Service | Confirmation that new policy is active | Protobuf with activation timestamp |

---

## 6. Controls and Guarantees

### 6.1 Default Deny
Any transaction not explicitly matching a permitted rule is **rejected**. There is no implicit allow. The absence of a matching rule results in DENY.

### 6.2 Tamper-Proof Rules
Active policies are stored in PostgreSQL with hash chains. Unauthorized modification triggers immediate alerts and policy engine self-lockdown.

### 6.3 Latency SLA
| Percentile | Target | Measurement |
|-----------|--------|-------------|
| P50 | < 1 ms | End-to-end evaluation |
| P99 | < 10 ms | End-to-end evaluation |
| P99.9 | < 50 ms | Including cache miss and DB read |

### 6.3.1 Scaling Strategy
The Policy Engine scales through several mechanisms:
1. **Sharding by Tenant ID** — Consistent hashing routes transactions to specific Policy Engine instances, reducing per-instance load
2. **Local caching with Redis Cluster** — Hot policy sets cached in Redis (sub-millisecond vs. 10ms DB); write-through cache invalidation via NATS
3. **PostgreSQL read replicas** — Policy lookups served from read replicas where eventual consistency is acceptable
4. **Circuit breaker pattern** — Prevents cascade failures if Policy Engine degrades; API Gateway returns `UNAVAILABLE` with retry-after header

### 6.4 Rule Isolation
Tenant A policies **cannot** reference Tenant B data or identities. Complete policy namespace isolation at the database and evaluation engine level.

### 6.5 Emergency Override
The BaaS Provider CISO can institute **global deny rules** without tenant consent:
- Freeze all transactions for a specific tenant
- Block all transactions above a value threshold across all tenants
- Require additional approval for specific chaincode functions
- Override expires automatically after 24 hours unless renewed

### 6.6 Deterministic Evaluation
The same `TransactionContext` evaluated against the same `PolicySet` must **always** produce the identical `Decision`. Rules must be pure functions with no side effects.

---

## 7. Data Managed

| Dataset | Schema | Retention | Access Pattern |
|---------|--------|-----------|----------------|
| **Active policy rule base** | `policy.rules` | Until rule deactivation | Hot cache; DB read on cache miss |
| **Policy sets** | `policy.policy_sets` | Permanent (versioned) | Read current version; historical for audit |
| **Transaction evaluation cache** | In-memory (Redis optional) | TTL 1 hour | High-throughput lookups |
| **Sanctions screening database** | `policy.sanctions` | Updated daily; queryable | Hash-based lookups |
| **Policy decision audit trail** | `policy.decisions` | 7 years (append-only) | Compliance queries; dispute resolution |
| **Exception grants** | `policy.exceptions` | Until expiration | Real-time checks during evaluation |

---

## 8. Key Processes

### 8.1 Transaction Screening

```
[API Gateway] → Transaction envelope
                    |
                    v
            [Policy Engine] Extract TransactionContext
                    (identity, channel, chaincode, function, payload, origin)
                    |
                    v
            [Cache] Check cached decision for (tx_hash, policy_version)
                    |
                    +-- Cache HIT --> Return cached decision
                    |
                    +-- Cache MISS
                            |
                            v
                    [Policy Engine] Load applicable PolicySet for tenant
                            |
                            v
                    [Policy Engine] Evaluate against rule stack
                            (ordered by priority: sanctions → geographic
                             → temporal → value → rate → counterparty
                             → payload → function)

> **Why sanctions first?** Sanctions screening provides the fastest rejection path for the highest-regulatory-priority checks. A sanctions match blocks the transaction immediately without evaluating lower-priority rules, minimizing latency for denied transactions and reducing computational load.
                            |
                            v
                    +-- Any rule DENY --> Return DENY with first violation
                    |
                    +-- All rules pass or no matching deny --> Return ALLOW
                            |
                            v
                    [Policy Engine] Persist decision to audit log
                            |
                            v
                    [Policy Engine] Cache decision (TTL 1 hour)
                            |
                            v
                    [API Gateway] Forward to Data Plane (ALLOW)
                            or block response (DENY)
```

**Time budget:** P99 < 10ms for complete evaluation pipeline.

### 8.2 Administrative Lock

```
[Control Plane Service] → Administrative action request
                                |
                                v
                        [Policy Engine] Classify action type
                                |
                                v
                        [Policy Engine] Load governance rules
                                (dual-approval requirements, role checks)
                                |
                                v
                        [Policy Engine] Evaluate authorization
                                |
                                +-- INSUFFICIENT --> Require additional signatures
                                |
                                +-- AUTHORIZED --> Return approval token
```

### 8.3 Sanctions Screening

```
[Transaction Context] → Extract counterparty identifiers
                            |
                            v
                    [Policy Engine] Normalize identifiers
                            (lowercase, trim whitespace, canonical format)
                            |
                            v
                    [Policy Engine] Hash identifier (SHA-256)
                            |
                            v
                    [Bloom Filter] Quick negative check
                            |
                            +-- Bloom negative --> Pass (not sanctioned)
                            |
                            +-- Bloom positive
                                    |
                                    v
                            [Database] Exact match verification
                                    |
                                    +-- Exact MATCH
                                            |
                                            v
                                    [Policy Engine] DENY transaction
                                    [Alert] Notify compliance team
                                    [Log] Record sanctions hit
                                    |
                                    +-- False positive
                                            |
                                            v
                                    [Policy Engine] Continue evaluation
```

### 8.4 Policy Propagation

```
[Policy Update] → New rule or modification
                        |
                        v
                [Policy Engine] Validate rule syntax (Rego parse)
                        |
                        v
                [Policy Engine] Validate semantic consistency
                        (no conflicts with existing rules)
                        |
                        v
                [PostgreSQL] Persist new policy set version
                        (hash-chained)
                        |
                        v
                [Policy Engine] Invalidate in-memory cache
                        |
                        v
                [NATS] Publish PolicySetUpdated event
                        |
                        v
                [API Gateway Sidecars] Receive invalidation
                        Refresh cached policy sets
                        |
                        v
                [Policy Engine] Verify acknowledgment from all sidecars
                        |
                        v
                [Requester] Return activation confirmation
```

---

## 9. Hexagonal Architecture

### 9.1 Layer Structure

| Layer | Components | Technology | Visibility |
|-------|-----------|------------|------------|
| **Domain** | `PolicySet` aggregate, `Rule`, `RuleVersion`, `TransactionEnvelope`, `Decision`, `PolicyEvaluator` | Pure Rust | No external dependencies |
| **Ports** | `PolicyRepository`, `DecisionLogger`, `SanctionsListProvider`, `AuditLogger` | Rust traits | Declared in domain |
| **Application** | `EvaluateTransactionHandler`, `RuleManagementHandler`, `AdministrativeScreeningHandler`, `ExceptionHandlingHandler` | Rust | Orchestrates domain |
| **Adapters** | PostgreSQL repository, In-memory cache, Rego/Regorus evaluator, gRPC server (Tonic) | PostgreSQL, Regorus, Tonic | Depends on domain |

### 9.2 Port Definitions (Rust)

```rust
/// Persists policy rules and their version history.
#[async_trait]
trait PolicyRepository: Send + Sync {
    async fn load_active_set(&self, tenant_id: &TenantID) -> Result<PolicySet, RepositoryError>;
    async fn save_rule(&self, tenant_id: &TenantID, rule: &PolicyRule) -> Result<(), RepositoryError>;
    async fn list_rule_versions(&self, tenant_id: &TenantID, rule_id: &RuleID) -> Result<Vec<PolicyRule>, RepositoryError>;
}

/// Records every evaluation result for compliance auditing.
#[async_trait]
trait DecisionLogger: Send + Sync {
    async fn log(&self, decision: &Decision, context: &TransactionContext) -> Result<(), LogError>;
    async fn query_by_correlation(&self, correlation_id: &str) -> Result<Vec<DecisionRecord>, LogError>;
}

/// Provides up-to-date sanctions and watchlist data.
#[async_trait]
trait SanctionsListProvider: Send + Sync {
    /// Privacy-preserving hashed lookup
    async fn check(&self, hashed_identifier: &[u8]) -> Result<bool, ProviderError>;
    async fn refresh(&self) -> Result<(), ProviderError>;
}

/// Core evaluation engine.
trait PolicyEvaluator {
    fn evaluate(&self, policy_set: &PolicySet, context: &TransactionContext) -> Decision;
}
```

### 9.3 Adapter Implementations

| Adapter | Port | Technology | Notes |
|---------|------|------------|-------|
| `PostgreSQLPolicyRepository` | `PolicyRepository` | PostgreSQL 16+ | Hash-chained; schema `policy`; high-partition tables for decisions |
| `InMemoryCacheAdapter` | Cache layer | DashMap (concurrent hash map) | Read-through cache; NATS-triggered invalidation |
| `RegorusEvaluator` | `PolicyEvaluator` | Regorus crate | Embedded Rego interpreter; zero external process calls |
| `BloomSanctionsProvider` | `SanctionsListProvider` | Bloom filter + PostgreSQL | Fast negative checks; DB verification on positives |
| `PolicyGRPCServer` | API exposure | Tonic (gRPC for Rust) | mTLS; optimized for sub-millisecond response |

---

## 10. Policy Evaluation Pipeline

```
Transaction Envelope
        |
        v
+------------------+
| Context Extraction |  ← Parse protobuf, extract identity/channel/chaincode/function/payload
+------------------+
        |
        v
+------------------+
|   Cache Lookup    |  ← Check (tx_hash, policy_version) in hot cache
+------------------+
        | Miss
        v
+------------------+
| PolicySet Load    |  ← Load current PolicySet for tenant (cached, invalidated on update)
+------------------+
        |
        v
+------------------+
| Rule Evaluation   |  ← Ordered by priority:
| Stack             |     1. Sanctions (fastest rejection)
|                   |     2. Geographic
|                   |     3. Temporal
|                   |     4. Value threshold
|                   |     5. Rate limit
|                   |     6. Counterparty
|                   |     7. Payload size
|                   |     8. Function whitelist
+------------------+
        |
        v
+------------------+
|  Early Exit       |  ← First DENY stops evaluation; return immediately
|  (if DENY)        |
+------------------+
        |
        v
+------------------+
| Decision Persist  |  ← Write to audit log (async, non-blocking)
+------------------+
        |
        v
+------------------+
|   Cache Store     |  ← Cache decision with 1-hour TTL
+------------------+
        |
        v
    Return Decision
```

---

## 11. Operational Characteristics

| Characteristic | Value | Rationale |
|---------------|-------|-----------|
| **Critical path** | Yes — every transaction | Must not be a bottleneck |
| **Latency requirement** | P99 < 10ms | Hot cache; embedded Rego engine |
| **Throughput target** | 10,000 evaluations/second | Single-node; horizontal scaling via API Gateway sidecars and tenant sharding |
| **Memory requirement** | Hot policy sets cached | Typical tenant: < 100 rules = ~1MB |
| **Rule isolation** | Complete namespace separation | Tenant A rules cannot reference Tenant B |
| **Determinism** | Same input → same output always | Rules are pure functions |
| **Audit retention** | 7 years | Regulatory requirement |
| **Language** | Rust 1.75+ | Zero GC pauses; predictable latency; memory safety |

### 11.1 Alternative Evaluation Technologies
While the current implementation uses the embedded **Regorus** crate (Rego), future roadmap includes:
- **WebAssembly (Wasm)** — Compile policies to Wasm for near-native speed if Rego latency becomes a bottleneck
- **eBPF** — Kernel-level policy enforcement for future high-throughput scenarios (research phase)

---

## 12. API Reference

```protobuf
// api/control/policy/v1/service.proto

service PolicyEngineService {
    // Transaction evaluation (hot path)
    rpc EvaluateTransaction(EvaluateTransactionRequest)
        returns (EvaluateTransactionResponse);

    // Rule management
    rpc CreateRule(CreateRuleRequest) returns (CreateRuleResponse);
    rpc UpdateRule(UpdateRuleRequest) returns (UpdateRuleResponse);
    rpc DeactivateRule(DeactivateRuleRequest) returns (DeactivateRuleResponse);
    rpc ListRules(ListRulesRequest) returns (ListRulesResponse);

    // Administrative screening
    rpc EvaluateAdministrativeAction(EvaluateAdministrativeActionRequest)
        returns (EvaluateAdministrativeActionResponse);

    // Exception management
    rpc GrantException(GrantExceptionRequest) returns (GrantExceptionResponse);
    rpc RevokeException(RevokeExceptionRequest) returns (RevokeExceptionResponse);

    // Emergency
    rpc EmergencyFreeze(EmergencyFreezeRequest) returns (EmergencyFreezeResponse);
    rpc LiftFreeze(LiftFreezeRequest) returns (LiftFreezeResponse);
}
```

---

## 13. Security Considerations

### 13.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Policy rule injection** | Tampering | Hash-chained tables; unauthorized modification triggers self-lockdown |
| **Sanctions list poisoning** | Tampering | Daily automated refresh from official sources; checksum verification |
| **Policy evaluation bypass** | Elevation of Privilege | Default-deny; no implicit allow; deterministic evaluation |
| **Denial of policy service** | Denial of Service | Circuit breaker; Redis caching; read replicas; HPA scaling |
| **Decision repudiation** | Repudiation | Every decision logged with correlation ID, rule reference, timestamp |

### 13.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Policy encryption keys | Vault Transit | 90 days |
| Sanctions feed API keys | Vault | 90 days |
| Redis cache auth | Kubernetes Secret + Vault | 90 days |

### 13.3 Audit Requirements (Regulatory Compliance)

- Every transaction evaluation logged: tx_hash, decision, rule_id, violation_code, latency_ms
- Every policy change logged: rule_id, previous version, new version, actor identity
- Every sanctions match logged: matching identifier, rule triggered, alert recipients
- Emergency freeze events logged with CISO authorization and automatic RBZ notification
- All events retained 7 years in `policy.decisions` (hash-chained; attested on System Channel)

## 14. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| TIS | [01-tenant-identity-service.md](01-tenant-identity-service.md) | Consumes IdentityEnrolled/Revoked for ABAC |
| Oracle Gateway | [05-oracle-gateway.md](05-oracle-gateway.md) | Oracle transactions bypass some policy checks |
| Compliance Engine | [06-compliance-reporting-engine.md](06-compliance-reporting-engine.md) | Receives all denial decisions |
| API Gateway | [07-api-gateway.md](07-api-gateway.md) | Primary caller; decision consumer; cache invalidation |
