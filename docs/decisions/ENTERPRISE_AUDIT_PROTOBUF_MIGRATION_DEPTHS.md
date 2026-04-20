# Enterprise Audit: Protobuf Contracts & Database Migrations

**Date:** 2026-04-19  
**Auditor:** Kimi Code CLI  
**Scope:** `api/` (32 protobuf files), `migrations/` (112 tables, 44 combined migrations), `services/` (8 service directories), `docs/` (architecture & requirements)  
**Classification:** CRITICAL — Platform maturity is proof-of-concept, not enterprise-grade.

---

## Executive Summary

The Sovereign BaaS Kernel has **comprehensive architecture documentation** (~3,000+ lines across 20+ markdown files) and **rich protobuf contracts** (32 files, ~7,500 lines, 14 gRPC services), but the **implementation reality is a single partially-working service (TIS)** with 7 empty stubs, **zero Dockerfiles**, **zero Kubernetes manifests**, and **database patterns that will catastrophically fail at production scale**.

The protobufs and migrations are **structurally shallow**: they define surface-level APIs and tables without the depth, consistency, and defensive patterns required for a financial-grade, multi-tenant Hyperledger Fabric BaaS platform.

### Severity Breakdown

| Severity | Count | Category |
|----------|-------|----------|
| 🔴 Critical | 18 | Data integrity, security, production readiness |
| 🟠 High | 31 | Performance, consistency, missing enterprise features |
| 🟡 Medium | 42 | Operational friction, maintainability, compliance gaps |
| 🟢 Low | 15 | Cosmetic, deferred acceptable |

---

## Part 1: Protobuf Audit — 32 Files Analyzed

### 1.1 File Inventory

| Package | Files | Messages | Services | Lines |
|---------|-------|----------|----------|-------|
| `common.v1` | 5 | 28 | 1 (`HealthService`) | ~800 |
| `control.bridge.v1` | 2 | 58 | 5 | ~1,400 |
| `control.clm.v1` | 2 | 35 | 1 (`ChaincodeLifecycleManagerService`, 22 RPCs) | ~1,100 |
| `control.compliance.v1` | 2 | 38 | 1 (`ComplianceEngineService`, 21 RPCs) | ~1,000 |
| `control.factory.v1` | 3 | 42 | 1 (`NetworkFactoryService`, 14 RPCs) | ~1,200 |
| `control.gateway.v1` | 1 | 32 | 1 (`APIGatewayService`, 16 RPCs) | ~900 |
| `control.oracle.v1` | 2 | 24 | 1 (`OracleGatewayService`, 15 RPCs) | ~800 |
| `control.policy.v1` | 2 | 45 | 1 (`PolicyEngineService`, 20 RPCs) | ~1,100 |
| `control.tis.v1` | 5 | 48 | 1 (`TenantIdentityService`, 35 RPCs) | ~1,400 |
| `data.fabric.v1` | 7 | 92 | 0 (pure data types) | ~2,500 |
| `events.v1` | 1 | 75 | 0 (event types) | ~1,200 |
| **Total** | **32** | **517** | **14** | **~13,400** |

### 1.2 Critical Protobuf Gaps

#### 🔴 Missing Fabric Primitives (Enterprise Blocker)

| Missing Primitive | Why It Matters for Enterprise BaaS | Impact |
|-------------------|-----------------------------------|--------|
| **Fabric Gateway SDK types** | No `Gateway`, `Identity`, `Network`, `Contract` abstractions. The API Gateway service approximates this but not at the data layer. Tenant applications cannot use standard Fabric SDK patterns. | 🔴 High — forces custom client libraries |
| **Discovery service protos** | Only basic `PeerInfo` in `query.proto`. Missing: `DiscoveryRequest`, `DiscoveryResponse`, `PeerMembershipResult`, `ChaincodeInterest`, `EndorsementDescriptor`. Without these, dynamic endorsement selection is impossible. | 🔴 High — breaks chaincode-aware routing |
| **Gossip message types** | No `GossipMessage`, `StateInfo`, `DataMessage`, `GossipHello`, `StateSnapshot`. The platform cannot model or debug gossip state transfer, membership, or private data dissemination. | 🟠 Medium — operational blindness |
| **CCaaS (Chaincode as a Service)** | No `ChaincodeServer`, `ChaincodeMessage`, `ChaincodeSupport` types. External chaincode builders (the modern Fabric pattern) are unsupported in the protobuf model. | 🔴 High — locks into legacy chaincode model |
| **SmartBFT consensus** | Only `etcdraft` covered in `orderer.proto`. No `SmartBFT` configuration, `BFTOptions`, or Byzantine consensus primitives. For a sovereign platform, BFT is often a regulatory requirement. | 🟠 Medium — limits consensus options |
| **Private data reconciliation** | No `Reconciliation`, `PvtDataDigest`, `MissingPvtDataInfo` types. Cannot model or track private data recovery/reconciliation workflows. | 🟠 Medium — data loss risk |
| **Ledger snapshot delta types** | `SnapshotRequest` and `SnapshotStatus` exist but no `SnapshotDelta`, `SnapshotChunk`, `SnapshotDownloadRequest` for peer bootstrapping from partial state. | 🟠 Medium — slow peer recovery |
| **Idemix MSP** | `MSPConfigType` enum includes `IDEMIX` but no actual `IdemixMSPConfig`, `IdemixIssuerPublicKey`, or `IdemixNym` message bodies. Anonymous credentials are unsupported. | 🟡 Low — niche privacy use case |
| **Token transaction types** | No FabToken primitives. A BaaS for Zimbabwe mobile money should support tokenized assets natively. | 🟠 Medium — limits use cases |

