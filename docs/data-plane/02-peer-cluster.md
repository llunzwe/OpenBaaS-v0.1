# Peer Cluster (Endorsement and Commitment)

> **Component:** Data Plane — Transaction Validator and State Maintainer  
> **Technology:** Hyperledger Fabric Peer + CouchDB  
> **Critical Path:** **YES** — validates and commits all transactions  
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
8. [Key Processes](#8-key-processes)
9. [Transaction Flow](#9-transaction-flow)
10. [Gossip Protocol](#10-gossip-protocol)
11. [Operational Characteristics](#11-operational-characteristics)
12. [Failure Scenarios](#12-failure-scenarios)
13. [Security Considerations](#13-security-considerations)
14. [Cross-References](#14-cross-references)

---

## 1. Purpose and Positioning

The Peer Cluster is the **Transaction Validator and State Maintainer**. Peers simulate smart contracts, collect endorsements, and commit cryptographically verified blocks to the ledger. They are the **only Data Plane components** that interact with both chaincode and world state.

**Position in Architecture:** Peers receive transaction proposals from clients, simulate chaincode to produce endorsements, receive ordered blocks from orderers, validate and commit those blocks, and maintain the world state database (CouchDB) and the blockchain file ledger.

---

## 2. Core Responsibilities

- Simulate chaincode execution against current world state (endorsement phase)
- Validate transaction signatures, endorsement policies, and read-write set consistency (commitment phase)
- Maintain the world state database (CouchDB) and the blockchain file ledger
- Participate in gossip protocol for block dissemination and private data distribution
- Serve ledger queries via Deliver service and chaincode query requests
- Maintain private data collections (sideDB) for confidential transactions

> **Private Data Collections:** Configured per chaincode via collection configuration JSON included in the chaincode package. Data is distributed via gossip only to authorized peers and never appears in the block itself (only hashes are recorded).

---

## 3. Domain Model

### 3.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **Peer Node** | A single Fabric peer participating in one or more channels. | Ledger storage, CouchDB connection, chaincode containers, gossip membership |
| **Endorsement** | Simulation of chaincode producing a signed read-write set. | Does not modify world state; produces proposed changes |
| **Commitment** | Validation and application of ordered transactions to world state. | MVCC validation marks conflicting transactions invalid |
| **World State** | The current value of all keys in a channel. | Stored in CouchDB per channel; separate database per channel |
| **Private Data Collection** | A side database for confidential transactions visible only to authorized organizations. | Stored in sideDB; distributed via gossip only to authorized peers |
| **Read-Write Set** | The set of keys read and written during chaincode simulation. | Used for MVCC validation at commitment time |

### 3.2 Peer Roles

| Role | Description | Configuration |
|------|-------------|---------------|
| **Endorsing Peer** | Simulates chaincode to produce endorsements. | Has chaincode installed; processes proposals |
| **Committing Peer** | Validates and commits blocks to ledger. | All peers are committing peers by default |
| **Anchor Peer** | Designated peer for cross-organization gossip. | At least one per org per channel; configured in channel config |
| **Leader Peer** | Elected peer that pulls blocks from orderer for the org. | One per org per channel; elected via gossip |

### 3.3 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `ReadSet` | Keys read during simulation with their version | Version = block number + transaction number |
| `WriteSet` | Keys written with new values | Values are byte arrays; may be empty (delete) |
| `Endorsement` | Peer signature over proposal response | Contains peer identity + signature |
| `ValidationCode` | Result of commitment validation | VALID (0), MVCC_READ_CONFLICT (11), ENDORSEMENT_POLICY_FAILURE (10), etc. |

---

## 4. Input Interfaces

| Input | Source | Description | Format |
|-------|--------|-------------|--------|
| **Transaction Proposal** | Client SDK / API Gateway | Unsigned or signed proposal for chaincode execution | Fabric `SignedProposal` protobuf |
| **Endorsed Transaction** | Client SDK / API Gateway | Fully endorsed transaction ready for ordering | Fabric `Envelope` protobuf |
| **Blocks** | Orderer Cluster | Ordered blocks for validation and commitment | Fabric `Block` protobuf via Deliver |
| **Gossip Messages** | Peer Cluster (other peers) | Block forwarding, private data dissemination, membership discovery | Fabric gossip protocol |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Endorsement Response** | Client SDK / API Gateway | Read-write set with peer signature | Fabric `ProposalResponse` protobuf |
| **Committed Block Events** | Event Listener / Mirror | Notification that block has been committed to ledger | Fabric `DeliverResponse` |
| **Chaincode Events** | Oracle Gateway / External Apps | Business events emitted by chaincode | Named events in block metadata |
| **Query Response** | Client SDK / API Gateway | Current world state read results | JSON or protobuf (chaincode-defined) |

---

## 6. Controls and Guarantees

### 6.1 Endorsement Policy Enforcement
A transaction is invalid if it lacks the required combination of organizational signatures. The policy is defined at chaincode deployment time.

**Example Policies:**
- `AND('Org1MSP.peer', 'Org2MSP.peer')` — Both organizations must endorse
- `OR('Org1MSP.peer', 'Org2MSP.peer')` — At least one organization must endorse
- `OutOf(2, 'Org1MSP', 'Org2MSP', 'Org3MSP')` — At least 2 of 3 organizations

### 6.2 MVCC Validation
If a read key was modified between endorsement and commitment, the transaction is marked **invalid** and does not change world state (but remains on the ledger for audit). This is called an MVCC read conflict.

**MVCC Check Process:**
1. At endorsement time, record version of each key read
2. At commitment time, check if any read key's current version differs from recorded version
3. If version changed → MVCC_READ_CONFLICT → transaction marked invalid
4. Invalid transactions are in the block but do not update world state

### 6.3 Resource Quotas & Chaincode Sandboxing
Chaincode containers operate under strict cgroup limits:
- **Memory:** 512 MB per chaincode container
- **CPU:** 0.5 vCPU per chaincode container
- Memory exhaustion kills only the container, not the peer process

> **Security Isolation:** In production, chaincode containers execute inside **Kata Containers** (lightweight VMs) or **gVisor** to provide kernel-level isolation. This prevents container escape in multi-tenant environments where a large enterprise tenant and a small agricultural cooperative may share the same peer infrastructure. The performance penalty (~5–10%) is acceptable for the security boundary gained.

### 6.4 State Database Isolation
Each channel has a **separate CouchDB database**. Cross-channel queries are impossible at the database level. Database names follow: `{peer_id}_{channel_id}`

### 6.5 Service Discovery
Peers expose endorsed endpoints dynamically via the Discovery service. Clients do not hardcode peer addresses; they query for available endorsing peers dynamically.

---

## 7. Data Managed

| Dataset | Storage | Retention | Access Pattern |
|---------|---------|-----------|----------------|
| **Blockchain ledger** | File system (`/var/hyperledger/production/ledgersData/chains/`) | Permanent (append-only) | Sequential read; block validation |
| **World state** | CouchDB (per channel) | Until key overwritten or deleted | Key-value lookup; range queries; rich queries (CouchDB Mango) |
| **Private data collections** | sideDB (LevelDB, per channel) | Until collection purged | Gossip distribution to authorized orgs only |
| **Chaincode container images** | Local Docker / Harbor registry | Until chaincode deleted | Pulled on first endorsement after peer restart |
| **Transient data store** | In-memory (per endorsement) | During endorsement only | Holds private data before distribution |

---

## 8. Key Processes

### 8.1 Endorsement

```
[Client SDK] → Transaction proposal (chaincode, function, args)
                    |
                    v
            [Peer] Validate proposal format
                    (signature if present, channel ID, chaincode exists)
                    |
                    v
            [Peer] Start chaincode container (if not running)
                    (Docker pull if needed, container start)
                    |
                    v
            [Peer] Invoke chaincode simulation
                    (chaincode reads/writes from simulated world state)
                    |
                    v
            [Peer] Collect read-write set
                    (all keys read with their versions, all keys written with new values)
                    |
                    v
            [Peer] Sign proposal response
                    (peer identity + signature over read-write set)
                    |
                    v
            [Peer] Return endorsement to client
                    (read-write set + peer signature)
                    |
                    v
            [Peer] Discard simulation state
                    (world state NOT modified during endorsement)
```

### 8.2 Commitment

```
[Orderer] → Ordered block (via Deliver service)
                |
                v
        [Peer] Receive block
                |
                v
        [Peer] Validate each transaction in block:
                |
                +-- 1. Signature validation
                |       (transaction signature valid)
                |
                +-- 2. Endorsement policy validation
                |       (required signatures present and valid)
                |
                +-- 3. MVCC validation
                |       (no read key changed since endorsement)
                |
                +-- 4. Chaincode-specific validation
                        (if any additional validation required)
                |
                v
        [Peer] For VALID transactions:
                - Apply writes to CouchDB world state
                - Update ledger with block
                - Emit chaincode events
                |
                v
        [Peer] For INVALID transactions:
                - Add to ledger (for audit)
                - Do NOT modify world state
                - Mark with validation code
                |
                v
        [Peer] Emit block event
                (for listeners like Compliance Engine)
                |
                v
        [Peer] Gossip block to org peers
                (leader pulls from orderer; gossips to other org peers)
```

### 8.3 Gossip

```
[Membership] → Periodic heartbeat messages
                    |
                    v
            [Peers] Exchange known peer lists
                    (build membership view of channel)
                    |
                    v
            [Block Forwarding]
                    - Leader peer pulls blocks from orderer
                    - Leader gossips blocks to other org peers
                    - Non-leader peers receive via gossip (not directly from orderer)
                    |
                    v
            [Private Data Distribution]
                    - Private data sent only to authorized organizations
                    - Based on collection config (which orgs can see which data)
                    - Sent via gossip (not in the block itself)
                    |
                    v
            [State Transfer]
                    - Lagging peers can request state snapshot from in-sync peers
                    - Used for catch-up after extended downtime
```

### 8.4 Query Service

```
[Client SDK] → Chaincode query request (read-only function)
                    |
                    v
            [Peer] Validate request
                    |
                    v
            [Peer] Execute chaincode read-only function
                    (direct read from CouchDB world state)
                    |
                    v
            [Peer] Return current state
                    |
                    v
            [Peer] NO block generated; NO state change
```

**Important:** Queries do not go through ordering. They read current world state directly. This means query results may be slightly stale (eventual consistency with the latest block).

---

## 9. Transaction Flow

Complete transaction lifecycle through the Peer Cluster:

| Phase | Action | Peer Role | State Change | Validation |
|-------|--------|-----------|--------------|------------|
| **1. Proposal** | Client submits transaction proposal | Receives proposal | None | Signature check, format validation |
| **2. Simulation** | Peer executes chaincode | Endorser | None (simulated) | Syntax, access control |
| **3. Endorsement** | Peer signs read-write set | Endorser | None | Policy check (will be verified at commit) |
| **4. Ordering** | Client submits to orderer | Not involved | None | N/A |
| **5. Delivery** | Peer receives ordered block | Committer | None | Block signature verification |
| **6. Validation** | Peer validates each transaction | Committer | None | Signature, endorsement policy, MVCC |
| **7. Commitment** | Valid transactions applied | Committer | **World state updated** | Final validation pass |
| **8. Event Emit** | Block and chaincode events emitted | Committer | N/A | N/A |

---

## 10. Gossip Protocol

### 10.1 Message Types

| Message Type | Purpose | Frequency |
|-------------|---------|-----------|
| **Alive** | Heartbeat indicating peer is live | Every 1 second |
| **Membership** | Exchange known peer lists | Every 1 second |
| **Data Message** | Block forwarding, private data | On event (block received) |
| **State Info** | Exchange ledger height, channel info | Every 5 seconds |
| **Identity** | Exchange peer identities | On membership change |
| **Leadership** | Leader election messages | On leader change |

### 10.2 Leader Election

One peer per organization per channel is elected as the **leader**:
- Leader pulls blocks directly from the orderer
- Leader gossips blocks to other peers in the same organization
- Leader election is based on ledger height (most up-to-date peer wins)
- If leader fails, a new leader is elected automatically

### 10.3 Private Data Distribution

```
[Endorsing Peer] → Has private data from simulation
                        |
                        v
                [Peer] Distribute via gossip
                        - To authorized organizations only
                        - Based on collection configuration
                        - Not included in the block (hashes only)
                        |
                        v
                [Authorized Peer] → Receives private data
                        |
                        v
                [Authorized Peer] → Stores in sideDB
                        |
                        v
                [Unauthorized Peer] → Never receives private data
                        (only sees hash in block)
```

---

## 11. Operational Characteristics

| Characteristic | Value | Notes |
|---------------|-------|-------|
| **Chaincode containers** | Ephemeral | Started on demand; terminated after endorsement |
| **I/O intensity** | High during commitment | CouchDB writes + block file appends |
| **Private data storage** | LevelDB sideDB | Separate from main ledger; org-scoped |
| **Committing-only mode** | Supported | Scale read capacity without endorsement load |
| **CouchDB queries** | Rich queries supported | Mango query language; indexes recommended |
| **Ledger pruning** | Not supported | Fabric ledger is append-only forever |
| **Chaincode isolation** | Kata Containers / gVisor | Kernel-level sandboxing prevents container escape |
| **Availability target** | 99.99% | Critical path for transaction processing |
| **Memory per peer** | 16-32 GB recommended | Includes CouchDB memory |
| **Storage per peer** | 500 GB - 1 TB recommended | Depends on transaction volume |

---

## 12. Failure Scenarios

| Failure | Impact | Automatic Recovery | Manual Intervention |
|---------|--------|-------------------|---------------------|
| Single peer crash | Reduced read capacity; endorsement may shift to other peers | Gossip redistributes; client retries | Restart peer; catch-up from orderer |
| CouchDB crash | Peer cannot commit or query | Peer retries CouchDB connection | Restart CouchDB; verify consistency |
| Chaincode container crash | Endorsement fails for that chaincode | Automatic container restart on next request | Debug chaincode if persistent |
| MVCC conflict storm | Many invalid transactions | None (application-level issue) | Review application concurrency model |
| Ledger corruption | Peer cannot validate/commit | Peer may request state transfer from other peers | Restore from snapshot; replay blocks |
| Network partition | Peer isolated from orderer or other peers | Gossip handles partial partitions | Diagnose network; restore connectivity |

---

## 13. Security Considerations

### 13.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Peer impersonation** | Spoofing | mTLS with MSP identities; enrollment required |
| **Endorsement policy bypass** | Elevation of Privilege | Endorsement policy enforced at commit time; cannot be bypassed |
| **Chaincode escape** | Elevation of Privilege | Kata Containers / gVisor; cgroup limits; non-root execution |
| **Private data leakage** | Information Disclosure | Gossip distribution to authorized orgs only; hashes in block |
| **World state tampering** | Tampering | MVCC validation; block-level hashes; immutable ledger |

### 13.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Peer TLS certificates | Fabric CA + Vault | 90 days (auto-renew) |
| Peer enrollment certificates | Fabric CA + Vault | 90 days (services) |
| CouchDB admin credentials | Vault | 90 days |
| Private data collection keys | Vault + sideDB encryption | Per collection policy |

### 13.3 Audit Requirements (RBZ Compliance)

- Every committed block logged with validation results: block number, tx count, valid/invalid counts
- Every endorsement logged: endorser identity, chaincode, function, proposal hash
- Every chaincode event logged: event name, payload hash, block position
- All ledger data retained permanently; mirrored to compliance tables for querying

## 14. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| Orderer Cluster | [01-orderer-cluster.md](01-orderer-cluster.md) | Provides ordered blocks; receives endorsed transactions |
| Certificate Authority | [03-certificate-authority.md](03-certificate-authority.md) | Issues peer identities and TLS certificates |
| State Mirror | [04-off-chain-state-mirror.md](04-off-chain-state-mirror.md) | Consumes peer block events via Deliver |
| Network Factory | [../control-plane/02-network-factory-service.md](../control-plane/02-network-factory-service.md) | Instructs peers to join channels |
| CLM | [../control-plane/03-chaincode-lifecycle-manager.md](../control-plane/03-chaincode-lifecycle-manager.md) | Installs chaincode on peers |
| Oracle Gateway | [../control-plane/05-oracle-gateway.md](../control-plane/05-oracle-gateway.md) | Receives ORACLE_OUT events from chaincode |
