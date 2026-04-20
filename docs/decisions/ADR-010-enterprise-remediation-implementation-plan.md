# ADR-010: Enterprise Remediation Implementation Plan

> **Document Type:** Implementation Plan  
> **Status:** Accepted  
> **Audience:** Engineering Team, CISO, SREs  
> **Dependencies:** ADR-009 (Enterprise-Grade Brutal Audit)  
> **Last Updated:** 2026-04-19

---

## 1. Executive Summary

This document provides the **detailed implementation plan** to address all 113 findings from ADR-009. The work is organized into 4 sprints with clear deliverables, file targets, and acceptance criteria.

**Total Estimated Effort:** 4 weeks (2 senior engineers)  
**Acceptance Criteria:** All services build, vet, test clean. Zero `|| true` in Makefile. Zero hardcoded secrets. Zero mock data in production paths.

---

## 2. Sprint 1: Stop the Bleeding (Week 1)

**Goal:** Fix critical blockers that make the system unusable or insecure.

### 2.1 Makefile Quality Gates (CRIT-018)
**Files:** `Makefile:107,109,113,115,118,120,126,128`  
**Action:** Remove ALL `|| true` patterns. Replace with explicit exit on failure.  
**Acceptance:** `make lint-all` fails if any service fails lint.

### 2.2 API Gateway gRPC — Remove 100% Mock Data (CRIT-001)
**Files:** `services/api-gateway/internal/adapters/grpc/server.go`  
**Action:**
- `SubmitTransactionREST`: Wire real transaction submission. Return real IDs via UUIDv7.
- `QueryTransactionREST`: Wire real query. Return actual query results.
- `GetTransactionStatusREST`: Wire real status polling.
- `RegisterWebhook`: Persist to repository. Generate real secrets.
- `ListWebhooks`: Query database. Return actual subscriptions.
- `GetChaincodeOpenAPI`: Wire to chaincode metadata service.
**Acceptance:** No string literal containing "mock" in the gRPC server file.

### 2.3 API Gateway HTTP — Fix Nil GatewayClient (CRIT-002)
**Files:** `services/api-gateway/internal/adapters/http/server.go:44-64`, `cmd/api-gateway/main.go`  
**Action:**
- Add `GatewayClient` parameter to `NewServer`.
- Wire real gRPC client in `main.go`.
- Remove nil fallback.
**Acceptance:** `go test` passes. No nil client initialization.

### 2.4 TIS — Fix `generateMSPID` Collision Bug (CRIT-005)
**Files:** `services/tis/internal/application/create_tenant.go:116-127`  
**Action:**
- Replace regex-based cleaning with SHA-256 hash of `legalName + timestamp + nonce`.
- Truncate to 32 characters.
- Validate against Fabric MSP ID rules (alphanumeric, dots, dashes, max 64).
- Make regex a package-level var (compiled once).
**Acceptance:** Two different legal names NEVER produce the same MSP ID.

### 2.5 TIS — Fix Certificate Dashboard Auth (CRIT-007)
**Files:** `services/tis/internal/adapters/http/cert_dashboard.go:28-37`  
**Action:**
- Add API key validation against PostgreSQL `tis.api_keys` table.
- Add RBAC: key must have `cert_dashboard:read` scope.
- Rate limit: 100 req/min per key.
**Acceptance:** Empty or invalid API key returns 401.

### 2.6 TIS — Fix `GetCRL` Hardcoded MockMSP (CRIT-004)
**Files:** `services/tis/internal/application/queries.go:172-178`  
**Action:**
- Look up tenant by `q.TenantID`.
- Extract real MSP ID from tenant.
- Pass real MSP ID to `GenerateCRL`.
**Acceptance:** CRL contains the actual tenant's MSP ID.

### 2.7 TIS — Fix `GetMSPTarball` Placeholder (CRIT-003)
**Files:** `services/tis/internal/application/queries.go:135-151`  
**Action:**
- Implement real tar.gz generation using `archive/tar` + `compress/gzip`.
- Assemble Fabric MSP structure: `msp/cacerts/`, `msp/intermediatecerts/`, `msp/tlscacerts/`.
**Acceptance:** Generated tarball is a valid tar.gz with proper MSP directory structure.