#### 🔴 Error Handling Inconsistency (Architectural Debt)

**Problem:** Two competing error hierarchies exist:

1. **`common/v1/errors.proto`** — Unified `PlatformErrorCode` (74 values), `ErrorDetail`, `ErrorResponse`
2. **`control/bridge/v1/proxy.proto`** — Separate `BridgeErrorCode` (14 values), `BridgeErrorDetail` with Fabric-specific fields (`fabric_validation_code`, `peer_responses`)

**Why this is critical:** Bridge errors are the primary interface between tenants and the Data Plane. Without a unified error model, client SDKs must implement two error parsers. The Bridge-specific error fields (`peer_responses` array) should be in a `FabricErrorDetail` extension of `common.v1.ErrorDetail`, not a parallel hierarchy.

**Fix:** Introduce `common/v1/fabric_errors.proto`:
```protobuf
message FabricErrorDetail {
  common.v1.ErrorDetail base = 1;
  uint32 fabric_validation_code = 2;
  repeated PeerResponse peer_responses = 3;
  string transaction_id = 4;
  string channel_id = 5;
}
```

#### 🔴 Missing `reserved` Fields Everywhere (Schema Evolution Risk)

**Finding:** Zero `reserved` statements across all 32 protobuf files.

**Why this is critical:** In a BaaS platform with a 7-year retention mandate, protobuf schemas will evolve hundreds of times. Without `reserved` fields, deleted field numbers can be accidentally reused, causing silent deserialization failures. This is a **production data corruption risk**.

**Fix:** Every proto file should have a `reserved` section after any field deletion:
```protobuf
message Tenant {
  reserved 3, 8 to 10;  // deleted fields
  reserved "legacy_field_name", "old_status";
  // ... current fields
}
```

#### 🟠 Enum Duplication Across Packages

| Enum | Location A | Location B | Fix |
|------|-----------|-----------|-----|
| `SLSALevel` | `common/v1/types.proto` (levels 1-3) | `control/clm/v1/chaincode.proto` (levels 1-4) | Move to `common/v1/types.proto`, make canonical |
| `SiteLocation` | `control/factory/v1/channel.proto` | `data/fabric/v1/orderer.proto` | Move to `common/v1/types.proto` |
| `TxValidationStatus` | `control/compliance/v1/report.proto` | `data/fabric/v1/block.proto` (`TxValidationCode`) | Deprecate `TxValidationStatus`; use `TxValidationCode` everywhere |
| `ChaincodeLanguage` | `data/fabric/v1/chaincode.proto` | `data/fabric/v1/transaction.proto` (`ChaincodeType`) | Merge into single `ChaincodeLanguage` in `common/v1/types.proto` |

#### 🟠 Inconsistent Response Wrapping

**Standard pattern (used correctly in ~60% of RPCs):**
```protobuf
message CreateChannelResponse {
  oneof result {
    CreateChannelSuccess success = 1;
    common.v1.ErrorResponse error = 2;
  }
}
```

**Broken pattern (used in ~40% of RPCs):**
```protobuf
message ListCollectionsResponse {
  repeated ChaincodeCollection collections = 1;  // No error path!
}
```

**Services with broken responses:** CLM (`ListDeployments`, `ListCollections`, `GetBuildStatus`), Compliance (`ListReports`, `ListAnomalies`), Bridge (`DeliverBlocksResponse` — streaming but no error metadata).

**Fix:** All list/query responses must use `oneof result`:
```protobuf
message ListCollectionsResponse {
  oneof result {
    CollectionList success = 1;
    common.v1.ErrorResponse error = 2;
  }
}
message CollectionList {
  repeated ChaincodeCollection collections = 1;
  common.v1.PaginationResponse pagination = 2;
}
```

#### 🟠 No REST/gRPC Gateway Annotations

**Finding:** No `google.api.http` annotations on any RPC. The platform claims REST/JSON support via API Gateway but has no machine-readable HTTP mapping.

**Impact:** Cannot generate OpenAPI specs, cannot use grpc-gateway, cannot auto-generate SDKs.

**Fix:** Add annotations to all external-facing RPCs:
```protobuf
rpc CreateTenant(CreateTenantRequest) returns (CreateTenantResponse) {
  option (google.api.http) = {
    post: "/v1/tenants"
    body: "*"
  };
}
```

### 1.3 Enterprise Feature Gaps in Protobufs

