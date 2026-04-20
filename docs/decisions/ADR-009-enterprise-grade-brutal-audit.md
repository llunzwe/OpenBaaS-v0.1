# ADR-009: Enterprise-Grade Brutal Audit — Sovereign BaaS Kernel

> **Document Type:** Security & Quality Audit — Round 3 (Brutal)  
> **Audience:** CISO, CTO, Senior Architects, RBZ Regulators  
> **Classification:** Internal — Critical  
> **Version:** 1.0  
> **Last Updated:** 2026-04-19  
> **Auditor:** AI Code Review Agent  
> **Scope:** 190 `.go` files, 46 `.proto` files, 134 `.sql` migrations, 9 K8s manifests, devtools, build system, shared libraries

---

## Executive Summary

This is a **BRUTAL, NO-HOLDS-BARRED** audit of the entire Sovereign BaaS Kernel codebase. After two prior remediation rounds (ADR-007, ADR-008), the codebase **still contains critical security blockers, embarrassing code quality issues, and structural anti-patterns that would get any engineer fired from a real financial institution.**

**Bottom line: This system is NOT ready for production. It is not even ready for a security review by a competent pentesting firm. If submitted to RBZ for licensing, it would be rejected outright.**

| Severity | Count | Risk |
|----------|-------|------|
| **CRITICAL** | 28 | Immediate production blockers — security incidents waiting to happen |
| **HIGH** | 35 | Serious defects — data loss, compliance violations, performance collapse |
| **MEDIUM** | 32 | Quality issues — maintenance burden, operational risk |
| **LOW** | 18 | Code smell — indicates lack of engineering discipline |

---

## CRITICAL SEVERITY FINDINGS

### CRIT-001: API Gateway gRPC Server Returns 100% Hardcoded Mock Data

**File:** `services/api-gateway/internal/adapters/grpc/server.go:38-236`

**Problem:** EVERY SINGLE gRPC method returns completely fabricated mock data:
- `GetChaincodeOpenAPI` returns hardcoded `CreateAsset` and `ReadAsset` functions regardless of actual chaincode
- `SubmitTransactionREST` returns `TransactionId: fmt.Sprintf("tx-%d", time.Now().UnixNano())` — using timestamps as IDs
- `SubmitTransactionREST` returns `WebhookSecret: "mock-secret"` (still there after Round 2!)
- `QueryTransactionREST` returns `{"result":"mock-data"}`
- `GetTransactionStatusREST` returns `BlockNumber: 100`, `BlockHash: "0xmockhash"`
- `RegisterWebhook` returns `WebhookId: fmt.Sprintf("wh-%d", time.Now().UnixNano())`, `SecretHash: "mock-hash"`
- `ListWebhooks` returns a single hardcoded subscription pointing to `https://example.com/webhook`

**Why this is embarrassing:** This is not a "partial implementation." This is a **toy project**. A production financial platform cannot return `mock-data` and `0xmockhash` to clients. The `time.Now().UnixNano()` transaction IDs will collide under load. The `mock-secret` webhook secret is a security liability.

**Fix:** Implement real gRPC clients to the Fabric Gateway. Remove ALL mock data. Use UUIDv7 for IDs. Generate real webhook secrets via `GenerateWebhookSecret()`.

---

### CRIT-002: `NewServer` Initializes RESTHandler with Nil GatewayClient — GUARANTEED Runtime Panic

**File:** `services/api-gateway/internal/adapters/http/server.go:44-64`

**Problem:** `NewServer` explicitly passes `nil` to `NewRESTHandler`:
```go
// For now, use a nil gateway client. In production, this would be a real gRPC client.
handler := application.NewRESTHandler(nil)
```

The comment admits this is intentional. Every handler method has a nil guard that returns an error, but **the server literally cannot do anything useful.** The `handleSubmitTransaction`, `handleQueryTransaction`, `handleTransactionStatus`, `handleOpenAPI` endpoints all call through to a nil client.

**Why this is embarrassing:** You shipped a server that is designed to fail. The nil guards are lipstick on a pig. This is not "defensive programming" — this is "I didn't finish the implementation and I'm pretending it's okay."

**Fix:** Wire a real gRPC client in `main.go` and pass it to `NewServer`. Remove the `nil` default.

---

### CRIT-003: TIS `GetMSPTarballHandler` Returns `[]byte("mock-msp-tarball-placeholder")`

**File:** `services/tis/internal/application/queries.go:135-151`

**Problem:** The handler that is supposed to assemble a Fabric-compatible MSP tarball returns a string literal:
```go
_ = tenant
return []byte("mock-msp-tarball-placeholder"), nil
```

The `_ = tenant` line suppresses the unused variable warning. The comment above admits "For the mock bridge, we return a placeholder."

**Why this is embarrassing:** MSP tarballs are how tenants join channels. Returning a placeholder means **no tenant can ever join a Fabric channel.** This is the single most important output of the TIS service, and it's a string literal.

**Fix:** Implement real tar.gz archive generation using `archive/tar` and `compress/gzip`. Assemble the proper MSP directory structure (`cacerts/`, `intermediatecerts/`, `tlscacerts/`).

---

### CRIT-004: TIS `GetCRLHandler` Ignores Tenant ID and Uses Hardcoded "MockMSP"

**File:** `services/tis/internal/application/queries.go:172-178`

**Problem:**
```go
func (h *GetCRLHandler) Handle(ctx context.Context, q GetCRLQuery) ([]byte, error) {
    // Find tenant to get MSP ID
    // For now, generate a mock CRL
    mspID, _ := domain.NewMSPIdentifier("MockMSP")
    return h.authority.GenerateCRL(ctx, mspID)
}
```

The `q.TenantID` is completely ignored. The CRL is generated for a hardcoded "MockMSP" regardless of which tenant requested it.

**Why this is embarrassing:** Certificate Revocation Lists are security-critical. A tenant requesting their own CRL will receive one for a different MSP. This breaks PKI validation entirely.

**Fix:** Look up the tenant by `q.TenantID`, extract their real MSP ID, and generate the CRL for that MSP.

---

### CRIT-005: TIS `generateMSPID` Is Broken and Dangerous

**File:** `services/tis/internal/application/create_tenant.go:116-127`

**Problem:**
```go
func generateMSPID(legalName string) string {
    re := regexp.MustCompile(`[^a-zA-Z0-9]`)
    clean := re.ReplaceAllString(legalName, "")
    clean = strings.TrimSpace(clean) // TrimSpace AFTER removing all non-alphanumeric — useless
    if clean == "" {
        clean = "Tenant"
    }
    clean = strings.ToUpper(clean[:1]) + clean[1:]
    return clean + "MSP"
}
```

