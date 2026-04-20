# Sovereign BaaS Kernel — Two-Plane Model

> **Document Type:** Architecture Foundation  
> **Audience:** AI Development Agents, Senior Engineers, System Architects  
> **Classification:** Internal Architecture  
> **Version:** 2.0  
> **Last Updated:** 2026-04-18

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [The Two-Plane Doctrine](#2-the-two-plane-doctrine)
3. [Control Plane: Governance Layer](#3-control-plane-governance-layer)
4. [Data Plane: Execution Layer](#4-data-plane-execution-layer)
5. [The Inter-Plane Contract (gRPC/mTLS Bridge)](#5-the-inter-plane-contract-grpcmtls-bridge)
6. [Identity Translation Flow](#6-identity-translation-flow)
7. [Communication Patterns](#7-communication-patterns)
8. [Failure Independence Model](#8-failure-independence-model)
9. [Governance Flow: New Tenant Onboarding](#9-governance-flow-new-tenant-onboarding)
10. [Security Architecture](#10-security-architecture)
11. [Operational Responsibility Matrix](#11-operational-responsibility-matrix)
12. [Cross-References](#12-cross-references)

---

## 1. Executive Summary

The Sovereign BaaS Kernel separates **concern for governance** from **concern for execution**. This mirrors enterprise operating system design where a hypervisor manages virtual machines but never touches guest data directly.

The Two-Plane model ensures:
- **Independent failure domains** — Control Plane outages do not halt transaction processing
- **Independent scaling** — Stateless horizontal scaling for governance; stateful consensus-bound scaling for execution
- **Audit clarity** — Unambiguous separation between "who decided what" and "what actually happened"
- **Regulatory alignment** — Inspect governance decisions separately from transaction execution

**The Non-Negotiable Boundary:** The Control Plane proposes. The Data Plane disposes. No Control Plane service can directly modify a committed block, reverse a transaction, or bypass endorsement policy. Conversely, the Data Plane cannot create a new tenant, issue a certificate, or modify a policy without a properly authorized Control Plane proposal.

---

## 2. The Two-Plane Doctrine

| Plane | Core Responsibility | Trust Model | Failure Impact |
|-------|-------------------|-------------|----------------|
| **Control Plane** | Defines who may participate, under what rules, and with what constraints | Governed by policy, identity, and administrative consent | Degraded operations; no new tenants or policy changes, but existing transactions continue |
| **Data Plane** | Cryptographically orders, validates, and commits transactions; maintains immutable state | Governed by consensus algorithms and cryptographic proofs | Catastrophic; no transactions can proceed without Data Plane availability |

### Why This Separation?

| Design Principle | Control Plane | Data Plane |
|-----------------|---------------|------------|
| **Primary Concern** | Who can do what, when, and under what rules | What actually happened, cryptographically proven |
| **Failure Domain** | Identity, policy, provisioning, compliance | Ordering, validation, state commitment, replication |
| **Scaling Logic** | Stateless horizontal scaling¹ | Stateful vertical scaling with consensus |

¹ Approximate replica counts under typical load: TIS: 2 replicas, Network Factory: 2 replicas, CLM: 2 replicas, Policy Engine: 3 replicas, Oracle Gateway: 2 replicas, Compliance Engine: 2 replicas.
| **Data Persistence** | PostgreSQL with hash-chained tables | File-based ledgers, CouchDB state, Raft WAL |
| **Identity Model** | SPIFFE/SPIRE service identities | X.509 MSP identities |
| **Communication** | gRPC, NATS JetStream | gRPC, gossip protocol |

---

## 3. Control Plane: Governance Layer

The Control Plane is the **Governance Layer** of the BaaS. It is stateless where possible and stateful only where cryptographic identity requires persistence. It does not process transactions, hold token balances, or execute business logic. It manages the **rights and topology** of the system.

### Control Plane Components

| Component | Purpose | Language | Critical Path? |
|-----------|---------|----------|----------------|
| [Tenant Identity Service (TIS)](../control-plane/01-tenant-identity-service.md) | Root of Trust for all platform identities | Go | No |
| [Network Factory Service](../control-plane/02-network-factory-service.md) | Topology Orchestrator — translates business intent to Fabric infrastructure | Go | No |
| [Chaincode Lifecycle Manager (CLM)](../control-plane/03-chaincode-lifecycle-manager.md) | Software Supply Chain Governor for smart contracts | Go | No |
| [Policy & Governance Engine](../control-plane/04-policy-governance-engine.md) | Admissions and Compliance Gatekeeper — evaluates every transaction | Rust | **Yes** |
| [Oracle Gateway](../control-plane/05-oracle-gateway.md) | Determinism Preserver — sole bridge to external data | Rust | **Yes** |
| [Compliance & Reporting Engine](../control-plane/06-compliance-reporting-engine.md) | Regulatory Interface — transforms ledger to human-readable reports | Python | No |

**Architecture Pattern:** Every Control Plane component is designed using **Hexagonal Architecture** (Ports and Adapters). See [Hexagonal Architecture Reference](../development/01-hexagonal-architecture.md).

---

## 4. Data Plane: Execution Layer

The Data Plane is the **Execution Layer**. It contains only Hyperledger Fabric components and the state mirror. It has no business logic, no policy interpretation, and no direct tenant API exposure. It executes what the Control Plane authorizes and cryptographically proves the result.

### Data Plane Components

| Component | Purpose | Technology | Consensus Role |
|-----------|---------|------------|----------------|
| [Orderer Cluster (Raft)](../data-plane/01-orderer-cluster.md) | Transaction Sequencer and Timekeeper | Hyperledger Fabric Orderer | Establishes total order |
| [Peer Cluster](../data-plane/02-peer-cluster.md) | Transaction Validator and State Maintainer | Hyperledger Fabric Peer + CouchDB | Validates and commits state |
| [Certificate Authority Hierarchy](../data-plane/03-certificate-authority.md) | Cryptographic Identity Factory | Hyperledger Fabric CA | Issues and revokes X.509 certificates |
| [Off-Chain State Mirror](../data-plane/04-off-chain-state-mirror.md) | Query and Compliance Layer (PostgreSQL) | PostgreSQL + event listener | Read-only analytical mirror |

---

## 5. The Inter-Plane Contract (gRPC/mTLS Bridge)

All interaction between planes traverses a single **gRPC/mTLS Bridge**. This is not a message queue. It is a strict RPC boundary.

> **BaaS System Channel:** A dedicated Hyperledger Fabric channel governed solely by the BaaS Provider MSP, used for cross-tenant attestations and platform-level governance. It is the anchor for all Control Plane state attestations.

### Bridge Properties

| Property | Implementation |
|----------|---------------|
| **Authentication** | Mutual TLS using an X.509 hierarchy rooted in an offline Root CA |
| **Authorization** | Control Plane services present certificates signed by the Control Plane Intermediate CA; Data Plane services accept only these certificates |
| **Non-Repudiation** | Every RPC call is logged in both planes with cryptographic correlation IDs |
| **Failure Mode** | If the bridge fails, the Data Plane continues operating independently; tenants can still submit transactions via direct peer connections if emergency policies allow |

### Bridge Responsibilities

1. **mTLS Termination** — Validates that incoming connections present certificates issued by the Control Plane Certificate Authority
2. **Identity Mapping** — Translates Control Plane SPIFFE identities into Data Plane Fabric MSP identities
3. **Authorization** — Consults an internal policy store to confirm that the authenticated identity is permitted to invoke the requested Data Plane method
4. **Request Forwarding** — Re-issues the request to the Data Plane using a Bridge-specific Fabric identity
5. **Audit Logging** — Records every crossing with full correlation context

### Bridge Identity Mapping Diagram

```
Control Plane Service          Bridge                  Data Plane
       |                         |                         |
       |  gRPC + mTLS            |   mTLS (MSP cert)       |
       |  SPIFFE ID              |   BridgeAdmin@BaaS      |
       |  spiffe://baas.zw/      |   ProviderMSP           |
       |  control/tis            |                         |
       |------------------------>|------------------------>|
       |                         |  Re-signed request      |
       |                         |  (authorization check)  |
       |<------------------------|<------------------------|
       |  Response               |   Response              |
```

### Bridge Is Not a Single Point of Failure

The Bridge is a single point of **administrative access** but not a single point of failure for transaction processing:
- **Existing channels continue processing transactions** — Peers and orderers do not require the Bridge for normal transaction flow
- **New governance actions are temporarily halted** — Tenant onboarding, channel creation, policy updates, and chaincode deployments cannot proceed until the Bridge recovers
- **Emergency direct access** — Pre-authorized administrative identities may connect directly to Data Plane components using offline credentials for disaster recovery

---

## 6. Identity Translation Flow

```
Step 1: Control Plane Service (e.g., Network Factory)
        makes gRPC call to bridge.internal:7050
        presenting certificate with SPIFFE ID:
        spiffe://baas.zw/control/network-factory
                |
                | mTLS (Control Plane CA)
                v
Step 2: Bridge validates certificate against
        Control Plane trusted CA bundle
                |
                v
Step 3: Bridge consults authorization policy
        confirming SPIFFE ID is permitted to call
        the requested Data Plane method
                |
                v
Step 4: Bridge re-signs request using Fabric
        MSP identity: BridgeAdmin@BaaSProviderMSP
                |
                | mTLS (Data Plane CA)
                v
Step 5: Bridge forwards to Data Plane component
                |
                v
Step 6: Response returned to caller with
        all correlation IDs preserved
```

---

## 7. Communication Patterns

The Bridge supports three interaction models:

| Pattern | Use Case | Characteristics |
|---------|----------|----------------|
| **Unary Commands** | Channel creation, configuration updates | Synchronous request-response; blocks until Data Plane returns definitive result or timeout |
| **Streaming Events** | Block event consumption | Continuous server-side streams; Bridge maintains persistent connections to Data Plane peers and multiplexes events |
| **Bidirectional Negotiation** | Oracle data injection | Full-duplex streams for high-frequency data injection; Control Plane pushes attested payloads while receiving delivery confirmations |

---

## 8. Failure Independence Model

| Failure Scenario | Control Plane Impact | Data Plane Impact | Recovery |
|-----------------|---------------------|-------------------|----------|
| **Bridge unavailable** | Cannot provision new channels or revoke identities | Continues processing transactions normally | Bridge auto-restart; emergency direct access |
| **TIS service down** | Cannot onboard new tenants or issue certificates | Existing identities remain valid; transactions continue | TIS replica promotion |
| **Policy Engine down** | Policy updates halted | Cached policies continue enforcing last known rules; transactions proceed | Policy Engine restart; cache TTL |
| **Network Factory down** | Cannot create channels or onboard peers | Existing channels operate normally | Resume from persisted provisioning tasks |
| **CLM down** | Cannot deploy or upgrade chaincode | Existing chaincode continues executing | CLM restart; resume from deployment records |
| **Orderer node failure** | No direct impact | Raft consensus continues with remaining quorum | Automatic leader election |
| **Peer node failure** | Mirror synchronization pauses for that peer | Other peers continue endorsement and commitment | Peer restart; catch-up from orderer |
| **CA node failure** | Cannot issue new certificates | Existing certificates remain valid; CRLs cached | CA restart; HSM maintains keys |

---

## 9. Governance Flow: New Tenant Onboarding

The following scenario illustrates the complete governance flow for onboarding a new tenant (e.g., a logistics company or agricultural cooperative):

| Step | Component | Action | Data Plane Interaction |
|------|-----------|--------|----------------------|
| 1 | **TIS** | Receives registration, generates `LogisticsMSP`, issues admin certificates, stores in Vault | None |
| 2 | **Network Factory** | Receives tenant activation event, generates `logistics-channel` genesis, submits to Orderer Cluster | Genesis block submitted via Bridge |
| 3 | **Orderer Cluster** | Replicates genesis block via Raft consensus | Acknowledges channel creation |
| 4 | **Network Factory** | Instructs Peers at Rackzar + TelOne to join `logistics-channel` | Join transactions via Bridge |
| 5 | **CLM** | Installs `baaskernel` System Chaincode on `logistics-channel`, collects approvals, commits definition | Install/approve/commit via Bridge |
| 6 | **Policy Engine** | Activates default rule set for `LogisticsMSP` (rate limits, geographic restrictions) | None (Control Plane only) |
| 7 | **Oracle Gateway** | Registers logistics GPS/IoT endpoint as authorized source | OracleMSP identity registered |
| 8 | **Compliance Engine** | Begins mirroring `logistics-channel` blocks, activates regulatory reporting views | Block event subscription via Bridge |
| 9 | **API Gateway** | Exposes `logistics.baas.zw/v1/*` endpoints; tenant admin receives connection credentials | None |

---

## 10. Security Architecture

### 10.1 Security Standards by Plane

| Layer | Control Plane Standard | Data Plane Standard |
|-------|------------------------|---------------------|
| **Transport** | mTLS 1.3 with ECDSA P-384 certificates | mTLS 1.3 for peer-to-peer and peer-to-orderer |
| **Authentication** | X.509 SPIFFE/SPIRE identities for services | X.509 MSP identities for all nodes and clients |
| **Authorization** | RBAC with ABAC extensions (tenant isolation) | Endorsement policies + channel ACLs |
| **Key Management** | HashiCorp Vault + HSM for Root/Intermediate CA keys | PKCS#11 HSM integration for peer and orderer signing keys |
| **Audit** | Every API call logged with correlation ID | Every transaction and config change is on-chain immutable |

### 10.2 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Bridge impersonation** | Spoofing | mTLS with distinct CA hierarchies per plane |
| **Policy tampering** | Tampering | Hash-chained PostgreSQL tables; blockchain attestation |
| **Repudiation of governance** | Repudiation | Every Control Plane action logged with SPIFFE ID and signed |
| **Control Plane DoS** | Denial of Service | Rate limiting; HPA; circuit breakers; Bridge isolation |
| **Privilege escalation** | Elevation of Privilege | Four-eyes principle; RBAC; ABAC; least privilege |

### 10.3 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Control Plane CA private key | HSM (offline root) | Manual ceremony only |
| Bridge mTLS certificates | Vault + cert-manager | 90 days (auto-renew) |
| Service SPIFFE identities | SPIRE + Vault | 24 hours (SPIFFE SVID rotation) |

### 10.4 Audit Requirements (Regulatory Compliance)

- Every Bridge crossing logged with correlation ID, SPIFFE ID, MSP ID, method, timestamp
- All tenant onboarding actions logged with two-administrator attestation
- All policy changes logged with before/after state and actor identity
- Retention: 7 years; hash-chained; attested on BaaS System Channel
- Regulatory reports configurable per industry (e.g., RBZ for financial, ZIMRA for customs/tax, PAC for public accounts)

---

## 11. Operational Responsibility Matrix

| Function | Control Plane Responsibility | Data Plane Responsibility |
|----------|------------------------------|---------------------------|
| **Deployment** | Provisioning tenant channels, identities, policies | Starting orderers, peers, CouchDB instances |
| **Scaling** | Adding new tenant organizations | Adding peer nodes to handle read load |
| **Monitoring** | Tenant quota usage, policy violation rates | Block commit latency, peer memory, orderer Raft health |
| **Backup** | TIS database, policy configurations, audit logs | Ledger files, CouchDB state, WAL files |
| **Recovery** | Restoring tenant metadata, re-enrolling identities | Replaying blocks from snapshot, rejoining Raft |

---

## 12. Cross-References

### Architecture Documentation

| Document | Path | Description |
|----------|------|-------------|
| Hexagonal Architecture Pattern | [../development/01-hexagonal-architecture.md](../development/01-hexagonal-architecture.md) | Complete Ports and Adapters reference |
| Monorepo Structure | [../development/02-monorepo-structure.md](../development/02-monorepo-structure.md) | Directory layout and module boundaries |
| Inter-Plane Communication | [../development/03-inter-plane-communication.md](../development/03-inter-plane-communication.md) | Protobuf contracts and event bus |
| PostgreSQL Immutable Design | [../development/04-postgresql-immutable-design.md](../development/04-postgresql-immutable-design.md) | Hash-chained tables and triggers |
| Deployment Boundaries | [../development/05-deployment-boundaries.md](../development/05-deployment-boundaries.md) | Infrastructure topology and packaging |
| Disaster Recovery | [../development/06-disaster-recovery.md](../development/06-disaster-recovery.md) | DR/BCP procedures and RTO/RPO targets |
| API Gateway | [../control-plane/07-api-gateway.md](../control-plane/07-api-gateway.md) | Tenant-facing API specification |
| Glossary | [../glossary.md](../glossary.md) | Terms and abbreviations |

### Control Plane Components

| Component | Path |
|-----------|------|
| Tenant Identity Service (TIS) | [../control-plane/01-tenant-identity-service.md](../control-plane/01-tenant-identity-service.md) |
| Network Factory Service | [../control-plane/02-network-factory-service.md](../control-plane/02-network-factory-service.md) |
| Chaincode Lifecycle Manager (CLM) | [../control-plane/03-chaincode-lifecycle-manager.md](../control-plane/03-chaincode-lifecycle-manager.md) |
| Policy & Governance Engine | [../control-plane/04-policy-governance-engine.md](../control-plane/04-policy-governance-engine.md) |
| Oracle Gateway | [../control-plane/05-oracle-gateway.md](../control-plane/05-oracle-gateway.md) |
| Compliance & Reporting Engine | [../control-plane/06-compliance-reporting-engine.md](../control-plane/06-compliance-reporting-engine.md) |

### Data Plane Components

| Component | Path |
|-----------|------|
| Orderer Cluster (Raft) | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) |
| Peer Cluster | [../data-plane/02-peer-cluster.md](../data-plane/02-peer-cluster.md) |
| Certificate Authority Hierarchy | [../data-plane/03-certificate-authority.md](../data-plane/03-certificate-authority.md) |
| Off-Chain State Mirror | [../data-plane/04-off-chain-state-mirror.md](../data-plane/04-off-chain-state-mirror.md) |