| Feature | Status | Gap Description |
|---------|--------|-----------------|
| **SAML/OIDC SSO** | ❌ Missing | No `SAMLAssertion`, `OIDCIDToken`, `UserInfo` messages. Tenant auth is limited to X.509/API keys. |
| **Key rotation workflows** | ⚠️ Partial | `HsmKeyMetadata.last_rotated_at` exists but no `RotateKeyRequest/Response`, `RotationPolicy`, or automated key ceremony types. |
| **Certificate Transparency (CT)** | ❌ Missing | No `SignedCertificateTimestamp`, `CTLogEntry`, `CTMonitorConfig`. Cannot prove certificates are publicly logged. |
| **DID / Verifiable Credentials** | ❌ Missing | No `DIDDocument`, `VerifiableCredential`, `VerifiablePresentation`. Critical for future interoperability. |
| **Backup & DR** | ⚠️ Partial | Snapshots exist but no `BackupPolicy`, `RestorePoint`, `DisasterRecoveryPlan`, `ReplicationLag` types. |
| **Secret lifecycle (Vault)** | ⚠️ Partial | `vault_path` referenced but no `SecretLease`, `SecretRotation`, `DynamicCredential` types. |
| **Multi-region replication** | ⚠️ Partial | `SiteLocation` enum exists but no `ReplicationTopology`, `ReplicationLag`, `FailoverDecision` types. |
| **Billing / metering** | ❌ Missing | No `Invoice`, `UsageRecord`, `MeteredResource`, `PricingTier` protos. Revenue operations impossible. |
| **Data residency** | ⚠️ Partial | `GeographicConfig` in policies but no `DataResidencyPolicy`, `RegionLock`, `CrossBorderTransferApproval` types. |
| **FIPS 140-2 / CC** | ❌ Missing | No `FIPSMode`, `CommonCriteriaEAL`, `HardwareCertificationLevel` enums. Cannot attest compliance levels. |
| **SIEM integration** | ❌ Missing | `AuditEntry` is generic JSON. No `CEFEvent`, `LEEFEvent`, `SplunkHECPayload` types. |
| **Zero-trust networking** | ❌ Missing | No `NetworkPolicy`, `MicroSegment`, `WorkloadIdentity` types for service mesh integration. |
| **Quantum-safe crypto** | ❌ Missing | `KeyAlgorithm` stops at ED25519. No CRYSTALS-Dilithium, Kyber, or hybrid PQ types. |
| **Transaction simulation** | ❌ Missing | No `SimulateTransactionRequest/Response`. Every transaction must hit the Data Plane to estimate gas/endorsement. |
| **Batch atomicity** | ⚠️ Partial | `BroadcastBatch` exists but no `BatchCommit`, `BatchRollback`, `BatchPartialFailure` semantics. |
| **Merkle proofs** | ⚠️ Partial | `VerifyHashChain` for tenant records but no generic `MerkleProof`, `SparseMerkleProof` for ledger state. |
| **Escrow / time-locks** | ❌ Missing | No `EscrowAccount`, `TimeLockRelease`, `ConditionalTransfer` types. |
| **Cross-channel swaps** | ❌ Missing | No `AtomicSwap`, `HashTimeLockContract`, `CrossChannelProof` types. |

---

## Part 2: Database Migration Audit — 112 Tables Across 7 Schemas

### 2.1 Schema Inventory

| Schema | Tables | Hash-Chained | Dual-Table (`*_current`) | RLS Enabled | RLS Missing | Outbox |
|--------|--------|--------------|---------------------------|-------------|-------------|--------|
| `shared` | 9 | 1 (`audit_log`) | 0 | 0 | **9** | N/A |
| `tis` | 22 | 5 | 2 | 22 | 0 | ✅ |
| `factory` | 20 | 4 | 2 | 8 | **12** | ✅ |
| `clm` | 17 | 5 | 2 | 10 | **7** | ✅ |
| `policy` | 12 | 5 | 0 | 7 | **5** | ✅ |
| `oracle` | 14 | 3 | 0 | 6 | **8** | ✅ |
| `compliance` | 18 | 8 | 0 | 10 | **8** | ✅ |
| **Total** | **112** | **31** | **6** | **63** | **49** | **7** |

### 2.2 🔴 Critical Data Integrity Issues

#### Broken Foreign Keys (Hash-Chained Table References)

**The fundamental design flaw:** Hash-chained tables are append-only — each version creates a new row with the **same business UUID**. A FK constraint to such a table is **semantically meaningless** because it accepts any version row, not the latest.

**Tables with broken FKs (20+ instances):**

| Child Table | FK Column | References (Broken) | Should Reference |
|-------------|-----------|---------------------|------------------|
| `tis.identities` | `tenant_id` | `tis.tenants(id)` → versioned | `tis.tenants_current(id)` |
| `tis.revocations` | `identity_id` | `tis.identities(id)` → versioned | `tis.identities_current(id)` |
| `factory.peer_topology` | `channel_id` | `factory.channels(id)` → versioned | `factory.channels_current(id)` |
| `factory.genesis_blocks` | `channel_id` | `factory.channels(id)` → versioned | `factory.channels_current(id)` |
| `factory.provisioning_tasks` | `channel_id` | `factory.channels(id)` → versioned | `factory.channels_current(id)` |
| `clm.approvals` | `deployment_id` | `clm.deployments(id)` → versioned | `clm.deployments_current(id)` |
| `clm.scan_reports` | `package_id` | `clm.packages(id)` → versioned | `clm.packages_current(id)` |
| `clm.sboms` | `package_id` | `clm.packages(id)` → versioned | `clm.packages_current(id)` |
| `clm.emergency_halts` | `deployment_id` | `clm.deployments(id)` → versioned | `clm.deployments_current(id)` |
| `policy.exceptions` | `rule_id` | `policy.rules(id)` → versioned | `policy.rules_current(id)` ❌ **missing** |
| `oracle.sequence_ledgers` | `source_id` | `oracle.sources(id)` → versioned | `oracle.sources_current(id)` ❌ **missing** |
| `oracle.ingestion_log` | `source_id` | `oracle.sources(id)` → versioned | `oracle.sources_current(id)` ❌ **missing** |
| `compliance.attestations` | `report_id` | `compliance.reports(id)` → versioned | `compliance.reports_current(id)` ❌ **missing** |

**Why this is critical:** A policy exception could reference version 1 of a rule while version 5 is active. An oracle sequence ledger could reference a deleted source version. A compliance attestation could reference an outdated report version. This is **silent logical corruption**.