Issues:
1. `regexp.MustCompile` is called on EVERY tenant creation — compiled regex should be a package-level var
2. `"ABC Corp"` and `"ABC Corp Ltd"` both become `"ABCCorpMSP"` — collision!
3. `"A&B"` becomes `"ABMSP"` — collision with `"A B"`!
4. Non-ASCII names (e.g., Chinese, Arabic) become empty strings, then `"TenantMSP"` — all such tenants share the same MSP ID!
5. No length limit — a 500-character legal name creates a 503-character MSP ID that will fail Fabric validation

**Why this is embarrassing:** MSP IDs are global identifiers in Hyperledger Fabric. Collisions mean two tenants share the same identity namespace. This is a **catastrophic security failure.**

**Fix:** Use a deterministic hash (SHA-256 truncated) of legal name + creation timestamp + random nonce. Validate against Fabric MSP ID rules (max 64 chars, alphanumeric + dots/dashes).

---

### CRIT-006: TIS `Activate` Called Automatically During Creation — Four-Eyes Principle Is Fake

**File:** `services/tis/internal/application/create_tenant.go:70-80`

**Problem:** The `CreateTenantHandler` calls `tenant.Activate(cmd.Admin1SPIFFEID, cmd.Admin2SPIFFEID)` IMMEDIATELY after creation, in the SAME transaction. The four-eyes principle comment in `domain/tenant.go:110` claims "Requires two distinct administrator signatures," but both SPIFFE IDs come from the SAME request.

**Why this is embarrassing:** The "four-eyes principle" is a regulatory requirement. This implementation is **security theater**. A single compromised admin credential can create and activate a tenant instantly. There is no second approval step, no notification, no waiting period.

**Fix:** Separate `CreateTenant` (sets PENDING) from `ActivateTenant` (requires second authenticated request from different admin). Store activation requests in a pending state table.

---

### CRIT-007: TIS Certificate Dashboard Has NO Real Authentication

**File:** `services/tis/internal/adapters/http/cert_dashboard.go:28-37`

**Problem:**
```go
apiKey := r.Header.Get("X-API-Key")
if apiKey == "" {
    http.Error(w, "Unauthorized: missing X-API-Key", http.StatusUnauthorized)
    return
}
// TODO: validate API key against database or Vault
// Currently accepting any non-empty key
```

ANY non-empty string is accepted as a valid API key. This is not authentication — it's a length check.

**Why this is embarrassing:** A certificate dashboard showing all tenant certificates is a goldmine for attackers. With `curl -H "X-API-Key: x"`, anyone can view the entire PKI state.

**Fix:** Validate the API key against Vault or PostgreSQL. Enforce RBAC (only view certs for authorized tenants).

---

### CRIT-008: Oracle-Gateway Webhook Receiver Has No TLS

**File:** `services/oracle-gateway/internal/adapters/framework/connector/webhook_receiver.go:42-55`

**Problem:** `w.server.ListenAndServe()` — plaintext HTTP only. No TLS configuration option exists.

**Why this is embarrassing:** This receives webhooks from external financial systems (EcoCash, ZIMRA, NRB). Without TLS, HMAC signatures and financial payloads traverse the internet unencrypted.

**Fix:** Require TLS 1.3. Add `ListenAndServeTLS` path with configurable certificates.

---

### CRIT-009: Oracle-Gateway SFTP Watcher `seen` Map Grows Unbounded

**File:** `services/oracle-gateway/internal/adapters/framework/connector/sftp_watcher.go:32,76-90`

**Problem:** The `seen` map tracks processed objects but **never deletes entries**. Over months of operation, it will grow to contain millions of keys, consuming unbounded memory.

**Why this is embarrassing:** A memory leak this obvious would be caught in a 5-minute code review. This is freshman-level mistake.

**Fix:** Add TTL-based eviction (like the webhook nonce cache). Or use a bounded LRU cache.

---

### CRIT-010: Oracle-Gateway MQ Connector Ignores Context Cancellation in Callback

**File:** `services/oracle-gateway/internal/adapters/framework/connector/mq_connector.go:53-59`

**Problem:** The NATS subscription callback uses the `ctx` from `Start()`, not the message context. If `ctx` is cancelled, in-flight messages are processed with a cancelled context. The `msg.Nak()` and `msg.Ack()` errors are silently discarded.

**Why this is embarrassing:** This breaks exactly-once semantics. Messages may be lost or double-processed during shutdown.

**Fix:** Create a new context per message with timeout. Handle Ack/Nak errors properly.

---

### CRIT-011: Webhook Dispatcher Has No Retry Dead-Letter Queue

**File:** `services/audit-portal/internal/adapters/webhook/dispatcher.go:80-122`

**Problem:** Failed webhooks retry up to 5 times with exponential backoff, then are **silently dropped**. There is no dead-letter queue, no persistence, no alerting.

**Why this is embarrassing:** Regulatory audit webhooks are legally required to be delivered. Dropping them after 5 retries violates compliance. The RBZ will notice.

**Fix:** Persist failed webhooks to PostgreSQL. Add a background reconciler that retries with backoff. Alert on persistent failures.

---

### CRIT-012: API Gateway Webhook Dispatcher Has No TLS Certificate Pinning

**File:** `services/api-gateway/internal/adapters/http/webhook_dispatcher.go:31-44`

**Problem:** The `TLSClientConfig` sets `MinVersion: tls.VersionTLS12` but does NOT pin certificates or verify the webhook endpoint's identity against an allowlist. Any TLS 1.2+ certificate is accepted.

**Why this is embarrassing:** A compromised CA or DNS hijacking can redirect webhooks to an attacker-controlled server. For a financial platform, this is unacceptable.

**Fix:** Add optional certificate pinning via `WEBHOOK_PINNED_CERT` env var. Validate webhook URLs against an allowlist.

---

### CRIT-013: `deriveWebhookKey` Uses a Hardcoded Salt

**File:** `services/api-gateway/internal/application/rest_handler.go:167-174`  
**File:** `services/api-gateway/internal/adapters/http/webhook_dispatcher.go:126-133`

**Problem:** Both files contain an IDENTICAL `deriveWebhookKey` function with a HARDCODED salt:
```go
salt := []byte("sovereign-baas-kernel-webhook-v1")
```

