# Sovereign BaaS Kernel — Glossary of Terms

> **Document Type:** Reference  
> **Audience:** All team members, new developers, regulators, auditors  
> **Version:** 1.0  
> **Last Updated:** 2026-04-18

---

## A

| Term | Definition |
|------|------------|
| **ABAC** | Attribute-Based Access Control — authorization based on attributes (role, organization, affiliation) embedded in X.509 certificates. |
| **ADR** | Architecture Decision Record — a document capturing significant architectural decisions, their context, and consequences. |
| **API Gateway** | The tenant-facing entry point that handles authentication, rate limiting, request validation, and routes traffic to the Policy Engine and Data Plane. |
| **Attestation** | A cryptographic proof linking a report or database state to a specific point in the blockchain via an `AUDIT` transaction. |

## B

| Term | Definition |
|------|------------|
| **BaaS** | Blockchain-as-a-Service — a managed platform allowing tenants to deploy and operate blockchain networks without managing infrastructure. |
| **BaaS System Channel** | A dedicated Hyperledger Fabric channel governed solely by the BaaS Provider MSP, used for cross-tenant attestations and platform-level governance. |
| **Batch Timeout** | The maximum time an orderer waits before cutting a block, regardless of transaction count. |
| **Bloom Filter** | A space-efficient probabilistic data structure used by the Policy Engine for fast negative checks against sanctions lists. |
| **Bridge** | The gRPC/mTLS Inter-Plane Bridge — the single authorized communication path between Control Plane and Data Plane. |

## C

| Term | Definition |
|------|------------|
| **CA** | Certificate Authority — issues and revokes X.509 certificates for identities in the Data Plane. |
| **Chaincode** | Smart contract logic deployed on Hyperledger Fabric channels; executed by peers during endorsement. |
| **Channel** | An isolated blockchain ledger with its own membership, policies, and chaincode; the primary isolation boundary in Fabric. |
| **CLM** | Chaincode Lifecycle Manager — the Control Plane service governing chaincode packaging, scanning, approval, and deployment. |
| **CloudEvents** | A specification for describing event data in a common way; used by the platform's NATS event bus. |
| **Commitment** | The process of validating and applying ordered transactions to the world state database. |
| **Control Plane** | The governance layer that manages identities, policies, topology, and compliance — does not process transactions directly. |
| **CouchDB** | The world state database used by Fabric peers for rich queries and JSON document storage. |
| **CRL** | Certificate Revocation List — a signed list of revoked certificates distributed to peers for trust validation. |

## D

| Term | Definition |
|------|------------|
| **Data Plane** | The execution layer containing Hyperledger Fabric components (orderers, peers, CAs) that order, validate, and commit transactions. |
| **Deliver Service** | Fabric peer service that streams committed blocks to listeners (Compliance Engine, Mirror). |
| **Determinism** | The property that chaincode produces identical read/write sets given identical inputs — required for consensus. |
| **DR** | Disaster Recovery — procedures and infrastructure for recovering from catastrophic failures. |

## E

| Term | Definition |
|------|------------|
| **ECert** | Enrollment Certificate — an X.509 identity certificate issued by the CA for transaction signing. |
| **Endorsement** | The simulation of chaincode execution by a peer, producing a signed read-write set. |
| **Endorsement Policy** | A rule defining which organizations must endorse a transaction for it to be considered valid. |

## F

| Term | Definition |
|------|------------|
| **Fabric** | Hyperledger Fabric — the enterprise permissioned blockchain framework used as the Data Plane. |
| **Four-Eyes Principle** | A security control requiring two distinct authorized individuals to approve sensitive operations (e.g., tenant creation). |

## G

| Term | Definition |
|------|------------|
| **Genesis Block** | The first block of a channel containing initial configuration; immutable after creation. |
| **Gossip Protocol** | Fabric's peer-to-peer protocol for block forwarding, membership discovery, and private data distribution. |

## H

| Term | Definition |
|------|------------|
| **HPA** | Horizontal Pod Autoscaler — Kubernetes mechanism for automatically scaling pod replicas based on metrics. |
| **HSM** | Hardware Security Module — a physical device that safeguards and manages digital keys, performing encryption and decryption. |
| **Hexagonal Architecture** | Also known as Ports and Adapters — an architectural pattern that isolates domain logic from infrastructure concerns. |
| **Hot Path** | A code path that is on the critical transaction flow and must sustain high throughput with low latency. |

## I

| Term | Definition |
|------|------------|
| **Idempotency Key** | A unique identifier derived from operation parameters to prevent duplicate execution. |
| **Inter-Plane Bridge** | See **Bridge**. |
| **IoC** | Inversion of Control — the architectural principle behind dependency injection in the hexagonal pattern. |

## J

| Term | Definition |
|------|------------|
| **JWT** | JSON Web Token — a compact, URL-safe means of representing claims used for authentication at the API Gateway. |

## K

| Term | Definition |
|------|------------|
| **Kata Containers** | Lightweight VMs used for chaincode isolation, providing stronger security boundaries than standard containers. |

## L

| Term | Definition |
|------|------------|
| **Ledger** | The append-only blockchain file maintained by peers and orderers containing all committed transactions. |

## M

