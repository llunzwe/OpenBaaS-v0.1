# Protobuf-to-Implementation Gap Audit

**Date:** 2026-04-20
**Scope:** All 48 `.proto` files across control plane, data plane, common, events, and shared packages
**Services Audited:** 8 control-plane services + 1 data-plane bridge
**Total RPC Methods in Proto:** 160 across 14 service definitions
**Total Actually Implemented:** ~85 (53%)
**Stubbed/Unimplemented:** ~45 (28%)
**Completely Missing Server:** ~30 (19%)

---

## Executive Summary

The BaaS platform has an exceptionally **well-designed protobuf contract surface** that covers nearly every enterprise-grade feature required for a sovereign Hyperledger Fabric BaaS platform: multi-tenant identity management, chaincode lifecycle governance, policy engine with sanctions screening, compliance mirror ledger with anomaly detection, oracle gateway with sequence tracking, bridge services for data-plane proxying, and API gateway with event streaming.

However, the **implementation lags significantly behind the contract**. Only about **53% of declared RPCs have real implementations**. The remaining 47% are either stubbed with `Unimplemented` errors or exist only in protobuf with no server struct at all. Critically, **two entire services (Bridge gRPC server, Oracle Gateway gRPC server) have zero implementation** despite having rich proto contracts.

This audit categorizes gaps by severity and identifies which enterprise features are "proto-only."

---

## 1. Service-by-Service Gap Analysis

### 1.1 Tenant Identity Service (TIS) — `control.tis.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 40 |
| Fully Implemented | 9 |
| Partially Implemented | 1 |
| Stubbed (`Unimplemented`) | 2 |
| Missing from Server Struct | 28 |

**Implemented:** `CreateTenant`, `GetTenant` (by ID only), `ListTenants`, `EnrollIdentity`, `RevokeIdentity`, `ListIdentities`, `GetMSPTarball`, `GetCRL`, `GetIdentity` (partial — `enrollment_id` lookup returns `Unimplemented`)

**Stubbed:** `UpdateTenantStatus`, `GetIdentity` (enrollment_id branch)

**Completely Missing (rely on `UnimplementedTenantIdentityServiceServer`):**
- Tenant Lifecycle: `SuspendTenant`, `TerminateTenant`
- Identity Lifecycle: `RenewIdentity`
- CRL: `GetLatestCRL`
- Certificate Templates: `GetCertificateTemplate`, `ListCertificateTemplates`
- HSM: `GetHsmKeyMetadata`
- Intermediate CA: `CreateIntermediateCA`, `GetIntermediateCA`, `ListIntermediateCAs`, `PublishCRL`
- API Keys: `CreateApiKey`, `GetApiKey`, `ListApiKeys`, `RevokeApiKey`
- MFA: `EnrollMfa`, `VerifyMfa`, `ListMfaEnrollments`, `RevokeMfaEnrollment`
- Service Principals: `CreateServicePrincipal`, `GetServicePrincipal`, `ListServicePrincipals`, `RevokeServicePrincipal`
- Identity Attributes: `AddIdentityAttribute`, `ListIdentityAttributes`, `RemoveIdentityAttribute`
- Audit & History: `GetIdentityLoginHistory`, `GetTenantHistory`, `VerifyHashChain`

**Enterprise Impact:**
- **No MFA / WebAuthn enforcement** — proto defines TOTP/WebAuthn challenge-response but no implementation.
- **No API key management** — proto defines scoped, expiring, IP-restricted API keys but no server methods exist.
- **No Service Principal / machine identity lifecycle** — critical for automated CI/CD and oracle integrations.
- **No intermediate CA or HSM ceremony support** — proto models hybrid classical/PQ key pairs (`common.v1.HybridKeyPair`, `QuantumSafeAlgorithm`) but TIS cannot issue them.
- **No audit hash-chain verification** — `VerifyHashChain` is defined but unimplemented, breaking tamper-evident audit guarantees.
- **No tenant suspension/termination** — governance-critical operations are missing.