**Why this is embarrassing:** Hardcoded salts defeat the purpose of salting. If the salt is known, rainbow tables become effective. The DRY violation (same function in two files) means a future update will likely only fix one copy.

**Fix:** Extract to `shared/go/pkg/crypto`. Load salt from Vault or environment. Rotate salts periodically.

---

### CRIT-014: `generateDeliveryID` Falls Back to Timestamp on `crypto/rand` Failure

**File:** `services/api-gateway/internal/adapters/http/webhook_dispatcher.go:117-124`

**Problem:**
```go
if _, err := rand.Read(b); err != nil {
    return fmt.Sprintf("dlv-%d", time.Now().UnixNano())
}
```

On `crypto/rand` failure, it falls back to a timestamp-based ID. Timestamps are predictable and can collide.

**Why this is embarrassing:** The "extremely unlikely" comment is wrong. `crypto/rand` CAN fail in containers with depleted entropy. A fallback to predictable IDs is a security regression.

**Fix:** Return the error. Do not deliver webhooks without cryptographically random delivery IDs.

---

### CRIT-015: `tenantScopeMiddleware` Allows Empty TenantID to Bypass Checks

**File:** `services/api-gateway/internal/adapters/http/auth.go:65-86`

**Problem:**
```go
tenantID := chi.URLParam(r, "tenant")
if tenantID == "" {
    next.ServeHTTP(w, r)
    return
}
```

If the URL doesn't contain a `{tenant}` parameter, the tenant scope check is **skipped entirely**.

**Why this is embarrassing:** Any route without a `{tenant}` parameter bypasses tenant isolation. Add a `/admin` route and suddenly it's globally accessible with any valid JWT.

**Fix:** Remove the bypass. All authenticated routes MUST have a tenant scope. Routes without tenants should use a different middleware stack.

---

### CRIT-016: PostgreSQL Health Check Returns Healthy on ALL Errors

**File:** `shared/go/pkg/health/postgres.go:76-87`

**Problem:** `queryReplicationLag` catches ANY error and returns `(0, nil)`:
```go
if err != nil {
    return 0, nil // Fallback: return 0 if we can't determine lag
}
```

Permission denied? Returns 0 (healthy). Connection lost? Returns 0 (healthy). Query timeout? Returns 0 (healthy).

**Why this is embarrassing:** A health check that lies is worse than no health check. During a database outage, Kubernetes will keep routing traffic because the check reports zero lag.

**Fix:** Distinguish "replication not configured" (primary node) from actual errors. Only return `(0, nil)` for the primary case.

---

### CRIT-017: NATS Publisher Mutates Input CloudEvent Struct

**File:** `shared/go/pkg/events/publisher.go:53-68`

**Problem:** `PublishCloudEvent` directly mutates the caller's `ce` parameter:
```go
ce.ID = uuid.Must(uuid.NewV7()).String()
ce.Time = time.Now().UTC()
// ...
```

**Why this is embarrassing:** Mutating input parameters in Go is a dangerous anti-pattern. Callers may reuse the struct or rely on original values. Race conditions in concurrent code.

**Fix:** Make a deep copy before mutating.

---

### CRIT-018: Build System Hides ALL Failures with `|| true`

**File:** `Makefile:107,109,113,115,118,120,126,128`

**Problem:** `lint-all`, `fmt-all`, `vet-all`, and `clean` all use `|| true`. If linting fails, the Makefile exits 0. CI passes. Broken code merges.

**Why this is embarrassing:** This is not a bug — this is a **deliberate choice to ignore quality failures.** No enterprise codebase does this.

**Fix:** Remove ALL `|| true`. If a service must be skipped, use an explicit allowlist.

---

### CRIT-019: Chaincode Templates Use `time.Now()` — Non-Deterministic

**File:** `devtools/templates/*/chaincode.go` (all 6 templates)

**Problem:** Multiple chaincode functions call `time.Now().UTC().Format(time.RFC3339)`. In Hyperledger Fabric, chaincode must be deterministic — all endorsing peers must produce identical read/write sets.

**Why this is embarrassing:** Non-deterministic chaincode causes `MVCC_READ_CONFLICT` or endorsement mismatches. This is **Blockchain 101.**

**Fix:** Use `ctx.GetStub().GetTxTimestamp()` for all timestamps.

---

### CRIT-020: Chaincode Template Tests Reference Non-Existent Types

**File:** `devtools/templates/agricultural-provenance/chaincode_test.go`  
**File:** `devtools/templates/mobile-money-reconciliation/chaincode_test.go`  
**File:** `devtools/templates/supply-chain-invoice/chaincode_test.go`

**Problem:** Test files define mocks for types like `SmartContract`, `AgriculturalBatch`, `MobileTransaction` that do NOT exist in the corresponding `chaincode.go` files. The tests are **guaranteed compilation failures.**

**Why this is embarrassing:** Shipping broken template tests destroys developer trust. A new engineer scaffolding a project immediately hits build failures.

**Fix:** Rewrite all test files to match actual chaincode types. Add CI validation.

---

### CRIT-021: RLS Policies Use `USING (true)` — Complete Bypass

**File:** `migrations/shared/054_storage_tiering.up.sql`, `migrations/shared/052_rbz_daily_digest.up.sql`, `migrations/combined/044_all_enhancements.up.sql`, etc.

**Problem:** At least **18 Row-Level Security policies** use `USING (true)`, meaning any authenticated database connection can read every row.

**Why this is embarrassing:** RLS that allows everything is **security theater**. A compromised service account can exfiltrate regulatory webhooks, checkpoint Merkle roots, and adapter configs.

**Fix:** Replace `USING (true)` with real tenant isolation predicates.

---

### CRIT-022: Kubernetes Manifests Have Zero Security Hardening

**File:** `deployments/k8s/**/*.yaml`

**Problem:**
- No `securityContext` anywhere (containers run as root)
- No `NetworkPolicy` (any pod can reach any other pod)
- No `PodDisruptionBudget` (all replicas can be evicted simultaneously)
- Images use `latest` tag with `imagePullPolicy: Always`

**Why this is embarrassing:** Running financial services as root with no network segmentation is a **regulatory disqualification** in every jurisdiction on Earth.

**Fix:** Add `runAsNonRoot: true`, `readOnlyRootFilesystem: true`, `capabilities: drop: [ALL]`. Pin image digests. Add NetworkPolicies and PDBs.

---

### CRIT-023: Protobufs Have Zero Input Validation