| Term | Definition |
|------|------------|
| **Materialized View** | A pre-computed database query result refreshed periodically for fast reporting. |
| **MinIO** | High-performance object storage used for warm/cold data archiving. |
| **Mirror** | See **State Mirror**. |
| **MSP** | Membership Service Provider — defines the rules and identities governing a Fabric organization. |
| **MVCC** | Multi-Version Concurrency Control — Fabric's mechanism for detecting read-write conflicts at commitment time. |

## N

| Term | Definition |
|------|------------|
| **NATS** | High-performance messaging system used for asynchronous event distribution between Control Plane services. |

## O

| Term | Definition |
|------|------------|
| **Off-Chain State Mirror** | See **State Mirror**. |
| **Oracle Gateway** | The Control Plane service that bridges external non-deterministic data into the deterministic blockchain. |
| **Orderer** | A Fabric node responsible for ordering transactions into blocks using Raft consensus. |

## P

| Term | Definition |
|------|------------|
| **Peer** | A Fabric node that endorses transactions, maintains the ledger, and commits blocks. |
| **Policy Engine** | The Control Plane admission controller that evaluates every transaction against declarative rules before Data Plane submission. |
| **PostgreSQL** | The primary relational database for Control Plane state, audit logs, and the Off-Chain State Mirror. |
| **Private Data Collection** | A side database for confidential transactions visible only to authorized channel members. |
| **Protobuf** | Protocol Buffers — Google's language-neutral serialization format used for all service contracts. |

## Q

| Term | Definition |
|------|------------|
| **Quorum** | The majority of Raft nodes required to commit a log entry. For 5 nodes, quorum = 3. |

## R

| Term | Definition |
|------|------------|
| **Raft** | A consensus algorithm used by Fabric orderers to establish total order across distributed nodes. |
| **RBAC** | Role-Based Access Control — authorization based on predefined roles. |
| **RBZ** | Reserve Bank of Zimbabwe — the primary regulatory body for the platform. |
| **Read-Write Set** | The set of keys read and written during chaincode simulation; used for MVCC validation. |
| **Rego** | The policy language used by the Policy Engine (via Regorus) for declarative rule definition. |
| **RTO** | Recovery Time Objective — the maximum acceptable time to restore service after a failure. |
| **RPO** | Recovery Point Objective — the maximum acceptable data loss measured in time. |

## S

| Term | Definition |
|------|------------|
| **Sanctions Screening** | Real-time checking of transaction counterparties against regulatory watchlists (RBZ, OFAC, UN). |
| **SLSA** | Supply Chain Levels for Software Artifacts — a framework for securing software supply chains. |
| **SPIFFE** | Secure Production Identity Framework for Everyone — standard for service identity used in the Control Plane. |
| **SPIRE** | The SPIFFE Runtime Environment — issues and validates SPIFFE identities. |
| **State Mirror** | The Off-Chain relational representation of blockchain state maintained for analytical queries and reporting. |

## T

| Term | Definition |
|------|------------|
| **TCert** | Transaction Certificate — a privacy-preserving certificate used for anonymous transaction signing. |
| **TIS** | Tenant Identity Service — the Root of Trust for all platform identities. |
| **TLS** | Transport Layer Security — cryptographic protocol for secure communication. |
| **Two-Plane Model** | The architectural separation of governance (Control Plane) from execution (Data Plane). |

## U

| Term | Definition |
|------|------------|
| **USSD** | Unstructured Supplementary Service Data — a protocol used for low-connectivity mobile interactions; supported as a fallback. |

## V

| Term | Definition |
|------|------------|
| **Vault** | HashiCorp Vault — secrets management and PKI engine used for certificate lifecycle and key storage. |

## W

| Term | Definition |
|------|------------|
| **WAF** | Web Application Firewall — edge security layer protecting against OWASP Top 10 threats. |
| **WAL** | Write-Ahead Log — PostgreSQL and Raft mechanism ensuring durability before commit. |
| **WORM** | Write-Once Read-Many — immutable storage media used for long-term regulatory archives. |
| **World State** | The current value of all keys in a channel; stored in CouchDB. |

## X

| Term | Definition |
|------|------------|
| **X.509** | The standard format for public key certificates used throughout the platform for identity and TLS. |

---

## Abbreviations Quick Reference

| Abbreviation | Full Form |
|-------------|-----------|
| ABAC | Attribute-Based Access Control |
| ADR | Architecture Decision Record |
| BaaS | Blockchain-as-a-Service |
| CA | Certificate Authority |
| CLM | Chaincode Lifecycle Manager |
| CRL | Certificate Revocation List |
| DR | Disaster Recovery |
| ECert | Enrollment Certificate |
| HPA | Horizontal Pod Autoscaler |
| HSM | Hardware Security Module |
| IoC | Inversion of Control |
| JWT | JSON Web Token |
| MSP | Membership Service Provider |
| MVCC | Multi-Version Concurrency Control |
| RBAC | Role-Based Access Control |
| RBZ | Reserve Bank of Zimbabwe |
| Rego | Policy language (OASIS standard) |
| RTO | Recovery Time Objective |
| RPO | Recovery Point Objective |
| SLSA | Supply Chain Levels for Software Artifacts |
| SPIFFE | Secure Production Identity Framework for Everyone |
| SPIRE | SPIFFE Runtime Environment |
| TCert | Transaction Certificate |
| TIS | Tenant Identity Service |
| TLS | Transport Layer Security |
| USSD | Unstructured Supplementary Service Data |
| WAF | Web Application Firewall |
| WAL | Write-Ahead Log |
| WORM | Write-Once Read-Many |