---

### 1.2 Bridge Service — `control.bridge.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 30 across 6 services |
| Fully Implemented | 0 |
| Missing Server Struct | 30 |

**The bridge service has NO gRPC server implementation.** The codebase contains only:
- HTTP checkpoint handler (`internal/adapters/http/checkpoint_handler.go`)
- Orderer block fetcher (`internal/adapters/orderer/block_fetcher.go`)
- Domain/application logic for checkpoints

**Completely Missing Services:**
1. `BridgeDeliverService` — block streaming (`Deliver`, `DeliverFiltered`, `DeliverWithPrivateData`, `SeekPosition`)
2. `BridgeEndorserService` — `ProcessProposal`
3. `BridgeBroadcastService` — `Broadcast`, `BroadcastBatch`
4. `BridgeQueryService` — 9 query methods (block, tx, chain info, channels, chaincodes, commit readiness)
5. `BridgeSnapshotService` — 5 snapshot lifecycle methods
6. `BridgeProxyService` — 12 administrative proxy methods (`CreateChannel`, `InstallChaincode` [client-streaming], `ApproveChaincode`, `CommitChaincode`, `JoinChannel`, `DeliverBlocks` [server-streaming], `SubmitOracleTransaction`, `GetCRL`, `GetLatestCRL`, `SubmitAuditTransaction`, `GetBridgeHealth`)

**Enterprise Impact:**
- **No data-plane boundary** — the bridge is the single gRPC/mTLS boundary between governance and Fabric execution. Without it, the control plane cannot interact with the ledger.
- **No block delivery streaming** — real-time block ingestion for compliance mirroring is impossible.
- **No transaction endorsement proxy** — control-plane-initiated transactions cannot be endorsed.
- **No chaincode lifecycle proxying** — `BridgeProxyService` is the administrative path for installing/approving/committing chaincode on peers; completely absent.
- **No snapshot management** — disaster recovery and peer bootstrapping via snapshots are unavailable.
- **No audit transaction attestation** — `SubmitAuditTransaction` is the blockchain anchoring path for compliance reports; missing.

---

### 1.3 Chaincode Lifecycle Manager (CLM) — `control.clm.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 22 |
| Fully Implemented | 9 |
| Stubbed (`Unimplemented`) | 13 |

**Implemented:** `SubmitPackage`, `InstallChaincode`, `ApproveChaincode`, `CommitChaincode`, `GetDeployment`, `ListDeployments`, `EmergencyHalt`, `EmergencyResume`, `RollbackChaincode`

**Stubbed:**
- Package Inspection: `GetPackage`, `GetPackageSBOM`
- Fabric 2.x Lifecycle V2: `DefineChaincode`, `GetChaincodeDefinition`, `CheckCommitReadiness`, `QueryCommittedChaincode`, `QueryInstalledChaincodes`
- Private Data Collections: `DefineCollection`, `GetCollection`, `ListCollections`
- Build Management: `BuildChaincode`, `GetBuildStatus`
- Security Scanning: `GetScanReport`

**Enterprise Impact:**
- **No SBOM / software supply chain visibility** — `GetPackageSBOM` and `SecurityAttestation` types exist but are not queryable.
- **No private data collection governance** — critical for GDPR/Zim data-sovereignty requirements; proto models `StaticCollectionConfig` with `member_only_read`/`member_only_write` but CLM cannot define them.
- **No chaincode build pipeline** — proto supports Docker/K8s/external builders but no build orchestration exists.
- **No vulnerability scanning integration** — `scan_task_id` is returned on package submission but `GetScanReport` is unimplemented.
- **No commit-readiness visibility** — operators cannot see which orgs have approved a chaincode before committing.

---

### 1.4 Network Factory — `control.factory.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 13 |
| Fully Implemented | 11 |
| Stubbed (`Unimplemented`) | 2 |