**File:** `api/**/*.proto` (all 46 files)

**Problem:** Not a single `buf.validate` annotation exists. **2,171 fields** (354 `bytes`, 1,817 `string`, 28 `map`) have zero length, format, or range constraints.

**Why this is embarrassing:** A client can send a 2GB payload into any `bytes` field. An empty `tenant_id` is accepted. A 10,000-character error message is accepted. This is a **guaranteed DoS vector.**

**Fix:** Add `buf.build/protovalidate`. Annotate every field.

---

### CRIT-024: Protobufs Have No REST Gateway Annotations

**File:** `api/control/tis/v1/service.proto`, `api/control/compliance/v1/service.proto`, etc.

**Problem:** Zero `google.api.http` annotations. REST mapping must be hand-maintained separately.

**Why this is embarrassing:** Hand-written REST gateways drift from the source of truth. Generated SDKs break. Developer portals show wrong schemas.

**Fix:** Import `google/api/annotations.proto` and annotate every RPC.

---

### CRIT-025: `ArchiveTable` Is an Exported Method That Always Errors

**File:** `shared/go/pkg/archive/archiver.go:83-111`

**Problem:** `ArchiveTable` is an exported API that unconditionally returns `fmt.Errorf("archive implementation requires parquet-go dependency")`.

**Why this is embarrassing:** Shipping a shared library with an exported API that always errors is a **trap for consumers**. It will break production pipelines.

**Fix:** Remove or implement. Do not ship broken exported APIs.

---

### CRIT-026: Docker Compose Uses Weak Default Credentials

**File:** `deployments/docker-compose/dev-infra.yaml`

**Problem:** `POSTGRES_PASSWORD: dev`, `VAULT_DEV_ROOT_TOKEN_ID: dev-token`, `minioadmin/minioadmin`.

**Why this is embarrassing:** Weak credentials in dev configs get cargo-culted into staging and production. There is no `.env.example` or warning.

**Fix:** Remove defaults. Add `.env.example` with strong placeholders and a README warning.

---

### CRIT-027: `checkAccess` Copy-Pasted in Every Chaincode Template

**File:** `devtools/templates/*/chaincode.go` (all 6 templates)

**Problem:** The identical `checkAccess` function is duplicated across all 6 chaincode templates. Any security fix must be applied 6 times.

**Why this is embarrassing:** DRY violations in security code guarantee future vulnerabilities. One template will diverge and harbor a bug.

**Fix:** Extract to a shared `chaincode-common` module.

---

### CRIT-028: Missing `go.work` Breaks Devtools Module Resolution

**File:** `devtools/cmd/baas-devtool/go.mod`

**Problem:** The devtools CLI imports parent module packages but there is no `go.work` file. Fresh clones cannot build the CLI.

**Why this is embarrassing:** A developer tool that cannot be built from a fresh clone is useless.

**Fix:** Add `go.work` or collapse the CLI into the main devtools module.

---

## HIGH SEVERITY FINDINGS

### HIGH-001: Update RPCs Lack FieldMask — Forces Full-Object Overwrites

**File:** `api/control/*/v1/service.proto` (all update endpoints)

**Problem:** Every update endpoint accepts the full message body with no `google.protobuf.FieldMask` for partial updates.

**Fix:** Add `FieldMask update_mask` to all update requests.

---

### HIGH-002: 90% of Migrations Have No Down Migration

**File:** `migrations/clm/`, `migrations/compliance/`, `migrations/factory/`, `migrations/policy/`

**Problem:** Out of 134 migration files, only 14 have `.down.sql` counterparts.

**Fix:** Every `.up.sql` must have a matching `.down.sql`. Test in CI.

---

### HIGH-003: `CREATE TYPE` Is Not Idempotent

**File:** `migrations/shared/002_custom_types.up.sql`

**Problem:** `CREATE TYPE ... AS ENUM` does not use `IF NOT EXISTS`. Rerunning migrations fails.

**Fix:** Wrap in `DO $$ ... IF NOT EXISTS (SELECT 1 FROM pg_type ...) ... END IF; END $$;`

---

### HIGH-004: Missing Indexes on Foreign Key Columns

**File:** `migrations/factory/001_init.up.sql`, `migrations/clm/001_init.up.sql`, etc.

**Problem:** Foreign keys like `channel_id`, `deployment_id`, `package_id` have no explicit index on the child side.

**Fix:** Add `CREATE INDEX idx_<table>_<fk_col> ON <table>(<fk_col>)` for every FK.

---

### HIGH-005: Health Check Framework Has No Per-Checker Timeout

**File:** `shared/go/pkg/health/health.go:37-86`

**Problem:** `AggregateChecker.Check` launches goroutines but never enforces a timeout. A hung checker blocks forever.

**Fix:** Wrap each checker with `context.WithTimeout`.

---

### HIGH-006: Massive Code Duplication in `Check` vs `CheckWithDetails`

**File:** `shared/go/pkg/health/health.go:37-138`

**Problem:** ~50 lines of identical logic duplicated. The comment on line 89 is misleading.

**Fix:** Implement `Check` as `status, _ := ac.CheckWithDetails(ctx); return status`.

---

### HIGH-007: `BuildCanonicalPayload` Has Non-Deterministic Fallback

**File:** `shared/go/pkg/crypto/hash.go:30-49`

**Problem:** The `default` case uses `fmt.Sprintf("%v", v)` which is not deterministic across Go versions.

**Fix:** Remove the `default` case. Return an error for unsupported types.

---

### HIGH-008: Audit Logger Performs Synchronous DB Writes with No Batching

**File:** `shared/go/pkg/audit/audit.go`

**Problem:** `LogEvent` executes an INSERT on every call with no batching or async channel.

**Fix:** Provide an async buffered implementation with circuit breaker.

---

### HIGH-009: Deploy Client Hardcodes Production API Endpoint

**File:** `devtools/internal/deploy/client.go:29`

**Problem:** Defaults to `https://api.baas.zw`.

**Fix:** Remove the default. Return an error if empty.

---

### HIGH-010: Deploy Client Ignores Response Body Read Errors

**File:** `devtools/internal/deploy/client.go:56`

**Problem:** `body, _ := io.ReadAll(resp.Body)` silently discards errors.

**Fix:** Handle the error.

---

### HIGH-011: Package Builder Is Not Cross-Platform

**File:** `devtools/internal/package/builder.go:20`

**Problem:** Uses `/dev/null` which doesn't exist on Windows.

