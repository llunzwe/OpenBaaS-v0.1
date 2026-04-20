# ADR-006 Implementation Plan: Competitive Improvements for Zimbabwe Sovereign BaaS

> **Document Type:** Detailed Implementation Plan
> **Audience:** AI Development Agents, Senior Architects, Engineering Leads
> **Classification:** Internal — Engineering Roadmap
> **Version:** 1.0
> **Last Updated:** 2026-04-19
> **Status:** Draft — Awaiting Review

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Improvement 4.1: Simplified REST Gateway](#2-improvement-41-simplified-rest-gateway)
3. [Improvement 4.2: Chaincode Templates & Developer Toolkit](#3-improvement-42-chaincode-templates--developer-toolkit)
4. [Improvement 4.3: Immutable Ordering Journal](#4-improvement-43-immutable-ordering-journal)
5. [Improvement 4.4: Bridge Resilience with Active-Active Replicas](#5-improvement-44-bridge-resilience)
6. [Improvement 4.5: Self-Healing Control Plane Automation](#6-improvement-45-self-healing-control-plane)
7. [Improvement 4.6: RBZ Real-Time Regulatory Sandbox API](#7-improvement-46-rbz-regulatory-sandbox-api)
8. [Improvement 4.7: Local Systems Integration Adapters](#8-improvement-47-local-systems-integration-adapters)
9. [Improvement 4.8: Simplified Monitoring Dashboard](#9-improvement-48-simplified-monitoring-dashboard)
10. [Improvement 4.9: Cost-Effective Storage Tiering](#10-improvement-49-storage-tiering)
11. [Improvement 4.10: Certificate Lifecycle Simplification](#11-improvement-410-certificate-lifecycle)
12. [Cross-Cutting Concerns](#12-cross-cutting-concerns)
13. [Appendix A: Current State Inventory](#appendix-a-current-state-inventory)

---

## 1. Executive Summary

This plan translates the 10 practical improvement opportunities identified in ADR-006 into concrete, implementable work packages. Each improvement includes:

- **Scope definition** — what is in scope and what is explicitly out of scope
- **Implementation steps** — ordered, file-level tasks
- **New files and directories** — exact paths
- **Existing files to modify** — exact paths
- **Database changes** — migrations required
- **Proto changes** — protobuf additions or modifications
- **Testing strategy** — unit, integration, and acceptance tests
- **Estimated effort** — in engineering days
- **Dependencies** — prerequisites from other improvements
- **Risks and mitigations**

### Roadmap Alignment

| Phase | Timeline | Improvements | Cumulative Effort |
|-------|----------|--------------|-------------------|
| **Phase 2** (Production) | Months 4–6 | 4.1, 4.2, 4.4, 4.10 | ~45 days |
| **Phase 3** (Scale) | Months 7–9 | 4.3, 4.5, 4.8, 4.9 | ~40 days |
| **Phase 4** (Enterprise) | Months 10–12 | 4.6, 4.7 | ~50 days |
| **Total** | Months 4–12 | All 10 | ~135 engineering days |

### Immediate Sprint 0 (Next 30 Days)

1. **SPIKE-001:** Design REST Gateway OpenAPI contract (5 days)
2. **SPIKE-002:** Create 3 chaincode templates with local test scaffolding (5 days)
3. **SPIKE-003:** Implement Merkle checkpoint emitter prototype (5 days)
4. **INFRA-001:** Bootstrap Kubernetes manifests for Bridge replicas (3 days)
5. **INFRA-002:** Set up cert-manager + Vault Agent integration (3 days)

---

## 2. Improvement 4.1: Simplified REST Gateway

**Goal:** Add a lightweight REST-to-gRPC translation layer in front of the API Gateway so Zimbabwean developers can interact with the blockchain using standard HTTP/JSON without Fabric SDK expertise.

**Effort:** 12 engineering days
**Phase:** Phase 2 (Months 4–6)
**Dependencies:** None (extends existing API Gateway)

### 2.1 Scope

**In scope:**
- Auto-generated OpenAPI 3.0 spec from chaincode metadata
- JSON request/response bodies for transaction submission and queries
- Automatic endorsement handling (Gateway selects endorsing peers)
- Webhook callbacks for async transaction completion
- JWT authentication pass-through
- Rate limiting pass-through

**Out of scope:**
- GraphQL (explicitly rejected in ADR-006 §6)
- WebSocket streaming
- Complex API aggregation
- REST-to-SOAP translation

### 2.2 Implementation Steps

#### Step 1: Chaincode Metadata Reflection API (3 days)

Add a new gRPC method to the API Gateway that introspects deployed chaincode and returns metadata:

**New proto:** `api/control/gateway/v1/rest_gateway.proto`
```protobuf
service RESTGatewayService {
  rpc GetChaincodeOpenAPI(GetChaincodeOpenAPIRequest) returns (GetChaincodeOpenAPIResponse);
  rpc SubmitTransactionREST(SubmitTransactionRESTRequest) returns (SubmitTransactionRESTResponse);
  rpc QueryTransactionREST(QueryTransactionRESTRequest) returns (QueryTransactionRESTResponse);
}

message SubmitTransactionRESTRequest {
  common.v1.RequestContext context = 1;
  string channel_id = 2;
  string chaincode_id = 3;
  string function = 4;
  // JSON-encoded args — Gateway deserializes and forwards
  repeated string json_args = 5;
  string webhook_url = 6;
}

message SubmitTransactionRESTResponse {
  oneof result {
    TransactionAccepted accepted = 1;
    common.v1.ErrorResponse error = 2;
  }
}

message TransactionAccepted {
  string transaction_id = 1;
  string status = 2;  // "PENDING", "COMMITTED", "FAILED"
  string webhook_secret = 3;  // HMAC key for webhook verification
}
```

**New file:** `services/api-gateway/internal/domain/rest_gateway.go`
- `RESTGatewayRoute` aggregate
- `ChaincodeMetadata` value object
- `WebhookSubscription` entity

**New file:** `services/api-gateway/internal/application/rest_handler.go`
- `SubmitRESTTransactionHandler`
- `GenerateOpenAPISpecHandler`

**Modified:** `services/api-gateway/internal/adapters/grpc/server.go`
- Register `RESTGatewayService` alongside `APIGatewayService`

#### Step 2: HTTP-to-gRPC Translation Adapter (4 days)

**New file:** `services/api-gateway/internal/adapters/http/server.go`
- Gorilla Mux or Chi router
- `/v1/{tenant}/channels/{channel}/chaincodes/{chaincode}/{function}` → `SubmitTransactionREST`
- `/v1/{tenant}/channels/{channel}/chaincodes/{chaincode}/{function}/query` → `QueryTransactionREST`
- `/v1/{tenant}/openapi` → `GetChaincodeOpenAPI`
- Middleware: JWT extraction, rate limiting header forwarding

**New file:** `services/api-gateway/internal/adapters/http/json_translator.go`
- JSON → protobuf `repeated bytes args` conversion
- Protobuf response → JSON conversion using `protojson.Marshal`

**New file:** `services/api-gateway/internal/adapters/http/webhook_dispatcher.go`
- Async HTTP POST to tenant webhook URLs
- HMAC-SHA256 signature on webhook payload
- Exponential backoff retry (max 5 retries, max 1 hour)
- NATS JetStream as retry queue

**Modified:** `services/api-gateway/cmd/api-gateway/main.go`
- Start both gRPC and HTTP servers
- HTTP server on port 8080 (gRPC remains on 50051)

#### Step 3: OpenAPI Spec Generator (3 days)

**New file:** `services/api-gateway/internal/adapters/openapi/generator.go`
- Reads chaincode metadata from CLM via gRPC
- Generates OpenAPI 3.0 spec with:
  - Path parameters: `channel_id`, `chaincode_id`, `function`
  - Request body: JSON schema derived from chaincode argument types
  - Response: JSON schema derived from chaincode return type
  - Security: Bearer JWT

**New file:** `services/api-gateway/internal/adapters/openapi/schema_builder.go`
- Maps Fabric chaincode types to JSON Schema types:
  - `string` → `{ "type": "string" }`
  - `int` → `{ "type": "integer" }`
  - `bytes` (if base64) → `{ "type": "string", "format": "base64" }`
  - Complex structs → nested `object` schemas

#### Step 4: Integration Testing (2 days)

**New file:** `services/api-gateway/internal/adapters/http/server_test.go`
- Spin up full Gateway + mock Policy Engine + mock Bridge
- Test HTTP POST → gRPC translation
- Test webhook dispatch with HTTP mock server
- Test JWT validation failure paths

### 2.3 Database Changes

**Migration:** `migrations/shared/048_rest_gateway.up.sql`
```sql
CREATE TABLE IF NOT EXISTS shared.webhook_subscriptions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(64) NOT NULL,
    channel_id      VARCHAR(64) NOT NULL,
    chaincode_id    VARCHAR(64) NOT NULL,
    url             VARCHAR(512) NOT NULL,
    secret_hash     BYTEA NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_webhooks_tenant ON shared.webhook_subscriptions(tenant_id, active);
```

### 2.4 Proto Changes

- **New:** `api/control/gateway/v1/rest_gateway.proto`
- **Modified:** `api/control/gateway/v1/service.proto` — add `rest_gateway.proto` import

### 2.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Unit | JSON translator 100%, OpenAPI generator 80% | `json_translator_test.go`, `generator_test.go` |
| Integration | Full HTTP→gRPC→Bridge round-trip | `server_test.go` |
| Acceptance | End-to-end with deployed chaincode | `tests/e2e/rest_gateway_test.go` |

---

## 3. Improvement 4.2: Chaincode Templates & Developer Toolkit

**Goal:** Provide pre-built chaincode templates for common Zimbabwean use cases, plus a simple CLI (`baas-devtool`) to scaffold, test, package, and deploy chaincode locally.

**Effort:** 10 engineering days
**Phase:** Phase 2 (Months 4–6)
**Dependencies:** None

### 3.1 Scope

**In scope:**
- 6 chaincode templates with pre-built access control and event emission
- CLI tool: `baas-devtool init|test|package|deploy`
- Local developer guide with Zimbabwe-specific examples
- Unit test scaffolding with mock Fabric stub

**Out of scope:**
- Visual drag-and-drop App Builder (explicitly rejected in ADR-006 §6)
- IDE extensions (VS Code plugin deferred to Phase 4)

### 3.2 Implementation Steps

#### Step 1: Directory Structure and CLI Skeleton (2 days)

**New directory:** `devtools/`
```
devtools/
├── cmd/baas-devtool/
│   └── main.go
├── internal/
│   ├── init/
│   │   └── scaffold.go
│   ├── test/
│   │   └── runner.go
│   ├── package/
│   │   └── builder.go
│   └── deploy/
│       └── client.go
├── templates/
│   ├── agricultural-provenance/
│   ├── supply-chain-invoice/
│   ├── property-land-registry/
│   ├── educational-credentials/
│   ├── healthcare-patient-record/
│   └── mobile-money-reconciliation/
└── docs/
    └── zimbabwe-developer-guide.md
```

**New file:** `devtools/cmd/baas-devtool/main.go`
- Cobra CLI framework
- Commands: `init`, `test`, `package`, `deploy`
- Configuration from `~/.baas/devtool.yaml`

#### Step 2: Chaincode Templates (5 days)

Each template is a complete, compilable Go module in `devtools/templates/{name}/`.

**Template 1: Agricultural Provenance** (`devtools/templates/agricultural-provenance/`)
- `chaincode.go` — Track coffee/tea/tobacco from farm to export
- `access_control.go` — Tenant-scoped, role-based (farmer, processor, exporter, regulator)
- `events.go` — Emit `BatchCreated`, `StageTransitioned`, `Certified` events
- `models.go` — `Batch`, `Stage`, `Certification` structs
- `chaincode_test.go` — Mock stub tests for all functions
- `baaskernel_integration.go` — Hooks for System Chaincode queries
- `README.md` — Zimbabwe-specific examples (ZimTrade export documentation)

**Template 2: Supply Chain Invoice** (`devtools/templates/supply-chain-invoice/`)
- `chaincode.go` — Purchase orders, delivery notes, invoices
- `access_control.go` — Buyer, supplier, logistics, auditor roles
- `events.go` — `OrderPlaced`, `DeliveryConfirmed`, `InvoicePaid`
- `models.go` — `PurchaseOrder`, `DeliveryNote`, `Invoice`
- `chaincode_test.go`
- `README.md`

**Template 3: Mobile Money Reconciliation** (`devtools/templates/mobile-money-reconciliation/`)
- `chaincode.go` — Transaction matching between EcoCash and merchant ledger
- `access_control.go` — Merchant, mobile money provider, auditor roles
- `events.go` — `TransactionMatched`, `DiscrepancyFound`, `Settled`
- `models.go` — `MobileTransaction`, `LedgerEntry`, `ReconciliationReport`
- `chaincode_test.go`
- `README.md` — ZWL currency handling, RBZ reporting hooks

**Templates 4–6:** Property land registry, educational credentials, healthcare patient record follow the same structure.

**Template common files:** Each template includes:
- `go.mod` with `github.com/hyperledger/fabric-contract-api-go` dependency
- `Dockerfile` for chaincode packaging
- `Makefile` with `test`, `package`, `deploy` targets
- `.gitignore`

#### Step 3: CLI Commands (2 days)

**`baas-devtool init`**
```bash
baas-devtool init --template agricultural-provenance --name coffee-tracker
# Scaffolds ./coffee-tracker/ from template
```

**`baas-devtool test`**
```bash
cd coffee-tracker
baas-devtool test
# Runs `go test ./...` with mock stub
# Validates chaincode compiles and all tests pass
```

**`baas-devtool package`**
```bash
baas-devtool package --label coffee-tracker-v1.0
# Builds chaincode as Docker image
# Generates package tarball for CLM submission
```

**`baas-devtool deploy`**
```bash
baas-devtool deploy \
  --channel ecocash-channel \
  --package coffee-tracker-v1.0.tar.gz \
  --gateway https://api.baas.zw
# Authenticates via JWT
# Submits to CLM via REST Gateway (Improvement 4.1)
```

#### Step 4: Developer Guide (1 day)

**New file:** `devtools/docs/zimbabwe-developer-guide.md`
- Step-by-step: from `baas-devtool init` to deployed chaincode
- ZWL currency handling best practices
- RBZ reporting hook integration
- Common pitfalls for local developers
- Troubleshooting guide

### 3.3 Database Changes

None. Templates are code artifacts, not database entities.

### 3.4 Proto Changes

None. Templates interact via the existing CLM and Gateway APIs.

### 3.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Unit | CLI commands 100% | `scaffold_test.go`, `runner_test.go`, `builder_test.go` |
| Integration | Each template compiles and passes mock stub tests | Template `*_test.go` files |
| Acceptance | End-to-end: init → test → package → deploy | `tests/e2e/devtool_test.go` |

---

## 4. Improvement 4.3: Immutable Ordering Journal

**Goal:** Add cryptographic checkpoint receipts to the Raft WAL so RBZ auditors can independently verify block sequence integrity without platform access.

**Effort:** 8 engineering days
**Phase:** Phase 3 (Months 7–9)
**Dependencies:** None (extends existing Orderer Cluster)

### 4.1 Scope

**In scope:**
- Merkle root hash computed every 100 blocks per channel
- Signed checkpoint stored in PostgreSQL (`orderer.checkpoints`)
- Checkpoint hash included in Compliance Engine RBZ reports
- Simple REST endpoint for RBZ auditors to query checkpoints

**Out of scope:**
- Full QLDB replacement (explicitly rejected in ADR-006 §4.3)
- Separate journal database

### 4.2 Implementation Steps

#### Step 1: Checkpoint Data Model and Protos (2 days)

**New proto:** `api/data/fabric/v1/checkpoint.proto`
```protobuf
syntax = "proto3";
package data.fabric.v1;

import "google/protobuf/timestamp.proto";

message Checkpoint {
  string channel_id = 1;
  uint64 start_block = 2;
  uint64 end_block = 3;
  bytes merkle_root = 4;
  bytes previous_checkpoint_hash = 5;
  bytes orderer_signature = 6;
  string orderer_msp_id = 7;
  google.protobuf.Timestamp created_at = 8;
  bytes block_hashes = 9;  // repeated bytes as a single concatenated field
}
```

**Migration:** `migrations/combined/049_orderer_checkpoints.up.sql`
```sql
CREATE TABLE IF NOT EXISTS orderer.checkpoints (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          VARCHAR(64) NOT NULL,
    start_block         BIGINT NOT NULL,
    end_block           BIGINT NOT NULL,
    merkle_root         BYTEA NOT NULL,
    previous_hash       BYTEA NOT NULL,
    orderer_signature   BYTEA NOT NULL,
    orderer_msp_id      VARCHAR(64) NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    row_hash            BYTEA NOT NULL DEFAULT '\x00',
    prev_hash           BYTEA
);

CREATE INDEX IF NOT EXISTS idx_checkpoints_channel ON orderer.checkpoints(channel_id, end_block DESC);
```

**New file:** `services/bridge/internal/domain/checkpoint.go`
- `Checkpoint` aggregate
- `MerkleTree` value object with `ComputeRoot()` method

#### Step 2: CheckpointEmitter Sidecar (4 days)

**New file:** `services/bridge/internal/application/checkpoint_emitter.go`
- `CheckpointEmitter` — runs as a background goroutine
- Every 100 blocks:
  1. Fetch block hashes for range [N-99, N] from Orderer
  2. Build Merkle tree (SHA-256, binary tree, pad with last hash if odd count)
  3. Sign Merkle root with Orderer identity key (via HSM/Vault)
  4. Compute `previous_checkpoint_hash = SHA-256(previous_checkpoint_row)`
  5. Persist to PostgreSQL
  6. Publish `CheckpointEmitted` NATS event

**New file:** `services/bridge/internal/adapters/postgresql/checkpoint_repository.go`
- `SaveCheckpoint(ctx, checkpoint) error`
- `GetLatestCheckpoint(ctx, channelID) (*Checkpoint, error)`
- `GetCheckpointRange(ctx, channelID, startBlock, endBlock) ([]*Checkpoint, error)`

**New file:** `services/bridge/internal/adapters/orderer/block_fetcher.go`
- `FetchBlockHashes(ctx, channelID, startBlock, endBlock) ([][]byte, error)`
- Uses Fabric Deliver service gRPC

**Modified:** `services/bridge/cmd/bridge/main.go`
- Start `CheckpointEmitter` alongside BridgeProxyService

#### Step 3: Compliance Engine Integration (1 day)

**Modified:** `services/compliance/internal/application/report_generator.go`
- Append latest checkpoint hash to every RBZ report footer
- New report section: "Orderer Checkpoint Attestation"

**Modified:** `api/control/compliance/v1/report.proto`
- Add `bytes orderer_checkpoint_hash = 11;` to `Report` message

#### Step 4: RBZ Auditor Query Endpoint (1 day)

**New file:** `services/bridge/internal/adapters/http/checkpoint_handler.go`
- `GET /v1/checkpoints/{channel_id}` — list checkpoints
- `GET /v1/checkpoints/{channel_id}/{end_block}` — specific checkpoint
- `POST /v1/checkpoints/verify` — verify a block sequence against checkpoint

**Modified:** `services/bridge/cmd/bridge/main.go`
- Start HTTP server on port 8081 for checkpoint queries

### 4.3 Database Changes

- **Migration:** `migrations/combined/049_orderer_checkpoints.up.sql` — `orderer.checkpoints` table
- **Migration:** `migrations/combined/049_orderer_checkpoints.down.sql` — DROP TABLE

### 4.4 Proto Changes

- **New:** `api/data/fabric/v1/checkpoint.proto`
- **Modified:** `api/control/compliance/v1/report.proto` — add checkpoint hash field

### 4.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Unit | Merkle tree computation 100%, signature verification 100% | `checkpoint_test.go`, `merkle_tree_test.go` |
| Integration | Full emit→persist→query cycle | `checkpoint_integration_test.go` |
| Acceptance | RBZ auditor verifies report integrity | `tests/e2e/checkpoint_audit_test.go` |

---

## 5. Improvement 4.4: Bridge Resilience with Active-Active Replicas

**Goal:** Deploy 3 Bridge replicas (one per site) with Kubernetes-native round-robin load balancing to eliminate the Bridge as a single point of failure for governance operations.

**Effort:** 6 engineering days
**Phase:** Phase 2 (Months 4–6)
**Dependencies:** None

### 5.1 Scope

**In scope:**
- Kubernetes Deployment with 3 replicas
- Independent mTLS connections per replica
- PostgreSQL audit log sharing
- Round-robin Service exposure

**Out of scope:**
- Tenant-affinity sharding
- Streaming multiplexing
- Circuit breaker logic inside Bridge

### 5.2 Implementation Steps

#### Step 1: Bridge Kubernetes Manifests (2 days)

**New file:** `deployments/k8s/bridge/deployment.yaml`
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: bridge-proxy
  namespace: bridge
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
  selector:
    matchLabels:
      app: bridge-proxy
  template:
    metadata:
      labels:
        app: bridge-proxy
    spec:
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
            - weight: 100
              podAffinityTerm:
                labelSelector:
                  matchLabels:
                    app: bridge-proxy
                topologyKey: topology.kubernetes.io/zone
      containers:
        - name: bridge
          image: sovereign-baas/bridge:latest
          ports:
            - containerPort: 50051
            - containerPort: 8081  # checkpoint queries (Improvement 4.3)
          env:
            - name: BRIDGE_SITE_ID
              valueFrom:
                fieldRef:
                  fieldPath: spec.nodeName
            - name: POSTGRES_DSN
              valueFrom:
                secretKeyRef:
                  name: bridge-postgres
                  key: dsn
          livenessProbe:
            grpc:
              port: 50051
            initialDelaySeconds: 10
            periodSeconds: 15
          readinessProbe:
            grpc:
              port: 50051
            initialDelaySeconds: 5
            periodSeconds: 5
```

**New file:** `deployments/k8s/bridge/service.yaml`
```yaml
apiVersion: v1
kind: Service
metadata:
  name: bridge-proxy
  namespace: bridge
spec:
  type: ClusterIP
  selector:
    app: bridge-proxy
  ports:
    - name: grpc
      port: 50051
      targetPort: 50051
    - name: http-checkpoint
      port: 8081
      targetPort: 8081
```

**New file:** `deployments/k8s/bridge/hpa.yaml`
```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: bridge-proxy
  namespace: bridge
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: bridge-proxy
  minReplicas: 3
  maxReplicas: 5
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
```

#### Step 2: Bridge Site-Awareness (2 days)

**Modified:** `services/bridge/internal/adapters/grpc/server.go`
- Log site ID with every RPC call
- Tag Prometheus metrics with `site_id` label
- Include `site_id` in audit log entries

**New file:** `services/bridge/internal/domain/site.go`
```go
package domain

type SiteID string

const (
    SiteRackzar   SiteID = "rackzar"
    SiteTelOne    SiteID = "telone"
    SiteThirdSite SiteID = "third-site"
)
```

#### Step 3: mTLS Connection Pooling Per Replica (1 day)

**Modified:** `services/bridge/internal/adapters/fabric/client.go`
- Each replica maintains its own independent mTLS connection pool
- No shared state between replicas
- Connection health checked every 30 seconds

#### Step 4: Health Check and Rollout Testing (1 day)

**New file:** `tests/integration/bridge_resilience_test.go`
- Kill one Bridge pod → verify traffic routes to remaining two
- Rolling update → verify zero-downtime deployment
- Site partition simulation → verify Bridge survives single-site loss

### 5.3 Database Changes

None. Bridge audit logs already go to PostgreSQL.

### 5.4 Proto Changes

None.

### 5.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Integration | Rolling update zero-downtime | `bridge_resilience_test.go` |
| Chaos | Kill pod, verify recovery | `tests/chaos/bridge_chaos_test.go` |
| Load | 3-replica load distribution | `tests/load/bridge_load_test.go` |

---

## 6. Improvement 4.5: Self-Healing Control Plane Automation

**Goal:** Implement Kubernetes-native self-healing using standard primitives (HPA, liveness probes, Patroni, cert-manager) — no custom controllers.

**Effort:** 8 engineering days
**Phase:** Phase 3 (Months 7–9)
**Dependencies:** Improvement 4.4 (Bridge replicas)

### 6.1 Scope

**In scope:**
- Patroni for PostgreSQL auto-failover
- cert-manager + Vault Agent for certificate auto-renewal
- Kubernetes liveness/readiness probes for all services
- HPA for Gateway, Policy Engine, Bridge
- Mirror lag detection via liveness probe

**Out of scope:**
- Custom Platform SRE Controller with CRDs (explicitly rejected in ADR-006 §4.5)

### 6.2 Implementation Steps

#### Step 1: Patroni PostgreSQL HA (2 days)

**New file:** `deployments/k8s/postgresql/patroni-statefulset.yaml`
- 3-node Patroni cluster (primary + 2 replicas)
- etcd for distributed consensus (embedded or separate)
- Automatic failover on primary loss
- Streaming replication to TelOne replica

**New file:** `deployments/k8s/postgresql/patroni-service.yaml`
- Primary service with `role=master` selector
- Replica service with `role=replica` selector

#### Step 2: cert-manager + Vault Agent (2 days)

**New file:** `deployments/k8s/cert-manager/issuer.yaml`
```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: vault-issuer
spec:
  vault:
    server: http://vault.infrastructure.svc:8200
    path: pki/sign/baas-internal
    auth:
      kubernetes:
        role: cert-manager
        mountPath: /v1/auth/kubernetes
        secretRef:
          name: cert-manager-vault-token
          key: token
```

**New file:** `deployments/k8s/cert-manager/certificate.yaml`
```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: bridge-tls
  namespace: bridge
spec:
  secretName: bridge-tls-secret
  issuerRef:
    name: vault-issuer
    kind: ClusterIssuer
  dnsNames:
    - bridge-proxy.bridge.svc.cluster.local
  renewBefore: 720h  # 30 days
```

**Modified:** All service Deployment manifests
- Mount TLS secrets from cert-manager
- Add `vault.hashicorp.com/agent-inject: "true"` annotations for services needing Vault secrets

#### Step 3: Liveness/Readiness Probes (2 days)

**Modified:** All service Deployment manifests
- `services/tis/` — liveness: gRPC health check; readiness: PostgreSQL connection
- `services/api-gateway/` — liveness: HTTP /healthz; readiness: Redis + Policy Engine reachable
- `services/bridge/` — liveness: gRPC health check; readiness: Fabric peer connections active
- `services/policy-engine/` — liveness: gRPC health check; readiness: rule compilation succeeds
- `services/oracle-gateway/` — liveness: HTTP /healthz; readiness: PostgreSQL + NATS reachable
- `services/compliance/` — liveness: gRPC health check; readiness: mirror lag < 5 blocks

**New file:** `shared/go/pkg/health/health.go`
- Standard health check framework for all Go services
- `HealthChecker` interface
- PostgreSQL, Redis, NATS, gRPC health implementations

#### Step 4: HPA for All Control Plane Services (1 day)

**New file:** `deployments/k8s/control-plane/hpa.yaml`
- HPA for: TIS, API Gateway, Policy Engine, Bridge, Oracle Gateway, Compliance
- Metrics: CPU (target 70%), custom metric: request queue depth
- Min replicas: 2 (except Bridge which has 3)
- Max replicas: 10

#### Step 5: Mirror Lag Liveness Probe (1 day)

**Modified:** `services/compliance/internal/adapters/grpc/health.go`
- `MirrorLagHealthCheck` — queries `compliance.mirror_health` table
- If `lag_blocks > 5` for > 60 seconds → return `UNHEALTHY`
- Kubernetes liveness probe restarts pod

### 6.3 Database Changes

None. Patroni uses existing PostgreSQL schema.

### 6.4 Proto Changes

None.

### 6.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Integration | Patroni failover | `tests/integration/patroni_failover_test.go` |
| Integration | cert-manager renewal | `tests/integration/cert_renewal_test.go` |
| Chaos | Kill primary PostgreSQL | `tests/chaos/postgres_chaos_test.go` |
| Acceptance | Full control plane survives single-node loss | `tests/e2e/disaster_recovery_test.go` |

---

## 7. Improvement 4.6: RBZ Real-Time Regulatory Sandbox API

**Goal:** Provide RBZ with a dedicated read-only streaming endpoint: auditor portal, webhook subscriptions, and daily digest API.

**Effort:** 15 engineering days
**Phase:** Phase 4 (Months 10–12)
**Dependencies:** Improvements 4.3 (checkpoints), 4.5 (self-healing)

### 7.1 Scope

**In scope:**
- RBZ Auditor Portal (simple web dashboard)
- Webhook push notifications for RBZ
- Daily Digest REST API (JSON/CSV)
- RBZ-specific X.509 certificates with `RBZ-Auditor` role

**Out of scope:**
- Compliance-as-Code rule engines
- Natural language query interfaces
- Automated suspension triggers

### 7.2 Implementation Steps

#### Step 1: RBZ Identity and Role Model (2 days)

**Modified:** `api/control/tis/v1/tenant.proto`
- Add `RBZ_AUDITOR = 10` to `IdentityRole` enum
- Add `rbz_auditor_cert` field to `Tenant` (for RBZ-specific certificate chain)

**Migration:** `migrations/tis/050_rbz_identity.up.sql`
```sql
ALTER TABLE tis.identities ADD COLUMN IF NOT EXISTS rbz_auditor_level VARCHAR(16);
-- VALUES: 'readonly', 'supervisor', 'investigator'
```

#### Step 2: RBZ Auditor Portal Backend (4 days)

**New directory:** `services/rbz-portal/`
```
services/rbz-portal/
├── cmd/rbz-portal/
│   └── main.go
├── internal/
│   ├── domain/
│   │   └── audit_view.go
│   ├── application/
│   │   ├── tenant_overview_handler.go
│   │   ├── transaction_volume_handler.go
│   │   ├── sanctions_alert_handler.go
│   │   └── certificate_timeline_handler.go
│   └── adapters/
│       ├── http/
│       │   ├── server.go
│       │   ├── dashboard_handler.go
│       │   └── static/
│       │       ├── index.html
│       │       ├── style.css
│       │       └── dashboard.js
│       ├── postgresql/
│       │   └── audit_repository.go
│       └── webhook/
│           └── dispatcher.go
```

**New file:** `services/rbz-portal/internal/domain/audit_view.go`
- `TenantOverview` — ID, legal name, status, transaction volume, certificate expiry
- `SanctionsAlert` — matched identifier, transaction ID, confidence score
- `CertificateTimeline` — MSP ID, cert type, expiry date, days remaining

**New file:** `services/rbz-portal/internal/adapters/http/dashboard_handler.go`
- `GET /dashboard` — HTML dashboard (server-rendered, no JS framework)
- `GET /api/tenants` — JSON list of active tenants
- `GET /api/alerts` — JSON sanctions alerts
- `GET /api/certificates` — JSON certificate timeline

#### Step 3: RBZ Webhook Subscriptions (3 days)

**Modified:** `api/shared/v1/webhook.proto`
- Add `RBZ_WEBHOOK` event category

**New file:** `services/rbz-portal/internal/adapters/webhook/dispatcher.go`
- Pushes events to RBZ-registered HTTPS endpoints
- Events: `TenantOnboarded`, `PolicyViolation`, `LargeTransaction`, `SanctionsMatch`
- HMAC-SHA256 signature verification
- Retry with exponential backoff

**Migration:** `migrations/shared/051_rbz_webhooks.up.sql`
```sql
CREATE TABLE IF NOT EXISTS shared.rbz_webhook_subscriptions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscriber_id   VARCHAR(64) NOT NULL,  -- RBZ department code
    url             VARCHAR(512) NOT NULL,
    event_types     TEXT[] NOT NULL,
    secret_hash     BYTEA NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

#### Step 4: Daily Digest API (3 days)

**New file:** `services/rbz-portal/internal/application/digest_handler.go`
- Nightly cron job (Kubernetes CronJob)
- Pre-computes:
  - Total transaction volume per tenant
  - New sanctions matches
  - Policy violations by type
  - Certificate expiries in next 30 days
- Stores in `shared.rbz_daily_digest` table

**New file:** `services/rbz-portal/internal/adapters/http/digest_handler.go`
- `GET /api/digest/latest` — JSON
- `GET /api/digest/{date}` — JSON or CSV (`?format=csv`)
- `GET /api/digest/{date}/download` — PDF report (simple, server-rendered)

**Migration:** `migrations/shared/052_rbz_daily_digest.up.sql`
```sql
CREATE TABLE IF NOT EXISTS shared.rbz_daily_digest (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    digest_date     DATE NOT NULL UNIQUE,
    tenant_summary  JSONB NOT NULL,
    alert_summary   JSONB NOT NULL,
    cert_summary    JSONB NOT NULL,
    checkpoint_hash BYTEA,  -- from Improvement 4.3
    generated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

#### Step 5: Portal Frontend (3 days)

**New file:** `services/rbz-portal/internal/adapters/http/static/index.html`
- Simple HTML with no JavaScript framework
- Sections: Platform Health, Tenant Overview, RBZ Alerts, Site Status, Action Items
- Color coding: Green/Yellow/Red
- Works on low-bandwidth connections

### 7.3 Database Changes

- `migrations/tis/050_rbz_identity.up.sql`
- `migrations/shared/051_rbz_webhooks.up.sql`
- `migrations/shared/052_rbz_daily_digest.up.sql`

### 7.4 Proto Changes

- **Modified:** `api/control/tis/v1/tenant.proto` — add RBZ auditor role
- **Modified:** `api/shared/v1/webhook.proto` — add RBZ event category

### 7.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Unit | Digest computation 100%, webhook dispatch 100% | `digest_handler_test.go`, `dispatcher_test.go` |
| Integration | Full portal → database → webhook cycle | `portal_integration_test.go` |
| Security | RBZ role cannot write | `rbz_rbac_test.go` |
| Acceptance | RBZ auditor views dashboard and downloads digest | `tests/e2e/rbz_portal_test.go` |

---

## 8. Improvement 4.7: Local Systems Integration Adapters

**Goal:** Build pre-configured Oracle Gateway adapters for common Zimbabwean systems: EcoCash, ZIMRA, NRB, MoHCC, ZIMSEC, local ERPs, and USSD gateways.

**Effort:** 20 engineering days
**Phase:** Phase 4 (Months 10–12)
**Dependencies:** Improvement 4.6 (RBZ webhook infrastructure)

### 8.1 Scope

**In scope:**
- 7 lightweight adapters as stateless microservices
- Poll or webhook-based ingestion
- Standardized payload format for Oracle Gateway
- NATS JetStream retry queue

**Out of scope:**
- Generic ETL pipelines
- Complex message transformation buses
- Bidirectional sync engines

### 8.2 Implementation Steps

#### Step 1: Adapter Framework (3 days)

**New directory:** `services/oracle-gateway/adapters/`
```
services/oracle-gateway/adapters/
├── framework/
│   ├── adapter.go          # Adapter interface
│   ├── poller.go           # Polling base
│   ├── webhook_receiver.go # Webhook base
│   └── payload_builder.go  # Standardized Oracle payload
├── ecocash/
├── onemoney/
├── telecash/
├── zimra/
├── nrb-deeds/
├── mohcc/
├── zimsec/
├── generic-erp/
└── ussd-gateway/
```

**New file:** `services/oracle-gateway/adapters/framework/adapter.go`
```go
type Adapter interface {
    Name() string
    Start(ctx context.Context) error
    Stop() error
    Health() HealthStatus
}

type Poller interface {
    Adapter
    PollInterval() time.Duration
    Fetch() ([]ExternalRecord, error)
}

type WebhookReceiver interface {
    Adapter
    ValidateSignature(r *http.Request) error
    ParsePayload(body []byte) (*ExternalRecord, error)
}
```

**New file:** `services/oracle-gateway/adapters/framework/payload_builder.go`
- Builds standardized `OraclePayload` protobuf
- Adds timestamp, source ID, sequence number, attestation hash

#### Step 2: Mobile Money Adapters (4 days)

**New file:** `services/oracle-gateway/adapters/ecocash/adapter.go`
- Polls EcoCash API every 30 seconds for transaction confirmations
- Maps EcoCash transaction fields to `OraclePayload`
- Uses HMAC-SHA256 for payload signing

**New file:** `services/oracle-gateway/adapters/onemoney/adapter.go`
- Same pattern for OneMoney

**New file:** `services/oracle-gateway/adapters/telecash/adapter.go`
- Same pattern for Telecash

#### Step 3: Government System Adapters (5 days)

**New file:** `services/oracle-gateway/adapters/zimra/adapter.go`
- Webhook receiver for customs declarations
- Validates ZIMRA digital signature
- Maps declaration fields to `OraclePayload`

**New file:** `services/oracle-gateway/adapters/nrb-deeds/adapter.go`
- Polls NRB property transfer API daily
- Maps deed transfer records to `OraclePayload`

**New file:** `services/oracle-gateway/adapters/mohcc/adapter.go`
- Webhook receiver for medical aid claims
- HIPAA-style consent verification
- Maps claim fields to `OraclePayload`

**New file:** `services/oracle-gateway/adapters/zimsec/adapter.go`
- Polls ZIMSEC certificate registry weekly
- Maps certificate records to `OraclePayload`

#### Step 4: Generic ERP and USSD Adapters (4 days)

**New file:** `services/oracle-gateway/adapters/generic-erp/adapter.go`
- Watches CSV/JSON file drops in MinIO bucket
- Parses and validates rows
- Maps to `OraclePayload`
- Configurable field mapping via YAML

**New file:** `services/oracle-gateway/adapters/ussd-gateway/adapter.go`
- HTTP receiver for USSD gateway callbacks
- Simple request/response mapping
- Validates USSD session token

#### Step 5: Adapter Registry and Deployment (4 days)

**New file:** `services/oracle-gateway/adapters/framework/registry.go`
- Dynamic adapter loading from configuration
- Health check aggregation across all adapters
- Metrics exposition (Prometheus)

**New file:** `deployments/k8s/oracle-gateway/adapters-configmap.yaml`
- Per-adapter configuration (endpoints, credentials, poll intervals)

**Modified:** `services/oracle-gateway/cmd/oracle-gateway/main.go`
- Load and start all configured adapters
- Graceful shutdown on SIGTERM

### 8.3 Database Changes

**Migration:** `migrations/oracle/053_adapter_configs.up.sql`
```sql
CREATE TABLE IF NOT EXISTS oracle.adapter_configs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    adapter_type    VARCHAR(64) NOT NULL,
    name            VARCHAR(128) NOT NULL,
    configuration   JSONB NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### 8.4 Proto Changes

None. Adapters use existing `OraclePayload` and `OracleSource` types.

### 8.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Unit | Each adapter's parse/validate logic 100% | `*_adapter_test.go` |
| Integration | Adapter → Oracle Gateway → Bridge → Data Plane | `adapter_integration_test.go` |
| Mock | External system mocks (EcoCash, ZIMRA) | `mocks/ecocash_server.go` |
| Acceptance | End-to-end mobile money confirmation on-chain | `tests/e2e/ecocash_adapter_test.go` |

---

## 9. Improvement 4.8: Simplified Monitoring Dashboard

**Goal:** Build a single-pane operations dashboard optimized for local SRE teams — simple status, action items, no investigative tooling.

**Effort:** 6 engineering days
**Phase:** Phase 3 (Months 7–9)
**Dependencies:** Improvement 4.5 (self-healing infrastructure)

### 9.1 Scope

**In scope:**
- Single HTML dashboard (no JS framework)
- Platform health (Green/Yellow/Red)
- Tenant overview
- RBZ alerts
- Site status
- Action items list

**Out of scope:**
- Distributed tracing UIs
- Log analytics exploration
- Multi-dimensional metric slicing

### 9.2 Implementation Steps

#### Step 1: Dashboard Backend (3 days)

**New directory:** `services/ops-dashboard/`
```
services/ops-dashboard/
├── cmd/ops-dashboard/
│   └── main.go
├── internal/
│   ├── domain/
│   │   └── dashboard.go
│   ├── application/
│   │   └── health_aggregator.go
│   └── adapters/
│       ├── http/
│       │   ├── server.go
│       │   └── static/
│       ├── prometheus/
│       │   └── metrics_client.go
│       └── postgresql/
│           └── status_repository.go
```

**New file:** `services/ops-dashboard/internal/application/health_aggregator.go`
- Queries Prometheus for service health
- Queries PostgreSQL for tenant status, certificate expiry
- Computes overall health: Green (all healthy), Yellow (warnings), Red (critical)

**New file:** `services/ops-dashboard/internal/adapters/prometheus/metrics_client.go`
- Simple PromQL client
- Queries: `up{job=~"tis|gateway|bridge|policy"}`, `hyperledger_fabric_block_height`

#### Step 2: Dashboard Frontend (2 days)

**New file:** `services/ops-dashboard/internal/adapters/http/static/index.html`
```html
<!DOCTYPE html>
<html>
<head><title>BaaS Operations Dashboard</title>
<style>
  .green { background: #2ecc71; }
  .yellow { background: #f1c40f; }
  .red { background: #e74c3c; color: white; }
  table { border-collapse: collapse; width: 100%; }
  th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
</style>
</head>
<body>
  <h1>Sovereign BaaS — Operations Dashboard</h1>
  <section id="platform-health">
    <h2>Platform Health</h2>
    <div class="status {{.PlatformHealth}}">{{.PlatformHealth}}</div>
  </section>
  <section id="tenants">
    <h2>Tenant Overview</h2>
    <table>...</table>
  </section>
  <section id="alerts">
    <h2>RBZ Alerts</h2>
    <table>...</table>
  </section>
  <section id="sites">
    <h2>Site Status</h2>
    <table>...</table>
  </section>
  <section id="actions">
    <h2>Action Items</h2>
    <ul>...</ul>
  </section>
  <meta http-equiv="refresh" content="30">
</body>
</html>
```

- Server-rendered Go templates
- Auto-refresh every 30 seconds
- Works on low-bandwidth connections
- No JavaScript frameworks

#### Step 3: Action Items Engine (1 day)

**New file:** `services/ops-dashboard/internal/application/action_items.go`
- Generates explicit action items:
  - "Renew {msp_id} admin cert by {date}"
  - "Review sanctions match #{id}"
  - "Investigate mirror lag on {channel}"
- Sorted by urgency

### 9.3 Database Changes

None. Dashboard queries existing tables.

### 9.4 Proto Changes

None.

### 9.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Unit | Health aggregation logic 100% | `health_aggregator_test.go` |
| Integration | Dashboard renders with live Prometheus | `dashboard_integration_test.go` |
| Acceptance | SRE views dashboard and identifies action item | `tests/e2e/ops_dashboard_test.go` |

---

## 10. Improvement 4.9: Cost-Effective Storage Tiering

**Goal:** Implement hot/warm/cold storage tiering for 7-year retention using locally available infrastructure.

**Effort:** 6 engineering days
**Phase:** Phase 3 (Months 7–9)
**Dependencies:** None

### 10.1 Scope

**In scope:**
- Automated hot→warm migration (PostgreSQL → MinIO Parquet)
- Warm→cold manual approval workflow
- Compression: Snappy for warm, Gzip for cold
- Nightly cron job

**Out of scope:**
- Cloud glacier archival
- Cross-border replication
- AI-driven lifecycle management

### 10.2 Implementation Steps

#### Step 1: Tiered Storage Data Model (1 day)

**Migration:** `migrations/shared/054_storage_tiering.up.sql`
```sql
CREATE TYPE storage_tier AS ENUM ('hot', 'warm', 'cold');

CREATE TABLE IF NOT EXISTS shared.storage_tier_registry (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    table_name      VARCHAR(128) NOT NULL,
    partition_key   VARCHAR(64) NOT NULL,
    partition_value VARCHAR(64) NOT NULL,
    tier            storage_tier NOT NULL DEFAULT 'hot',
    location        VARCHAR(512) NOT NULL,  -- PostgreSQL table or MinIO path
    compressed_size BIGINT,
    original_size   BIGINT,
    moved_at        TIMESTAMPTZ,
    moved_by        TEXT,
    checksum        BYTEA,
    retention_until DATE NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_storage_tier ON shared.storage_tier_registry(tier, retention_until);
CREATE INDEX IF NOT EXISTS idx_storage_table ON shared.storage_tier_registry(table_name, partition_value);
```

#### Step 2: Archiver Job (3 days)

**New file:** `shared/go/pkg/archive/archiver.go`
- `ArchiveTable(ctx, tableName, partitionColumn, cutoffDate) error`
- Reads from PostgreSQL in batches
- Writes to Parquet files using `github.com/xitongsys/parquet-go`
- Compression: Snappy for warm tier
- Uploads to MinIO
- Verifies checksum
- Deletes from PostgreSQL (soft delete with tombstone)

**New file:** `shared/go/pkg/archive/parquet_writer.go`
- Schema inference from PostgreSQL column types
- Type mapping:
  - `VARCHAR` → `UTF8`
  - `INT` → `INT32`
  - `BIGINT` → `INT64`
  - `TIMESTAMPTZ` → `INT64` (Unix micros)
  - `BYTEA` → `BYTE_ARRAY`
  - `JSONB` → `UTF8`

**New file:** `cmd/archive-job/main.go`
- Kubernetes CronJob running nightly at 02:00
- Configurable tables and retention policies via YAML
- Logs to structured JSON

#### Step 3: Cold Storage Approval Workflow (1 day)

**New file:** `shared/go/pkg/archive/cold_storage.go`
- After 2 years in warm tier, generates approval request
- Emails compliance officer (simple SMTP)
- On approval: compresses with Gzip, moves to offline tape/WORM disk
- On rejection: extends warm tier retention by 6 months

#### Step 4: Restore API (1 day)

**New file:** `services/compliance/internal/adapters/http/restore_handler.go`
- `POST /v1/admin/restore` — request warm data restore
- `GET /v1/admin/restore/{id}/status` — check restore progress
- Restores Parquet from MinIO back to temporary PostgreSQL table
- Available for 30 days, then re-archived

### 10.3 Database Changes

- `migrations/shared/054_storage_tiering.up.sql`

### 10.4 Proto Changes

None.

### 10.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Unit | Parquet writer 100%, archiver 80% | `archiver_test.go`, `parquet_writer_test.go` |
| Integration | PostgreSQL → Parquet → MinIO round-trip | `archive_integration_test.go` |
| Acceptance | Restore archived data and query it | `tests/e2e/archive_restore_test.go` |

---

## 11. Improvement 4.10: Certificate Lifecycle Simplification

**Goal:** Ensure certificates can survive extended offline periods common in Zimbabwe through extended grace periods, offline CRL caching, emergency manual renewal, and a certificate dashboard.

**Effort:** 5 engineering days
**Phase:** Phase 2 (Months 4–6)
**Dependencies:** None

### 11.1 Scope

**In scope:**
- Extended grace periods (60 days human, 14 days service)
- Offline CRL caching (48 hours minimum)
- Emergency manual renewal with offline CSRs
- Certificate expiry dashboard

**Out of scope:**
- Distributed HSM federation
- Threshold BLS signatures
- Automated HSM failover across continents

### 11.2 Implementation Steps

#### Step 1: Extended Grace Periods (1 day)

**Modified:** `services/tis/internal/domain/identity.go`
```go
const (
    HumanCertificateGracePeriod    = 60 * 24 * time.Hour  // 60 days
    ServiceCertificateGracePeriod  = 14 * 24 * time.Hour  // 14 days
)
```

**Modified:** `services/tis/internal/application/renew_identity.go`
- Check grace period before hard rejection
- Log warning at 90, 60, 30 days before expiry

#### Step 2: Offline CRL Caching (1 day)

**Modified:** `api/control/tis/v1/service.proto`
- Add `CRLCachingPolicy` message:
```protobuf
message CRLCachingPolicy {
  uint64 min_cache_duration_hours = 1;  // 48 hours
  bool allow_stale_on_unreachable = 2;   // true
  uint64 max_staleness_hours = 3;        // 72 hours
}
```

**Modified:** `services/tis/internal/adapters/grpc/server.go`
- `GetCRL` returns cached CRL if Bridge is unreachable
- Cache stored in PostgreSQL `tis.crl_cache` table

**Migration:** `migrations/tis/055_crl_cache.up.sql`
```sql
CREATE TABLE IF NOT EXISTS tis.crl_cache (
    msp_id          VARCHAR(64) PRIMARY KEY,
    crl_der         BYTEA NOT NULL,
    generated_at    TIMESTAMPTZ NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    cached_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

#### Step 3: Emergency Manual Renewal (1 day)

**New file:** `services/tis/internal/application/emergency_renewal.go`
- `EmergencyRenewalHandler` — manual renewal path
- Accepts pre-generated CSR from physical safe
- Signs with offline intermediate CA key (stored in HSM backup)
- Logs emergency renewal for audit
- Requires dual authorization (2 of 3 security officers)

**New file:** `services/tis/internal/adapters/grpc/emergency_renewal_handler.go`
- `EmergencyRenewIdentity` RPC
- Validates dual authorization signatures
- Returns emergency certificate

#### Step 4: Certificate Dashboard (2 days)

**New file:** `services/tis/internal/adapters/http/cert_dashboard.go`
- `GET /certs` — HTML dashboard
- Sorted by expiry date (ascending)
- Color coding:
  - Red: < 30 days
  - Yellow: 30–60 days
  - Green: > 60 days
- Shows: MSP ID, cert type, expiry date, days remaining, auto-renewal status

**Modified:** `services/tis/cmd/tis/main.go`
- Start HTTP server on port 8080 alongside gRPC

### 11.3 Database Changes

- `migrations/tis/055_crl_cache.up.sql`

### 11.4 Proto Changes

- **Modified:** `api/control/tis/v1/service.proto` — add `CRLCachingPolicy`, `EmergencyRenewIdentityRequest/Response`

### 11.5 Testing Strategy

| Test Type | Coverage Target | Files |
|-----------|-----------------|-------|
| Unit | Grace period logic 100%, emergency renewal 100% | `renew_identity_test.go`, `emergency_renewal_test.go` |
| Integration | CRL cache hit/miss | `crl_cache_integration_test.go` |
| Acceptance | SRE views dashboard and triggers emergency renewal | `tests/e2e/cert_dashboard_test.go` |

---

## 12. Cross-Cutting Concerns

### 12.1 Proto Evolution Strategy

All proto changes must follow these rules:
1. Never remove fields — use `reserved` for deprecated fields
2. Never change field numbers
3. New fields get the next available number
4. All new messages need `go_package` option
5. Run `buf generate` and `buf lint` before committing
6. Update `gen/go/go.mod` if new dependencies are needed

### 12.2 Migration Strategy

All database changes:
1. Use `IF NOT EXISTS` for idempotent application
2. Include corresponding `.down.sql` for rollback
3. Follow naming: `{sequence}_{description}.up.sql` / `.down.sql`
4. Test with `make dev-clean && make dev-up && make migrate-all-up`
5. Large migrations (> 1M rows affected) require batching

### 12.3 Testing Strategy

| Layer | Target Coverage | Tools |
|-------|-----------------|-------|
| Domain | 100% | Go test, table-driven tests |
| Application | 90% | Go test, mock adapters |
| Adapters | 80% | Go test, test containers (PostgreSQL, Redis, NATS) |
| Integration | Critical paths only | Docker Compose, `tests/integration/` |
| E2E | Happy path + 3 error paths | `tests/e2e/`, ephemeral infrastructure |
| Chaos | Single-node failure per quarter | `tests/chaos/`, Kubernetes disruption |

### 12.4 Observability Requirements

Every new service must expose:
- `/{service}/metrics` — Prometheus metrics (latency, errors, throughput)
- `/{service}/healthz` — Kubernetes liveness probe
- `/{service}/readyz` — Kubernetes readiness probe
- Structured JSON logs to stdout (collected by Loki)

### 12.5 Security Requirements

Every new RPC endpoint must:
- Validate `RequestContext` (SPIFFE ID, correlation ID)
- Enforce tenant isolation (RLS policies in PostgreSQL)
- Log all access for audit (7-year retention)
- Use mTLS for inter-service communication
- Store secrets in Vault (never in code or config files)

### 12.6 Documentation Requirements

Every improvement must include:
- `docs/control-plane/` or `docs/data-plane/` update
- README in new service directory
- ADR update if architecture changes
- Runbook update for operational procedures

---

## Appendix A: Current State Inventory

### Existing Services (Built)

| Service | Language | Status | Has Code | Has Tests |
|---------|----------|--------|----------|-----------|
| TIS | Go | Functional | ✅ | ✅ |
| API Gateway | Go | Scaffolded | ⚠️ Empty packages | ❌ |
| Bridge | Go | Scaffolded | ⚠️ Empty packages | ❌ |
| CLM | Go | Scaffolded | ⚠️ Empty packages | ❌ |
| Policy Engine | Rust | Scaffolded | ⚠️ Empty packages | ❌ |
| Oracle Gateway | Rust | Scaffolded | ⚠️ Empty packages | ❌ |
| Compliance | — | Scaffolded | ❌ No go.mod | ❌ |
| Network Factory | Go | Scaffolded | ⚠️ Empty packages | ❌ |

### Existing Infrastructure

| Component | Technology | Status |
|-----------|------------|--------|
| PostgreSQL | 16-alpine | ✅ Running (port 5434) |
| NATS | 2-alpine | ✅ Running (port 4222) |
| Redis | 7-alpine | ✅ Running (port 6379) |
| MinIO | latest | ✅ Running (port 9000) |
| Vault | 1.15 | ✅ Running (port 8200) |
| Prometheus | — | ❌ Not deployed |
| Grafana | — | ❌ Not deployed |
| cert-manager | — | ❌ Not deployed |
| Kubernetes | — | ❌ Not deployed (docker-compose only) |

### Existing Protos

| Package | Files | Messages | Status |
|---------|-------|----------|--------|
| common.v1 | 5 | ~30 | ✅ Stable |
| control.bridge.v1 | 2 | ~25 | ✅ Stable |
| control.clm.v1 | 2 | ~35 | ✅ Stable |
| control.factory.v1 | 3 | ~30 | ✅ Stable |
| control.gateway.v1 | 1 | ~25 | ✅ Stable |
| control.oracle.v1 | 3 | ~25 | ✅ Stable |
| control.policy.v1 | 2 | ~30 | ✅ Stable |
| control.tis.v1 | 6 | ~40 | ✅ Stable |
| control.compliance.v1 | 3 | ~20 | ✅ Stable |
| data.fabric.v1 | 11 | ~60 | ✅ Stable |
| shared.v1 | 3 | ~15 | ✅ Stable |

---

*End of Implementation Plan*