### 2.8 TIS — Separate Four-Eyes Activation (CRIT-006)
**Files:** `services/tis/internal/application/create_tenant.go:70-80`, `domain/tenant.go:110-125`  
**Action:**
- Remove `Activate()` call from `CreateTenantHandler`.
- Create new `ActivateTenantHandler` that requires second authenticated request.
- Add `TenantActivationRequest` aggregate with pending state.
- Update gRPC server to expose separate `ActivateTenant` RPC.
**Acceptance:** Tenant created = PENDING. Activation requires second distinct admin.

---

## 3. Sprint 2: Security Hardening (Week 2)

### 3.1 PostgreSQL Health Check — Fix Error Swallowing (CRIT-016)
**Files:** `shared/go/pkg/health/postgres.go:76-87`  
**Action:**
- Distinguish primary node (no replication) from actual errors.
- Only return `(0, nil)` when `pg_is_in_recovery() == false`.
- Return error for all other cases.
**Acceptance:** Connection loss reports unhealthy.

### 3.2 NATS Publisher — Fix Input Mutation (CRIT-017)
**Files:** `shared/go/pkg/events/publisher.go:53-68`  
**Action:**
- Deep copy `ce` before mutating.
**Acceptance:** Caller's original struct unchanged after publish.

### 3.3 Shared Crypto — Fix Non-Deterministic Fallback (HIGH-007)
**Files:** `shared/go/pkg/crypto/hash.go:30-49`  
**Action:**
- Remove `default` case.
- Return error for unsupported types.
**Acceptance:** `BuildCanonicalPayload` returns error for structs/maps.

### 3.4 Audit Logger — Add Async Batching (HIGH-008)
**Files:** `shared/go/pkg/audit/audit.go`  
**Action:**
- Add `BufferedAuditLogger` with channel + background flusher.
- Batch size: 100 events or 5 seconds.
- Circuit breaker: fallback to sync on buffer full.
**Acceptance:** Benchmark shows <1ms overhead per event.

### 3.5 Thread-Safe Test Fakes (HIGH-015)
**Files:** `shared/go/pkg/audit/audit.go`, `shared/go/pkg/events/publisher.go`  
**Action:**
- Add `sync.Mutex` to `InMemoryLogger` and `InMemoryPublisher`.
**Acceptance:** `go test -race` passes on parallel tests.

### 3.6 Webhook Dispatcher — Dead Letter Queue (CRIT-011)
**Files:** `services/audit-portal/internal/adapters/webhook/dispatcher.go`  
**Action:**
- Persist failed notifications to PostgreSQL `audit.failed_webhooks`.
- Add background reconciler with exponential backoff.
- Alert after 24h of persistent failure.
**Acceptance:** Zero lost notifications. All failures recoverable.

### 3.7 DeriveWebhookKey — Remove Hardcoded Salt (CRIT-013)
**Files:** `services/api-gateway/internal/application/rest_handler.go:167-174`, `services/api-gateway/internal/adapters/http/webhook_dispatcher.go:126-133`  
**Action:**
- Extract to `shared/go/pkg/crypto/webhook.go`.
- Load salt from `WEBHOOK_SALT` env var (min 32 bytes from Vault).
**Acceptance:** Single source of truth. Salt not in source code.

### 3.8 Webhook Delivery ID — Remove Timestamp Fallback (CRIT-014)
**Files:** `services/api-gateway/internal/adapters/http/webhook_dispatcher.go:117-124`  
**Action:**
- Return error on `crypto/rand` failure.
- Do not deliver without random ID.
**Acceptance:** No timestamp fallback code exists.

### 3.9 Tenant Scope Middleware — Remove Empty Bypass (CRIT-015)
**Files:** `services/api-gateway/internal/adapters/http/auth.go:65-86`  
**Action:**
- Remove `if tenantID == "" { next.ServeHTTP(w, r); return }`.
- All authenticated routes must have tenant scope.
**Acceptance:** Routes without tenant param return 403.

### 3.10 Oracle-Gateway — Add TLS to Webhook Receiver (CRIT-008)
**Files:** `services/oracle-gateway/internal/adapters/framework/connector/webhook_receiver.go`  
**Action:**
- Add `StartTLS` method with `tls.Config`.
- Default to TLS 1.3.
**Acceptance:** Webhooks received over HTTPS only.

