# Compliance & Reporting Engine

> **Component:** Control Plane — Regulatory Interface  
> **Language:** Python  
> **Critical Path:** No  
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
8. [Key Processes](#8-key-processes)
9. [Hexagonal Architecture](#9-hexagonal-architecture)
10. [Report Generation Pipeline](#10-report-generation-pipeline)
11. [Operational Characteristics](#11-operational-characteristics)
12. [API Reference](#12-api-reference)
13. [Security Considerations](#13-security-considerations)
14. [Cross-References](#14-cross-references)

---

## 1. Purpose and Positioning

The Compliance Engine is the **Regulatory Interface**. It transforms the cryptographic ledger into structured, queryable, and attestable reports without requiring regulators or auditors to interact directly with blockchain infrastructure. It maintains the legal and regulatory coherence of the platform.

**Why Python?** Python is the standard tool for data processing and report generation. The Compliance Engine is **not on the transaction critical path**, so its performance characteristics (single-threaded GIL) are acceptable. The rich ecosystem of data science and reporting libraries (pandas, ReportLab, WeasyPrint) provides significant productivity advantages.

> **Report Template Management:** Report templates are stored as versioned assets in the monorepo (`/templates/reports/`) and injected into the container at build time. Template changes require CI build and deployment.

**Position in Architecture:** The Compliance Engine operates under a separate MSP (`AuditorMSP`) with **read-only access**. It can consume blocks and generate reports but cannot submit transactions or modify policy. It subscribes to block events from the Data Plane and maintains a relational mirror for analytical queries.

---

## 2. Domain Model

### 2.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **LedgerMirror** | A relational representation of blockchain state maintained by consuming committed blocks. | Eventually consistent with the ledger; optimized for analytical queries |
| **Report** | A structured output generated from mirrored data to satisfy a specific regulatory or business requirement. | PDF or Excel with embedded cryptographic proof-of-integrity |
| **Attestation** | A cryptographic proof linking a report to a specific point in the blockchain. | Report hash recorded on BaaS System Channel via `AUDIT` primitive |
| **RetentionPolicy** | Rules governing the lifecycle of mirrored data. | Hot (90 days) → Warm (1 year) → Cold (7 years) |

### 2.2 Report Types

| Report Type | Description | Frequency | Recipients |
|------------|-------------|-----------|------------|
| **Daily Transaction Summary** | Aggregated transaction volumes, values, and statuses per tenant | Daily | Tenant admins, regulators |
| **Sanctions Screening Log** | All transactions screened against sanctions lists with results | Real-time | Compliance officer, regulators |
| **Suspicious Activity Alert** | Flagged transactions matching anomaly patterns | Real-time | Compliance officer, FIU |
| **Balance Attestation** | Cryptographic proof of account balances or inventory at a point in time | Monthly | Auditors, regulators |
| **Chaincode Deployment Audit** | All chaincode deployments with approvals and checksums | Quarterly | Security team, regulators |
| **Identity Lifecycle Report** | All enrollments, renewals, and revocations per tenant | Monthly | Tenant admins, regulators |
| **System Channel Governance** | All configuration changes and votes | Quarterly | BaaS governance board |

### 2.3 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `BlockRange` | Start and end block numbers for a report | start_block <= end_block; both must exist |
| `ReportHash` | SHA-256 of the finalized report document | Computed after generation; used for attestation |
| `AttestationTxID` | Fabric transaction ID of the AUDIT transaction | Links report to immutable ledger |
| `RetentionTier` | Hot, Warm, or Cold | Auto-migrated based on age |

### 2.4 Domain Events

| Event | Publisher | Subscribers | Payload |
|-------|-----------|-------------|---------|
| `MirrorSynced` | Compliance Engine | Internal | Block height, channel, lag time |
| `ReportGenerated` | Compliance Engine | Regulator Portal | Report metadata, download URL |
| `AnomalyDetected` | Compliance Engine | Compliance Officer | Pattern type, evidence, severity |
| `AttestationConfirmed` | Compliance Engine | Report record | Transaction ID, block number |
| `DataArchived` | Compliance Engine | Internal | Archive reference, original block range |

---

## 3. Responsibilities

- Consume block events from the Data Plane and maintain a normalized, queryable state mirror in PostgreSQL
- Generate standardized reports: daily transaction summaries, sanctions screening logs, suspicious activity alerts, and balance attestations
- Compute cryptographic proofs linking report contents to specific ledger blocks and transaction IDs
- Automate regulatory submission workflows for applicable oversight bodies (e.g., RBZ for financial, ZIMRA for customs, PAC for public sector)
- Manage data retention policies: hot data (recent 90 days) in PostgreSQL, warm data (1 year) in compressed archive, cold data (7 years) in offline encrypted storage

---

## 4. Input Interfaces

| Input | Source | Description | Format |
|-------|--------|-------------|--------|
| **Block Events** | Data Plane Event Stream (via Bridge) | Committed blocks, transactions, state changes, chaincode events | Fabric `common.Block` protobuf over gRPC Deliver |
| **Tenant Metadata** | TIS (via gRPC) | Legal entity names, license numbers, regulatory classification | Protobuf `GetTenant` response |
| **Policy Violation Alerts** | Policy Engine (via NATS) | Denied transactions, sanctions hits, limit breaches | CloudEvents |
| **Report Request** | Regulator Portal / API | Date range, tenant scope, report type | gRPC or REST API request |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Regulatory Report** | Regulator Portal / Secure Email | PDF/Excel with embedded cryptographic proof-of-integrity | PDF (PDF/A-2a) or Excel (XLSX) |
| **Attestation Transaction** | Data Plane (BaaS System Channel) | `AUDIT` primitive containing report hash | Fabric transaction via Bridge |
| **Anomaly Alert** | Compliance Officer / Regulators | Real-time notification of suspicious patterns | Email + PagerDuty for P1 |
| **Data Retention Archive** | MinIO (TelOne) | Compressed, encrypted historical datasets | Parquet (compressed with Snappy) |

---

## 6. Controls and Guarantees

### 6.1 Tamper Evidence
Every report contains a SHA-256 hash that is **attested on the blockchain**. Modifying the report after generation invalidates the cryptographic proof. The attestation process:
1. Generate report
2. Compute SHA-256 hash of report file
3. Submit `AUDIT` transaction to BaaS System Channel containing hash
4. Receive block confirmation
5. Append transaction ID to report footer

### 6.2 Least Privilege Access
Regulatory users receive **read-only credentials**. They cannot query live transaction streams, only processed reports. Access is scoped by tenant and report type.

### 6.3 Data Sovereignty
All compliance data remains **within Zimbabwe**. No cross-border replication of regulatory reports. Hot data at Rackzar; warm/cold at TelOne.

### 6.4 Audit Independence
The Compliance Engine operates under a separate MSP (`AuditorMSP`) with read-only access. It cannot submit transactions (except `AUDIT` attestation), modify policy, or alter mirrored data.

### 6.5 Retention Policy
| Tier | Storage | Medium | Access Time | Retention |
|------|---------|--------|-------------|-----------|
| **Hot** | PostgreSQL primary | NVMe SSD | Milliseconds | 90 days |
| **Warm** | MinIO at TelOne | SATA SSD (compressed) | Seconds | 1 year |
| **Cold** | MinIO at TelOne (replica) | HDD (encrypted) | Minutes | 7 years |

---

## 7. Data Managed

| Dataset | Schema | Retention | Access Pattern |
|---------|--------|-----------|----------------|
| **Block headers** | `compliance.mirror_blocks` | Hot 90d, Warm 1yr, Cold 7yr | Time-range queries |
| **Transaction records** | `compliance.mirror_transactions` | Hot 90d, Warm 1yr, Cold 7yr | Tenant-filtered queries |
| **State history** | `compliance.mirror_state` | Hot 90d, Warm 1yr, Cold 7yr | Key-value temporal queries |
| **Chaincode events** | `compliance.mirror_events` | Hot 90d, Warm 1yr, Cold 7yr | Event-type filtered queries |
| **Daily aggregates** | `compliance.mv_daily_aggregates` | Hot 90d, Warm 1yr | Pre-computed reporting |
| **Balance snapshots** | `compliance.mv_balance_snapshots` | Hot 90d, Warm 1yr | Point-in-time attestation |
| **Generated reports** | `compliance.reports` | Permanent (metadata only) | Lookup by ID, date, tenant |
| **Attestation index** | `compliance.attestations` | Permanent | Report hash → tx ID mapping |
| **Anomaly records** | `compliance.anomalies` | 7 years | Compliance investigation |

---

## 8. Key Processes

### 8.1 Mirror Synchronization

```
[Peer] → Committed block (via Bridge Deliver stream)
            |
            v
    [Compliance Engine] Deserialize protobuf
            |
            v
    [Compliance Engine] Parse transactions
            (extract tx_id, msp_identity, chaincode, function, status)
            |
            v
    [Compliance Engine] Extract state writes
            (parse read-write sets, identify written keys/values)
            |
            v
    [Compliance Engine] Insert into PostgreSQL mirror
            (blocks, transactions, state_history tables)
            |
            v
    [Compliance Engine] Update materialized views
            (async refresh of aggregate tables)
            |
            v
    [Compliance Engine] Update checkpoint
            (persist last processed block number per channel)
            |
            v
    [Compliance Engine] Emit MirrorSynced event
```

**Consistency guarantee:** Mirror is eventually consistent. Lag is monitored; alert fires if lag exceeds 5 blocks.

### 8.2 Report Generation

```
[Requester] → Report request (type, tenant scope, date range)
                    |
                    v
            [Compliance Engine] Validate request
                    (authorization, date range within retention)
                    |
                    v
            [Compliance Engine] Query mirror
                    (tenant-filtered, date-range constrained)
                    |
                    v
            [Compliance Engine] Compute aggregates
                    (group by day, sum values, count transactions)
                    |
                    v
            [Compliance Engine] Embed block hash references
                    (first and last block in range)
                    |
                    v
            [Compliance Engine] Delegate to Report Generator
                    (PDF or Excel formatting)
                    |
                    v
            [Compliance Engine] Compute SHA-256 hash of report
                    |
                    v
            [Compliance Engine] Submit AUDIT transaction
                    (report hash to BaaS System Channel)
                    |
                    v
            [Compliance Engine] Wait for block confirmation
                    |
                    v
            [Compliance Engine] Append tx ID to report footer
                    |
                    v
            [Compliance Engine] Persist report record
                    (metadata + storage location + attestation reference)
                    |
                    v
            [Compliance Engine] Return report to requester
                    (download URL + attestation proof)
```

### 8.3 Anomaly Detection

```
[Scheduled Job] → Every hour
                        |
                        v
                [Compliance Engine] Run SQL anomaly queries:
                        - Structuring: multiple transactions just below reporting threshold
                        - Rapid movement: funds transferred through multiple accounts quickly
                        - Sanctioned counterparties: post-hoc verification against updated lists
                        - Round-trip transactions: A→B→A patterns
                        - Unusual hours: transactions outside normal business hours
                        |
                        v
                [Compliance Engine] Score each finding
                        (severity: LOW, MEDIUM, HIGH, CRITICAL)
                        |
                        v
                [Compliance Engine] Persist anomaly records
                        |
                        v
                [Compliance Engine] Alert on HIGH and CRITICAL
                        (Email to compliance officer)
                        |
                        v
                [Compliance Engine] Alert on CRITICAL
                        (PagerDuty P1 + immediate regulatory notification)
```

### 8.4 Retention Enforcement

```
[Scheduled Job] → Daily at 02:00 CAT
                        |
                        v
                [Compliance Engine] Identify records exceeding retention
                        (Hot > 90 days, Warm > 1 year)
                        |
                        v
                Hot → Warm:
                        Export to Parquet (Snappy compression)
                        Upload to MinIO (TelOne)
                        Verify checksum
                        Delete from PostgreSQL (VACUUM)
                        |
                        v
                Warm → Cold:
                        Encrypt with AES-256-GCM
                        Move to cold storage tier
                        Update catalog
                        |
                        v
                [Compliance Engine] Log all migrations
                        (audit trail of data movement)
                        |
                        v
                Attestation proofs retained permanently
                        (even when underlying data is archived)
```

---

## 9. Hexagonal Architecture

### 9.1 Layer Structure

| Layer | Components | Technology | Visibility |
|-------|-----------|------------|------------|
| **Domain** | `Report` aggregate, `AttestationRecord`, `BlockRange`, `LedgerMirror` | Pure Python | No external dependencies |
| **Ports** | `MirrorRepository`, `ReportRepository`, `BlockEventSubscriber`, `ReportGenerator`, `AttestationClient` | Python protocols/ABC | Declared in domain |
| **Application** | `MirrorSynchronizationService`, `ReportRequestHandler`, `AnomalyDetectionService`, `RetentionPolicyEnforcer` | Python | Orchestrates domain |
| **Adapters** | PostgreSQL mirror, Fabric event listener, ReportLab/WeasyPrint generator, gRPC server | PostgreSQL, Fabric SDK, ReportLab, gRPC | Depends on domain |

### 9.2 Port Definitions (Python)

```python
from typing import Protocol, List, Optional
from dataclasses import dataclass

class MirrorRepository(Protocol):
    """Persists normalized blockchain data."""
    async def insert_block(self, block: Block) -> None: ...
    async def insert_transactions(self, txs: List[Transaction]) -> None: ...
    async def insert_state_writes(self, writes: List[StateWrite]) -> None: ...
    async def get_last_checkpoint(self, channel_id: str) -> int: ...
    async def query_for_report(self, filter: ReportFilter) -> QueryResult: ...

class ReportGenerator(Protocol):
    """Produces formatted documents from query results."""
    async def generate_pdf(self, data: QueryResult, template: str) -> bytes: ...
    async def generate_excel(self, data: QueryResult, template: str) -> bytes: ...

class BlockEventSubscriber(Protocol):
    """Consumes committed blocks from Fabric peers."""
    async def subscribe(self, channel_id: str, start_block: int) -> AsyncIterator[Block]: ...
    async def get_current_height(self, channel_id: str) -> int: ...

class AttestationClient(Protocol):
    """Submits report hashes to the Data Plane for immutable recording."""
    async def attest(self, report_hash: str) -> AttestationRecord: ...
```

### 9.3 Adapter Implementations

| Adapter | Port | Technology | Notes |
|---------|------|------------|-------|
| `PostgreSQLMirrorRepository` | `MirrorRepository` | PostgreSQL 16+, asyncpg | Optimized indexes on block_height, timestamp; hash-chained audit |
| `FabricEventListenerAdapter` | `BlockEventSubscriber` | Fabric Python SDK | Persistent gRPC stream to peer Deliver service |
| `ReportLabAdapter` | `ReportGenerator` | ReportLab (PDF), openpyxl (Excel) | Templates per regulatory requirement |
| `BridgeAttestationClient` | `AttestationClient` | gRPC via Bridge | Uses `AuditorMSP` identity |
| `ComplianceGRPCServer` | API exposure | grpcio | Report requests, status queries |
| `MinIOArchiveAdapter` | Cold storage | MinIO Python SDK | Parquet export, encryption |

---

## 10. Report Generation Pipeline

```
Report Request
        |
        v
+------------------+
|  Authorization   |  ← Validate requester has access to tenant and report type
+------------------+
        |
        v
+------------------+
|   Data Query     |  ← Query mirror with tenant filter + date range
+------------------+
        |
        v
+------------------+
|  Aggregation     |  ← Compute sums, counts, averages per period
+------------------+
        |
        v
+------------------+
| Block References |  ← Embed first/last block hashes for cryptographic proof
+------------------+
        |
        v
+------------------+
|   Formatting     |  ← Generate PDF or Excel with branding and metadata
+------------------+
        |
        v
+------------------+
|  Hash Compute    |  ← SHA-256 of report document
+------------------+
        |
        v
+------------------+
|  Attestation     |  ← Submit AUDIT transaction to System Channel
+------------------+
        |
        v
+------------------+
|  Confirmation    |  ← Wait for block inclusion
+------------------+
        |
        v
+------------------+
|  Footer Append   |  ← Add tx ID and block number to report footer
+------------------+
        |
        v
+------------------+
|  Storage + Return|  ← Persist record, return download URL
+------------------+
```

---

## 11. Operational Characteristics

| Characteristic | Value | Rationale |
|---------------|-------|-----------|
| **Mirror access** | Read-only | No application may modify mirrored data |
| **Report generation** | Asynchronous and resource-intensive | Queued and processed by priority |
| **Attestation** | Non-repudiable proof of integrity | Hash mismatch = tampering |
| **Availability target** | 99.5% | Not on critical transaction path |
| **Mirror lag tolerance** | Alert at > 5 blocks | Eventually consistent |
| **Report generation SLA** | P99 < 5 minutes for standard reports | Complex reports may take longer |
| **Anomaly detection** | Hourly batch + real-time alerts | Balance between thoroughness and latency |
| **Language** | Python 3.12+ | Rich ecosystem for data processing and reporting |

### 11.1 SLO/SLI Definitions

| SLI | SLO | Error Budget |
|-----|-----|--------------|
| Mirror lag (blocks) | < 3 blocks 99% of the time | 1% of month |
| Report generation latency (P99) | < 5 minutes | 1% of month |
| Anomaly detection coverage | 100% of scheduled runs complete | 0 |
| Attestation success rate | > 99.9% | 0.1% of month |

### 11.2 Recommended Dashboards
1. **Tenant Health Dashboard** — Per-tenant transaction success rates, latency, policy denials
2. **Consensus Health** — Raft term stability, leader election frequency, block cutting rates
3. **Compliance Posture** — Time since last attestation, mirror lag, audit log integrity

---

## 12. API Reference

```protobuf
// api/control/compliance/v1/service.proto

service ComplianceEngineService {
    // Report management
    rpc GenerateReport(GenerateReportRequest) returns (GenerateReportResponse);
    rpc GetReport(GetReportRequest) returns (GetReportResponse);
    rpc ListReports(ListReportsRequest) returns (ListReportsResponse);
    rpc DownloadReport(DownloadReportRequest) returns (stream DownloadReportResponse);

    // Attestation
    rpc VerifyAttestation(VerifyAttestationRequest) returns (VerifyAttestationResponse);

    // Mirror status
    rpc GetMirrorStatus(GetMirrorStatusRequest) returns (GetMirrorStatusResponse);

    // Anomaly management
    rpc ListAnomalies(ListAnomaliesRequest) returns (ListAnomaliesResponse);
    rpc AcknowledgeAnomaly(AcknowledgeAnomalyRequest) returns (AcknowledgeAnomalyResponse);
}
```

---

## 13. Security Considerations

### 13.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Report tampering** | Tampering | SHA-256 hash attested on blockchain; tamper-evident footer |
| **Unauthorized data access** | Information Disclosure | Row-level security; tenant-scoped queries; read-only AuditorMSP |
| **Mirror data modification** | Tampering | Read-only access; hash-chained audit; no application writes |
| **Regulatory report suppression** | Repudiation | Automated scheduling; immutable report registry |
| **Anomaly alert suppression** | Denial of Service | Independent alerting paths (email + PagerDuty + regulatory API) |

### 13.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Report encryption keys | Vault Transit | 90 days |
| MinIO archive credentials | Vault | 90 days |
| Regulatory reporting API keys | Vault | 90 days |

### 13.3 Audit Requirements (Regulatory Compliance)

- Every report generation logged: report_type, tenant_scope, block_range, report_hash, attestation_tx_id
- Every anomaly detection logged: pattern_type, evidence, severity, acknowledgment_status
- Every data archive migration logged: source_table, archive_reference, checksum, deletion_timestamp
- Regulatory reporting views are tenant-configurable per industry requirements
- All events retained 7 years in `compliance.reports` and `compliance.anomalies` (hash-chained; attested on System Channel)

## 14. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| TIS | [01-tenant-identity-service.md](01-tenant-identity-service.md) | Retrieves tenant metadata for reports |
| Policy Engine | [04-policy-governance-engine.md](04-policy-governance-engine.md) | Receives denial decisions for reporting |
| Oracle Gateway | [05-oracle-gateway.md](05-oracle-gateway.md) | Receives ingestion events for reporting |
| Peer Cluster | [../data-plane/02-peer-cluster.md](../data-plane/02-peer-cluster.md) | Consumes block events via Deliver |
| Orderer Cluster | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) | Submits AUDIT attestation transactions |