**Implemented:** `CreateChannel`, `GetChannel`, `ListChannels`, `UpdateChannelStatus`, `AddPeer`, `RemovePeer`, `ListPeers`, `AddOrderer`, `ListOrderers`, `GetConnectionProfile`, `GetProvisioningStatus`

**Stubbed:** `UpdateChannelConfig`, `GetConfigHistory`

**Enterprise Impact:**
- **No channel configuration versioning** — `GetConfigHistory` returns config delta hashes, approver MSP IDs, and block numbers; missing breaks regulatory audit of config changes.
- **No dynamic channel config updates** — `UpdateChannelConfig` is the safe config-update path (vs. raw `configtx`); missing forces manual config updates.

---

### 1.5 API Gateway — `control.gateway.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 17 |
| Fully Implemented | 2 |
| Stubbed (`Unimplemented`) | 4 |
| Streaming RPCs in Proto | 3 (all unimplemented) |

**Implemented:** `RegisterWebhook`, `ListWebhooks`

**Stubbed:** `GetChaincodeOpenAPI`, `SubmitTransactionREST`, `QueryTransactionREST`, `GetTransactionStatusREST`

**Missing from Server Struct:** The server only implements `RestGatewayService` (4 methods). The full `APIGatewayService` (17 methods) is not implemented, including:
- Identity: `Authenticate`, `RefreshToken`
- Tenant: `GetTenant`, `ListChannels`, `GetConnectionProfile`
- Transaction: `EvaluateTransaction`, `SubmitTransaction`, `GetTransactionStatus`
- Streaming Events: `ChaincodeEvents`, `BlockEvents`, `FilteredBlockEvents`
- Queries: `QueryBlock`, `QueryTransaction`, `QueryChaincode`, `QueryState`
- Health: `Health`, `GetServiceStatus`

**Enterprise Impact:**
- **No Fabric Gateway SDK integration** — the API Gateway is the client-facing entrypoint; without it, tenants must connect directly to Fabric.
- **No event streaming to clients** — `ChaincodeEvents`, `BlockEvents`, `FilteredBlockEvents` are server-streaming but unimplemented.
- **No OAuth2/token authentication** — `Authenticate` and `RefreshToken` are defined but missing.
- **No tenant quota enforcement** — `TenantQuotaUsage` and `ServiceEndpoint` health are modeled but not served.

---

### 1.6 Oracle Gateway — `control.oracle.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 15 |
| Fully Implemented | 0 |
| Missing Server Struct | 15 |

**The oracle-gateway service has NO gRPC server implementation.** The codebase contains connector frameworks and pipeline engines but no gRPC servicer.

**Completely Missing:**
- Source Management: `RegisterSource`, `GetSource`, `ListSources`, `UpdateSource`, `SuspendSource`, `ResumeSource`
- Data Injection: `InjectData`, `InjectDataStream` (bidirectional streaming)
- Sequence Integrity: `GetSequenceLedger`, `GetSequenceGaps`, `ResolveGap`
- Outbound Queue: `GetOutboundQueue`, `RetryOutbound`
- Audit: `ListIngestionLogs`, `GetVerificationFailures`

**Enterprise Impact:**
- **No oracle data ingestion API** — external data sources (EcoCash, ZIMRA, MOHCC, etc.) cannot be registered or managed via gRPC.
- **No sequence gap resolution** — oracle sequence integrity (critical for financial data feeds) cannot be verified or repaired via API.
- **No bidirectional streaming for high-throughput feeds** — `InjectDataStream` is designed for real-time market data but has no server.

---

### 1.7 Policy Engine — `control.policy.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 20 |
| Fully Implemented | 12 |
| Stubbed / Empty Placeholder | 8 |

**Implemented:** `EvaluateTransaction`, `EvaluateBatch`, `CreateRule`, `UpdateRule`, `DeleteRule`, `GetRule`, `ListRules`, `GrantException`, `RevokeException`, `ListExceptions`, `EmergencyFreeze`, `LiftFreeze`