**Fix:** Use `os.DevNull` or a temp file.

---

### HIGH-012: Scaffold Tool Sets Execute Permission on Go Source Files

**File:** `devtools/internal/init/scaffold.go:134-137`

**Problem:** Sets `0755` on `.go` files.

**Fix:** Always use `0644` for source files.

---

### HIGH-013: `QueryBatchHistory` Queries Composite Keys That Were Never Created

**File:** `devtools/templates/agricultural-provenance/chaincode.go:189-209`

**Problem:** Uses `GetStateByPartialCompositeKey` but data was stored with plain string keys.

**Fix:** Use `CreateCompositeKey` when storing, or change query to `GetStateByRange`.

---

### HIGH-014: Dockerfile Templates Run as Root with Outdated Base Image

**File:** `devtools/templates/*/Dockerfile`

**Problem:** Uses `alpine:3.19` (outdated). No `USER` directive. No `HEALTHCHECK`.

**Fix:** Update to `alpine:3.21` or `distroless`. Add non-root user and healthcheck.

---

### HIGH-015: `InMemoryLogger` and `InMemoryPublisher` Are Not Thread-Safe

**File:** `shared/go/pkg/audit/audit.go`, `shared/go/pkg/events/publisher.go`

**Problem:** Appends to slices without mutex protection.

**Fix:** Add `sync.Mutex`.

---

### HIGH-016: Sensitive Chaincode Templates Lack Private Data Collections

**File:** `devtools/templates/healthcare-patient-record/chaincode.go`, `devtools/templates/mobile-money-reconciliation/chaincode.go`

**Problem:** Patient records and mobile money data stored on public ledger.

**Fix:** Use Hyperledger Fabric Private Data Collections.

---

### HIGH-017: `validateSignature` Compares Hex-Encoded Expected Against Raw Header String

**File:** `services/oracle-gateway/internal/adapters/framework/connector/webhook_receiver.go:109-114`

**Problem:** `expected` is hex-encoded but `signature` header may be raw bytes. `hmac.Equal` compares different encodings.

**Fix:** Ensure both sides use the same encoding before comparison.

---

### HIGH-018: TIS `Save` Uses `"system"` as Created By

**File:** `services/tis/internal/adapters/postgresql/tenant_repository.go:44`

**Problem:** `created_by` is hardcoded to `"system"` with a TODO comment.

**Fix:** Pass the actual SPIFFE ID from the request context through the repository interface.

---

### HIGH-019: TIS `UpdateStatus` Query Is Brittle

**File:** `services/tis/internal/adapters/postgresql/tenant_repository.go:101-112`

**Problem:** Uses a subquery `(SELECT COALESCE(MAX(version), 0) + 1 ...)` inside an INSERT. Race conditions under concurrent updates.

**Fix:** Use `FOR UPDATE` or an atomic counter. Or use a dedicated version sequence.

---

### HIGH-020: Bridge `Checkpoint.Validate` Has Incorrect Hash Count Check

**File:** `services/bridge/internal/domain/checkpoint.go:53-56`

**Problem:** `expectedCount := c.EndBlock - c.StartBlock + 1` but `EndBlock` may have been capped to `ledgerHeight - 1` during emission.

**Fix:** Ensure `EndBlock` is recalculated consistently or store the actual expected count.

---

### HIGH-021: Bridge `MerkleTree.computeRoot` Recursively Clones Slices

**File:** `services/bridge/internal/domain/checkpoint.go:91-112`

**Problem:** `level = append([][]byte(nil), level...)` clones the entire slice at every recursion level. O(n log n) memory allocation for a simple tree computation.

**Fix:** Use an iterative approach without cloning.

---

### HIGH-022: Bridge `MerkleTree.Verify` Is Useless

**File:** `services/bridge/internal/domain/checkpoint.go:115-123`

**Problem:** `Verify` checks `string(mt.Leaves[leafIndex]) == string(leafHash)` and `string(mt.Root) == string(root)`. It does NOT verify the Merkle path. A malicious prover can replace any leaf and the check still passes if they also replace the root.

**Fix:** Implement actual Merkle path verification or remove the misleading method.

---

### HIGH-023: Bridge `emitForChannel` Uses `time.Now()` in Signature Data

**File:** `services/bridge/internal/application/checkpoint_emitter.go:181`

**Problem:** `CreatedAt: time.Now().UTC()` is included in the checkpoint struct but NOT in the signed `sigData`. However, `ComputeRowHash` includes `CreatedAt`.

**Fix:** Include `CreatedAt` in `sigData` or exclude it from `ComputeRowHash`.

---

### HIGH-024: API Gateway `handleRegisterWebhook` Returns Secret in Plaintext

**File:** `services/api-gateway/internal/adapters/http/server.go:274-281`

**Problem:** Returns the raw webhook secret in the JSON response. The comment says "Returned once at creation; tenant must store it securely" but there is no rate limiting or audit log of who viewed it.

**Fix:** Log every secret retrieval. Add rate limiting. Consider encrypting at rest.

---

### HIGH-025: API Gateway `handleListWebhooks` Is a Stub

**File:** `services/api-gateway/internal/adapters/http/server.go:283-289`

**Problem:** Returns empty array always. No database query.

**Fix:** Implement actual persistence and querying.

---

### HIGH-026: `ops-dashboard` `handleDashboard` Has No Authentication

**File:** `services/ops-dashboard/internal/adapters/http/server.go:70-87`

**Problem:** The ops dashboard is publicly accessible with no auth. Anyone can view tenant health, certificate status, and action items.

**Fix:** Add authentication middleware. Enforce RBAC.

---

### HIGH-027: `ops-dashboard` `handleAPIActions` Returns Data from `Aggregator` with No Authorization

**File:** `services/ops-dashboard/internal/adapters/http/server.go:111-118`

**Problem:** Same as above — no auth on API endpoints.

**Fix:** Add auth.

---

### HIGH-028: `json_translator.go` `parseArgs` Silently Falls Back to Raw Body

**File:** `services/api-gateway/internal/adapters/http/json_translator.go:94-107`

**Problem:** If the body is not a JSON array, the entire raw body becomes a single argument. A malformed JSON body like `"hello"` becomes a single argument instead of an error.

**Fix:** Return an error for non-array bodies when arrays are expected.

---

### HIGH-029: `json_translator.go` `BuildEvaluateTransactionRequest` Double-Reads Body

**File:** `services/api-gateway/internal/adapters/http/json_translator.go:45-79`