### 3.11 Oracle-Gateway — Fix SFTP Watcher Unbounded Map (CRIT-009)
**Files:** `services/oracle-gateway/internal/adapters/framework/connector/sftp_watcher.go`  
**Action:**
- Add TTL-based eviction (24h) to `seen` map.
- Or switch to bounded LRU cache.
**Acceptance:** Memory usage stable after 30 days.

### 3.12 Oracle-Gateway — Fix MQ Connector Context Bug (CRIT-010)
**Files:** `services/oracle-gateway/internal/adapters/framework/connector/mq_connector.go`  
**Action:**
- Create per-message context with timeout.
- Handle Ack/Nak errors.
**Acceptance:** Graceful shutdown doesn't lose messages.

### 3.13 API Gateway — Add TLS Certificate Pinning (CRIT-012)
**Files:** `services/api-gateway/internal/adapters/http/webhook_dispatcher.go`  
**Action:**
- Add optional `WEBHOOK_PINNED_CERT` env var.
- Validate webhook URL against allowlist.
**Acceptance:** Unknown certificates rejected.

---

## 4. Sprint 3: Quality & Reliability (Week 3)

### 4.1 Chaincode Templates — Remove `time.Now()` (CRIT-019)
**Files:** `devtools/templates/*/chaincode.go`  
**Action:**
- Replace all `time.Now()` with `ctx.GetStub().GetTxTimestamp()`.
**Acceptance:** Chaincode determinism verified across peers.

### 4.2 Chaincode Template Tests — Fix Compilation (CRIT-020)
**Files:** `devtools/templates/agricultural-provenance/chaincode_test.go`, etc.  
**Action:**
- Rewrite tests to match actual chaincode types.
- Add CI step: scaffold + `go test`.
**Acceptance:** All 6 template test suites pass.

### 4.3 Protobuf Validation (CRIT-023)
**Files:** `api/**/*.proto`  
**Action:**
- Add `buf.build/protovalidate` dependency.
- Annotate all `string` fields with `max_len`.
- Annotate all `bytes` fields with `max_len`.
- Annotate IDs with `uuid` format.
**Acceptance:** `buf lint` passes with validation rules.

### 4.4 Protobuf REST Annotations (CRIT-024)
**Files:** `api/control/*/v1/service.proto`  
**Action:**
- Import `google/api/annotations.proto`.
- Add `google.api.http` option to every RPC.
**Acceptance:** REST gateway auto-generated from protos.

### 4.5 RLS Policies — Remove `USING (true)` (CRIT-021)
**Files:** `migrations/shared/*.sql`, `migrations/combined/*.sql`  
**Action:**
- Replace `USING (true)` with tenant-scoped predicates.
- Add `current_setting('app.current_tenant')` checks.
**Acceptance:** Cross-tenant data access blocked.

### 4.6 Kubernetes Hardening (CRIT-022)
**Files:** `deployments/k8s/**/*.yaml`  
**Action:**
- Add `securityContext` to all containers.
- Add `NetworkPolicy` default-deny + allow-list.
- Add `PodDisruptionBudget`.
- Pin image digests.
**Acceptance:** `kube-score` passes with no warnings.

### 4.7 Docker Compose — Remove Weak Defaults (CRIT-026)
**Files:** `deployments/docker-compose/dev-infra.yaml`  
**Action:**
- Remove hardcoded passwords.
- Add `.env.example`.
- Add resource limits.
**Acceptance:** `docker compose config` requires env vars.

### 4.8 Down Migrations (HIGH-002)
**Files:** `migrations/clm/`, `migrations/compliance/`, `migrations/factory/`, `migrations/policy/`  
**Action:**
- Write `.down.sql` for every `.up.sql`.
- Test in CI.
**Acceptance:** `migrate down` works for all services.

### 4.9 `CREATE TYPE` Idempotency (HIGH-003)
**Files:** `migrations/shared/002_custom_types.up.sql`  
**Action:**
- Wrap in `DO $$ ... IF NOT EXISTS ... END IF; END $$;`.
**Acceptance:** Migrations can be re-run.

### 4.10 Foreign Key Indexes (HIGH-004)
**Files:** All migration `001_init.up.sql` files  
**Action:**
- Add `CREATE INDEX` for every FK column.
**Acceptance:** `EXPLAIN ANALYZE` shows index usage.