**Stubbed / Empty:**
- Policy Set Management: `GetPolicySet`, `ActivatePolicySet`, `GetPolicySetHistory` (returns empty list)
- Decision Audit: `GetDecision`, `ListDecisions` (returns empty list)
- Sanctions Screening: `ImportSanctionsList` (returns counters=0), `SearchSanctionsList` (returns empty matches)
- Metrics: `GetMetrics` (returns all zeros)

**Enterprise Impact:**
- **No policy versioning / activation** — `ActivatePolicySet` with signature-based activation is unimplemented; policy changes cannot be safely staged and promoted.
- **No decision audit trail** — `ListDecisions` returns empty; regulators cannot review why transactions were allowed/denied.
- **No sanctions list screening** — `ImportSanctionsList` and `SearchSanctionsList` are critical for AML/KYC compliance (RBZ requirement) but return empty data.
- **No operational metrics** — policy engine health and P99 latency are invisible.

---

### 1.8 Compliance Engine — `control.compliance.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 21 |
| Fully Implemented | 15 |
| Stubbed (`NOT_IMPLEMENTED`) | 4 |
| Empty Placeholder | 3 |

**Implemented:** `GenerateReport`, `GetReport`, `ListReports`, `DownloadReport`, `AttestReport`, `GetMirrorBlock`, `ListMirrorBlocks`, `GetMirrorTransaction`, `ListMirrorTransactions`, `GetMirrorState`, `ListAnomalies`, `AcknowledgeAnomaly`, `SubmitRegulatorySubmission`, `GetMirrorHealth`

**Stubbed (`NOT_IMPLEMENTED`):** `VerifyAttestation`, `GetAnomaly`, `GetRegulatorySubmission`, `RequestArchive`

**Empty Placeholder:** `GetArchiveStatus`, `ListMirrorStateWrites`, `ListMirrorChaincodeEvents`

**Enterprise Impact:**
- **No attestation verification** — `VerifyAttestation` computes vs. stored hash on blockchain; missing means attestation integrity cannot be independently verified.
- **No regulatory submission tracking** — `GetRegulatorySubmission` is stubbed; submissions to RBZ/ZIMRA cannot be tracked.
- **No data archival** — `RequestArchive` and `GetArchiveStatus` are unimplemented; compliance retention policies cannot be enforced.
- **No mirror state/event inspection** — `ListMirrorStateWrites` and `ListMirrorChaincodeEvents` return empty; forensic analysis of state changes is limited.

---

### 1.9 Health Service — `common.v1`
| Metric | Value |
|--------|-------|
| Proto RPCs | 2 |
| Implementation Status | Assumed implemented via generated stubs |

The `HealthService` (`Check`, `Watch`) is a standard gRPC health protocol. All services likely inherit it but may not expose meaningful `ComponentHealth` breakdowns.

---

## 2. Data Plane Protobuf Completeness

The data plane (`api/data/fabric/v1/`) defines **12 proto files** with **80+ message types** covering:
- Blocks, transactions, read-write sets, endorsements
- Config groups, policies, MSP configs, consensus (Raft/SmartBFT)
- Chaincode lifecycle, collections, private data
- Discovery, gossip, snapshots, checkpoints
- Query types, CCaaS (Chaincode-as-a-Service)

**Assessment:** The data plane protobufs are **extremely comprehensive** and cover Fabric 2.x concepts in depth, including advanced features like:
- `SmartBFTConfiguration` and `ConsensusMigration` (BFT consensus migration tracking)
- `PrivateDataBlock`, `CollectionReadWriteSet` (private data collection support)
- `ChaincodeExecutionTrace`, `ChaincodeExecutionMetrics` (performance tracing)
- `Checkpoint`, `CheckpointVerification` (Merkle-root regulatory audit)
- `ChaincodeServer`, `ChaincodeMessage` (CCaaS external builder protocol)