**Problem:** First tries query param `args`, then falls back to reading `r.Body`. But `r.Body` can only be read once. If a previous middleware already consumed it, this returns empty.

**Fix:** Use `io.TeeReader` or read body once in middleware and store in context.

---

### HIGH-030: `auth.go` `JWTClaims` Uses `jwt.RegisteredClaims` but Doesn't Validate `iss`/`aud`/`nbf`

**File:** `services/api-gateway/internal/adapters/http/auth.go:37-62`

**Problem:** Only validates `exp`. `iss`, `aud`, `nbf` are ignored.

**Fix:** Validate all registered claims.

---

### HIGH-031: `auth.go` `HMACJWTValidator` Accepts Weak Signing Methods

**File:** `services/api-gateway/internal/adapters/http/auth.go:43`

**Problem:** `jwt.WithValidMethods([]string{"HS256", "HS384", "HS512"})` accepts all three. HS256 with a short secret is vulnerable to brute force.

**Fix:** Restrict to HS512 only. Enforce minimum secret length.

---

### HIGH-032: `corsMiddleware` Sets `Access-Control-Allow-Credentials: true` Globally

**File:** `services/api-gateway/internal/adapters/http/server.go:395-419`

**Problem:** Credentials are allowed for ALL origins, including localhost. This is a CSRF vector.

**Fix:** Only set `Allow-Credentials` for exact origin matches, not wildcards.

---

### HIGH-033: `isAllowedOrigin` Allows All Localhost During Development

**File:** `services/api-gateway/internal/adapters/http/server.go:421-432`

**Problem:** Default behavior allows `http://localhost:*` and `https://localhost:*`. In production, if `corsOrigins` is empty, this default applies.

**Fix:** Default to DENY ALL. Require explicit configuration.

---

### HIGH-034: `CheckpointEmitter.Start` Uses Fixed 30-Second Ticker

**File:** `services/bridge/internal/application/checkpoint_emitter.go:76-92`

**Problem:** Hardcoded `30 * time.Second` ticker. No configuration. No jitter. If many channels exist, the ticker fires simultaneously for all.

**Fix:** Make interval configurable. Add per-channel jitter.

---

### HIGH-035: `CheckpointEmitter.emitForChannel` Has No Idempotency Check

**File:** `services/bridge/internal/application/checkpoint_emitter.go:105-207`

**Problem:** If the emitter crashes after saving but before publishing, a restart will create a DUPLICATE checkpoint for the same block range.

**Fix:** Check if a checkpoint already exists for the range before creating.

---

## MEDIUM SEVERITY FINDINGS

### MED-001: `NewUUIDv7` Is Absurdly Over-Engineered

**File:** `shared/go/pkg/crypto/uuid.go`

**Problem:** `return uuid.MustParse(uuid.Must(uuid.NewV7()).String()), nil` generates UUID, converts to string, parses back. Returns error that is always nil.

**Fix:** `func NewUUIDv7() uuid.UUID { return uuid.Must(uuid.NewV7()) }`

---

### MED-002: SPIFFE Validator Hardcodes Domain

**File:** `shared/go/pkg/validators/validators.go`

**Problem:** `spiffeIDRegex` hardcodes `baas.zw`.

**Fix:** Make trust domain configurable.

---

### MED-003: `Publish` Ignores Context Cancellation

**File:** `shared/go/pkg/events/publisher.go:44-50`

**Problem:** `ctx` parameter accepted but never used.

**Fix:** Use `js.PublishMsg` with timeout wrapper, or remove `ctx` from signature.

---

### MED-004: `dev-up` Uses Blind `sleep 5`

**File:** `Makefile:18-21`

**Problem:** Race condition. Services may not be ready.

**Fix:** Poll health endpoints until healthy.

---

### MED-005: No Parallelism in `build-all` / `test-all`

**File:** `Makefile:62-97`

**Problem:** Sequential builds waste CI time.

**Fix:** Use `make -j$(nproc)` or `xargs -P`.

---

### MED-006: `writeHealthStatus` Silently Ignores JSON Encode Errors

**File:** `shared/go/pkg/health/health.go:177`

**Problem:** `_ = json.NewEncoder(w).Encode(status)` discards error.

**Fix:** Log the error.

---

### MED-007: Missing `updated_at` on Operational Tables

**File:** `migrations/combined/044_all_enhancements.up.sql`

**Problem:** 29+ tables lack `updated_at`.

**Fix:** Add `updated_at` with auto-update trigger.

---

### MED-008: CHECK Constraints Virtually Absent

**File:** Across 134 migration files

**Problem:** Only 60 CHECK constraints exist. VARCHAR status columns accept any value.

**Fix:** Add CHECK constraints or migrate to enum types.

---

### MED-009: `ComputeHash` Ignores `hash.Write` Error

**File:** `shared/go/pkg/archive/archiver.go:116`

**Problem:** `_, _ = h.Write(data)` discards error.

**Fix:** Handle the error.

---

### MED-010: `health.go` Comment About `Results()` Is Wrong

**File:** `shared/go/pkg/health/health.go:88-90`

**Problem:** Stale comment misleads maintainers.

**Fix:** Delete misleading comment.

---

### MED-011: `grpc.go` Interface Uses `int` Instead of Typed State

**File:** `shared/go/pkg/health/grpc.go`

**Problem:** `GRPCStateReader.GetState() int` loses type safety.

**Fix:** Use `connectivity.State`.

---

### MED-012: `package/builder.go` Hardcodes `docker` Command

**File:** `devtools/internal/package/builder.go`

**Problem:** No way to use `podman`.

**Fix:** Allow `DOCKER_CMD` env var override.

---

### MED-013: `AuditLog` Uses `time.Now()` Instead of Clock Interface

**File:** `shared/go/pkg/audit/audit.go`

**Problem:** Untestable synchronous time dependency.

**Fix:** Inject `clock.Clock` interface.

---

### MED-014: TIS `ListAll` Returns All Tenants Without Max Limit Guard

**File:** `services/tis/internal/application/queries.go:60-64`

**Problem:** If `Limit` is 0 or very large, repository returns unlimited rows.

**Fix:** Cap maximum limit to 1000 in the handler.

---

### MED-015: TIS `ReconstructTenant` Bypasses All Validation

**File:** `services/tis/internal/domain/tenant.go:156-170`

**Problem:** Repository can construct invalid tenants with no validation.

