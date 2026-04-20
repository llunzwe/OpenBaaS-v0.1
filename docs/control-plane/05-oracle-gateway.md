# Oracle Gateway

> **Component:** Control Plane — Determinism Preserver  
> **Language:** Rust  
> **Critical Path:** **YES** — oracle data injection blocks chaincode execution  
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
10. [Operational Characteristics](#10-operational-characteristics)
11. [API Reference](#11-api-reference)
12. [Security Considerations](#12-security-considerations)
13. [Cross-References](#13-cross-references)

---

## 1. Purpose and Positioning

The Oracle Gateway is the **Determinism Preserver**. It is the sole authorized bridge between non-deterministic external reality (bank APIs, weather sensors, mobile money switches) and the deterministic world of the blockchain. It ensures that all external data is attested, timestamped, and ordered before any chaincode reads it.

**Why Rust?** The Oracle Gateway must handle thousands of concurrent HTTP connections from external systems with strict timeout and retry logic. Rust's Tokio async runtime provides:
- **Zero-cost async/await** — efficient handling of thousands of concurrent connections
- **Memory safety** — no data races in concurrent request handling
- **Predictable latency** — no GC pauses during time-critical injection

**Position in Architecture:** The Oracle Gateway operates under a dedicated MSP (`OracleMSP`). It is the **only entity** that may submit transactions invoking the `ORACLE_IN` primitive. Any transaction from any other identity attempting to invoke `ORACLE_IN` is rejected by endorsement policy.

---

## 2. Domain Model

### 2.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **OracleSource** | An authorized external entity providing data to the platform. | Unique identity, verification key (HMAC or ECDSA), data type classification, rate limits |
| **AttestedPayload** | A unit of external data cryptographically verified and prepared for injection. | Verified signature, validated sequence number, timestamp, normalized payload |
| **SequenceLedger** | Per-source, per-channel record of sequence numbers. | Prevents duplicate injection, detects gaps, enforces strict ordering |
| **OutboundRequest** | Request initiated by chaincode for external data retrieval. | Queued and dispatched asynchronously with callback routing |

### 2.2 Data Type Classifications

| Classification | Description | Sources | Latency Requirement |
|---------------|-------------|---------|-------------------|
| **Financial** | Mobile money confirmations, bank transfers | EcoCash, OneMoney, ZimSwitch | < 2 seconds |
| **IoT Sensor** | Temperature, humidity, GPS readings | Weather stations, fleet trackers | < 5 seconds |
| **Market Data** | Stock prices, exchange rates | ZSE, RBZ, forex APIs | < 1 second |
| **Identity** | KYC verification, document validation | National ID registry, passport office | < 10 seconds |
| **Legal** | Court orders, regulatory directives | Judicial system, RBZ | < 30 seconds |

### 2.3 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `SourceID` | Unique oracle source identifier | Format: `[a-z][a-z0-9-]{2,64}` |
| `SequenceNumber` | Monotonic counter per source-channel pair | u64; wraps handled explicitly |
| `VerificationKey` | HMAC shared secret or ECDSA public key | Stored in Vault; never in application memory |
| `AttestationHash` | SHA-256 of verified payload + metadata | Used for duplicate detection |

### 2.4 Domain Events

| Event | Publisher | Subscribers | Payload |
|-------|-----------|-------------|---------|
| `SourceRegistered` | Oracle Gateway | Compliance Engine | Source configuration |
| `DataIngested` | Oracle Gateway | Compliance Engine | Attested payload, block reference |
| `SequenceGapDetected` | Oracle Gateway | Operations Team | Source ID, expected/actual sequence |
| `SourceSuspended` | Oracle Gateway | Operations Team, Tenant Admins | Source ID, failure reason |
| `OutboundDispatched` | Oracle Gateway | Compliance Engine | Request ID, external endpoint |

---

## 3. Responsibilities

- Receive signed data feeds from authorized external systems (EcoCash, OneMoney, weather stations, stock exchanges)
- Verify data source authenticity using HMAC or ECDSA signatures
- Inject attested data into tenant channels via the `ORACLE_IN` primitive
- Maintain sequence integrity: detect gaps, duplicates, or out-of-order messages
- Queue outbound oracle requests from chaincode and dispatch them to external systems via secure callbacks
- Operate under a dedicated MSP (`OracleMSP`) with restricted, auditable permissions

---

## 4. Input Interfaces

| Input | Source | Description | Format |
|-------|--------|-------------|--------|
| **External Data Feed** | Authorized External System | JSON payload with source signature | HTTPS POST; Content-Type: `application/json` |
| **Outbound Oracle Request** | Data Plane (Chaincode Event) | Request for external data injection with callback URL | Fabric chaincode event (`ORACLE_OUT`) |
| **Source Registration** | BaaS Provider Admin | New oracle source registration with public key and rate limits | gRPC admin API |
| **Sequence Audit Request** | Compliance Engine | Request to verify no oracle messages were lost or reordered | gRPC query API |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Attested Oracle Transaction** | Data Plane (Orderer Cluster) | Fabric transaction invoking `ORACLE_IN` with verified payload | Fabric `common.Envelope` via Bridge |
| **Outbound Webhook** | External System | HTTPS callback triggered by chaincode event | HTTPS POST with BaaS Provider signature |
| **Source Status Report** | Operations Dashboard | Latency, error rate, sequence gaps per oracle source | Prometheus metrics + gRPC query |
| **Audit Trail** | Compliance Engine | Every ingestion with hash, signature verification result, block number | Structured JSON + hash-chained row |

---

## 6. Controls and Guarantees

### 6.1 Exclusive Write Privilege
Only the Oracle Gateway's MSP identity can invoke the `ORACLE_IN` primitive. Tenant chaincode calling it directly is rejected by endorsement policy. This is enforced at the Data Plane level, not just the application level.

### 6.2 Source Verification
Every payload must carry a cryptographic signature verifiable against a pre-registered public key:
- **HMAC sources:** `HMAC-SHA256(key, payload)` in `X-Oracle-Signature` header
- **ECDSA sources:** Base64-encoded ECDSA signature in `X-Oracle-Signature` header

### 6.3 Idempotency Window
Duplicate sequence numbers within a **5-minute window** are rejected to prevent double-injection. After 5 minutes, a repeated sequence number is treated as a gap fill (if source explicitly requests retransmission).

### 6.4 Latency SLA
| Use Case | Target | Measurement |
|----------|--------|-------------|
| Mobile money (USSD) | < 2 seconds | Receipt at source to injection submission |
| IoT sensor data | < 5 seconds | Same |
| Stock prices | < 1 second | Same |
| KYC verification | < 10 seconds | Same |

### 6.5 Circuit Breaker
If an oracle source fails verification 3 consecutive times:
1. Source is **automatically suspended**
2. Operations team alerted (PagerDuty)
3. Tenant admin notified
4. Source remains suspended until manual review and reactivation

### 6.6 Sequence Integrity
| Scenario | Behavior |
|----------|----------|
| In-order delivery (N+1) | Process immediately, inject to Data Plane |
| Duplicate (N within 5 min) | Reject with `ALREADY_PROCESSED` |
| Out-of-order (N+k where k>1) | Hold in reordering buffer for up to 30 seconds |
| Permanent gap | Alert operations; suspend source if gap persists > 5 minutes |
| Reordered message arrives | Process from buffer; clear buffer entries up to this sequence |

---

## 7. Data Managed

| Dataset | Schema | Retention | Access Pattern |
|---------|--------|-----------|----------------|
| **Registered oracle sources** | `oracle.sources` | Permanent | Read at startup; updated on registration |
| **Sequence ledger** | `oracle.sequences` | 90 days | Frequent read-write per ingestion |
| **Ingestion log** | `oracle.ingestion_log` | 7 years (append-only) | Compliance queries; gap detection |
| **Pending outbound queue** | `oracle.outbound_queue` | Until delivery confirmed | Producer-consumer pattern |
| **Verification failure log** | `oracle.verification_failures` | 90 days | Operations analysis; circuit breaker input |
| **Attestation receipts** | `oracle.attestation_receipts` | 7 years | Compliance proof |

---

## 8. Key Processes

### 8.1 Data Ingestion

```
[External System] → HTTPS POST with signed payload
                        |
                        v
                [Oracle Gateway] Accept connection (Axum)
                        |
                        v
                [Oracle Gateway] Identify source (API key / client cert)
                        |
                        v
                [Oracle Gateway] Verify signature
                        (HMAC-SHA256 or ECDSA against registered key)
                        |
                        +-- INVALID --> Reject 401; log failure; increment counter
                        |
                        +-- VALID
                                |
                                v
                        [Oracle Gateway] Validate sequence number
                                |
                                +-- DUPLICATE --> Reject 409 ALREADY_PROCESSED
                                |
                                +-- OUT_OF_ORDER --> Hold in reordering buffer
                                |
                                +-- VALID (in order)
                                        |
                                        v
                                [Oracle Gateway] Construct attested payload
                                        |
                                        v
                                [Bridge] Submit as OracleMSP transaction
                                        invoking ORACLE_IN
                                        |
                                        v
                                [Data Plane] Orderer sequences, peers commit
                                        |
                                        v
                                [Oracle Gateway] Return transaction ID to source
                                        |
                                        v
                                [PostgreSQL] Persist ingestion record
                                        |
                                        v
                                [NATS] Publish DataIngested event
```

### 8.2 Outbound Dispatch

```
[Chaincode] → Emit ORACLE_OUT event (callback_url, payload)
                    |
                    v
            [Peer] Include event in committed block
                    |
                    v
            [Oracle Gateway] Block event listener receives event
                    |
                    v
            [Oracle Gateway] Parse callback URL and payload
                    |
                    v
            [Oracle Gateway] Validate callback URL against allowlist
                    |
                    v
            [Oracle Gateway] Construct HTTPS POST with BaaS Provider signature
                    |
                    v
            [External System] Receive callback, respond
                    |
                    v
            [Oracle Gateway] Confirm delivery
                    |
                    +-- Success --> Log delivery, remove from queue
                    |
                    +-- Failure --> Retry with exponential backoff
                                    (max 5 retries, max 1 hour total)
```

### 8.3 Gap Detection and Reconciliation

```
[Scheduled Job] → Every hour
                        |
                        v
                [Oracle Gateway] Scan ingestion_log per source-channel
                        |
                        v
                [Oracle Gateway] Detect sequence gaps
                        |
                        v
                +-- No gaps --> Log health check; done
                |
                +-- Gap detected
                        |
                        v
                [Oracle Gateway] Alert operations team
                        (PagerDuty: P2 for gaps < 100, P1 for gaps >= 100)
                        |
                        v
                [Oracle Gateway] Request retransmission from source
                        (if source supports retransmission API)
                        |
                        v
                [Oracle Gateway] If gap persists > 5 minutes
                        --> Suspend source (circuit breaker)
```

#### Gap Filling Protocol
When a sequence gap is detected:
1. **Retransmission request** — If the source supports a retransmission API, the Gateway requests the missing sequence range
2. **Backfill ingestion** — Retransmitted payloads are validated and ingested with the original sequence numbers
3. **Gap persistence** — If the source does not support retransmission or the gap persists after retry, the source is suspended and operations team alerted
4. **Audit record** — All gap events are recorded in `oracle.sequence_gaps` with expected/actual sequence numbers and resolution status

---

## 9. Hexagonal Architecture

### 9.1 Layer Structure

| Layer | Components | Technology | Visibility |
|-------|-----------|------------|------------|
| **Domain** | `OracleSource` aggregate, `AttestedPayload`, `SequenceValidator`, `OutboundRequest` | Pure Rust | No external dependencies |
| **Ports** | `SourceRepository`, `SequenceRepository`, `IngestionLog`, `BlockchainInjector`, `OutboundDispatcher` | Rust traits | Declared in domain |
| **Application** | `SourceRegistrationHandler`, `DataIngestionPipeline`, `GapDetector`, `OutboundDispatcher` | Rust (async/Tokio) | Orchestrates domain |
| **Adapters** | PostgreSQL repository, HTTP server (Axum), gRPC Bridge client, NATS JetStream queue | PostgreSQL, Axum, gRPC, NATS | Depends on domain |

### 9.2 Port Definitions (Rust)

```rust
#[async_trait]
trait SourceRepository: Send + Sync {
    async fn save(&self, source: &OracleSource) -> Result<(), RepositoryError>;
    async fn find_by_id(&self, id: &SourceID) -> Result<Option<OracleSource>, RepositoryError>;
    async fn find_by_endpoint(&self, endpoint: &str) -> Result<Option<OracleSource>, RepositoryError>;
    async fn list_active(&self) -> Result<Vec<OracleSource>, RepositoryError>;
}

#[async_trait]
trait SequenceRepository: Send + Sync {
    /// Atomic increment-and-return
    async fn next_sequence(&self, source_id: &SourceID, channel_id: &ChannelID) -> Result<u64, RepositoryError>;
    async fn get_last_ingested(&self, source_id: &SourceID, channel_id: &ChannelID) -> Result<Option<u64>, RepositoryError>;
}

#[async_trait]
trait BlockchainInjector: Send + Sync {
    /// Submit attested data as OracleMSP transaction
    async fn inject(&self, channel_id: &ChannelID, payload: &AttestedPayload) -> Result<TxID, InjectError>;
}

#[async_trait]
trait OutboundDispatcher: Send + Sync {
    async fn dispatch(&self, request: OutboundRequest) -> Result<DeliveryConfirmation, DispatchError>;
}
```

### 9.3 Adapter Implementations

| Adapter | Port | Technology | Notes |
|---------|------|------------|-------|
| `PostgreSQLSourceRepository` | `SourceRepository` | PostgreSQL 16+ | Schema `oracle` |
| `PostgreSQLSequenceRepository` | `SequenceRepository` | PostgreSQL 16+ | `FOR UPDATE` for atomic operations |
| `BridgeInjector` | `BlockchainInjector` | gRPC via Bridge | Uses `OracleMSP` identity exclusively |
| `NATSOutboundQueue` | `OutboundDispatcher` | NATS JetStream | At-least-once delivery with backoff |
| `OracleHTTPServer` | Inbound ingestion | Axum (Rust web framework) | HMAC and ECDSA signature verification |
| `OracleGRPCServer` | Admin/query API | Tonic | Source registration, status queries |

---

## 10. Operational Characteristics

| Characteristic | Value | Rationale |
|---------------|-------|-----------|
| **Exclusive identity** | Only OracleMSP may invoke ORACLE_IN | Endorsement policy enforcement at Data Plane |
| **Sequence integrity** | Strict ordering with gap detection | Prevents double-spend via duplicate oracle data |
| **Ingestion latency** | Critical for real-time use cases | USSD/mobile money timeouts if too slow |
| **Circuit breaker** | 3 consecutive failures = suspension | Prevents poisoned data from entering ledger |
| **Language** | Rust 1.75+ | Tokio async for thousands of concurrent connections |
| **Availability target** | 99.95% | Critical for real-time enterprise use cases |
| **Throughput target** | 5,000 ingestions/second | Supports high-frequency IoT + mobile money |
| **Connection handling** | Persistent HTTP/2 + connection pooling | Efficient reuse to external systems |

---

## 11. API Reference

### 11.1 HTTP Ingestion Endpoint

```
POST /v1/ingest/{source_id}
Content-Type: application/json
X-Oracle-Signature: <HMAC-SHA256 or ECDSA signature>
X-Oracle-Sequence: <sequence number>

{
    "payload": { ... },
    "timestamp": "2026-04-18T12:00:00Z"
}

Response:
201 Created
{
    "transaction_id": "abc123...",
    "block_number": 42,
    "sequence_accepted": true
}
```

### 11.2 gRPC Service Definition

```protobuf
// api/control/oracle/v1/service.proto

service OracleGatewayService {
    // Source management (admin only)
    rpc RegisterSource(RegisterSourceRequest) returns (RegisterSourceResponse);
    rpc UpdateSource(UpdateSourceRequest) returns (UpdateSourceResponse);
    rpc DeactivateSource(DeactivateSourceRequest) returns (DeactivateSourceResponse);
    rpc ListSources(ListSourcesRequest) returns (ListSourcesResponse);

    // Status and audit
    rpc GetSourceStatus(GetSourceStatusRequest) returns (GetSourceStatusResponse);
    rpc AuditSequence(AuditSequenceRequest) returns (AuditSequenceResponse);

    // Outbound request handling (internal)
    rpc SubmitOutboundResponse(SubmitOutboundResponseRequest)
        returns (SubmitOutboundResponseResponse);
}
```

---

## 12. Security Considerations

### 12.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Oracle identity spoofing** | Spoofing | HMAC-SHA256 or ECDSA signature verification on every payload |
| **Replay attack** | Tampering | Sequence number validation; 5-minute idempotency window |
| **Data injection** | Elevation of Privilege | Only OracleMSP may invoke ORACLE_IN (endorsement policy) |
| **Oracle DoS** | Denial of Service | Circuit breaker; rate limiting per source; connection pooling |
| **Payload tampering in transit** | Tampering | HTTPS with mTLS; payload signature verification |

### 12.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Oracle source HMAC keys | Vault | 90 days |
| Oracle source ECDSA keys | Vault | 90 days |
| Bridge OracleMSP identity | SPIRE + Vault | 24 hours (SVID) |

### 12.3 Audit Requirements (Regulatory Compliance)

- Every ingestion logged: source_id, sequence_number, payload_hash, signature_valid, block_number
- Every sequence gap logged: expected, actual, resolution action, source status
- Every source suspension logged: reason, failure count, operator notification
- All events retained 7 years in `oracle.ingestion_log` (hash-chained; attested on System Channel)

## 13. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| Policy Engine | [04-policy-governance-engine.md](04-policy-governance-engine.md) | Oracle transactions may bypass some policy checks |
| Compliance Engine | [06-compliance-reporting-engine.md](06-compliance-reporting-engine.md) | Receives all ingestion events |
| Orderer Cluster | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) | Submits oracle transactions |
| Peer Cluster | [../data-plane/02-peer-cluster.md](../data-plane/02-peer-cluster.md) | Receives ORACLE_OUT events |
| Legacy Integration | [../development/10-legacy-integration.md](../development/10-legacy-integration.md) | ERP, supply chain, and payment system adapters |