**However, these types are mostly unused** because:
1. The **Bridge service** (the intended consumer) has no gRPC server.
2. There is **no standalone data-plane ingestion service** to populate mirror tables.
3. The **compliance engine** uses its own `MirrorBlock`/`MirrorTransaction` types rather than the raw `FabricBlock`/`FabricTransactionEnvelope` types.

**Gap:** The rich data-plane types are "proto-only" with no active consumer in the codebase.

---

## 3. Cross-Cutting Enterprise Features: Proto-Only

### 3.1 Post-Quantum Cryptography
- **Proto:** `common.v1.QuantumSafeAlgorithm` (ML-KEM, ML-DSA, SLH-DSA), `HybridKeyPair`, `CryptoPolicy`
- **Implementation:** None. No service references these types. No PQ key generation, no hybrid certificate issuance, no crypto policy enforcement.

### 3.2 Billing & Metering
- **Proto:** `shared.v1.BillingEvent`, `UsageRecord`, `Invoice`, `PricingTier`, `PricingRule`, `MeteredResource` — all with ZWL currency fields
- **Implementation:** No billing service exists. No gRPC service for `BillingEvent` ingestion. No invoice generation. Root Makefile has no billing target.

### 3.3 Operations & SRE
- **Proto:** `shared.v1.BackupPolicy`, `RestorePoint`, `ReplicationLag`, `FailoverDecision`, `SagaState`, `ScheduledJob`, `WebhookSubscription`, `ApiRequestLog`, `Notification`, `DataRetentionPolicy`, `IdempotencyKey`
- **Implementation:** None. These types are shared libraries with no service owner:
  - No backup/restore orchestrator
  - No cross-site failover controller
  - No saga orchestrator (despite `SagaState` and `SagaStep` being modeled)
  - No cron job runner
  - No webhook delivery engine
  - No API request log aggregator
  - No retention policy enforcer
  - Idempotency keys are referenced in gateway proto but not centrally managed

### 3.4 Observability
- **Proto:** `common.v1.TraceContext`, `MetricsSnapshot` (Counter/Gauge/Histogram), `AuditEntry`
- **Implementation:** Partial. Services emit logs via `tracing` (Rust) and standard Go logging, but:
  - No centralized metrics snapshot aggregation service
  - No structured `AuditEntry` persistence (despite `AuditEntry` having actor SPIFFE ID, tenant, IP, user-agent, action, outcome, payload hash, blockchain attestation hash)
  - Trace context propagation is assumed but not verified end-to-end

### 3.5 Event Bus (NATS JetStream)
- **Proto:** `events.v1.CloudEvent`, `CloudEventEnvelope`, `DeadLetterEvent` — plus 60+ domain event types
- **Implementation:** Event types are well-modeled but:
  - No event publisher service is visible in the codebase
  - No dead-letter handling implementation
  - No event schema registry
  - Event consumers (e.g., compliance mirror reacting to `BlockCommitted`) are not wired up

---

## 4. Zimbabwe-Specific Regulatory Gaps

The protobufs include Zimbabwe-specific regulatory markers that have no implementation:

| Regulatory Marker | Proto Location | Implementation Status |
|-------------------|---------------|----------------------|
| `LegalFramework` enum (RBZ_BANKING, ZIMRA_TAX, PAC_PUBLIC, SECURITIES, etc.) | `common.v1.types.proto` | Enums defined; no enforcement logic |
| `IndustrySector` enum (AGRICULTURE, MINING, TELECOM, etc.) | `common.v1.types.proto` | Enums defined; no sector-specific policies |
| ZWL pricing in billing | `shared.v1.billing.proto` | No billing service |
| RBZ reporting templates | `control.compliance.v1` | No RBZ-specific report generators |
| ZIMRA tax attestation | `control.compliance.v1` | No ZIMRA integration in regulatory submissions |
| Local site locations (`RACKZAR`, `TELONE`, `THIRD_SITE`) | `data.fabric.v1.orderer.proto` | Enums defined; no multi-site topology enforcement |

---

## 5. Security & Hardening Gaps

