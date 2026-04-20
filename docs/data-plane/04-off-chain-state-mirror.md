# Off-Chain State Mirror (PostgreSQL)

> **Component:** Data Plane — Query and Compliance Layer  
> **Technology:** PostgreSQL 16+  
> **Critical Path:** No  
> **Document Version:** 2.0

---

## Table of Contents

1. [Purpose and Positioning](#1-purpose-and-positioning)
2. [Core Responsibilities](#2-core-responsibilities)
3. [Domain Model](#3-domain-model)
4. [Input Interfaces](#4-input-interfaces)
5. [Output Interfaces](#5-output-interfaces)
6. [Controls and Guarantees](#6-controls-and-guarantees)
7. [Data Managed](#7-data-managed)
8. [Schema Design](#8-schema-design)
9. [Key Processes](#9-key-processes)
10. [Retention Policy](#10-retention-policy)
11. [Operational Characteristics](#11-operational-characteristics)
12. [Failure Scenarios](#12-failure-scenarios)
13. [Security Considerations](#13-security-considerations)
14. [Cross-References](#14-cross-references)

---

## 1. Purpose and Positioning

The State Mirror is the **Query and Compliance Layer** of the Data Plane. It exists because Fabric peers are optimized for consensus and validation, not for complex analytics or regulatory reporting. The mirror provides read-only, relational access to blockchain state without compromising the ledger's integrity.

**Key Principle:** The mirror is **strictly eventually consistent** with the peer ledger. It does not participate in consensus and cannot alter blockchain state. It serves as the primary data source for the Compliance Engine, tenant dashboards, and regulatory reporting tools.

**Position in Architecture:** The State Mirror consumes committed block events from peers via the Deliver service, deserializes transaction payloads and read-write sets, and populates relational tables optimized for querying and reporting. It sits alongside (not within) the Peer Cluster.

---

## 2. Core Responsibilities

- Consume committed block events from peers in real-time
- Parse transaction envelopes, read-write sets, and chaincode events
- Normalize blockchain data into relational tables (transactions, state history, blocks)
- Maintain materialized views for common reporting patterns
- Provide query interfaces for the Compliance Engine, tenant dashboards, and regulatory portals
- Guarantee eventual consistency: the mirror state converges to peer state; it never diverges permanently

---

## 3. Domain Model

### 3.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **Block Event** | A committed block consumed from a peer. | Contains header, transactions, metadata, hash; processed sequentially |
| **Transaction Record** | Normalized representation of a transaction. | ID, status, validation code, MSP identity, chaincode invoked, timestamp |
| **State History** | Temporal record of all key-value writes. | Key-value pairs with block context, transaction ID, and timestamp |
| **Chaincode Event** | Named event emitted by business logic during execution. | Event name, payload, block position, transaction ID |
| **Materialized View** | Pre-computed analytical query result. | Refreshed on schedule; optimized for reporting performance |
| **Checkpoint** | Last processed block number per channel. | Used for crash recovery and resuming synchronization |

### 3.2 Consistency Model

The mirror maintains **eventual consistency** with the peer ledger:
- Under normal conditions, mirror lag should not exceed 2-3 blocks
- Lag is monitored continuously; alert fires if lag exceeds 5 blocks
- The mirror processes blocks in strict sequential order per channel
- No block is skipped; every committed block is mirrored

---

## 4. Input Interfaces

| Input | Source | Description | Format |
|-------|--------|-------------|--------|
| **Committed Blocks** | Peer Cluster (Deliver Service) | Full blocks with all transactions and metadata | Fabric `common.Block` protobuf over gRPC |
| **Chaincode Events** | Peer Cluster (Event Service) | Named events emitted by business logic | Fabric chaincode events over gRPC |
| **Schema Migration** | Compliance Engine / DBA | SQL DDL for new tables, indexes, or views | SQL migration files (versioned) |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Query Results** | Compliance Engine, API Gateway, Regulator Portal | SQL result sets for reports and dashboards | JSON, CSV, or direct SQL |
| **Sync Status** | Observability Stack | Block height lag between mirror and peer | Prometheus metrics |
| **Audit Extract** | Compliance Engine | Filtered datasets for specific regulatory investigations | Parquet or CSV export |

---

## 6. Controls and Guarantees

### 6.1 Read-Only Isolation
The mirror is **never written to by application logic**. Only the event listener inserts data. All application queries are read-only.

### 6.2 Cryptographic Verification
Every mirrored transaction references its block number and transaction ID. Report footers contain block hashes for cross-verification against the ledger.

### 6.3 Data Retention
| Tier | Storage | Medium | Retention | Access Time |
|------|---------|--------|-----------|-------------|
| **Hot** | PostgreSQL primary | NVMe SSD | 90 days | Milliseconds |
| **Warm** | MinIO at TelOne | SATA SSD (compressed Parquet) | 1 year | Seconds |
| **Cold** | MinIO at TelOne (replica) | HDD (encrypted) | 7 years | Minutes |

### 6.4 Access Control
Database users are role-restricted:
- **Compliance officers:** See all tenants (read-only)
- **Tenant admins:** See only their channel's data (row-level security)
- **Regulators:** See specific tenant data via report interface (read-only)
- **Mirror service account:** Write-only (event listener)

### 6.5 Consistency Monitoring
Prometheus alert fires if mirror block height lags peer block height by more than 5 blocks for more than 2 minutes.

---

## 7. Data Managed

| Dataset | Schema Table | Retention | Description |
|---------|-------------|-----------|-------------|
| **Block headers** | `compliance.mirror_blocks` | Tiered | Block hash, timestamp, transaction count, previous hash |
| **Transaction records** | `compliance.mirror_transactions` | Tiered | TX ID, status, validation code, MSP identity, chaincode, function |
| **State history** | `compliance.mirror_state_history` | Tiered | Key, value, block number, transaction ID, timestamp |
| **Chaincode events** | `compliance.mirror_events` | Tiered | Event name, payload, block number, transaction ID |
| **Daily aggregates** | `compliance.mv_daily_aggregates` | Tiered | Pre-computed: tx count, total value, unique identities per day |
| **Balance snapshots** | `compliance.mv_balance_snapshots` | Tiered | Point-in-time balance records per account |
| **Counterparty summaries** | `compliance.mv_counterparty_summaries` | Tiered | Aggregate flows between counterparties |
| **Sync checkpoints** | `compliance.sync_checkpoints` | Permanent | Last processed block number per channel |
| **Anomaly records** | `compliance.anomalies` | 7 years | Detected suspicious patterns |

---

## 8. Schema Design

### 8.1 Core Tables

#### `compliance.mirror_blocks`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `block_number` | `BIGINT` | PK | Block sequence number |
| `channel_id` | `VARCHAR(64)` | PK | Channel identifier |
| `block_hash` | `BYTEA` | NOT NULL | SHA-256 hash of block header |
| `previous_hash` | `BYTEA` | NOT NULL | Hash of previous block |
| `timestamp` | `TIMESTAMPTZ` | NOT NULL | Block timestamp (from Fabric) |
| `tx_count` | `INT` | NOT NULL | Number of transactions in block |
| `data_hash` | `BYTEA` | NOT NULL | Merkle root of transaction hashes |
| `created_at` | `TIMESTAMPTZ` | DEFAULT NOW() | Mirror insertion timestamp |

**Indexes:** `channel_id + block_number` (clustered), `timestamp`, `block_hash`

#### `compliance.mirror_transactions`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `tx_id` | `VARCHAR(128)` | PK | Fabric transaction ID |
| `block_number` | `BIGINT` | FK → blocks | Block containing this transaction |
| `channel_id` | `VARCHAR(64)` | FK → blocks | Channel |
| `msp_identity` | `VARCHAR(128)` | NOT NULL | Submitting identity MSP |
| `chaincode_id` | `VARCHAR(64)` | NOT NULL | Invoked chaincode |
| `function` | `VARCHAR(128)` | | Chaincode function called |
| `validation_code` | `SMALLINT` | NOT NULL | 0=VALID, 11=MVCC_CONFLICT, etc. |
| `status` | `VARCHAR(16)` | NOT NULL | VALID or INVALID |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | Transaction timestamp |
| `ingested_at` | `TIMESTAMPTZ` | DEFAULT NOW() | Mirror insertion timestamp |

**Indexes:** `channel_id + block_number`, `msp_identity`, `chaincode_id`, `created_at`, `validation_code`

#### `compliance.mirror_state_history`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | `BIGSERIAL` | PK | Surrogate key |
| `channel_id` | `VARCHAR(64)` | NOT NULL | Channel |
| `state_key` | `VARCHAR(256)` | NOT NULL | State key (namespace + key) |
| `state_value` | `JSONB` | | Value written (JSON if parseable) |
| `state_value_raw` | `BYTEA` | | Raw bytes if not JSON |
| `block_number` | `BIGINT` | NOT NULL | Block where write occurred |
| `tx_id` | `VARCHAR(128)` | FK → transactions | Transaction that wrote this value |
| `is_delete` | `BOOLEAN` | DEFAULT FALSE | Whether this is a delete operation |
| `written_at` | `TIMESTAMPTZ` | NOT NULL | Block timestamp |

**Indexes:** `channel_id + state_key + written_at` (clustered), `tx_id`, `block_number`

#### `compliance.mirror_events`

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| `id` | `BIGSERIAL` | PK | Surrogate key |
| `channel_id` | `VARCHAR(64)` | NOT NULL | Channel |
| `event_name` | `VARCHAR(128)` | NOT NULL | Chaincode event name |
| `payload` | `JSONB` | | Event payload |
| `block_number` | `BIGINT` | NOT NULL | Block position |
| `tx_id` | `VARCHAR(128)` | NOT NULL | Source transaction |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | Event timestamp |

**Indexes:** `channel_id + event_name`, `block_number`, `created_at`

### 8.2 Materialized Views

#### `compliance.mv_daily_aggregates`

| Column | Type | Description |
|--------|------|-------------|
| `date` | `DATE` | Aggregation date |
| `channel_id` | `VARCHAR(64)` | Channel |
| `tx_count` | `BIGINT` | Total transactions |
| `valid_tx_count` | `BIGINT` | Valid transactions |
| `invalid_tx_count` | `BIGINT` | Invalid transactions |
| `unique_identities` | `BIGINT` | Unique submitting identities |
| `peak_tps` | `INT` | Peak transactions per second |

**Refresh:** Hourly, concurrently (`REFRESH MATERIALIZED VIEW CONCURRENTLY`)

> **Performance Note:** Concurrent refresh requires a unique index on the materialized view. Use `REFRESH MATERIALIZED VIEW CONCURRENTLY` to avoid locking the view during refresh, ensuring reporting queries are not blocked.

#### `compliance.mv_balance_snapshots`

| Column | Type | Description |
|--------|------|-------------|
| `account` | `VARCHAR(256)` | Account identifier (state key) |
| `channel_id` | `VARCHAR(64)` | Channel |
| `balance` | `JSONB` | Current balance |
| `snapshot_time` | `TIMESTAMPTZ` | Snapshot timestamp |
| `block_number` | `BIGINT` | Block at snapshot |

**Refresh:** Daily at 00:00 CAT

---

## 9. Key Processes

### 9.1 Event Consumption

```
[Peer] → Committed block (via Deliver service)
            |
            v
    [Mirror] Open persistent gRPC stream to peer
            (seek to last checkpointed block)
            |
            v
    [Mirror] Receive block → Deserialize protobuf
            |
            v
    [Mirror] Parse header
            (block number, hash, timestamp, tx count)
            |
            v
    [Mirror] Parse each transaction
            (tx_id, msp_identity, chaincode, function, validation code)
            |
            v
    [Mirror] Parse read-write sets
            (identify all state writes)
            |
            v
    [Mirror] Parse chaincode events
            (extract named events and payloads)
            |
            v
    [Mirror] Insert into PostgreSQL (within transaction)
            BEGIN;
            INSERT INTO mirror_blocks ...;
            INSERT INTO mirror_transactions ...;
            INSERT INTO mirror_state_history ...;
            INSERT INTO mirror_events ...;
            UPDATE sync_checkpoints ...;
            COMMIT;
            |
            v
    [Mirror] Update Prometheus metrics
            (lag gauge, throughput counter)
```

### 9.2 State Extraction

For each transaction in a block:
1. Extract the `NsReadWriteSet` from the transaction envelope
2. For each namespace (chaincode) in the read-write set:
   - Iterate through writes
   - For each write: insert into `mirror_state_history` with block context
3. Mark deletes with `is_delete = TRUE`
4. Attempt JSON parsing of values; store both `state_value` (JSONB) and `state_value_raw` (BYTEA)

### 9.3 Aggregation Refresh

```
[Scheduler] → Every hour
                    |
                    v
            [Mirror] REFRESH MATERIALIZED VIEW CONCURRENTLY
                    mv_daily_aggregates
                    |
                    v
            [Mirror] REFRESH MATERIALIZED VIEW CONCURRENTLY
                    mv_balance_snapshots (if scheduled)
                    |
                    v
            [Mirror] Alert on refresh failure
                    (PagerDuty if refresh fails 3 consecutive times)
```

### 9.4 Archive Rotation

```
[Scheduler] → Daily at 02:00 CAT
                    |
                    v
            [Mirror] Identify records > 90 days old (Hot → Warm)
                    |
                    v
            [Mirror] Export to Parquet (partitioned by date)
                    |
                    v
            [Mirror] Compress with Snappy
                    |
                    v
            [Mirror] Upload to MinIO (TelOne)
                    |
                    v
            [Mirror] Verify checksum (source vs uploaded)
                    |
                    v
            [Mirror] DELETE FROM PostgreSQL
                    |
                    v
            [Mirror] VACUUM ANALYZE
                    |
                    v
            [Mirror] Update catalog with archive reference
                    |
                    v
            [Mirror] Log migration event
```

---

## 10. Retention Policy

| Data Age | Tier | Storage | Compression | Encryption | Access Method |
|----------|------|---------|-------------|------------|---------------|
| 0-90 days | Hot | PostgreSQL primary | None | At-rest (disk encryption) | Direct SQL queries |
| 90 days - 1 year | Warm | MinIO (TelOne) | Snappy (Parquet) | At-rest | SQL + Parquet scan |
| 1-7 years | Cold | MinIO (TelOne replica) | Snappy + Gzip | AES-256-GCM | Archive request workflow |
| 7+ years | Deleted | — | — | — | Retained only as attestation proofs |

**Attestation proofs** (report hashes and their blockchain transaction IDs) are retained **permanently** regardless of data tier migration.

---

## 11. Operational Characteristics

| Characteristic | Value | Notes |
|---------------|-------|-------|
| **Consistency model** | Eventual consistency | Lag target: < 3 blocks under normal conditions |
| **Consumption model** | Single-threaded per channel | Maintains write ordering consistency |
| **Materialized view refresh** | During low-traffic periods | 02:00-04:00 CAT window |
| **Archive rotation** | Background job | pg_cron or external scheduler |
| **Replication** | Streaming replication | Primary at Rackzar; replica at TelOne |
| **Availability target** | 99.9% | Read-only; replica can serve queries |
| **Lag alert threshold** | > 5 blocks for > 2 minutes | Prometheus alert → PagerDuty |
| **Ingestion throughput** | 10,000 transactions/second | Sufficient for projected load |
| **Query latency (hot)** | P99 < 100ms | Indexed queries on NVMe |
| **Query latency (warm)** | P99 < 5 seconds | Parquet scan on SATA |

---

## 12. Failure Scenarios

| Failure | Impact | Automatic Recovery | Manual Intervention |
|---------|--------|-------------------|---------------------|
| Mirror consumer crash | Lag increases | Consumer restarts; resumes from checkpoint | Investigate crash cause |
| PostgreSQL primary crash | Queries fail; ingestion halts | Automatic failover to replica | Restore primary; re-sync |
| Peer disconnect | Ingestion halts for that peer | Automatic reconnect with exponential backoff | Check peer health |
| Schema migration failure | May block ingestion | Migration rolled back; alert fired | Fix migration; retry |
| Disk full | Ingestion halts | Alert fired well before (at 80% capacity) | Archive older data; expand storage |
| Network partition (mirror → peer) | Lag increases | Automatic reconnect when partition heals | Diagnose network |
| Warm storage unreachable | Archive rotation fails | Retry with backoff; alert fired | Restore MinIO connectivity |

---

## 13. Security Considerations

### 13.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Mirror data modification** | Tampering | Read-only access; write restricted to event listener; hash-chained audit |
| **Unauthorized query access** | Information Disclosure | Role-restricted DB users; row-level security for tenant admins |
| **Mirror lag exploitation** | Information Disclosure | Lag monitoring; alert if > 5 blocks; read-only queries do not affect consensus |
| **Event listener spoofing** | Spoofing | mTLS with AuditorMSP identity; Bridge authorization |
| **Archive tampering** | Tampering | Checksum verification; encrypted cold storage; attested on blockchain |

### 13.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| PostgreSQL mirror credentials | Vault | 90 days |
| MinIO archive credentials | Vault | 90 days |
| Peer Deliver stream credentials | SPIRE + Vault | 24 hours (SVID) |

### 13.3 Audit Requirements (Regulatory Compliance)

- Every block ingestion logged: block_number, channel_id, tx_count, ingestion_latency_ms
- Every materialized view refresh logged: view_name, refresh_duration, row_count
- Every archive migration logged: record_count, source_checksum, archive_reference, verification_result
- All events retained 7 years in `compliance.audit_log` (hash-chained; attested on System Channel)

## 14. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| Peer Cluster | [02-peer-cluster.md](02-peer-cluster.md) | Consumes block events via Deliver service |
| Compliance Engine | [../control-plane/06-compliance-reporting-engine.md](../control-plane/06-compliance-reporting-engine.md) | Primary consumer of mirrored data |
| PostgreSQL Immutable Design | [../development/04-postgresql-immutable-design.md](../development/04-postgresql-immutable-design.md) | Hash-chained table implementation |
| Deployment Boundaries | [../development/05-deployment-boundaries.md](../development/05-deployment-boundaries.md) | Infrastructure topology and storage |