**Fix:** Add validation in `ReconstructTenant` or rename to make danger obvious.

---

### MED-016: Bridge `CheckpointHandler` No Rate Limiting

**File:** `services/bridge/internal/adapters/http/checkpoint_handler.go`

**Problem:** No rate limits on checkpoint queries.

**Fix:** Add per-IP rate limiting.

---

### MED-017: Oracle-Gateway `SFTPWatcher` Name Is Misleading

**File:** `services/oracle-gateway/internal/adapters/framework/connector/sftp_watcher.go`

**Problem:** File is named `sftp_watcher.go` but implements S3/MinIO watching, not SFTP.

**Fix:** Rename to `s3_watcher.go` or `minio_watcher.go`.

---

### MED-018: `WebhookReceiver` `isIPAllowed` Does String Comparison, Not CIDR

**File:** `services/oracle-gateway/internal/adapters/framework/connector/webhook_receiver.go:116-123`

**Problem:** `allowed == ip` compares exact strings. CIDR ranges like `10.0.0.0/8` don't work.

**Fix:** Parse CIDR and use `net.ParseIP` + `net.IPNet.Contains`.

---

### MED-019: `WebhookReceiver` Body Read Has No Size Limit

**File:** `services/oracle-gateway/internal/adapters/framework/connector/webhook_receiver.go:81-86`

**Problem:** `io.ReadAll(r.Body)` can exhaust memory with large payloads.

**Fix:** Use `io.LimitReader(r.Body, maxBodySize)`.

---

### MED-020: `Dispatcher` Retry Uses Quadratic Backoff, Not Exponential

**File:** `services/audit-portal/internal/adapters/webhook/dispatcher.go:105,118`

**Problem:** `time.Duration(n.Retries*n.Retries) * time.Second` is quadratic (1, 4, 9, 16, 25). True exponential backoff is `2^retries`.

**Fix:** Use `time.Duration(math.Pow(2, float64(n.Retries))) * time.Second` or a proper backoff library.

---

### MED-021: `Dispatcher` Does Not Respect `Retry-After` Header

**File:** `services/audit-portal/internal/adapters/webhook/dispatcher.go`

**Problem:** Ignores HTTP `Retry-After` responses.

**Fix:** Parse and respect `Retry-After`.

---

### MED-022: `sanitizeLogValue` Does Not Sanitize URL Passwords

**File:** `services/audit-portal/internal/adapters/webhook/dispatcher.go:132-143`

**Problem:** URLs like `https://user:password@example.com` are logged with credentials intact.

**Fix:** Parse URL and redact `User.Password` before logging.

---

### MED-023: TIS `certificate_lifecycle.go` Is Empty-ish

**File:** `services/tis/internal/application/certificate_lifecycle.go`

**Problem:** Contains a handler struct with no real implementation.

**Fix:** Implement or remove.

---

### MED-024: `ops-dashboard` Template Has Inline CSS and JS

**File:** `services/ops-dashboard/internal/adapters/http/server.go:163-243`

**Problem:** 80-line inline template. No external file. Hard to maintain.

**Fix:** Use `embed` for template files.

---

### MED-025: `api-gateway` `openapi/generator.go` Has No Tests

**File:** `services/api-gateway/internal/adapters/openapi/generator.go`

**Problem:** Complex OpenAPI generation logic with zero test coverage.

**Fix:** Add unit tests.

---

### MED-026: `webhook_repository.go` Is a Stub

**File:** `services/api-gateway/internal/adapters/postgresql/webhook_repository.go`

**Problem:** Likely empty or stubbed. Webhooks have no persistence.

**Fix:** Implement full CRUD.

---

### MED-027: `bridge` `block_fetcher.go` `FetchLedgerHeight` Returns `0, nil` for Missing Channel

**File:** `services/bridge/internal/adapters/orderer/block_fetcher.go:69-78`

**Problem:** Returns `0, nil` instead of an error when channel is not tracked.

**Fix:** Return an error for unknown channels.

---

### MED-028: `bridge` `checkpoint_handler.go` `handleVerify` Does Not Verify Block Hash Count

**File:** `services/bridge/internal/adapters/http/checkpoint_handler.go:160-232`

**Problem:** Accepts any number of block hashes. No count validation against checkpoint range.

**Fix:** Verify `len(req.BlockHashes) == req.EndBlock - req.StartBlock + 1`.

---

### MED-029: `gatewayv1` gRPC Server Does Not Implement `GetChaincodeMetadata`

**File:** `services/api-gateway/internal/adapters/grpc/server.go`

**Problem:** `GetChaincodeOpenAPI` fabricates metadata instead of querying the chaincode.

**Fix:** Implement real chaincode metadata retrieval.

---

### MED-030: `gatewayv1` Error Response Does Not Set gRPC Status Code

**File:** `services/api-gateway/internal/adapters/grpc/server.go:73-87`

**Problem:** On generator error, returns a successful gRPC response containing an error message. The gRPC status code is `OK`.

**Fix:** Return `status.Error(codes.Internal, ...)` instead.

---

### MED-031: TIS `EnrollIdentity` Handler Does Not Check Tenant Status

**File:** `services/tis/internal/application/enroll_identity.go`

**Problem:** Does not verify the tenant is ACTIVE before enrolling an identity.

**Fix:** Add `tenant.CanEnrollIdentity()` check.

---

### MED-032: TIS `RevokeIdentity` Handler Does Not Check if Identity Belongs to Tenant

**File:** `services/tis/internal/application/revoke_identity.go`

**Problem:** No cross-tenant boundary validation. A request with a valid JWT for Tenant A could revoke an identity belonging to Tenant B if the ID is known.

**Fix:** Validate identity belongs to the authenticated tenant.

---

## LOW SEVERITY FINDINGS

### LOW-001: Inconsistent Error Response Formats

**Files:** Multiple services use different error envelope shapes.

**Fix:** Standardize on a single `ErrorResponse` struct across all services.

---

### LOW-002: Missing Package-Level Godoc on Many Files

**Files:** `services/tis/internal/application/*.go`, `services/bridge/internal/domain/*.go`

**Fix:** Add package comments explaining purpose and boundaries.

---

### LOW-003: `TODO` Comments Without Tickets

**Files:** Everywhere

**Problem:** `// TODO: pass actual SPIFFE ID`, `// TODO: add dependency health checks`, etc. No Jira/GitHub issue references.

**Fix:** Convert every TODO to a tracked ticket. Format: `// TODO(#123): description`

---