### 4.11 Health Check Timeouts (HIGH-005)
**Files:** `shared/go/pkg/health/health.go`  
**Action:**
- Add `context.WithTimeout` per checker.
- Default timeout: 5 seconds.
**Acceptance:** Hung checker doesn't block aggregate.

### 4.12 `Check`/`CheckWithDetails` Deduplication (HIGH-006)
**Files:** `shared/go/pkg/health/health.go`  
**Action:**
- Implement `Check` as wrapper around `CheckWithDetails`.
**Acceptance:** Single source of truth.

---

## 5. Sprint 4: Production Readiness (Week 4)

### 5.1 API Gateway — Wire Real gRPC Client
**Files:** `services/api-gateway/cmd/api-gateway/main.go`  
**Action:**
- Initialize real gRPC connection to Fabric Gateway.
- Pass client to `NewServer`.
**Acceptance:** End-to-end transaction submission works.

### 5.2 TIS — `UpdateStatus` Race Condition Fix (HIGH-019)
**Files:** `services/tis/internal/adapters/postgresql/tenant_repository.go`  
**Action:**
- Use `FOR UPDATE` on latest row.
- Or use atomic sequence for version.
**Acceptance:** Concurrent updates don't corrupt version chain.

### 5.3 Bridge — Merkle Tree Verification Fix (HIGH-022)
**Files:** `services/bridge/internal/domain/checkpoint.go`  
**Action:**
- Implement actual Merkle path verification.
- Or remove misleading `Verify` method.
**Acceptance:** Merkle proof verification is cryptographically sound.

### 5.4 Bridge — Checkpoint Signature Includes Timestamp (HIGH-023)
**Files:** `services/bridge/internal/application/checkpoint_emitter.go`  
**Action:**
- Include `CreatedAt` in `sigData`.
**Acceptance:** Tampering with timestamp invalidates signature.

### 5.5 TIS — EnrollIdentity Tenant Status Check (MED-031)
**Files:** `services/tis/internal/application/enroll_identity.go`  
**Action:**
- Verify tenant is ACTIVE before enrollment.
**Acceptance:** Enrollment on PENDING tenant returns error.

### 5.6 TIS — RevokeIdentity Cross-Tenant Validation (MED-032)
**Files:** `services/tis/internal/application/revoke_identity.go`  
**Action:**
- Verify identity belongs to authenticated tenant.
**Acceptance:** Cross-tenant revocation returns 403.

### 5.7 Standardize Error Response Formats (LOW-001)
**Files:** All services  
**Action:**
- Create `shared/go/pkg/errors` package.
- All services use standardized envelope.
**Acceptance:** Consistent error format across all APIs.

### 5.8 TODO Comments → Tracked Tickets (LOW-003)
**Files:** All services  
**Action:**
- Convert every `TODO` to `TODO(#<issue_number>)`.
- Create GitHub/Jira issues.
**Acceptance:** Zero un-ticketed TODOs.

### 5.9 Operational Runbooks (LOW-015)
**Files:** `docs/operations/`  
**Action:**
- Patroni failover runbook.
- Certificate rotation runbook.
- Incident response runbook.
**Acceptance:** On-call engineer can follow checklists at 3 AM.

### 5.10 Integration Tests
**Files:** `services/tis/`, `services/api-gateway/`, `services/bridge/`  
**Action:**
- End-to-end tenant creation → enrollment → revocation.
- Bridge checkpoint emission and verification.
- Webhook delivery and retry.
**Acceptance:** `make test-integration` passes.

---

## 6. Acceptance Criteria

| Criterion | Verification |
|-----------|-------------|
| All services build | `make build-all` exits 0 |
| All services test | `make test-all` exits 0 |
| No `|| true` in Makefile | `grep -r '|| true' Makefile` returns empty |
| No hardcoded "mock" in prod | `grep -ri 'mock' services/*/internal/adapters/` returns only test files |
| No hardcoded secrets | `grep -ri 'mock-secret\|mock-hash\|dev-token' services/ shared/` returns empty |
| K8s manifests hardened | `kube-score` score >= 90% |
| Protobufs validated | `buf lint` and `buf breaking` pass |
| Chaincode deterministic | Peer endorsement tests pass |
| RLS enforced | Cross-tenant query returns 0 rows |
| Health checks honest | Simulated DB failure reports unhealthy |

---

*End of Implementation Plan*
