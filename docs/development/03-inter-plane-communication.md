# Inter-Plane Communication Contracts

> **Document Type:** Integration Specification  
> **Audience:** AI Development Agents, Integration Engineers, QA Engineers  
> **Document Version:** 2.0

---

## Table of Contents

1. [Overview](#1-overview)
2. [The Bridge Architecture](#2-the-bridge-architecture)
3. [Identity Translation](#3-identity-translation)
4. [Communication Patterns](#4-communication-patterns)
5. [Service API Contracts](#5-service-api-contracts)
6. [Event Bus Contracts (NATS)](#6-event-bus-contracts-nats)
7. [Request Context Propagation](#7-request-context-propagation)
8. [Failure Handling](#8-failure-handling)
9. [Security Boundaries](#9-security-boundaries)
10. [Cross-References](#10-cross-references)

---

## 1. Overview

All inter-plane communication is defined by **protobuf contracts** located in the `api/` directory. These contracts are the **only** allowed dependency between Control Plane and Data Plane code.

**Key Principles:**
- Control Plane services never import Data Plane implementation packages
- Data Plane components never import Control Plane implementation packages
- All communication flows through the gRPC/mTLS Bridge
- Asynchronous events use NATS JetStream

---

## 2. The Bridge Architecture

### 2.1 Bridge Responsibilities

| # | Responsibility | Implementation |
|---|---------------|----------------|
| 1 | **mTLS Termination** | Validates Control Plane SPIFFE certificates |
| 2 | **Identity Mapping** | Translates SPIFFE IDs to Fabric MSP identities |
| 3 | **Authorization** | Confirms caller is permitted to invoke Data Plane method |
| 4 | **Request Forwarding** | Re-signs request with Bridge MSP identity |
| 5 | **Audit Logging** | Records every crossing with correlation ID |
| 6 | **Response Relay** | Returns Data Plane response to Control Plane caller |

### 2.2 Bridge as Constitutional Boundary

The Bridge enforces the Two-Plane separation at the network level:
- Control Plane services reside in a separate Kubernetes namespace with separate network policies
- Data Plane components reside in their own namespace
- The Bridge pod is the **only** pod with network access to both namespaces
- Direct Control Plane → Data Plane connections are blocked by network policies

---

## 3. Identity Translation

### 3.1 SPIFFE to MSP Mapping

| SPIFFE ID | Mapped MSP Identity | Permitted Operations |
|-----------|-------------------|---------------------|
| `spiffe://baas.zw/control/tis` | `TISAdmin@BaaSProviderMSP` | Read CA info; CRL distribution |
| `spiffe://baas.zw/control/network-factory` | `FactoryAdmin@BaaSProviderMSP` | Channel creation; config updates; peer join |
| `spiffe://baas.zw/control/clm` | `CLMAdmin@BaaSProviderMSP` | Chaincode install/approve/commit |
| `spiffe://baas.zw/control/policy` | `PolicyReader@BaaSProviderMSP` | Read-only: audit log queries |
| `spiffe://baas.zw/control/oracle` | `OracleMSP` | Oracle data injection only |
| `spiffe://baas.zw/control/compliance` | `AuditorMSP` | Block events; AUDIT attestation |
| `spiffe://baas.zw/control/bridge` | `BridgeAdmin@BaaSProviderMSP` | (internal; used by Bridge itself) |

### 3.2 Authorization Matrix

| Data Plane Method | Required SPIFFE ID | Additional Checks |
|-------------------|-------------------|-------------------|
| `orderer.CreateChannel` | `network-factory` | Channel name must match pattern |
| `orderer.SubmitConfigUpdate` | `network-factory` | Modification policy must be satisfied |
| `peer.InstallChaincode` | `clm` | Chaincode package hash must match registry |
| `peer.ApproveChaincode` | `clm` | Approval must be from registered org |
| `peer.CommitChaincode` | `clm` | Required approvals must be collected |
| `peer.JoinChannel` | `network-factory` | Peer identity must be valid |
| `peer.DeliverBlocks` | `compliance` | Channel must exist; read-only |
| `orderer.SubmitOracleTx` | `oracle` | Sequence validation passed |
| `ca.GetCRL` | `tis` | MSP ID must exist |

---

## 4. Communication Patterns

### 4.1 Unary Commands

Synchronous request-response for administrative operations.

```
[Control Plane Service]          [Bridge]          [Data Plane]
        |                            |                  |
        |---- gRPC request ---------->|                  |
        |    (SPIFFE cert)           |                  |
        |                            |-- mTLS request ->|
        |                            |  (MSP cert)      |
        |                            |                  |
        |                            |<-- response -----|
        |                            |                  |
        |<---- gRPC response --------|                  |
        |                            |                  |
```

**Used for:** Channel creation, configuration updates, chaincode lifecycle operations

**Timeout:** 30 seconds (configurable per method)

**Retry policy:** 3 retries with exponential backoff (only for idempotent operations)

### 4.2 Streaming Events

Continuous server-side streams for block event consumption.

```
[Compliance Engine]              [Bridge]          [Peer]
        |                            |                  |
        |---- SubscribeBlocks ------> |                  |
        |    (channel, from_block)   |                  |
        |                            |-- Deliver RPC -->|
        |                            |                  |
        |<---- Block 1 --------------| <-- Block 1 -----|
        |<---- Block 2 --------------| <-- Block 2 -----|
        |<---- Block N --------------| <-- Block N -----|
        |    (continuous stream)     |                  |
```

**Used for:** Mirror synchronization, real-time monitoring

**Reconnection:** Automatic resume from last acknowledged block

**Heartbeat:** Keepalive every 30 seconds

### 4.3 Bidirectional Negotiation

Full-duplex streams for high-frequency oracle data injection.

```
[Oracle Gateway]                 [Bridge]          [Orderer]
        |                            |                  |
        |---- BidirectionalOpen ---> |                  |
        |                            |-- Bidirectional->|
        |                            |                 |
        |---- Oracle Payload 1 ----->| -- Payload 1 --->|
        |<---- Ack 1 ----------------|<-- Ack 1 --------|
        |                            |                  |
        |---- Oracle Payload 2 ----->| -- Payload 2 --->|
        |<---- Ack 2 ----------------|<-- Ack 2 --------|
        |                            |                  |
```

**Used for:** Oracle data injection with delivery confirmation

**Timeout:** 5 seconds per payload

**Backpressure:** Bridge applies backpressure if orderer is slow

#### Backpressure Signaling Sequence

```
[Oracle Gateway]          [Bridge]              [Orderer]
       |                      |                      |
       |-- Payload N -------->|                      |
       |                      |-- Payload N -------->|
       |                      |                      |
       |                      |<-- Buffer Full ------|
       |<-- Backpressure -----|                      |
       |                      |                      |
       |-- Pause sending -----|                      |
       |                      |-- Drain buffer ----->|
       |                      |<-- Ready ------------|
       |<-- Resume -----------|                      |
       |                      |                      |
       |-- Payload N+1 ------>|-- Payload N+1 ------>|
```

When the orderer's transaction buffer reaches 80% capacity, the Bridge signals backpressure to the Oracle Gateway. The Gateway pauses ingestion, buffers externally received payloads in NATS JetStream, and resumes when the ready signal is received. This prevents memory exhaustion during traffic spikes.

---

## 5. Service API Contracts

### 5.1 Bridge Proxy Contract

```protobuf
// api/control/bridge/v1/proxy.proto

service BridgeProxyService {
    // Channel management
    rpc CreateChannel(CreateChannelRequest) returns (CreateChannelResponse);
    rpc SubmitConfigUpdate(SubmitConfigUpdateRequest) returns (SubmitConfigUpdateResponse);

    // Chaincode lifecycle
    rpc InstallChaincode(stream InstallChaincodeRequest) returns (InstallChaincodeResponse);
    rpc ApproveChaincode(ApproveChaincodeRequest) returns (ApproveChaincodeResponse);
    rpc CommitChaincode(CommitChaincodeRequest) returns (CommitChaincodeResponse);

    // Peer management
    rpc JoinChannel(JoinChannelRequest) returns (JoinChannelResponse);

    // Block events
    rpc DeliverBlocks(DeliverBlocksRequest) returns (stream DeliverBlocksResponse);

    // Oracle
    rpc SubmitOracleTransaction(SubmitOracleTransactionRequest) returns (SubmitOracleTransactionResponse);

    // CA
    rpc GetCRL(GetCRLRequest) returns (GetCRLResponse);
}
```

### 5.2 Control Plane Service APIs

Each Control Plane service exposes its own gRPC API for intra-plane communication:

```protobuf
// api/control/tis/v1/service.proto
service TenantIdentityService { /* ... */ }

// api/control/factory/v1/service.proto
service NetworkFactoryService { /* ... */ }

// api/control/clm/v1/service.proto
service ChaincodeLifecycleManagerService { /* ... */ }

// api/control/policy/v1/service.proto
service PolicyEngineService { /* ... */ }

// api/control/oracle/v1/service.proto
service OracleGatewayService { /* ... */ }

// api/control/compliance/v1/service.proto
service ComplianceEngineService { /* ... */ }
```

---

## 6. Event Bus Contracts (NATS)

### 6.1 Subject Hierarchy

```
baas.events.{service}.{entity}.{action}
```

### 6.2 Published Events

| Subject | Publisher | Payload Schema | Delivery |
|---------|-----------|---------------|----------|
| `baas.events.tis.tenant.created` | TIS | `TenantRecord` | At-least-once |
| `baas.events.tis.identity.enrolled` | TIS | `IdentityRecord` | At-least-once |
| `baas.events.tis.identity.revoked` | TIS | `RevocationRecord` | At-least-once |
| `baas.events.factory.channel.activated` | Network Factory | `ChannelRecord` | At-least-once |
| `baas.events.factory.peer.joined` | Network Factory | `PeerRecord` | At-least-once |
| `baas.events.factory.config.updated` | Network Factory | `ConfigDelta` | At-least-once |
| `baas.events.clm.package.submitted` | CLM | `PackageRecord` | At-least-once |
| `baas.events.clm.scan.completed` | CLM | `ScanReport` | At-least-once |
| `baas.events.clm.chaincode.committed` | CLM | `DeploymentRecord` | At-least-once |
| `baas.events.clm.emergency.halt` | CLM | `EmergencyHaltRecord` | At-least-once |
| `baas.events.policy.set.updated` | Policy Engine | `PolicySetDelta` | At-least-once |
| `baas.events.policy.tx.denied` | Policy Engine | `DenialRecord` | At-least-once |
| `baas.events.policy.sanctions.match` | Policy Engine | `SanctionsMatchRecord` | At-least-once |
| `baas.events.oracle.source.registered` | Oracle Gateway | `SourceRecord` | At-least-once |
| `baas.events.oracle.data.ingested` | Oracle Gateway | `IngestionRecord` | At-least-once |
| `baas.events.oracle.sequence.gap` | Oracle Gateway | `GapRecord` | At-least-once |
| `baas.events.oracle.source.suspended` | Oracle Gateway | `SourceSuspensionRecord` | At-least-once |
| `baas.events.compliance.mirror.synced` | Compliance Engine | `SyncStatusRecord` | At-least-once |
| `baas.events.compliance.report.generated` | Compliance Engine | `ReportRecord` | At-least-once |
| `baas.events.compliance.anomaly.detected` | Compliance Engine | `AnomalyRecord` | At-least-once |

### 6.3 Consumer Groups

Each service maintains a **durable consumer** on the NATS JetStream:

```
Stream: baas-events
    Subjects: baas.events.>
    Retention: Work Queue (acknowledged messages removed)
    Max Age: 7 days
    Replicas: 3 (Rackzar x2 + TelOne x1)

Consumers:
    - factory-consumer (Network Factory)
    - clm-consumer (CLM)
    - policy-consumer (Policy Engine)
    - oracle-consumer (Oracle Gateway)
    - compliance-consumer (Compliance Engine)
```

### 6.4 Event Payload Schema

All events follow CloudEvents 1.0 specification:

```json
{
    "specversion": "1.0",
    "type": "baas.events.tis.tenant.created",
    "source": "spiffe://baas.zw/control/tis",
    "id": "uuid-v7",
    "time": "2026-04-18T12:00:00Z",
    "datacontenttype": "application/protobuf",
    "data": "base64-encoded-protobuf-payload",
    "baascorrelationid": "uuid-v7",
    "baastenantid": "ecocash"
}
```

---

## 7. Request Context Propagation

### 7.1 Context Chain

The `RequestContext` is propagated through every hop:

```
[API Gateway]
    correlation_id: "abc-123"
    spiffe_id: "spiffe://baas.zw/gateway/api"
    tenant_id: "ecocash"
        |
        v
    [gRPC to Policy Engine]
        correlation_id: "abc-123" (preserved)
        spiffe_id: "spiffe://baas.zw/gateway/api" (preserved)
        tenant_id: "ecocash" (preserved)
        |
        v
    [gRPC to Bridge (if policy allows)]
        correlation_id: "abc-123" (preserved)
        spiffe_id: "spiffe://baas.zw/gateway/api" (preserved)
        tenant_id: "ecocash" (preserved)
        |
        v
    [Bridge re-signs to Data Plane]
        correlation_id: "abc-123" (preserved)
        spiffe_id: "spiffe://baas.zw/control/bridge" (updated)
        tenant_id: "ecocash" (preserved)
```

### 7.2 gRPC Metadata Propagation

```go
// Outgoing: attach context to gRPC metadata
md := metadata.Pairs(
    "x-correlation-id", ctx.CorrelationID(),
    "x-spiffe-id", ctx.SPIFFEID(),
    "x-tenant-id", ctx.TenantID(),
)
ctx = metadata.NewOutgoingContext(parentCtx, md)

// Incoming: extract context from gRPC metadata
md, _ := metadata.FromIncomingContext(ctx)
correlationID := md.Get("x-correlation-id")[0]
```

### 7.3 OpenTelemetry Integration

The correlation ID is also used as the **trace ID** in OpenTelemetry:

```
Correlation ID: abc-123
Trace ID:      abc-123 (same value)
Span ID:       auto-generated per operation
```

This allows correlation between logs, metrics, and traces using a single identifier.

---

## 8. Failure Handling

### 8.1 Bridge Unavailable

| Scenario | Behavior |
|----------|----------|
| Bridge temporarily down | Control Plane services retry with backoff; queue non-urgent operations |
| Bridge down > 5 minutes | Governance actions halted; alert fired; emergency direct access may be enabled |
| Data Plane unaffected | Peers and orderers continue normal transaction processing |

### 8.2 NATS Unavailable

| Scenario | Behavior |
|----------|----------|
| NATS temporarily down | Services buffer events locally; replay when NATS recovers |
| NATS down > 10 minutes | Alert fired; services operate in degraded mode (no cross-service events) |
| Event durability | JetStream persists events to disk; no loss on NATS restart |

### 8.3 Data Plane Unreachable

| Scenario | Behavior |
|----------|----------|
| Orderer temporarily down | Bridge retries; transactions queue in client SDKs |
| Peer temporarily down | Bridge retries; mirror lag increases |
| Quorum lost | Orderer halts; Bridge propagates error; transactions cannot proceed |

### 8.4 Error Mapping

| Domain Error | gRPC Status Code | HTTP Status Code | Client Action |
|-------------|-----------------|-----------------|---------------|
| `ErrNotFound` | `NOT_FOUND` (5) | 404 | Display error; may retry |
| `ErrAlreadyExists` | `ALREADY_EXISTS` (6) | 409 | Display error; do not retry |
| `ErrInvalidInput` | `INVALID_ARGUMENT` (3) | 400 | Fix input; retry |
| `ErrUnauthorized` | `PERMISSION_DENIED` (7) | 403 | Check credentials |
| `ErrRateLimited` | `RESOURCE_EXHAUSTED` (8) | 429 | Backoff and retry |
| `ErrTimeout` | `DEADLINE_EXCEEDED` (4) | 504 | Retry with longer timeout |
| `ErrInternal` | `INTERNAL` (13) | 500 | Alert operations; retry |

---

## 9. Security Boundaries

### 9.1 mTLS Configuration

| Layer | Certificate | CA | Verification |
|-------|-------------|-----|-------------|
| Client → Service | SPIFFE identity | Control Plane CA | Mutual TLS |
| Service → Bridge | SPIFFE identity | Control Plane CA | Mutual TLS |
| Bridge → Data Plane | MSP identity (BridgeAdmin) | Data Plane CA | Mutual TLS |
| Data Plane internal | MSP identities | Data Plane CA | Mutual TLS |

### 9.2 Network Policies

```yaml
# Control Plane namespace: allows outbound to Bridge only
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: control-plane-default
  namespace: control-plane
spec:
  podSelector: {}
  policyTypes:
    - Egress
  egress:
    - to:
        - namespaceSelector:
            matchLabels:
              name: bridge
    - to:
        - namespaceSelector:
            matchLabels:
              name: messaging  # NATS
    - to:
        - namespaceSelector:
            matchLabels:
              name: database   # PostgreSQL

# Data Plane namespace: allows no ingress from Control Plane directly
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: data-plane-default
  namespace: data-plane
spec:
  podSelector: {}
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: bridge     # Only Bridge can connect
```

---

## 10. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| Monorepo Structure | [02-monorepo-structure.md](02-monorepo-structure.md) | Where contracts are defined |
| Hexagonal Architecture | [01-hexagonal-architecture.md](01-hexagonal-architecture.md) | How adapters implement these contracts |
| Deployment Boundaries | [05-deployment-boundaries.md](05-deployment-boundaries.md) | Network policies and infrastructure |
