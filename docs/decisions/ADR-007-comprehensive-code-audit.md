# Comprehensive Code Audit Report — Sovereign BaaS Kernel

> **Document Type:** Security & Quality Audit  
> **Audience:** CISO, Senior Architects, SREs, AI Development Agents  
> **Classification:** Internal — Critical  
> **Version:** 1.0  
> **Last Updated:** 2026-04-19  
> **Auditor:** AI Code Review Agent  
> **Scope:** Full codebase (services, shared libraries, devtools, deployments, API definitions)

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Critical Severity Issues (Blockers)](#2-critical-severity-issues-blockers)
3. [High Severity Issues](#3-high-severity-issues)
4. [Medium Severity Issues](#4-medium-severity-issues)
5. [Low Severity / Code Quality Issues](#5-low-severity--code-quality-issues)
6. [Architecture & Design Anomalies](#6-architecture--design-anomalies)
7. [Incomplete Implementations (TODO/FIXME)](#7-incomplete-implementations-todofixme)
8. [Remediation Roadmap](#8-remediation-roadmap)
9. [Appendix: File-Level Findings Index](#9-appendix-file-level-findings-index)

---

## 1. Executive Summary

This audit examined **~4,200 lines of production code** across 8 services, 6 chaincode templates, shared libraries, Kubernetes manifests, and protobuf definitions. **10 Critical, 10 High, 10 Medium, and 10 Low-severity issues** were identified, along with **7 incomplete implementations** marked by TODO comments.

**Overall Assessment:** The codebase demonstrates solid architectural foundations (hexagonal architecture, Two-Plane separation, hash-chained PostgreSQL) but contains **multiple security blockers that must be resolved before any production deployment**. The most severe issues are in authentication/authorization stubs, cryptographic randomness, and TLS configuration.

| Severity | Count | Risk Summary |
|----------|-------|--------------|
| **Critical** | 10 | Authentication bypass, predictable secrets, plaintext transport, missing access control |
| **High** | 10 | Unimplemented core features, data integrity gaps, resource leaks, API inconsistencies |
| **Medium** | 10 | Error handling gaps, non-deterministic behavior, missing validations |
| **Low** | 10 | Code style, logging inconsistency, missing documentation |

---

## 2. Critical Severity Issues (Blockers)

### CRIT-SEC-001: Predictable Webhook Secret Generation (Cryptographic Failure)

**File:** `services/api-gateway/internal/application/rest_handler.go:230-236`

**Issue:** `GenerateWebhookSecret()` uses `time.Now().UnixNano()` modulo 256 to generate a 32-byte "secret." This is **not random** — timestamps are predictable and the modulo operation reduces entropy to 8 bits per byte.

```go
// VULNERABLE CODE:
for i := range b {
    b[i] = byte(time.Now().UnixNano() % 256)
}
```

**Impact:** Attackers can guess webhook HMAC secrets, forge webhook signatures, and inject fraudulent transaction notifications to tenants.

**Remediation:** Replace with `crypto/rand.Read(b)`.

---

### CRIT-SEC-002: REST Gateway Serves Plaintext HTTP (No TLS)

**File:** `services/api-gateway/cmd/api-gateway/main.go:41-46`

**Issue:** The API Gateway — the public-facing tenant entry point — uses `srv.ListenAndServe()` with no TLS configuration. The `REST_GATEWAY_ADDR` defaults to `:8080`.

**Impact:** All tenant transactions, credentials, and webhook secrets traverse the network unencrypted. Man-in-the-middle attacks are trivial.

**Remediation:** Require TLS 1.3 with ECDSA P-384 certificates. Use `srv.ListenAndServeTLS()` or terminate TLS at a reverse proxy with mTLS to the backend.

---

### CRIT-SEC-003: Authentication Middleware Is a Non-Validating Stub

**File:** `services/api-gateway/internal/adapters/http/server.go:281-299`

**Issue:** `authMiddleware` parses the `Authorization: Bearer <token>` header but **never validates the JWT signature, expiry, or tenant scope**. The token is extracted and discarded (`_ = parts[1]`).

```go
// In production, validate JWT signature, expiry, and tenant scope
_ = parts[1]
```

**Impact:** Any request with a syntactically valid Bearer header is treated as authenticated. Complete authentication bypass.

**Remediation:** Implement JWT validation with JWKS, signature verification, `exp`/`nbf` checks, and tenant scoping before Phase 2.

---

### CRIT-SEC-004: Chaincode Access Control Is Completely Disabled

**File:** `devtools/templates/*/chaincode.go` (all templates)

**Issue:** `checkAccess()` in every chaincode template is a stub that returns `nil` unconditionally, ignoring `allowedRoles`.

```go
func checkAccess(ctx contractapi.TransactionContextInterface, allowedRoles []string) error {
    _ = allowedRoles
    return nil
}
```

**Impact:** Any identity can invoke any chaincode function, including administrative operations like `AddCertification` or `TransitionStage`.

**Remediation:** Implement MSP attribute-based access control (ABAC) using `ctx.GetClientIdentity().GetAttributeValue("role")` before any template is deployed.

---

### CRIT-SEC-005: Hardcoded Development Credentials in Build Artifacts

**Files:**
- `Makefile:45` — `MIGRATE_DB_URL := postgres://dev:dev@localhost:5434/baas?sslmode=disable`
- `deployments/docker-compose/dev-infra.yaml:13-14` — `POSTGRES_USER: dev`, `POSTGRES_PASSWORD: dev`
- `services/tis/cmd/tis/main.go:25` — `databaseURL := getEnv("DATABASE_URL", "postgres://dev:dev@localhost:5434/baas?sslmode=disable")`

**Issue:** Default database passwords are hardcoded in source control. Even though these are "dev" credentials, they increase the risk of production misconfiguration (developers copy-pasting defaults).

**Impact:** If these defaults reach production, complete database compromise.

**Remediation:** Remove all defaults containing passwords. Require explicit environment variables. Use Vault or Kubernetes Secrets exclusively.

---

### CRIT-SEC-006: CORS Allows Wildcard Origin on Authenticated Routes

**File:** `services/api-gateway/internal/adapters/http/server.go:337-349`

**Issue:** `corsMiddleware` sets `Access-Control-Allow-Origin: *` for **all routes**, including authenticated transaction submission. This enables cross-origin requests from any malicious website.

**Impact:** Cross-Site Request Forgery (CSRF) attacks against tenant APIs from attacker-controlled domains.

**Remediation:** Restrict CORS origins to a whitelist per tenant. Never use `*` on authenticated endpoints.

---

### CRIT-SEC-007: Mock Cryptographic Authority Silently Ignores All Errors

**File:** `services/tis/internal/adapters/mock/crypto.go:60-91`

**Issue:** `generateCert()` ignores errors from `ecdsa.GenerateKey()`, `x509.ParseCertificate()`, and `x509.CreateCertificate()` using `_ = err` assignments. If crypto operations fail, the code continues with nil/invalid values.

```go
priv, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
parentCert, _ = x509.ParseCertificate(block.Bytes)
certDER, _ := x509.CreateCertificate(rand.Reader, template, parentCert, &priv.PublicKey, parentKey)
```

**Impact:** Failed key generation or certificate parsing produces invalid certificates that may crash downstream services or create security vulnerabilities.

**Remediation:** Propagate and handle every error. Fail fast on cryptographic failures.

---

### CRIT-SEC-008: TIS gRPC Server Has No Authentication or Authorization

**File:** `services/tis/internal/adapters/grpc/server.go:290-306`

**Issue:** `grpc.NewServer()` is created with **no interceptors** — no mTLS, no SPIFFE validation, no RBAC. Anyone who can reach the port can invoke tenant creation, identity enrollment, and revocation.

**Impact:** Complete compromise of the Root of Trust. Attackers can create arbitrary tenants and identities.

**Remediation:** Add `grpc.ChainUnaryInterceptor` with mTLS, SPIFFE ID validation, and RBAC enforcement before production.

---

### CRIT-SEC-009: Webhook Dispatcher Does Not Validate Server TLS Certificates

**File:** `services/api-gateway/internal/adapters/http/webhook_dispatcher.go:27-33`

**Issue:** The webhook HTTP client uses the default `http.Client` with no custom `TLSConfig`. This means it **does not verify the webhook endpoint's TLS certificate** in environments with custom CAs, and conversely, it accepts any certificate in misconfigured environments.

**Impact:** Webhook payloads (including transaction secrets) may be sent to attacker-controlled servers via DNS hijacking or certificate spoofing.

**Remediation:** Pin expected webhook TLS certificates or CAs. Validate certificate chains strictly.

---

### CRIT-SEC-010: HMAC Uses Raw Secret Without Key Derivation

**File:** `services/api-gateway/internal/application/rest_handler.go:223-226`

**Issue:** `computeWebhookSignature` uses the raw tenant-provided secret directly as the HMAC key. If tenants provide weak or short secrets, the HMAC is easily brute-forced.

**Impact:** Weak tenant secrets enable signature forgery.

**Remediation:** Derive HMAC keys using HKDF-SHA256 with a platform salt. Enforce minimum secret entropy (128 bits).

---

## 3. High Severity Issues

### HIGH-BUG-001: Bridge Block Fetcher Is Completely Unimplemented

**File:** `services/bridge/internal/adapters/orderer/block_fetcher.go`

**Issue:** `FetchBlockHashes` and `FetchLedgerHeight` return `fmt.Errorf("not yet implemented")`. The Bridge cannot retrieve actual block data from the Orderer.

**Impact:** The Checkpoint Emitter (Merkle tree checkpoints for RBZ auditability) cannot function. Regulatory auditability is broken.

**Remediation:** Implement Fabric Deliver service gRPC client integration.

---

### HIGH-BUG-002: Checkpoint Emitter Uses Time-Based Ticker Instead of Block Height

**File:** `services/bridge/internal/application/checkpoint_emitter.go:76-90`

**Issue:** The emitter runs on a fixed `30 * time.Second` ticker. It attempts to emit checkpoints every 30 seconds regardless of whether new blocks have been cut. With an unimplemented `BlockFetcher`, this generates empty or failed checkpoint attempts continuously.

**Impact:** Wasted compute, log spam, and incorrect checkpoint semantics (checkpoints should be block-height-driven, not time-driven).

**Remediation:** Query ledger height before emission. Emit only when `ledgerHeight >= lastCheckpointEnd + checkpointInterval`.

---

### HIGH-BUG-003: MerkleTree.computeRoot Mutates Input Slice (Side Effect)

**File:** `services/bridge/internal/domain/checkpoint.go:91-109`

**Issue:** `computeRoot` appends padding to the input `level` slice when the length is odd. This mutates the caller's `BlockHashes` array.

```go
if len(level)%2 == 1 {
    level = append(level, level[len(level)-1])
}
```

**Impact:** After computing a Merkle root, the original `Checkpoint.BlockHashes` slice is modified, corrupting the stored data.

**Remediation:** Clone the slice before appending: `level = append([][]byte(nil), level...)` before padding.

---

### HIGH-BUG-004: GetMSPTarball Uses MSP ID as Tenant ID Without Lookup

**File:** `services/tis/internal/adapters/grpc/server.go:256-270`

**Issue:** `GetMSPTarball` passes `req.MspId` directly to `GetMSPTarballQuery{TenantID: req.MspId}` without validating that the MSP ID exists or mapping it to a tenant UUID.

**Impact:** Passing an arbitrary string as TenantID may cause repository query failures or information leakage.

**Remediation:** Look up tenant by MSP ID first, then use the canonical tenant UUID for tarball retrieval.

---

### HIGH-BUG-005: Webhook ID Generation Is Predictable and Non-Unique

**File:** `services/api-gateway/internal/adapters/http/server.go:234`

**Issue:** Webhook IDs are generated via `fmt.Sprintf("wh-%d", time.Now().UnixNano())`. Under concurrent requests or clock resolution limits, IDs may collide.

**Impact:** Duplicate webhook IDs cause database constraint violations or overwrite existing webhooks.

**Remediation:** Use UUID v7 (`github.com/google/uuid`) for all entity identifiers.

---

### HIGH-BUG-006: TenantRepository Save Does Not Compute Hash-Chain Fields

**File:** `services/tis/internal/adapters/postgresql/tenant_repository.go:23-41`

**Issue:** The `Save` method inserts into `tis.tenants` but does not set `previous_hash` or `row_hash` — the columns required for the hash-chained immutable audit design documented in `04-postgresql-immutable-design.md`.

**Impact:** The hash chain is broken at the point of creation. Regulatory tamper-evidence is compromised.

**Remediation:** Compute `previous_hash` from the latest version row and `row_hash` from the current row's canonical payload before every INSERT.

---

### HIGH-BUG-007: Audit Portal and Ops Dashboard Are Non-Functional Stubs

**Files:**
- `services/audit-portal/cmd/audit-portal/main.go`
- `services/ops-dashboard/cmd/ops-dashboard/main.go`

**Issue:** Both services serve static HTML/JSON with no real data integration. The audit portal has no repository wiring; the ops dashboard has no Prometheus or PostgreSQL clients.

**Impact:** RBZ auditors and platform operators have no operational visibility.

**Remediation:** Complete implementation or remove from production deployments until functional.

---

### HIGH-BUG-008: gRPC ListTenants and UpdateTenantStatus Are Unimplemented

**File:** `services/tis/internal/adapters/grpc/server.go:182-189`

**Issue:** `ListTenants` and `UpdateTenantStatus` return `codes.Unimplemented`. Tenant lifecycle management is incomplete.

**Impact:** Administrators cannot list tenants or update tenant status via the API.

**Remediation:** Implement handlers and wire them to the gRPC server.

---

### HIGH-BUG-009: Nonce Cache in WebhookReceiver Grows Unbounded

**File:** `services/oracle-gateway/internal/adapters/framework/connector/webhook_receiver.go:123-135`

**Issue:** `nonceCache` map is append-only with no eviction. A high-volume webhook source will eventually exhaust memory.

**Impact:** Memory exhaustion and OOM kills on the Oracle Gateway.

**Remediation:** Implement TTL-based eviction (e.g., purge entries older than 10 minutes) or use an LRU cache.

---

### HIGH-BUG-010: HTTPPoller Stop Closes Channel Without Sync Safety

**File:** `services/oracle-gateway/internal/adapters/framework/connector/http_poller.go:98-101`

**Issue:** `Stop()` calls `close(p.stopCh)` without checking if already closed. Double-close panics.

```go
func (p *HTTPPoller) Stop(ctx context.Context) error {
    close(p.stopCh)  // PANICS on second call
    return nil
}
```

**Impact:** Calling Stop twice (e.g., during shutdown race) causes a panic.

**Remediation:** Use `sync.Once` to guard channel closure.

---

## 4. Medium Severity Issues

### MED-BUG-001: OraclePayload.ComputeHash Is Non-Deterministic

**File:** `services/oracle-gateway/internal/domain/payload.go:21-28`

**Issue:** `ComputeHash` iterates over `p.Metadata` map. Go map iteration order is randomized, so the same payload produces different hashes across runs.

**Impact:** Attestation hash verification fails intermittently.

**Remediation:** Sort map keys before hashing.

---

### MED-BUG-002: EmergencyRenewalHandler Lacks Bounds Check on Officer Slice

**File:** `services/tis/internal/application/emergency_renewal.go:73`

**Issue:** `validateRequest` checks `len(req.AuthorizingOfficers) < 3`, but `EmergencyRenew` accesses `req.AuthorizingOfficers[0] + "," + req.AuthorizingOfficers[1]` without verifying the slice has at least 2 elements after validation.

**Impact:** Panic if exactly 1 officer is provided (validation misses this edge case because it only checks `< 3`).

**Remediation:** Change validation to require `>= 2` distinct officers, and guard slice access.

---

### MED-BUG-003: generateMSPID Can Produce Collisions

**File:** `services/tis/internal/application/create_tenant.go:106-117`

**Issue:** `generateMSPID` strips non-alphanumeric characters from legal names. "ABC Ltd" and "ABC-Ltd" both become "ABCLtdMSP".

**Impact:** MSP ID collisions cause tenant creation failures or incorrect tenant associations.

**Remediation:** Append a random suffix or use a disambiguation counter. Validate uniqueness after generation.

---

### MED-BUG-004: TIS Certificate Dashboard Lacks Authentication

**File:** `services/tis/internal/adapters/http/cert_dashboard.go`

**Issue:** The `/certs` endpoint on the TIS HTTP server serves the certificate dashboard with **no authentication**.

**Impact:** Anyone who discovers the endpoint can view all tenant certificate expiry dates — information useful for timing attacks.

**Remediation:** Require RBAC-authenticated session or API key for the dashboard.

---

### MED-BUG-005: REST Handler Webhook Dispatcher Never Started

**File:** `services/api-gateway/internal/application/rest_handler.go:166-227`

**Issue:** `WebhookDispatcher` has a `Run()` method, but nothing in the codebase calls it. The dispatcher's queue will block and then drop events.

**Impact:** Webhook notifications are never delivered.

**Remediation:** Start `dispatcher.Run(ctx)` in `api-gateway/cmd/api-gateway/main.go`.

---

### MED-BUG-006: InMemoryPublisher Silently Ignores Marshal Errors

**File:** `shared/go/pkg/events/publisher.go:105-107`

**Issue:** `PublishCloudEvent` on `InMemoryPublisher` ignores `json.Marshal` errors.

```go
data, _ := json.Marshal(ce)
```

**Impact:** Test code may silently publish malformed events, masking bugs.

**Remediation:** Handle the error or panic in test fakes.

---

### MED-BUG-007: SPIFFEID Regex Is Too Restrictive

**File:** `shared/go/pkg/validators/validators.go:11`

**Issue:** `spiffeIDRegex` requires exactly two path segments: `spiffe://baas.zw/{namespace}/{service}`. However, the architecture docs mention deeper paths (e.g., `spiffe://baas.zw/control/tis/replica-1`).

**Impact:** Valid SPIFFE IDs are rejected.

**Remediation:** Update regex to allow multi-segment paths: `^spiffe://baas\.zw(/[a-z0-9-]+)+$`.

---

### MED-BUG-008: TIS HTTP Server Has No Timeouts

**File:** `services/tis/cmd/tis/main.go:93-96`

**Issue:** The TIS HTTP server (`httpServer`) is created with no `ReadTimeout`, `WriteTimeout`, or `IdleTimeout`.

**Impact:** Slowloris attacks and hung connections can exhaust file descriptors.

**Remediation:** Add timeouts matching the API Gateway configuration.

---

### MED-BUG-009: Bridge Checkpoint Previous Hash Not Stored Correctly

**File:** `services/bridge/internal/adapters/postgresql/checkpoint_repository.go:24-45`

**Issue:** The `Save` query inserts `cp.PreviousCheckpointHash` into both `previous_hash` and `prev_hash` columns (duplicate). The `ON CONFLICT` update may overwrite verified checkpoints.

**Impact:** Data model inconsistency and potential checkpoint tampering via re-insertion.

**Remediation:** Remove duplicate column. Use `ON CONFLICT DO NOTHING` or versioned updates.

---

### MED-BUG-010: DevTool Template Files Use 0644 Permissions

**File:** `devtools/internal/init/scaffold.go:130-134`

**Issue:** `writeFile` creates all files with `0644`. Chaincode binaries and entrypoints may need execute permissions.

**Impact:** Developers may encounter "permission denied" when building Docker images from scaffolded projects.

**Remediation:** Detect executable files (e.g., those with `package main`) and set `0755`.

---

## 5. Low Severity / Code Quality Issues

| ID | File | Issue | Remediation |
|----|------|-------|-------------|
| LOW-QUAL-001 | `services/tis/cmd/tis/main.go:39` | Uses `fmt.Println` instead of structured `slog` | Migrate all services to structured logging |
| LOW-QUAL-002 | `services/tis/internal/adapters/grpc/server.go:300` | Uses `fmt.Printf` for server error | Use logger with structured fields |
| LOW-QUAL-003 | `services/api-gateway/internal/adapters/http/server.go:352` | `responseWriter` doesn't implement `http.Flusher` | Add `Flush()` method if streaming is needed |
| LOW-QUAL-004 | Multiple | Inconsistent error wrapping: some use `%w`, others `%v` | Standardize on `%w` for all wrapped errors |
| LOW-QUAL-005 | Multiple | Unused variables (`_ = crlRepo`, `_ = certLifecycleHandler`) | Remove or wire unused dependencies |
| LOW-QUAL-006 | Multiple | Missing `rows.Err()` check after some `for rows.Next()` loops | Add `rows.Err()` checks |
| LOW-QUAL-007 | `services/tis/internal/application/create_tenant.go:34` | Hardcoded `"system"` actor in repository | Pass actual SPIFFE ID from context |
| LOW-QUAL-008 | `services/api-gateway/internal/adapters/http/server.go:57-58` | `/healthz` and `/readyz` return identical static JSON | `/readyz` should check downstream dependencies |
| LOW-QUAL-009 | `services/tis/internal/adapters/postgresql/tenant_repository.go:30` | `createdAt` declared as `sql.NullTime` but never checked for null | Use plain `time.Time` or validate null |
| LOW-QUAL-010 | `api/common/v1/errors.proto:37` | `reserved 4 to 10` with no explanation | Document why fields are reserved |

---

## 6. Architecture & Design Anomalies

### ANOM-001: Dual Webhook Dispatchers (Code Duplication)

**Files:**
- `services/api-gateway/internal/application/rest_handler.go:166-227`
- `services/api-gateway/internal/adapters/http/webhook_dispatcher.go`

**Issue:** Two separate `WebhookDispatcher` implementations exist in the same service with overlapping responsibilities. The `application` layer dispatcher is never started; the `adapters/http` dispatcher is the one actually used.

**Remediation:** Delete the `application` layer dispatcher. Consolidate all webhook logic in `adapters/http`.

---

### ANOM-002: Policy Engine and Oracle Gateway Are Rust Shells

**Files:** `services/policy-engine/`, `services/oracle-gateway/`

**Issue:** Both Rust services have `Cargo.toml` with full dependency declarations but **no source files implementing the actual service logic**. The Oracle Gateway has Go code, but the Rust workspace entry suggests a partial migration or abandoned plan.

**Remediation:** Clarify language strategy in architecture docs. Remove dead Rust modules if Go is the chosen implementation language.

---

### ANOM-003: Go Module Proliferation

**Issue:** There are **14 separate `go.mod` files** (services, shared, gen, devtools, templates). This creates significant maintenance overhead for dependency updates and version synchronization.

**Remediation:** Consider a single workspace `go.work` file or consolidate modules. At minimum, automate dependency updates with Dependabot.

---

### ANOM-004: Missing Network Factory and CLM Implementations

**Files:** `services/network-factory/`, `services/clm/`

**Issue:** Both services exist as module stubs with `go.mod` but contain no significant implementation files.

**Remediation:** Complete implementation or remove from `build-all` targets until ready.

---

### ANOM-005: Compliance Engine Has Only Python Config

**File:** `services/compliance/pyproject.toml`

**Issue:** The Compliance Engine service has a Python project configuration but no visible source files.

**Remediation:** Implement or remove from build orchestration.

---

## 7. Incomplete Implementations (TODO/FIXME)

| Location | TODO Text | Impact |
|----------|-----------|--------|
| `services/bridge/internal/adapters/orderer/block_fetcher.go:23` | "integrate with Fabric Deliver service" | Checkpoint system non-functional |
| `services/bridge/internal/application/checkpoint_emitter.go:115` | "integrate with Fabric Deliver service for real block height" | Emits empty checkpoints |
| `services/audit-portal/cmd/audit-portal/main.go:19` | "wire real repositories, handlers, and webhook dispatcher" | Audit portal is static HTML only |
| `services/ops-dashboard/cmd/ops-dashboard/main.go:19` | "wire real Prometheus and PostgreSQL clients" | Dashboard shows stub data |
| `services/tis/internal/application/queries.go:57` | "add status filter and pagination to repository interface" | List queries may return unbounded results |
| `services/tis/internal/adapters/postgresql/tenant_repository.go:34` | "pass actual SPIFFE ID" | Audit logs show "system" instead of real actor |
| `services/tis/internal/adapters/postgresql/identity_repository.go:34` | "pass actual SPIFFE ID" | Audit logs show "system" instead of real actor |
| `services/tis/internal/adapters/grpc/server.go:257` | "look up tenant by MSP ID" | GetMSPTarball uses wrong identifier |

---

## 8. Remediation Roadmap

### Phase 1: Security Blockers (Week 1)
- [ ] CRIT-SEC-001: Fix `GenerateWebhookSecret` to use `crypto/rand`
- [ ] CRIT-SEC-002: Enforce TLS 1.3 on API Gateway
- [ ] CRIT-SEC-003: Implement real JWT validation in `authMiddleware`
- [ ] CRIT-SEC-004: Implement ABAC in all chaincode templates
- [ ] CRIT-SEC-005: Remove all hardcoded credentials
- [ ] CRIT-SEC-006: Restrict CORS to tenant-specific whitelists
- [ ] CRIT-SEC-007: Handle all errors in mock crypto authority
- [ ] CRIT-SEC-008: Add mTLS + SPIFFE interceptors to TIS gRPC

### Phase 2: High Severity (Week 2)
- [ ] HIGH-BUG-001: Implement Fabric Deliver client in BlockFetcher
- [ ] HIGH-BUG-002: Change CheckpointEmitter to block-height-driven
- [ ] HIGH-BUG-003: Fix MerkleTree side effect
- [ ] HIGH-BUG-006: Add hash-chain computation to TenantRepository
- [ ] HIGH-BUG-007: Complete Audit Portal and Ops Dashboard
- [ ] HIGH-BUG-008: Implement ListTenants and UpdateTenantStatus

### Phase 3: Medium & Quality (Week 3)
- [ ] MED-BUG-001: Sort metadata keys in OraclePayload.ComputeHash
- [ ] MED-BUG-003: Fix MSP ID collision logic
- [ ] MED-BUG-005: Start webhook dispatcher in main.go
- [ ] LOW-QUAL-001/002: Standardize structured logging across all services
- [ ] ANOM-001: Remove duplicate webhook dispatcher

### Phase 4: Architecture (Week 4)
- [ ] ANOM-002: Resolve Rust/Go language strategy
- [ ] ANOM-003: Consolidate Go modules or add `go.work`
- [ ] ANOM-004/005: Complete or remove empty service stubs

---

## 9. Appendix: File-Level Findings Index

| File | Critical | High | Medium | Low |
|------|----------|------|--------|-----|
| `services/api-gateway/internal/application/rest_handler.go` | CRIT-SEC-001, CRIT-SEC-010 | HIGH-BUG-005 | MED-BUG-005 | LOW-QUAL-004 |
| `services/api-gateway/cmd/api-gateway/main.go` | CRIT-SEC-002 | — | — | LOW-QUAL-001 |
| `services/api-gateway/internal/adapters/http/server.go` | CRIT-SEC-003, CRIT-SEC-006 | HIGH-BUG-005 | — | LOW-QUAL-003, LOW-QUAL-008 |
| `devtools/templates/*/chaincode.go` | CRIT-SEC-004 | — | — | — |
| `services/tis/internal/adapters/mock/crypto.go` | CRIT-SEC-007 | — | — | — |
| `services/tis/internal/adapters/grpc/server.go` | CRIT-SEC-008 | HIGH-BUG-004, HIGH-BUG-008 | MED-BUG-002 | LOW-QUAL-002 |
| `services/tis/internal/adapters/postgresql/tenant_repository.go` | — | HIGH-BUG-006 | MED-BUG-003 | LOW-QUAL-007, LOW-QUAL-009 |
| `services/bridge/internal/adapters/orderer/block_fetcher.go` | — | HIGH-BUG-001 | — | — |
| `services/bridge/internal/application/checkpoint_emitter.go` | — | HIGH-BUG-002 | — | — |
| `services/bridge/internal/domain/checkpoint.go` | — | HIGH-BUG-003 | — | — |
| `services/oracle-gateway/internal/adapters/framework/connector/webhook_receiver.go` | — | HIGH-BUG-009 | — | — |
| `services/oracle-gateway/internal/adapters/framework/connector/http_poller.go` | — | HIGH-BUG-010 | — | — |
| `services/tis/internal/application/emergency_renewal.go` | — | — | MED-BUG-002 | — |
| `services/oracle-gateway/internal/domain/payload.go` | — | — | MED-BUG-001 | — |
| `services/tis/internal/adapters/http/cert_dashboard.go` | — | — | MED-BUG-004 | — |
| `services/bridge/internal/adapters/postgresql/checkpoint_repository.go` | — | — | MED-BUG-009 | — |
| `devtools/internal/init/scaffold.go` | — | — | MED-BUG-010 | — |
| `shared/go/pkg/events/publisher.go` | — | — | MED-BUG-006 | — |
| `shared/go/pkg/validators/validators.go` | — | — | MED-BUG-007 | — |
| `Makefile` | CRIT-SEC-005 | — | — | — |
| `deployments/docker-compose/dev-infra.yaml` | CRIT-SEC-005 | — | — | — |
| `services/tis/cmd/tis/main.go` | CRIT-SEC-005 | — | MED-BUG-008 | LOW-QUAL-001, LOW-QUAL-005 |

---

*End of Audit Report*