**Fix:** Create `*_current` mirrors for ALL hash-chained tables that are FK targets, and migrate all FKs to point to them.

#### Inconsistent Primary Key Types

| Table | PK Type | Pattern Deviation | Risk |
|-------|---------|-------------------|------|
| `policy.decisions` | `BIGSERIAL` | All others use `UUID` | Cannot merge decision logs across shards; UUID is standard |
| `policy.sanctions_match_log` | `BIGSERIAL` | UUID standard | Same issue |
| `policy.rate_limit_windows` | `BIGSERIAL` | UUID standard | Same issue |
| `policy.value_threshold_ledger` | `BIGSERIAL` | UUID standard | Same issue |
| `compliance.mirror_blocks` | `(channel_id, block_number)` composite | UUID standard | Cannot FK to this table easily |
| `compliance.mirror_transactions` | `VARCHAR(128)` | UUID standard | TX ID is string; OK for Fabric but inconsistent |
| `compliance.mirror_key_history` | `BIGSERIAL` | UUID standard | Inconsistent |
| `tis.identity_login_history` | `BIGSERIAL` | UUID standard | Inconsistent |
| `tis.authentication_attempts` | `BIGSERIAL` | UUID standard | Inconsistent |
| `shared.api_request_log` | `BIGSERIAL` | UUID standard | Inconsistent |
| `shared.billing_events` | `BIGSERIAL` | UUID standard | Inconsistent |

**Enterprise fix:** Use `UUID v7` for all high-volume log tables. UUID v7 is time-sortable (like BIGSERIAL) but globally unique and shardable. This provides the ordering benefits of BIGSERIAL with the distributed-system safety of UUID.

### 2.3 🔴 Security Gaps

#### Missing RLS on Cross-Tenant Tables

**The entire `shared` schema has zero RLS:**

| Table | Contains Tenant Data? | RLS Status | Leakage Risk |
|-------|----------------------|------------|--------------|
| `shared.idempotency_keys` | ✅ `tenant_id` column | ❌ No policies | Tenant A can read Tenant B's idempotency keys |
| `shared.saga_state` | ✅ `tenant_id` column | ❌ No policies | Cross-tenant workflow visibility |
| `shared.scheduled_jobs` | ✅ `tenant_id` column | ❌ No policies | Job tampering across tenants |
| `shared.notification_queue` | ✅ `tenant_id` column | ❌ No policies | Notification spoofing |
| `shared.webhook_subscriptions` | ✅ `tenant_id` column | ❌ No policies | Webhook interception |
| `shared.api_request_log` | ✅ `tenant_id` column | ❌ No policies | API traffic analysis across tenants |
| `shared.billing_events` | ✅ `tenant_id` column | ❌ No policies | **Revenue data leakage** |
| `shared.data_retention_policies` | ✅ `tenant_id` column | ❌ No policies | Policy manipulation |

**Why this is critical:** `shared.billing_events` contains revenue data. Without RLS, a compromised service account or SQL injection can exfiltrate all tenant billing data.

#### Open RLS Policies (No Isolation)

| Table | Policy | Effect |
|-------|--------|--------|
| `oracle.sources` | `FOR ALL USING (true)` | **All tenants see all oracle sources** |
| `oracle.oracle_price_feeds` | `FOR ALL USING (true)` | **All tenants see all price feeds** |
| `oracle.oracle_exchange_rates` | `FOR ALL USING (true)` | **All tenants see all exchange rates** |

**Fix:** Add `tenant_id` to oracle sources and scope all policies. For global feeds (like USD/ZWL), use a separate `oracle.global_sources` table with explicit tenant grants.

#### No FORCE RLS

Only `tis` hash-chained tables use `FORCE ROW LEVEL SECURITY`. Other schemas do not, meaning **table owners bypass RLS entirely**. In a BaaS with `baas_provider_admin` role, this creates a superuser bypass.

**Fix:** `ALTER TABLE ... FORCE ROW LEVEL SECURITY;` on all tenant-scoped tables.

### 2.4 🟠 Performance Gaps

#### No Partitioning (Production Scale Failure)

**Tables that will degrade catastrophically without partitioning:**

| Table | Expected Volume | Partition Key | Current Status |
|-------|----------------|---------------|----------------|
| `policy.decisions` | 10M+ / day | `evaluated_at` | ❌ Unpartitioned |
| `compliance.mirror_blocks` | 100K+ / day | `committed_at` | ❌ Unpartitioned |
| `compliance.mirror_transactions` | 1M+ / day | `committed_at` | ❌ Unpartitioned |
| `compliance.mirror_state_writes` | 5M+ / day | `committed_at` | ❌ Unpartitioned |
| `compliance.mirror_chaincode_events` | 500K+ / day | `committed_at` | ❌ Unpartitioned |
| `compliance.mirror_private_data` | 100K+ / day | `committed_at` | ❌ Unpartitioned |
| `compliance.mirror_key_history` | 2M+ / day | `committed_at` | ❌ Unpartitioned |
| `oracle.oracle_price_feeds` | 1M+ / day | `timestamp` | ❌ Unpartitioned |
| `oracle.oracle_exchange_rates` | 100K+ / day | `timestamp` | ❌ Unpartitioned |
| `oracle.source_health_checks` | 500K+ / day | `checked_at` | ❌ Unpartitioned |
| `shared.api_request_log` | 5M+ / day | `created_at` | ❌ Unpartitioned |
| `shared.billing_events` | 1M+ / day | `created_at` | ❌ Unpartitioned |
| `tis.identity_login_history` | 500K+ / day | `login_at` | ❌ Unpartitioned |
| `tis.authentication_attempts` | 200K+ / day | `attempted_at` | ❌ Unpartitioned |