### LOW-004: `time.Now().UTC().Format(time.RFC3339)` Repeated Everywhere

**Files:** Dozens of locations

**Fix:** Extract to a helper `func FormatTimestamp(t time.Time) string`.

---

### LOW-005: `slog.Default()` Used Instead of Injected Logger

**Files:** `services/tis/internal/application/create_tenant.go:98`, `enroll_identity.go`, etc.

**Problem:** Falls back to global default logger instead of the handler's injected logger.

**Fix:** Store logger in handler struct.

---

### LOW-006: `nethttp` Alias in `main.go` Is Unnecessary

**File:** `services/api-gateway/cmd/api-gateway/main.go:6`

**Problem:** `nethttp "net/http"` alias serves no purpose.

**Fix:** Remove alias.

---

### LOW-007: `dashboardTemplate` Is `template.Must` Which Panics on Error

**Files:** `services/ops-dashboard/internal/adapters/http/server.go`, `services/tis/internal/adapters/http/cert_dashboard.go`

**Problem:** `template.Must` panics on parse error. For embedded templates, this is acceptable but unnecessary.

**Fix:** Use `template.Parse` and handle error gracefully in `init()`.

---

### LOW-008: `responseWriter` in `api-gateway` Does Not Implement `http.Hijacker`

**File:** `services/api-gateway/internal/adapters/http/server.go:435-450`

**Problem:** Wrapped `ResponseWriter` loses `Hijacker` capability.

**Fix:** Implement `http.Hijacker` if the underlying writer supports it.

---

### LOW-009: `chi.URLParam` Results Not Validated

**Files:** Multiple handlers

**Problem:** URL parameters like `tenantID`, `channelID` are used without length/format validation.

**Fix:** Validate URL params (reject empty, max length, character whitelist).

---

### LOW-010: `strings.Contains(arg, "\x00")` Is a Weak Injection Check

**File:** `services/api-gateway/internal/adapters/http/server.go:175`

**Problem:** Only checks for null bytes. Other control characters and Unicode tricks are allowed.

**Fix:** Use a proper input validator.

---

### LOW-011: `ComputeHash` Re-Export Is Confusing

**File:** `shared/go/pkg/audit/audit.go`

**Problem:** `var ComputeHash = crypto.CanonicalHash` re-exports with different name.

**Fix:** Remove. Use `crypto.CanonicalHash` directly.

---

### LOW-012: `Cargo.toml` Workspace Looks Correct but Rust Crates Are Empty

**File:** `Cargo.toml`

**Problem:** No actual Rust source files exist.

**Fix:** Remove empty Rust workspace or implement the crates.

---

### LOW-013: `docs/decisions/ADR-006-implementation-plan.md` Still Marked "Draft"

**File:** `docs/decisions/ADR-006-implementation-plan.md`

**Problem:** Foundational ADR is still draft after code exists.

**Fix:** Finalize and mark Accepted.

---

### LOW-014: `ADR-008` Documents TODOs Instead of Fixing Them

**File:** `docs/decisions/ADR-008-second-deep-audit-remediation.md`

**Problem:** Critical security controls documented as "PARTIALLY ADDRESSED" with TODOs.

**Fix:** Convert to tracked tickets with due dates.

---

### LOW-015: No Operational Runbooks

**File:** `docs/`

**Problem:** No runbooks for failover, cert rotation, incident response.

**Fix:** Create `docs/operations/`.

---

### LOW-016: Inconsistent Documentation Style

**Files:** Multiple docs

**Problem:** Some use tables, some use narrative. Inconsistent.

**Fix:** Adopt a single ADR template.

---

### LOW-017: `api-gateway` `openapi/schema_builder.go` Has No Comments

**File:** `services/api-gateway/internal/adapters/openapi/schema_builder.go`

**Problem:** Complex logic with zero comments.

**Fix:** Add inline comments.

---

### LOW-018: `bridge` `site.go` Is Completely Empty

**File:** `services/bridge/internal/domain/site.go`

**Problem:** Empty file in domain package.

**Fix:** Remove or implement.

---

## Propagation Risk Matrix

| Component | Risk Level | Blast Radius |
|-----------|-----------|--------------|
| `shared/go/pkg/health` | **CRITICAL** | All Go services — false health positives |
| `shared/go/pkg/events` | **CRITICAL** | All Go services — event corruption, lost messages |
| `shared/go/pkg/audit` | **HIGH** | All Go services — sync DB bottleneck |
| `shared/go/pkg/crypto` | **HIGH** | Hash chains — non-deterministic consensus risk |
| `devtools/templates` | **CRITICAL** | Every new chaincode inherits broken tests, non-determinism |
| `Makefile` | **HIGH** | CI/CD — `|| true` hides all quality failures |
| `api-gateway/grpc` | **CRITICAL** | All clients — 100% mock data |
| `tis/application` | **CRITICAL** | Tenant security — fake four-eyes, broken MSP IDs |
| `migrations/rls` | **CRITICAL** | Database — `USING (true)` exposes all rows |
| `deployments/k8s` | **CRITICAL** | Infrastructure — root containers, no network policies |

---

## Recommended Priority Order

### Week 1 — Stop the Bleeding
1. Fix Makefile `|| true` — quality gates must work
2. Remove ALL hardcoded mock data from api-gateway gRPC
3. Fix `generateMSPID` — use hash-based collision-free IDs
4. Fix cert dashboard authentication — no more empty API key bypass
5. Fix TIS `GetCRL` — use real tenant MSP ID
6. Fix TIS `GetMSPTarball` — implement real tar.gz generation

### Week 2 — Security Hardening
7. Implement real four-eyes activation (separate API, pending state)
8. Add TLS to oracle-gateway webhook receiver
9. Fix PostgreSQL health check error swallowing
10. Fix NATS publisher mutation bug
11. Add K8s securityContext, NetworkPolicy, PDB
12. Fix RLS policies — remove `USING (true)`

### Week 3 — Quality & Reliability
13. Fix chaincode template tests and `time.Now()`
14. Add protobuf validation annotations
15. Add REST gateway annotations to protos
16. Fix webhook dispatcher DLQ
17. Fix SFTP watcher unbounded `seen` map
18. Add down migrations for all services

### Month 2 — Production Readiness
19. Implement real api-gateway gRPC client wiring
20. Add operational runbooks
21. Standardize error response formats
22. Add comprehensive integration tests
23. Performance test audit logger batching
24. RBZ compliance review

---

*End of Brutal Audit*