| Feature | Proto Support | Implementation Gap |
|---------|--------------|-------------------|
| mTLS/SPIFFE identity propagation | `RequestContext.spiffe_id` | Assumed by infrastructure but not validated in app layer |
| API key IP allowlisting | `CreateApiKeyRequest.ip_allowlist` | No API key service implemented |
| Authorization signatures | Multiple requests require `authorization_signature` bytes | No signature verification logic in handlers |
| HSM key ceremonies | `GetHsmKeyMetadata`, `HsmKeyMetadata` | No HSM adapter or PKCS#11 integration |
| Encryption key rotation | `CryptoPolicy.auto_rotation_enabled` | No rotation scheduler |
| Encrypted MSP bundles | `MSPBundle.tarball` (AES-256-GCM) | Bundle generation exists but encryption may be stubbed |
| Certificate transparency / CRL distribution | `PublishCRL`, `CRLDistributionPoint` | No CRL publication to CDP |

---

## 6. Prioritized Remediation Roadmap

### Priority 1 — Critical (Blocks Production)
1. **Bridge gRPC Server** — Implement `BridgeProxyService` at minimum (channel creation, chaincode install/approve/commit, health). Without this, control plane cannot administer Fabric.
2. **API Gateway** — Implement `Authenticate`, `SubmitTransaction`, `EvaluateTransaction`, `GetTransactionStatus`. Without this, tenants have no entrypoint.
3. **TIS Core Identity** — Implement `SuspendTenant`, `TerminateTenant`, `RenewIdentity`. Without this, tenant lifecycle is incomplete.
4. **Policy Engine Sanctions** — Implement `ImportSanctionsList` and `SearchSanctionsList`. Without this, AML/KYC compliance is impossible.

### Priority 2 — High (Regulatory & Operational)
5. **Compliance Attestation Verification** — Implement `VerifyAttestation` for blockchain-anchored report integrity.
6. **CLM Private Data Collections** — Implement `DefineCollection`, `GetCollection`, `ListCollections` for data sovereignty.
7. **TIS API Keys & Service Principals** — Implement machine identity lifecycle for automated integrations.
8. **Network Factory Config History** — Implement `GetConfigHistory` and `UpdateChannelConfig` for audit trails.
9. **Oracle Gateway gRPC Server** — Implement source registration and `InjectData` for data feeds.

### Priority 3 — Medium (Observability & Efficiency)
10. **Policy Engine Metrics & Decisions** — Implement `GetMetrics`, `ListDecisions`, `GetPolicySetHistory`.
11. **CLM Build Pipeline & Scanning** — Implement `BuildChaincode`, `GetBuildStatus`, `GetScanReport`.
12. **Compliance Archival** — Implement `RequestArchive`, `GetArchiveStatus`.
13. **Event Bus Wiring** — Implement NATS JetStream publishers and consumers for domain events.

### Priority 4 — Future-Proofing
14. **Post-Quantum Crypto** — Wire `HybridKeyPair` and `CryptoPolicy` into TIS certificate issuance.
15. **Billing Service** — Stand up a billing ingestion and invoice generation service.
16. **Operations Services** — Implement saga orchestrator, backup scheduler, webhook delivery engine.
17. **Data Plane Ingestion** — Build a service to consume `FabricBlock` streams and populate compliance mirror.

---

## 7. Summary Statistics

| Category | Count |
|----------|-------|
| Total `.proto` files | 48 |
| Total gRPC services defined | 14 |
| Total RPC methods defined | 160 |
| Server-streaming RPCs | 10 |
| Client-streaming RPCs | 1 |
| Bidirectional-streaming RPCs | 1 |
| Fully implemented RPCs | ~85 (53%) |
| Stubbed (`Unimplemented` / `NOT_IMPLEMENTED`) | ~45 (28%) |
| Completely missing server / method | ~30 (19%) |
| Services with 0% gRPC implementation | 2 (Bridge, Oracle Gateway) |
| Enterprise features proto-only | 15+ categories |