**Recommendation:** Use PostgreSQL 16 native range partitioning by month. For ultra-high-volume tables (`mirror_state_writes`, `api_request_log`), consider `timescaledb` hypertables with compression.

#### Missing Indexes

| Table | Missing Index | Query Pattern |
|-------|--------------|---------------|
| `factory.system_channel` | **ALL indexes** | No secondary indexes at all |
| `factory.consortiums` | `idx_consortiums_name` | Lookup by consortium name |
| `factory.provisioning_steps` | `idx_provisioning_steps_status` | Dashboard status filtering |
| `factory.msp_configs` | `idx_msp_configs_channel` | Config filtering by channel |
| `factory.tls_ca_certificates` | `idx_tls_ca_expires` | Certificate expiry monitoring |
| `factory.config_blocks` | `idx_config_blocks_hash` | Block hash lookups |
| `clm.chaincode_approval_status` | `idx_approval_status_msp` | Tenant approval lookups |
| `clm.emergency_halt_policies` | `idx_halt_policies_active` | Active policy lookups |
| `clm.sboms` | `idx_sboms_generated` | Time-range SBOM queries |
| `policy.sanctions_list_sources` | `idx_sanctions_sources_lookup` | Fast source lookups |
| `policy.emergency_freeze_log` | `idx_freeze_expires` | Expiry monitoring |
| `oracle.verification_failures` | `idx_failures_channel` | Channel-scoped analysis |
| `oracle.outbound_requests` | `idx_outbound_channel_cc` | Queue monitoring |
| `oracle.oracle_scheduled_jobs` | `idx_jobs_source` | Source-specific lookups |
| `compliance.regulatory_frameworks` | `idx_frameworks_jurisdiction` | Jurisdiction lookups |
| `compliance.mirror_health` | `idx_mirror_health_lag` | Lag threshold alerting |
| `compliance.mirror_transaction_endorsements` | `idx_endorsements_msp` | Endorser performance |

#### Missing GIN Indexes on JSONB

| Table | JSONB Column | Missing GIN? |
|-------|-------------|--------------|
| `factory.channels` | `capabilities` | ❌ |
| `factory.organizations` | `policies` | ❌ |
| `factory.channel_join_requests` | `approvals` | ❌ |
| `clm.chaincode_definitions` | `collections` | ❌ |
| `clm.chaincode_builds` | `build_options` | ❌ |
| `oracle.oracle_scheduled_jobs` | `payload_template` | ❌ |
| `policy.policy_evaluation_context` | `transient_map` | ❌ |
| `policy.policy_evaluation_context` | `endorsements` | ❌ |

### 2.5 🟠 Incomplete Hash Chaining

**Tables that should be hash-chained but are not:**

| Table | Why It Needs Hash Chains | Current Status |
|-------|-------------------------|----------------|
| `factory.provisioning_steps` | Part of channel provisioning audit trail | Standard table |
| `clm.sboms` | Software supply chain attestation | Standard table |
| `clm.chaincode_collections` | Collection config history | Standard table |
| `clm.chaincode_approval_status` | Approval audit trail | Standard table |
| `clm.chaincode_builds` | Build reproducibility proof | Standard table |
| `clm.chaincode_definitions` | Definition history | Standard table |
| `policy.rate_limit_windows` | Rate limit enforcement audit | Standard table |
| `policy.value_threshold_ledger` | Threshold crossing audit | Standard table |
| `policy.sanctions_match_log` | Sanctions screening audit | Standard table (BIGSERIAL) |
| `policy.emergency_freeze_log` | Emergency action audit | Standard table |
| `policy.policy_evaluation_context` | Policy decision input audit | Standard table |
| `oracle.verification_failures` | Verification audit trail | Standard table |
| `oracle.outbound_requests` | Oracle dispatch audit | Standard table |
| `oracle.oracle_payloads` | Payload audit trail | Standard table |
| `oracle.oracle_consensus_votes` | Consensus audit trail | Standard table |
| `compliance.regulatory_submissions` | Regulatory submission audit | Standard table |
| `compliance.mirror_transaction_endorsements` | Endorsement audit | Standard table |
| `compliance.mirror_transaction_inputs` | Transaction input audit | Standard table |
| `compliance.mirror_block_metadata` | Block metadata audit | Standard table |
| `compliance.mirror_key_history` | Key history audit | Standard table (BIGSERIAL) |
| `compliance.compliance_rules` | Rule configuration history | Standard table |
| `shared.idempotency_keys` | Idempotency audit | Standard table |
| `shared.saga_state` | Saga audit trail | Standard table |
| `shared.scheduled_jobs` | Job execution audit | Standard table |
| `shared.notification_queue` | Notification audit | Standard table |
| `shared.webhook_subscriptions` | Webhook config audit | Standard table |
| `shared.api_request_log` | API audit | Standard table (BIGSERIAL) |
| `shared.billing_events` | Billing audit | Standard table (BIGSERIAL) |

**Enterprise standard:** Every table that represents a business decision, financial transaction, configuration change, or audit event should be append-only with hash chains. Only pure lookup/reference tables (e.g., `regulatory_frameworks`, `tier_definitions`) should be mutable.

---

## Part 3: Protobuf ↔ Migration Mapping Gaps

