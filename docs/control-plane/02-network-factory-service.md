# Network Factory Service

> **Component:** Control Plane — Topology Orchestrator  
> **Language:** Go  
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
10. [Provisioning Task State Machine](#10-provisioning-task-state-machine)
11. [Operational Characteristics](#11-operational-characteristics)
12. [API Reference](#12-api-reference)
13. [Security Considerations](#13-security-considerations)
14. [Cross-References](#14-cross-references)

---

## 1. Purpose and Positioning

The Network Factory is the **Topology Orchestrator**. It translates the abstract concept of a tenant channel into concrete Hyperledger Fabric infrastructure. While TIS establishes who exists, the Network Factory establishes where and how they participate in consensus.

It is the **only service** authorized to:
- Modify channel configurations
- Add organizations to channels
- Redefine consensus participation

**Position in Architecture:** Network Factory consumes `TenantCreated` events from TIS and orchestrates the complete channel provisioning lifecycle through the Data Plane via the Inter-Plane Bridge.

---

## 2. Domain Model

### 2.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **Channel** | An isolated blockchain ledger dedicated to a tenant or consortium. The primary isolation boundary in Fabric. | Unique identifier, genesis configuration, membership roster, operational status |
| **Peer Topology** | The geographical and logical placement of peer nodes within a channel. | Role (anchor, committing, endorsing), physical location (Rackzar, TelOne, Third-Site) |
| **Provisioning Task** | A durable state machine tracking channel creation progress. | Recoverable across restarts; idempotent operations |
| **Anchor Peer** | Designated peer for cross-organization gossip communication. | At least one per organization per channel |
| **Consortium Definition** | The set of organizations that govern a channel. | Encoded in genesis block; requires majority to modify |

### 2.2 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `ChannelID` | Unique channel identifier | Format: `[a-z][a-z0-9-]{2,63}`; must be DNS-compatible |
| `EndorsementPolicy` | Rule defining required endorsers | Syntax: `AND('Org1MSP.peer', 'Org2MSP.peer')` or `OutOf(2, 'Org1MSP', 'Org2MSP', 'Org3MSP')` |
| `GenesisBlock` | First block of a channel | Contains initial configuration; immutable after creation |
| `ConnectionProfile` | Client SDK configuration | JSON with endpoints, TLS certs, channel capabilities |

### 2.3 Domain Events

| Event | Publisher | Subscribers | Payload |
|-------|-----------|-------------|---------|
| `ChannelActivated` | Network Factory | CLM, Policy Engine, Oracle Gateway, Compliance Engine | Channel ID, member MSPs, configuration |
| `PeerJoined` | Network Factory | Compliance Engine | Peer endpoint, channel ID, MSP ID |
| `ConfigurationUpdated` | Network Factory | Compliance Engine | Channel ID, configuration delta |

---

## 3. Responsibilities

- Generate channel genesis blocks and configuration transactions
- Coordinate peer joining across geographically distributed sites (Rackzar, TelOne)
- Define and enforce anchor peer topology for cross-organization gossip
- Manage channel configuration updates: adding organizations, modifying policies, updating Fabric capabilities
- Maintain the immutable log of all infrastructure changes for regulatory reconstruction

---

## 4. Input Interfaces

| Input | Source | Description | Validation |
|-------|--------|-------------|------------|
| **Tenant Activation Event** | TIS (via NATS) | MSP ID, cryptographic bundle, organizational policies | TIS signature verification; tenant must be ACTIVE |
| **Network Provision Request** | API Gateway | Channel name, requested peer count, endorsement policy preferences | Channel ID uniqueness check; peer count within quota |
| **Peer Join Request** | CLM or Tenant Admin | Target channel, peer endpoint, MSP credentials | Peer identity must be issued by TIS; channel must be ACTIVE |
| **Configuration Update** | Policy Engine or Governance vote | Policy changes, capability upgrades, membership modifications | Modification policy must be satisfied; majority of current members must sign |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Genesis Block** | Data Plane (Orderer Cluster) | Cryptographically signed channel creation transaction | Fabric `common.Block` protobuf |
| **Channel Configuration Update** | Data Plane (Orderer Cluster) | Reconfiguration envelopes for consensus | Fabric `common.Envelope` protobuf |
| **Peer Connection Profile** | API Gateway | Endpoint list, TLS certificates, channel capabilities | JSON (Fabric SDK compatible) |
| **Infrastructure Change Log** | Compliance Engine, PostgreSQL | Timestamped record of every topology mutation | Structured JSON + hash-chained row |

---

## 6. Controls and Guarantees

### 6.1 Idempotency
All provisioning operations are idempotent. Re-executing the same request produces no side effects. The application layer checks `ProvisioningTask` state before any Data Plane call.

**IdempotencyKey Generation:** The key is derived as `SHA-256(channel_id + operation_type + canonical_params)` to ensure duplicate requests with identical parameters are detected deterministically.

### 6.2 Quorum Requirement
Channel configuration changes affecting the BaaS Provider require **two distinct administrator signatures**.

### 6.3 Topology Lock
Once a channel is active, its membership cannot be modified without a configuration transaction signed by the **current majority of existing members**.

### 6.4 Geographic Distribution Mandate
Every production channel must have at least one peer on **Rackzar** and one on **TelOne**. Single-site channels are automatically rejected.

### 6.5 Configuration Validation
Before any configuration update is submitted to the Data Plane, the Network Factory:
1. Simulates the update against current channel state
2. Verifies all modification policies would be satisfied
3. Validates no existing endorsement policies would be violated
4. Requires explicit approval for changes affecting the BaaS Provider MSP

---

## 7. Data Managed

| Dataset | Schema | Retention | Access Pattern |
|---------|--------|-----------|----------------|
| **Channel registry** | `factory.channels` | Permanent | Read-heavy after creation |
| **Peer topology map** | `factory.peer_topology` | Permanent; append-only for history | Frequent lookups by channel |
| **Genesis block archive** | `factory.genesis_blocks` | Permanent | Rarely read after distribution |
| **Configuration transaction history** | `factory.config_history` | Permanent (append-only) | Compliance queries; rollback reference |
| **Anchor peer designations** | `factory.anchor_peers` | Permanent; updated on change | Gossip protocol queries |
| **Provisioning tasks** | `factory.provisioning_tasks` | 90 days after completion | Status tracking; crash recovery |

---

## 8. Key Processes

### 8.1 Channel Genesis

```
[TIS Event: TenantCreated]
        |
        v
[Network Factory] Collect MSPs from TIS
        |
        v
[Network Factory] Render channel configuration
        (consortium, policies, capabilities)
        |
        v
[Network Factory] Generate genesis block (via Fabric configtx)
        |
        v
[Network Factory] Persist ProvisioningTask (PENDING_GENESIS)
        |
        v
[Bridge] Submit genesis block to Orderer Cluster
        |
        v
[Data Plane] Orderer replicates via Raft
        |
        v
[Network Factory] Verify Raft replication (polling)
        |
        v
[Network Factory] Update ProvisioningTask (GENESIS_CREATED)
        |
        v
[Network Factory] Trigger peer joining at Rackzar + TelOne
        |
        v
[Network Factory] Update ProvisioningTask (PEERS_JOINED)
        |
        v
[Network Factory] Set anchor peers
        |
        v
[Network Factory] Update ProvisioningTask (ACTIVE)
        |
        v
[NATS] Publish ChannelActivated event
```

**Timeout:** Each step has a configurable timeout (default: 5 minutes). Failed steps are retried with exponential backoff (max 3 attempts).

### 8.2 Peer Onboarding

```
[Requester] → Peer Join Request (channel_id, peer_endpoint, msp_id)
                    |
                    v
            [Network Factory] Validate peer identity (consult TIS)
                    |
                    v
            [Network Factory] Verify channel is ACTIVE
                    |
                    v
            [Network Factory] Generate join transaction (channel config block)
                    |
                    v
            [Bridge] Submit join to target peer
                    |
                    v
            [Data Plane] Peer validates join, synchronizes blocks
                    |
                    v
            [Network Factory] Verify block height synchronization
                    |
                    v
            [Network Factory] Update peer topology registry
                    |
                    v
            [NATS] Publish PeerJoined event
```

### 8.3 Configuration Update

```
[Governance Proposal] → Configuration change request
                            |
                            v
                    [Network Factory] Validate change against current state
                            |
                            v
                    [Network Factory] Simulate configuration update
                            |
                            v
                    [Network Factory] Verify modification policy satisfaction
                            |
                            v
                    [Network Factory] Collect required signatures
                            (current majority of channel members)
                            |
                            v
                    [Bridge] Submit configuration update envelope to orderer
                            |
                            v
                    [Data Plane] Orderer processes via Raft, generates new block
                            |
                            v
                    [Network Factory] Monitor block inclusion
                            |
                            v
                    [Network Factory] Confirm application
                            |
                            v
                    [NATS] Publish ConfigurationUpdated event
```

---

## 9. Hexagonal Architecture

### 9.1 Layer Structure

| Layer | Components | Technology | Visibility |
|-------|-----------|------------|------------|
| **Domain** | `Channel` aggregate, `PeerEndpoint`, `OrdererNode`, `ProvisioningTask` state machine | Pure Go | No external dependencies |
| **Ports** | `ChannelRepository`, `ProvisioningTaskRepository`, `FabricConfigurationGenerator`, `FabricAdminClient`, `AuditLogger` | Go interfaces | Declared in domain |
| **Application** | `CreateChannelOrchestrator`, `PeerOnboardingHandler`, `ConfigurationUpdateHandler`, `IdempotencyGuard` | Go | Orchestrates domain objects |
| **Adapters** | PostgreSQL repository, Fabric configtx adapter, gRPC Bridge client, gRPC server | PostgreSQL, Fabric SDK, gRPC | Depends on domain |
| **Infrastructure** | Wire configuration, `main.go`, health endpoints | Go | Wires everything together |

### 9.2 Port Definitions

```go
// ChannelRepository — persistence for channel aggregates
type ChannelRepository interface {
    Save(ctx context.Context, channel *Channel) error
    FindByID(ctx context.Context, id ChannelID) (*Channel, error)
    FindByTenant(ctx context.Context, tenantID TenantID) ([]*Channel, error)
    UpdateStatus(ctx context.Context, id ChannelID, status ChannelStatus) error
}

// ProvisioningTaskRepository — durable state machine tracking
type ProvisioningTaskRepository interface {
    Save(ctx context.Context, task *ProvisioningTask) error
    FindPending(ctx context.Context) ([]*ProvisioningTask, error)
    FindByIdempotencyKey(ctx context.Context, key string) (*ProvisioningTask, error)
    TransitionState(ctx context.Context, taskID TaskID, from, to TaskState) error
}

// FabricConfigurationGenerator — genesis block and config construction
type FabricConfigurationGenerator interface {
    GenerateGenesisBlock(config ChannelConfiguration) (*GenesisBlock, error)
    GenerateConfigUpdate(current, proposed ChannelConfiguration) (*ConfigUpdate, error)
    ValidateConfiguration(config ChannelConfiguration) error
}

// FabricAdminClient — Data Plane administrative operations
type FabricAdminClient interface {
    SubmitChannelCreation(ctx context.Context, genesisBlock *GenesisBlock) error
    JoinChannel(ctx context.Context, peer PeerEndpoint, channelID ChannelID) error
    UpdateChannelConfig(ctx context.Context, channelID ChannelID, update *ConfigUpdate) error
}
```

### 9.3 Adapter Implementations

| Adapter | Port | Technology | Notes |
|---------|------|------------|-------|
| `PostgreSQLChannelRepository` | `ChannelRepository` | PostgreSQL 16+ | Hash-chained; schema `factory` |
| `PostgreSQLTaskRepository` | `ProvisioningTaskRepository` | PostgreSQL 16+ | Optimistic locking for state transitions |
| `FabricConfigtxAdapter` | `FabricConfigurationGenerator` | Fabric configtxgen library | Renders Fabric-specific artifacts |
| `BridgeFabricClient` | `FabricAdminClient` | gRPC via Bridge | Uses `BridgeAdmin@BaaSProviderMSP` identity |
| `NetworkFactoryGRPCServer` | API exposure | gRPC + protobuf | mTLS; SPIFFE validation |

---

## 10. Provisioning Task State Machine

```
                    [Provision Request]
                            |
                            v
                    +---------------+
                    |  PENDING_GEN  | ← Genesis block generation requested
                    +---------------+
                            | Genesis block created
                            v
                    +---------------+
                    |  GENESIS_OK   | ← Genesis created; distributing to orderers
                    +---------------+
                            | Raft replication confirmed
                            v
                    +---------------+
                    |  PEERS_JOIN   | ← Instructing peers to join
                    +---------------+
                            | All peers synchronized
                            v
                    +---------------+
                    |  ANCHOR_SET   | ← Anchor peers configured
                    +---------------+
                            | Gossip confirmed
                            v
                    +---------------+
                    |    ACTIVE     | ← Channel fully operational
                    +---------------+
                            |
                    +-------+-------+
                    |               |
                    v               v
            +---------+     +---------+
            | FAILED  |     |  ARCHIVED|
            +---------+     +---------+
```

**Failed State Recovery:**
- The Network Factory polls `factory.provisioning_tasks` for non-terminal states on startup
- Interrupted tasks resume from their last persisted state
- Failed tasks are retried up to 3 times before transitioning to `FAILED`

---

## 11. Operational Characteristics

| Characteristic | Value | Rationale |
|---------------|-------|-----------|
| **Execution model** | Long-running and asynchronous | Channel provisioning waits for Raft consensus across geographically distributed orderers |
| **Durability** | State machine persists across restarts | Interrupted tasks resume from last persisted state |
| **Proof of consent** | Cryptographic majority required | Channel config changes require signed approval from current members |
| **Availability target** | 99.5% | Not on critical transaction path |
| **Latency SLA (channel creation)** | P99 < 10 minutes | Includes Raft consensus across 3 sites |
| **Latency SLA (config update)** | P99 < 5 minutes | Majority signature collection + Raft |
| **Throughput target** | 10 channels/hour | Sufficient for enterprise onboarding |
| **Language** | Go 1.22+ | Fabric SDK Go provides richest utilities for channel configuration and genesis blocks |

---

## 12. API Reference

### 12.1 gRPC Service Definition

```protobuf
// api/control/factory/v1/service.proto

service NetworkFactoryService {
    // Channel lifecycle
    rpc CreateChannel(CreateChannelRequest) returns (CreateChannelResponse);
    rpc GetChannel(GetChannelRequest) returns (GetChannelResponse);
    rpc ListChannels(ListChannelsRequest) returns (ListChannelsResponse);

    // Peer management
    rpc AddPeer(AddPeerRequest) returns (AddPeerResponse);
    rpc RemovePeer(RemovePeerRequest) returns (RemovePeerResponse);
    rpc ListPeers(ListPeersRequest) returns (ListPeersResponse);

    // Configuration
    rpc UpdateChannelConfig(UpdateChannelConfigRequest) returns (UpdateChannelConfigResponse);
    rpc GetConnectionProfile(GetConnectionProfileRequest) returns (GetConnectionProfileResponse);

    // Provisioning status
    rpc GetProvisioningStatus(GetProvisioningStatusRequest) returns (GetProvisioningStatusResponse);
}
```

---

## 13. Security Considerations

### 13.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Unauthorized channel creation** | Elevation of Privilege | Majority signature required; modification policy enforcement |
| **Genesis block tampering** | Tampering | Genesis block hash-chained; attested on System Channel |
| **Topology enumeration** | Information Disclosure | API authorization restricts channel list to member tenants |
| **Config update replay** | Repudiation | Idempotency keys; configuration versioning |
| **Provisioning task manipulation** | Tampering | Optimistic locking; state machine validation at DB level |

### 13.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Channel creation credentials | Vault | 90 days |
| Genesis block encryption keys | Vault Transit | 90 days |
| Bridge admin identity | SPIRE + Vault | 24 hours (SVID) |

### 13.3 Audit Requirements (Regulatory Compliance)

- Every channel creation logged: channel ID, genesis hash, participating MSPs, actor identities
- Every configuration update logged: delta hash, previous config hash, approval signatures
- Every peer join logged: peer identity, channel ID, block height at join
- All events retained 7 years in `factory.config_history` (hash-chained; attested on System Channel)

## 14. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| TIS | [01-tenant-identity-service.md](01-tenant-identity-service.md) | Consumes TenantCreated events; validates identities |
| CLM | [03-chaincode-lifecycle-manager.md](03-chaincode-lifecycle-manager.md) | CLM deploys chaincode to channels created by Network Factory |
| Policy Engine | [04-policy-governance-engine.md](04-policy-governance-engine.md) | Receives ChannelActivated for policy activation |
| Compliance Engine | [06-compliance-reporting-engine.md](06-compliance-reporting-engine.md) | Receives all topology change events |
| Orderer Cluster | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) | Submits genesis blocks and config updates |
| Peer Cluster | [../data-plane/02-peer-cluster.md](../data-plane/02-peer-cluster.md) | Instructs peers to join channels |
