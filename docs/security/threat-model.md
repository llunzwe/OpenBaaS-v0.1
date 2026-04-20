# Threat Model — Sovereign BaaS Kernel

> **Status:** Draft  
> **Scope:** Control Plane, Data Plane, Bridge Proxy, and external integrations  
> **Methodology:** STRIDE per component  

---

## 1. System Boundary Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              External Actors                                 │
│   ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│   │  Tenant  │  │  Auditor │  │ Oracle   │  │  Admin   │  │  Fabric  │   │
│   │   User   │  │  Portal  │  │ Systems  │  │  Console │  │  Admin   │   │
│   └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘   │
└────────┼─────────────┼─────────────┼─────────────┼─────────────┼───────────┘
         │             │             │             │             │
         ▼             ▼             ▼             ▼             ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Trust Boundary A                                   │
│                        Control Plane Perimeter                               │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                         API Gateway                                  │    │
│  │  (gRPC/REST, JWT validation, rate limiting, webhook management)      │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
│         │                         │                         │               │
│  ┌──────┴──────┐         ┌────────┴────────┐       ┌───────┴───────┐      │
│  │     TIS     │         │  Policy Engine  │       │ Network + CLM │      │
│  │  (SPIFFE)   │         │    (Rust/WASM)  │       │    (Go)       │      │
│  └─────────────┘         └─────────────────┘       └───────────────┘      │
│         │                         │                         │               │
│  ┌──────┴─────────────────────────┴─────────────────────────┴───────┐      │
│  │                     NATS JetStream (Events)                       │      │
│  └───────────────────────────────────────────────────────────────────┘      │
│         │                         │                         │               │
│  ┌──────┴──────┐         ┌────────┴────────┐       ┌───────┴───────┐      │
│  │   Oracle    │         │   Compliance    │       │     Vault     │      │
│  │   Gateway   │         │     Engine      │       │   (Secrets)   │      │
│  └─────────────┘         └─────────────────┘       └───────────────┘      │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼ mTLS + SPIFFE
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Trust Boundary B                                   │
│                         Bridge Proxy Perimeter                               │
│  ┌─────────────────────────────────────────────────────────────────────┐    │
│  │                         Bridge Proxy                                 │    │
│  │              (gRPC → Fabric SDK, checkpointing, metrics)             │    │
│  └─────────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼ mTLS / TLS
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Trust Boundary C                                   │
│                          Data Plane Perimeter                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌───────────────────┐  │
│  │   Orderer   │  │    Peer     │  │      CA     │  │  Off-Chain Mirror │  │
│  │   Cluster   │  │   Cluster   │  │             │  │                   │  │
│  └─────────────┘  └─────────────┘  └─────────────┘  └───────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Trust Boundaries

| Boundary | Description | Controls |
|----------|-------------|----------|
| **A — Control Plane Perimeter** | All Control Plane services, databases, messaging, and secret stores. | Network policies, JWT auth, SPIFFE identities, RBAC, rate limiting. |
| **B — Bridge Proxy Perimeter** | The Bridge proxy that translates Control Plane commands into Fabric transactions. | mTLS, SPIFFE verification, request signing, audit logging. |
| **C — Data Plane Perimeter** | Hyperledger Fabric nodes (orderers, peers, CA) and the off-chain mirror. | Fabric MSP / channel policies, TLS, node attestation. |

---

## 3. STRIDE-per-Component Table

### API Gateway

| Threat | Description | Mitigation | Status |
|--------|-------------|------------|--------|
| **Spoofing** | Fake JWT or stolen tokens used to impersonate tenants. | HMAC-SHA256 JWT validation; `JWT_SECRET` enforced; tenant claim scoping. | In Place |
| **Tampering** | Request payloads or webhook configurations modified in transit. | TLS 1.3; webhook payload signing via `WEBHOOK_SALT`. | In Place |
| **Repudiation** | Actions performed without traceable audit records. | All gateway requests logged with correlation IDs; NATS events emitted. | In Place |
| **Info Disclosure** | Sensitive tenant data exposed in error messages or logs. | Structured logging with PII redaction; generic error messages to clients. | Partial |
| **DoS** | High-volume requests overwhelm the gateway. | Rate limiting; circuit breakers; horizontal pod autoscaling (HPA). | In Place |
| **Elevation** | Empty tenant claim bypasses scoping checks. | Fixed: empty `TenantID` no longer treated as wildcard. | Remediated |

### TIS (Tenant Identity Service)

| Threat | Description | Mitigation | Status |
|--------|-------------|------------|--------|
| **Spoofing** | Rogue workloads present fake SPIFFE IDs. | `SPIFFE_ID_ALLOWLIST` enforced; mTLS with client cert verification. | In Place |
| **Tampering** | MSP config or enrollment records altered. | Immutable PostgreSQL design; signed audit events. | In Place |
| **Repudiation** | Unauthorized enrollment actions denied later. | All identity mutations logged with operator SPIFFE ID and timestamp. | In Place |
| **Info Disclosure** | Private keys or CSR material leaked. | Keys generated inside Vault; never persisted in application memory. | In Place |
| **DoS** | Mass enrollment requests exhaust CA resources. | Rate limiting per tenant; queue-based enrollment with NATS. | In Place |
| **Elevation** | Service account used to create cross-tenant identities. | Strict RBAC; row-level security in PostgreSQL per tenant. | In Place |