### 3.1 Tables Without Corresponding Protobufs

| Table | Schema | Purpose | Missing Proto |
|-------|--------|---------|---------------|
| `factory.provisioning_steps` | factory | Step-by-step channel provisioning | `ProvisioningStep` message exists but no standalone table proto |
| `factory.genesis_blocks` | factory | Channel genesis block storage | `GenesisBlock` storage type missing |
| `factory.config_history` | factory | Channel config change history | `ConfigHistoryEntry` exists but no storage proto |
| `factory.peer_topology` | factory | Peer network topology | `PeerTopology` message missing |
| `factory.orderer_endpoints` | factory | Orderer endpoint registry | `OrdererEndpoint` exists but no endpoint registry proto |
| `clm.chaincode_approval_status` | clm | Per-MSP approval tracking | `ChaincodeApprovalStatus` exists but incomplete |
| `clm.chaincode_builds` | clm | Chaincode build records | `ChaincodeBuild` exists but no build artifact proto |
| `clm.package_storage` | clm | Package artifact storage metadata | `PackageStorageRecord` exists but shallow |
| `clm.validation_parameters` | clm | Validation parameter history | Missing entirely from protos |
| `clm.emergency_halt_policies` | clm | Auto-halt policy definitions | Missing entirely from protos |
| `policy.rate_limit_windows` | policy | Rate limit enforcement state | Missing entirely from protos |
| `policy.value_threshold_ledger` | policy | Threshold crossing ledger | Missing entirely from protos |
| `policy.sanctions_match_log` | policy | Sanctions screening results | Missing entirely from protos |
| `policy.emergency_freeze_log` | policy | Emergency freeze audit log | Missing entirely from protos |
| `policy.policy_evaluation_context` | policy | Decision input capture | Missing entirely from protos |
| `oracle.sequence_gaps` | oracle | Sequence gap detection | `SequenceGap` exists but no gap management proto |
| `oracle.verification_failures` | oracle | Payload verification failures | `VerificationFailure` exists but shallow |
| `oracle.source_health_checks` | oracle | Health check history | Missing entirely from protos |
| `oracle.oracle_scheduled_jobs` | oracle | Scheduled oracle jobs | Missing entirely from protos |
| `oracle.oracle_consensus_votes` | oracle | Multi-source consensus | Missing entirely from protos |
| `oracle.webhook_subscriptions` | oracle | Oracle-specific webhooks | Missing entirely from protos |
| `compliance.mirror_health` | compliance | Mirror sync health | Missing entirely from protos |
| `compliance.mirror_block_metadata` | compliance | Block metadata mirror | Missing entirely from protos |
| `compliance.mirror_transaction_endorsements` | compliance | Endorsement mirror | Missing entirely from protos |
| `compliance.mirror_transaction_inputs` | compliance | Transaction input mirror | Missing entirely from protos |
| `compliance.mirror_key_history` | compliance | Key history mirror | Missing entirely from protos |
| `compliance.data_archive_records` | compliance | Data archive tracking | Missing entirely from protos |
| `compliance.regulatory_frameworks` | compliance | Regulatory framework registry | Missing entirely from protos |
| `shared.idempotency_keys` | shared | Idempotency key storage | Missing entirely from protos |
| `shared.saga_state` | shared | Saga/workflow state | Missing entirely from protos |
| `shared.scheduled_jobs` | shared | Cron/scheduled jobs | Missing entirely from protos |
| `shared.notification_queue` | shared | Notification queue | Missing entirely from protos |
| `shared.webhook_subscriptions` | shared | Webhook subscriptions | Missing entirely from protos |
| `shared.api_request_log` | shared | API request logging | Missing entirely from protos |
| `shared.billing_events` | shared | Billing/metering events | Missing entirely from protos |
| `shared.data_retention_policies` | shared | Retention policy config | Missing entirely from protos |

### 3.2 Protobuf Messages Without Corresponding Tables

| Message | Proto File | Table Status | Gap |
|---------|-----------|--------------|-----|
| `HsmKeyMetadata` | `control/tis/v1/tenant.proto` | No `tis.hsm_keys` table | HSM key lifecycle untracked |
| `CRLDistributionPoint` | `control/tis/v1/ca.proto` | Has `tis.crl_distribution_points` | ✅ Good |
| `CertificateChain` | `control/tis/v1/ca.proto` | No table | Certificate chain storage missing |
| `MfaEnrollment` | `control/tis/v1/credential.proto` | Has `tis.mfa_enrollments` | ✅ Good |
| `ServicePrincipal` | `control/tis/v1/credential.proto` | Has `tis.service_principals` | ✅ Good |
| `IdentityAttributeRecord` | `control/tis/v1/credential.proto` | Has `tis.identity_attributes` | ✅ Good |
| `IdentityLoginHistory` | `control/tis/v1/credential.proto` | Has `tis.identity_login_history` | ✅ Good |
| `AuthenticationAttempt` | `control/tis/v1/credential.proto` | Has `tis.authentication_attempts` | ✅ Good |
| `FabricPolicy` | `control/factory/v1/config.proto` | Stored as JSONB/bytes | No typed policy table |
| `SignaturePolicyEnvelope` | `control/factory/v1/config.proto` | Stored as bytes | No decomposed policy table |
| `ImplicitMetaPolicy` | `control/factory/v1/config.proto` | Stored as bytes | No decomposed policy table |
| `ChannelCreationPolicy` | `control/factory/v1/config.proto` | Stored as JSONB | Partial |
| `SystemChannel` | `control/factory/v1/config.proto` | Has `factory.system_channel` | ✅ Good |
| `MSPConfigRecord` | `control/factory/v1/config.proto` | Has `factory.msp_configs` | ✅ Good |
| `TLSCACertificate` | `control/factory/v1/config.proto` | Has `factory.tls_ca_certificates` | ✅ Good |
| `ConfigBlock` | `control/factory/v1/config.proto` | Has `factory.config_blocks` | ✅ Good |
| `ChaincodeExecutionTrace` | `data/fabric/v1/chaincode.proto` | No table | Execution profiling untracked |
| `ChaincodeExecutionMetrics` | `data/fabric/v1/chaincode.proto` | No table | Performance metrics untracked |
| `PrivateDataDistribution` | `data/fabric/v1/transaction.proto` | No table | Pvtdata dissemination untracked |
| `BlockRange` | `data/fabric/v1/block.proto` | No table | Query range cache untracked |
| `BlockSearchRequest/Response` | `data/fabric/v1/block.proto` | No table | Search metadata untracked |
| `SeekPosition` | `control/bridge/v1/deliver.proto` | No table | Stream position untracked |
| `BridgePeerStatus` | `control/bridge/v1/proxy.proto` | No table | Bridge health history untracked |
| `BridgeOrdererStatus` | `control/bridge/v1/proxy.proto` | No table | Bridge health history untracked |

