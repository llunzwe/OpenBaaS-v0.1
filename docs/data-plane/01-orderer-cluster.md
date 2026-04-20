# Orderer Cluster (Raft Consensus)

> **Component:** Data Plane — Transaction Sequencer and Timekeeper  
> **Technology:** Hyperledger Fabric Orderer (Raft consensus)  
> **Critical Path:** **YES** — without ordering, no transactions proceed  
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
9. [Raft Consensus Mechanics](#9-raft-consensus-mechanics)
10. [Infrastructure Layout](#10-infrastructure-layout)
11. [Operational Characteristics](#11-operational-characteristics)
12. [Failure Scenarios](#12-failure-scenarios)
13. [Security Considerations](#13-security-considerations)
14. [Cross-References](#14-cross-references)

---

## 1. Purpose and Positioning

The Orderer Cluster is the **Transaction Sequencer and Timekeeper**. It determines the global order of transactions across all tenant channels. Without the orderer, there is no consensus; with a compromised orderer, there is no integrity.

The cluster is distributed across three physical sites to tolerate site-level failures. Raft requires a majority quorum; a five-node cluster tolerates the simultaneous loss of two nodes. Leader election occurs automatically upon node failure.

**Position in Architecture:** The Orderer Cluster receives endorsed transactions from peers (via client SDKs), establishes total order within each channel, packages transactions into blocks, and distributes those blocks to all committing peers. It does not execute chaincode or maintain world state.

---

## 2. Core Responsibilities

- Receive endorsed transaction proposals from peers
- Establish total order within each channel using the Raft consensus algorithm
- Package ordered transactions into blocks
- Distribute blocks to all committing peers in the channel
- Maintain the system channel for cross-channel governance
- Tolerate crash faults: continue operating if a minority of nodes fail or are partitioned

---

## 3. Domain Model

### 3.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **Orderer Node** | A single node in the Raft cluster responsible for ordering transactions. | Unique identity, etcd/Raft WAL storage, TLS certificates |
| **Raft Quorum** | The majority of nodes required for consensus. | 5-node cluster: 3 votes required; tolerates 2 failures |
| **Channel Ledger** | Append-only block storage per channel. | Physically separate files per channel; shared nothing |
| **System Channel** | The special channel governing all other channels. | Contains consortium definitions and channel creation policies |
| **Block** | A batch of ordered transactions with metadata. | Header, data (transactions), metadata (signatures, Raft info) |
| **Raft Log** | The distributed write-ahead log replicated across all nodes. | Every entry is a block or configuration change |

### 3.2 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `BlockNumber` | Monotonic sequence number within a channel | u64; starts at 0 (genesis) |
| `BatchTimeout` | Maximum time to wait before cutting a block | Default: 2 seconds; configurable per channel |
| `BatchSize` | Maximum transactions per block | Default: 500 transactions; configurable per channel |
| `PreferredMaxBytes` | Maximum block size in bytes | Default: 2 MB |

---

## 4. Input Interfaces

| Input | Source | Description | Validation |
|-------|--------|-------------|------------|
| **Endorsed Transaction** | Peer Cluster (via Client SDK / Gateway) | Transaction envelope with sufficient endorsement signatures | Signature structure validation; channel ID existence check |
| **Configuration Update** | Network Factory (via Control Plane / Bridge) | Channel reconfiguration envelope | Modification policy verification; signature validation |
| **Genesis Block** | Network Factory | Initial channel configuration for bootstrapping | Included in Raft log as entry 0 |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Block** | Peer Cluster | Ordered batch of transactions with metadata | Fabric `common.Block` protobuf |
| **Consensus Events** | Observability Stack | Leader election, heartbeat status, snapshot events | Prometheus metrics + structured logs |
| **Channel Config** | Peer Cluster (on change) | Updated channel configuration post-reconfiguration | Deliver service response |

---

## 6. Controls and Guarantees

### 6.1 Raft Quorum
5 nodes tolerate 2 failures. Leader election requires a majority (3 votes). Writes are committed only when replicated to a majority.

**Quorum Formula:** For N nodes, quorum = floor(N/2) + 1. With N=5, quorum = 3.

### 6.2 Channel Isolation
Orderer nodes process transactions for multiple channels, but state and ledger storage are logically separated. Compromise of one channel does not affect others.

### 6.3 No Execution
Orderers order transactions but do not execute chaincode. They validate only configuration transactions. This separation of concerns prevents orderers from seeing transaction state.

### 6.4 Geographic Distribution
Nodes are placed at:
- **Rackzar (Harare):** 2 nodes (primary site)
- **TelOne Data Center:** 1 node (secondary site)
- **Third-Site Tie-Breaker:** 2 nodes (disaster recovery)

This distribution survives any single site loss.

### 6.5 Snapshot Integrity
Periodic Raft snapshots are:
- Checksummed (SHA-256)
- Replicated to MinIO
- Corruption detection triggers automatic replay from WAL

### 6.6 Block Cutting Rules
A block is cut when:
1. **Batch timeout** expires (default: 2 seconds), OR
2. **Batch size** is reached (default: 500 transactions), OR
3. **Preferred max bytes** is reached (default: 2 MB)

---

## 7. Data Managed

| Dataset | Location | Retention | Access Pattern |
|---------|----------|-----------|----------------|
| **Channel ledgers** | File system (`/var/hyperledger/production/orderer/chains/`) | Permanent (append-only) | Sequential read by peers |
| **Raft WAL** | File system (`/var/hyperledger/production/orderer/etcdraft/wal/`) | Last 10 segments | Recovery and catch-up |
| **Snapshot files** | File system + MinIO | Last 5 snapshots | Fast peer catch-up |
| **System channel config** | Embedded in system channel ledger | Permanent | Channel creation governance |

---

## 8. Key Processes

### 8.1 Transaction Ordering

```
[Client SDK] → Endorsed transaction envelope
                    |
                    v
            [Orderer] Validate signature structure
                    (envelope format, channel ID exists)
                    |
                    v
            [Orderer] Assign to channel
                    (route to channel-specific ordering pipeline)
                    |
                    v
            [Raft Leader] Append to Raft log
                    (propose entry to followers)
                    |
                    v
            [Raft Followers] Replicate log entry
                    (acknowledge receipt)
                    |
                    v
            [Raft Leader] Commit to ledger
                    (majority acknowledged)
                    |
                    v
            [Orderer] Cut block
                    (when batch timeout/size/bytes threshold met)
                    |
                    v
            [Orderer] Distribute block to channel peers
                    (via Deliver service)
```

### 8.2 Block Distribution

```
[Block Created] → Deliver to all channel peers
                        |
                        v
                [Peer 1] Receive block via Deliver
                        |
                        v
                [Peer 2] Receive block via Deliver
                        |
                        v
                [Peer N] Receive block via Deliver
                        |
                        v
                [Orderer] Track acknowledgment
                        (not strictly required; peers pull if missed)
```

### 8.3 Configuration Change

```
[Network Factory] → Configuration update envelope
                        |
                        v
                [Orderer] Verify modification policy satisfaction
                        (required signatures present)
                        |
                        v
                [Raft Leader] Write to Raft log
                        |
                        v
                [Raft Followers] Replicate and apply atomically
                        |
                        v
                [All Nodes] Apply configuration change simultaneously
                        (atomic across cluster)
                        |
                        v
                [Orderer] Generate new block with config update
                        |
                        v
                [Orderer] Distribute to peers
```

### 8.4 Leader Election

```
[Follower] → Detect leader failure (heartbeat timeout: 1 second)
                |
                v
        [Candidate] Increment term
                |
                v
        [Candidate] Request votes from all other nodes
                |
                v
        [Other Nodes] Grant vote (if term is higher, log is at least as up-to-date)
                |
                v
        [Candidate] Collect majority votes
                |
                v
        [New Leader] Assume leadership
                |
                v
        [New Leader] Begin sending heartbeats
                |
                v
        [New Leader] Resume log replication and block cutting
```

---

## 9. Raft Consensus Mechanics

### 9.1 Node States

```
                    +-----------+
                    |  Follower | ← Initial state; receives AppendEntries
                    +-----------+
                          |
                    (election timeout)
                          |
                          v
                    +-----------+
                    |  Candidate| ← Requests votes; increments term
                    +-----------+
                          |
                    (wins election / loses / splits)
                          |
                    +-----+-----+
                    |           |
                    v           v
              +---------+   +-----------+
              |  Leader |   |  Follower |
              +---------+   +-----------+
                    |
              (steps down)
                    |
                    v
              +-----------+
              |  Follower |
              +-----------+
```

### 9.2 Log Replication

| Step | Action | Guarantee |
|------|--------|-----------|
| 1 | Leader receives client request | — |
| 2 | Leader appends entry to local log | Durability on leader |
| 3 | Leader sends AppendEntries to followers | Parallel to all followers |
| 4 | Followers append entry to local log | Durability on followers |
| 5 | Followers send acknowledgment | — |
| 6 | Leader marks entry committed on majority | Safety guarantee |
| 7 | Leader applies committed entry | Visible to clients |
| 8 | Leader notifies followers of commit in next AppendEntries | Followers apply |

### 9.3 Safety Properties

| Property | Guarantee | Mechanism |
|----------|-----------|-----------|
| **Election Safety** | At most one leader per term | Majority required; each node votes once per term |
| **Leader Append-Only** | Leader never overwrites/deletes entries | Log matching property |
| **Log Matching** | If two logs have same index+term, entries are identical | Inductive proof via consistency check |
| **Leader Completeness** | Committed entries present in all future leaders | Leader must have all committed entries to be elected |
| **State Machine Safety** | All nodes apply same entries in same order | Follow leader's commit index |

---

## 10. Infrastructure Layout

| Site | Location | Node Count | Role | Network Requirements |
|------|----------|------------|------|---------------------|
| **Rackzar VPS** | Harare (Primary) | 2 | Primary + Follower | < 10ms to each other; < 50ms to TelOne |
| **TelOne Data Center** | Secondary | 1 | Follower | < 50ms to Rackzar; < 100ms to Third-Site |
| **Third-Site Tie-Breaker** | Disaster Recovery | 2 | Followers | < 100ms to Rackzar; < 100ms to TelOne |

### Network Partition Tolerance

| Scenario | Nodes Available | Quorum? | Outcome |
|----------|----------------|---------|---------|
| Full network | 5/5 | Yes (3 needed) | Normal operation |
| Rackzar down | 3/5 (TelOne + Third-Site) | Yes | Continues; leader migrates |
| TelOne down | 4/5 (Rackzar + Third-Site) | Yes | Normal operation |
| Third-Site down | 3/5 (Rackzar + TelOne) | Yes | Normal operation |
| Rackzar + TelOne down | 2/5 (Third-Site only) | **No** | **Halts** — cannot reach majority |
| Split: Rackzar vs TelOne+Third-Site | 2 vs 3 | 3 side continues | Minority (Rackzar) steps down |

---

## 11. Operational Characteristics

| Characteristic | Value | Notes |
|---------------|-------|-------|
| **Consensus algorithm** | etcd/Raft | Crash fault tolerant; not Byzantine fault tolerant |
| **Block cutting** | Timeout OR Size OR Bytes | Default: 2s / 500 tx / 2MB |
| **Client-facing APIs** | None | Clients submit through peers, not directly to orderers |
| **Chaincode execution** | None | Orderers do not execute chaincode |
| **World state** | None | Orderers do not maintain world state |
| **Availability target** | 99.99% | Critical path; highest availability requirement |
| **Leader election time** | < 2 seconds | Typically < 1 second |
| **Log replication lag** | P99 < 100ms | Under normal network conditions |
| **Snapshot frequency** | Every 10,000 blocks | Based on a target of ~10 GB of WAL before compaction; adjustable per deployment |

---

## 12. Failure Scenarios

| Failure | Impact | Automatic Recovery | Manual Intervention |
|---------|--------|-------------------|---------------------|
| Single node crash | None (majority remains) | Leader election if leader failed | Replace node; replay WAL |
| Two nodes crash | **Halts** (no quorum) | None | Restore at least one node |
| Network partition (minority) | Minority steps down | Automatic when partition heals | Diagnose network |
| Disk corruption on follower | Follower replays from WAL or snapshot | Automatic replay | Restore from backup if needed |
| Disk corruption on leader | Leader steps down; new leader elected | Automatic leader election | Restore old leader from backup |
| Configuration error | May reject valid transactions | None | Fix configuration; resubmit |
| Clock skew | Raft uses logical terms, not clocks | Minimal impact | NTP synchronization |

---

## 13. Security Considerations

### 13.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Orderer impersonation** | Spoofing | mTLS with MSP identities; only enrolled orderers participate |
| **Block tampering** | Tampering | Cryptographic block hashes; Raft log replication; majority quorum |
| **Replay of old blocks** | Repudiation | Monotonic block numbers; chain of hashes |
| **Orderer DoS** | Denial of Service | Rate limiting at Gateway; cgroup limits; network policies |
| **Configuration injection** | Elevation of Privilege | Modification policy requires majority signatures |

### 13.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Orderer TLS certificates | Fabric CA + Vault | 90 days (auto-renew) |
| Orderer signing keys | HSM via PKCS#11 | 90 days |
| Raft consensus certificates | Fabric CA | 90 days |

### 13.3 Audit Requirements (Regulatory Compliance)

- Every configuration change logged on-chain: config update envelope, signatures, block number
- Every leader election logged: term, previous leader, new leader, timestamp
- All block metadata (signatures, Raft info) retained permanently in ledger
- Ledger files retained permanently; archival to warm/cold tiers after 90 days

## 14. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| Network Factory | [../control-plane/02-network-factory-service.md](../control-plane/02-network-factory-service.md) | Submits genesis blocks and config updates |
| Peer Cluster | [02-peer-cluster.md](02-peer-cluster.md) | Distributes blocks to peers; receives endorsed transactions |
| Certificate Authority | [03-certificate-authority.md](03-certificate-authority.md) | TLS certificates for orderer-to-orderer communication |
| Inter-Plane Communication | [../development/03-inter-plane-communication.md](../development/03-inter-plane-communication.md) | Bridge forwards config updates to orderer |