### Bridge Proxy

| Threat | Description | Mitigation | Status |
|--------|-------------|------------|--------|
| **Spoofing** | Fake Control Plane commands submitted to Bridge. | mTLS + SPIFFE identity verification on every gRPC call. | In Place |
| **Tampering** | Fabric transaction payloads modified before submission. | Request signing; checksum verification at Bridge and Fabric peer. | Partial |
| **Repudiation** | Transaction submission denied by operator. | All Bridge calls logged with request hash and response hash. | In Place |
| **Info Disclosure** | Fabric MSP credentials leaked from Bridge containers. | Secrets injected via Vault sidecar; read-only root filesystem. | In Place |
| **DoS** | Checkpoint or health endpoints flooded. | Separate HTTP checkpoint port with dedicated rate limits; HPA. | In Place |
| **Elevation** | Bridge container escape to host Fabric nodes. | Non-root execution; seccomp profiles; drop-all capabilities. | In Place |

### Oracle Gateway

| Threat | Description | Mitigation | Status |
|--------|-------------|------------|--------|
| **Spoofing** | Malicious oracle adapter impersonates a trusted bank or ERP. | Adapter registration requires admin approval; mTLS where supported. | Partial |
| **Tampering** | External responses modified before policy evaluation. | Response signing and timestamp validation; idempotency keys. | Open |
| **Repudiation** | Oracle source disputes data it provided. | Cryptographic receipts stored in immutable audit log. | Partial |
| **Info Disclosure** | PII from external systems leaked into blockchain events. | Data minimization rules in adapter pipeline; field-level encryption. | Open |
| **DoS** | External oracle endpoint becomes unavailable. | Circuit breakers; cached fallback values; adapter health checks. | In Place |
| **Elevation** | Compromised oracle adapter elevates to write blockchain state. | Policy Engine enforces read-only adapters by default. | In Place |

### Policy Engine

| Threat | Description | Mitigation | Status |
|--------|-------------|------------|--------|
| **Spoofing** | Fake policy bundles loaded from unauthorized source. | Bundles signed and verified via Sigstore / cosign before execution. | Partial |
| **Tampering** | WASM policy bytecode replaced with malicious logic. | Immutable artifact storage (MinIO/S3) with checksum verification. | Partial |
| **Repudiation** | Admin denies authoring a restrictive policy. | Git-ops workflow with signed commits; policy ADR trail. | In Place |
| **Info Disclosure** | Policy evaluation leaks cross-tenant data. | WASM sandboxing; no filesystem or network access from policies. | In Place |
| **DoS** | Deep recursion or heavy computation in WASM policy. | Gas metering and execution timeout; resource quotas. | In Place |
| **Elevation** | Policy bypasses normal authorization checks. | Policy Engine is advisory; Control Plane services retain final authz. | In Place |

---

## 4. Mitigations Already in Place

1. **Authentication**: JWT (HMAC-SHA256) for users; SPIFFE / mTLS for service identities.
2. **Authorization**: Tenant-scoped RBAC; row-level security in PostgreSQL; Fabric MSP channel policies.
3. **Encryption**: TLS 1.3 for all external and inter-service traffic; field-level encryption for PII.
4. **Audit**: Immutable audit log in PostgreSQL; NATS event stream for cross-service tracing.
5. **Secrets Management**: HashiCorp Vault with dynamic credentials; no hardcoded secrets in source.
6. **Infrastructure Security**: Non-root containers; read-only root filesystems; seccomp; network policies; PodSecurityAdmission.
7. **Resilience**: Rate limiting; circuit breakers; HPA; Patroni PostgreSQL HA; active-active Bridge replicas.

---

## 5. Open Risks

| Risk ID | Description | Impact | Planned Mitigation |
|---------|-------------|--------|-------------------|
| R-001 | Oracle adapter tampering and response integrity cannot be fully verified for all external partners. | High | Implement adapter response signing and onboard external partners to mTLS. |
| R-002 | PII leakage through oracle gateway adapters remains possible due to lack of automated schema scanning. | High | Introduce automated PII detection in adapter pipeline before event emission. |
| R-003 | Policy bundle provenance relies partially on manual verification; cosign integration is not yet enforced in CI. | Medium | Automate cosign verification in `make build-all` and admission controller. |
| R-004 | Bridge request signing is not yet implemented end-to-end; tampering at the transport boundary is theoretically possible. | Medium | Add request/response HMAC signatures between Control Plane and Bridge. |
| R-005 | API Gateway error messages may still leak internal paths in development mode (`DEV_MODE=true`). | Low | Standardize error sanitization across all adapters regardless of environment. |

---

## References

- ADR-010: Enterprise Remediation Implementation Plan (`docs/decisions/ADR-010-enterprise-remediation-implementation-plan.md`)
- ADR-011: Enterprise Code Quality Audit (`docs/decisions/ADR-011-enterprise-code-quality-audit.md`)
- `docs/architecture/01-two-plane-model.md`