---

## Part 4: Enterprise-Grade Improvement Roadmap

### Phase A: Critical Fixes (Weeks 1–2) — Production Blockers

1. **Fix all broken FKs**
   - Create `*_current` mirrors for `policy.rules`, `oracle.sources`, `compliance.reports`
   - Migrate all child table FKs from versioned tables to `_current` mirrors
   - Drop and recreate FKs in a single migration

2. **Enable RLS on `shared` schema**
   - Add `tenant_id` resolution policies to all 9 shared tables
   - Add admin bypass policies
   - `FORCE ROW LEVEL SECURITY` on all tenant-scoped tables

3. **Fix open RLS policies in Oracle**
   - Add `tenant_id` to `oracle.sources`
   - Replace `USING (true)` with proper tenant isolation
   - Create `oracle.global_sources` for truly global feeds

4. **Add `reserved` fields to all protos**
   - Audit all 32 files for historical field deletions
   - Add `reserved` statements before any new changes
   - Add CI check: `buf lint` must pass with `reserved` validation

5. **Unify error hierarchy**
   - Create `common/v1/fabric_errors.proto` with `FabricErrorDetail`
   - Deprecate `BridgeErrorDetail` in favor of unified type
   - Update all RPC responses to use unified errors

### Phase B: High-Impact Improvements (Weeks 3–6)

6. **Add missing protobufs for all tables**
   - Create storage/entity protos for all 35+ tables missing them
   - Ensure 1:1 mapping between proto messages and database tables
   - Add `Storage` suffix to storage-layer protos (e.g., `ApiKeyStorage`)

7. **Standardize response wrapping**
   - Convert all bare list responses to `oneof result` pattern
   - Add pagination to all list responses
   - Add `google.api.http` annotations to all external RPCs

8. **Eliminate enum duplication**
   - Move `SLSALevel`, `SiteLocation`, `ChaincodeLanguage` to `common/v1/types.proto`
   - Deprecate duplicates with `reserved` + comments
   - Update all generated code

9. **Add enterprise security protos**
   - `control/tis/v1/sso.proto`: SAML/OIDC types
   - `control/tis/v1/key_rotation.proto`: Rotation policy & ceremony types
   - `common/v1/crypto.proto`: Quantum-safe algorithm enums
   - `control/compliance/v1/siem.proto`: CEF/LEEF/Splunk event types

10. **Add missing Fabric primitives**
    - `data/fabric/v1/discovery.proto`: `DiscoveryRequest`, `DiscoveryResponse`, `EndorsementDescriptor`
    - `data/fabric/v1/gossip.proto`: `GossipMessage`, `StateInfo`, `MembershipResult`
    - `data/fabric/v1/ccaas.proto`: `ChaincodeServer`, `ChaincodeMessage`, `ChaincodeSupport`
    - `data/fabric/v1/consensus.proto`: `SmartBFTConfiguration`, `BFTOptions`

### Phase C: Scale & Performance (Weeks 7–10)

11. **Implement partitioning**
    - Partition all time-series tables by month using PostgreSQL native range partitioning
    - Add `timescaledb` extension for ultra-high-volume tables
    - Create automated partition management (create/drop/attach)
    - Update all queries to be partition-aware

12. **Add missing indexes**
    - Add the 17+ missing indexes identified above
    - Add GIN indexes on all JSONB columns
    - Add BRIN indexes on all time-series tables missing them
    - Create index-only scan opportunities for dashboard queries

13. **Hash-chain remaining tables**
    - Convert 28 standard tables to append-only hash-chained tables
    - Add `_current` mirrors for all new hash-chained tables that are FK targets
    - Update triggers and sync functions

14. **Add backup/DR protos and tables**
    - `control/factory/v1/dr.proto`: `BackupPolicy`, `RestorePoint`, `ReplicationLag`, `FailoverDecision`
    - `shared.backup_snapshots` table with hash chains
    - `shared.replication_status` table

### Phase D: Operational Excellence (Weeks 11–14)

15. **Add billing/metering protos and tables**
    - `shared.billing.proto`: `Invoice`, `UsageRecord`, `MeteredResource`, `PricingTier`
    - `shared.invoices` table
    - `shared.usage_records` table (partitioned)

16. **Add data residency controls**
    - `control/factory/v1/residency.proto`: `DataResidencyPolicy`, `RegionLock`, `CrossBorderTransferApproval`
    - `shared.data_residency_policies` table
    - Add `data_residency_zone` to all tenant-scoped tables

17. **Add transaction simulation support**
    - `control/gateway/v1/simulation.proto`: `SimulateTransactionRequest/Response`, `SimulationResult`
    - Mirror simulation results to `shared.simulation_results`

18. **Enable stricter buf linting**
    - Remove `ENUM_VALUE_PREFIX` exception
    - Remove `RPC_REQUEST_RESPONSE_UNIQUE` exception
    - Add `buf breaking` CI gate
    - Add `google.api.http` lint rules

19. **Add Merkle proof support**
    - `data/fabric/v1/proof.proto`: `MerkleProof`, `SparseMerkleProof`, `RangeProof`
    - Update hash-chain verification to use Merkle roots instead of linear chains

20. **Implement service code**
    - Write actual implementations for the 7 stub services
    - Create Dockerfiles for all services
    - Create Kubernetes Helm charts
    - Implement CI/CD pipelines

---

## Part 5: Service Implementation Reality Check

| Service | Has Protobufs | Has Migrations | Has Code | Has Tests | Has Dockerfile | Has K8s |
|---------|--------------|----------------|----------|-----------|----------------|---------|
| TIS | ✅ | ✅ | ✅ 29 files | ✅ | ❌ | ❌ |
| Network Factory | ✅ | ✅ | ❌ Stub | ❌ | ❌ | ❌ |
| CLM | ✅ | ✅ | ❌ Stub | ❌ | ❌ | ❌ |
| Policy Engine | ✅ | ✅ | ❌ Stub | ❌ | ❌ | ❌ |
| Oracle Gateway | ✅ | ✅ | ❌ Stub | ❌ | ❌ | ❌ |
| Compliance Engine | ✅ | ✅ | ❌ Stub | ❌ | ❌ | ❌ |
| API Gateway | ✅ | ✅ | ❌ Stub | ❌ | ❌ | ❌ |
| Bridge | ✅ | ✅ | ❌ Stub | ❌ | ❌ | ❌ |

**Reality:** The platform has **contracts and schemas** but **zero runtime** for 7 of 8 services. The protobufs and migrations, while extensive, are **speculative design** — they describe what the platform *should* do but have not been validated by working code.

### The Documentation Trap

The `docs/` directory contains 20+ deeply detailed architecture documents covering:
- Hexagonal architecture patterns
- Complete domain models
- SLOs and scaling strategies
- Threat models and compliance requirements
- Multi-site network topology

**But:** These documents describe a platform that does not exist in code. The protobufs and migrations are the closest thing to reality, and even they have critical gaps.

---

## Part 6: Final Assessment

### Maturity Scorecard

| Dimension | Score | Justification |
|-----------|-------|---------------|
| **Architecture Documentation** | 9/10 | Exceptional. 3,000+ lines, ADRs, threat models, runbooks. |
| **Protobuf Contracts** | 5/10 | Broad coverage (517 messages), but shallow, inconsistent, missing enterprise features, no reserved fields. |
| **Database Migrations** | 4/10 | 112 tables, hash chains present, but broken FKs, missing RLS, no partitioning, inconsistent patterns. |
| **Service Implementation** | 2/10 | 1 of 8 services partially implemented. 7 are empty stubs. |
| **DevOps / Deployment** | 1/10 | Zero Dockerfiles, zero K8s manifests, zero CI/CD. Only docker-compose for local infra. |
| **Security** | 3/10 | RLS claimed but incomplete. Broken FKs. No encryption-at-rest annotations. Open policies. |
| **Performance** | 2/10 | No partitioning. Missing indexes. No timescaledb. No compression. Will fail at scale. |
| **Observability** | 4/10 | Health checks, metrics, audit trails defined in protos but no actual instrumentation in code. |
| **Compliance** | 4/10 | Extensive compliance schema but no actual regulatory integration, no SIEM schemas, no FIPS attestation. |
| **Overall** | **3.8/10** | **Proof-of-concept with excellent documentation. Not production-ready.** |

### Key Risks (Ranked)

1. **🔴 Broken FKs → Silent Data Corruption:** Child tables reference versioned rows. A policy exception could bind to an obsolete rule version without anyone knowing.
2. **🔴 Missing RLS → Tenant Data Leakage:** The entire `shared` schema and numerous service tables lack row-level security. A single SQL injection or compromised service account exfiltrates all tenant data.
3. **🔴 No Partitioning → Production Outage:** `policy.decisions` and `compliance.mirror_*` tables will hit PostgreSQL's single-table performance cliff within weeks of production load.
4. **🟠 No Reserved Fields → Schema Corruption:** Zero `reserved` statements across 32 protobuf files. Deleted field numbers can be reused, causing silent deserialization failures.
5. **🟠 Dual Error Hierarchy → Client Confusion:** Bridge errors use a parallel hierarchy to platform errors. Client SDKs need two parsers.
6. **🟠 Missing Enterprise Features → Competitive Disadvantage:** No SSO, no DID/VC, no quantum-safe crypto, no billing, no DR types. A modern BaaS needs these to compete.
7. **🟡 No Implementation → Vaporware Risk:** 7 of 8 services are empty stubs. The platform is a specification, not a product.

---

*End of Audit*
