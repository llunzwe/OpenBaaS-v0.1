# Competitive BaaS Analysis & Practical Improvements for Zimbabwe Sovereign BaaS

> **Document Type:** Strategic Architecture Analysis  
> **Audience:** C-Level Executives, Senior Architects, AI Development Agents, Board Members  
> **Classification:** Internal — Strategic Planning  
> **Version:** 2.0  
> **Last Updated:** 2026-04-19

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Competitive Landscape Analysis](#2-competitive-landscape-analysis)
   - 2.1 [IBM Blockchain Platform](#21-ibm-blockchain-platform)
   - 2.2 [AWS Managed Blockchain](#22-aws-managed-blockchain)
   - 2.3 [Azure Confidential Ledger](#23-azure-confidential-ledger)
   - 2.4 [Oracle Blockchain Platform](#24-oracle-blockchain-platform)
3. [Comparative Capability Matrix](#3-comparative-capability-matrix)
4. [Practical Improvement Opportunities for Zimbabwe](#4-practical-improvement-opportunities-for-zimbabwe)
   - 4.1 [Simplified REST Gateway for Local Developers](#41-simplified-rest-gateway-for-local-developers)
   - 4.2 [Chaincode Templates & Local Developer Toolkit](#42-chaincode-templates--local-developer-toolkit)
   - 4.3 [Immutable Ordering Journal for RBZ Auditability](#43-immutable-ordering-journal-for-rbz-auditability)
   - 4.4 [Bridge Resilience with Active-Active Replicas](#44-bridge-resilience-with-active-active-replicas)
   - 4.5 [Self-Healing Control Plane Automation](#45-self-healing-control-plane-automation)
   - 4.6 [RBZ Real-Time Regulatory Sandbox API](#46-rbz-real-time-regulatory-sandbox-api)
   - 4.7 [Local Systems Integration Adapters](#47-local-systems-integration-adapters)
   - 4.8 [Simplified Monitoring Dashboard for Local Operations](#48-simplified-monitoring-dashboard-for-local-operations)
   - 4.9 [Cost-Effective Storage Tiering for 7-Year Retention](#49-cost-effective-storage-tiering-for-7-year-retention)
   - 4.10 [Certificate Lifecycle Simplification & Offline Resilience](#410-certificate-lifecycle-simplification--offline-resilience)
5. [Implementation Roadmap Recommendations](#5-implementation-roadmap-recommendations)
6. [What We Will NOT Implement](#6-what-we-will-not-implement)
7. [Cross-References](#7-cross-references)

---

## 1. Executive Summary

This document analyzes four leading Blockchain-as-a-Service (BaaS) platforms — **IBM Blockchain Platform**, **AWS Managed Blockchain**, **Azure Confidential Ledger**, and **Oracle Blockchain Platform** — and extracts **practical, relevant improvements** for the Sovereign BaaS Kernel serving Zimbabwe.

**Critical Principle:** This platform serves Zimbabwean agriculture, manufacturing, logistics, healthcare, education, and energy sectors under Reserve Bank of Zimbabwe (RBZ) supervision. It is **not** competing with global cloud giants on feature breadth. Our competitive advantage is **sovereign control, regulatory alignment, local integration, and operational simplicity** — not advanced cryptography, multi-protocol support, or cross-chain bridges.

**Key Finding:** The incumbent platforms are either (a) discontinued (IBM), (b) vendor-locked to foreign clouds incompatible with Zimbabwean data sovereignty (AWS, Azure, Oracle), or (c) operationally complex for local teams. Our focus must remain on **practical reliability, local developer enablement, and RBZ compliance automation**.

---

## 2. Competitive Landscape Analysis

### 2.1 IBM Blockchain Platform

**Architecture:** Kubernetes/OpenShift-based Hyperledger Fabric v2.5.x. Deployable on various clouds or on-premises.

**Relevant Strengths:**
- **Certificate auto-renewal:** Reduces operational toil — relevant for our small local operations team.
- **Developer tooling:** VS Code extension lowers chaincode development barriers.
- **Multicloud portability:** Valid approach, though we remain Zimbabwe-only.

**Critical Weaknesses:**
- **Product discontinued:** IBM Blockchain Platform *Software Edition* was sunset in April 2023. Customers forced to migrate. This validates our sovereign, self-controlled approach — we cannot rely on foreign vendors who may abandon the product.
- **Self-managed burden:** Requires Kubernetes expertise that is scarce and expensive to retain in Zimbabwe.
- **No local integration:** No native USSD, mobile money, or local ERP adapters.

**Lesson for Zimbabwe:**
> Foreign platform lifecycles are unpredictable. Our sovereign stack must be simple enough to operate and maintain with local talent. IBM's certificate automation and developer tooling are benchmarks we should match with simpler tooling.

---

### 2.2 AWS Managed Blockchain

**Architecture:** Fully managed Hyperledger Fabric/Ethereum on AWS. Uses QLDB for immutable ordering journal.

**Relevant Strengths:**
- **Immutable ordering journal (QLDB):** Cryptographically verifiable transaction history is excellent for regulatory audit. This concept is directly applicable to RBZ reporting requirements.
- **Fully managed:** Low operational burden — though this is impossible for us since AWS has no Zimbabwe region and violates data sovereignty.

**Critical Weaknesses:**
- **No Zimbabwe presence:** AWS has no data centers in Zimbabwe. All data would leave the country — **legally prohibited** under RBZ data sovereignty requirements.
- **Vendor lock-in:** Cannot export to on-premises or other clouds. Complete dependency on a foreign entity.
- **Deprecation history:** AWS sunset Ethereum support. Foreign cloud providers cannot be trusted for long-term critical national infrastructure.

**Lesson for Zimbabwe:**
> The **immutable journal concept** from QLDB is worth adapting for our Orderer Cluster to strengthen RBZ auditability. However, foreign managed services are fundamentally incompatible with sovereign financial infrastructure.

---

### 2.3 Azure Confidential Ledger

**Architecture:** Built on Microsoft's Confidential Consortium Framework (CCF) using Intel SGX enclaves and Merkle trees.

**Relevant Strengths:**
- **Merkle tree verification:** Simple cryptographic receipts proving transaction inclusion — useful for regulatory attestation.
- **Tamper evidence:** Any data modification breaks the hash chain — directly supports our existing hash-chained PostgreSQL design.

**Critical Weaknesses:**
- **Not a smart contract platform:** Cannot run Hyperledger Fabric chaincode. It is only an audit log — insufficient for our use cases.
- **No Zimbabwe Azure region:** Data would leave the country.
- **Intel SGX complexity:** Requires specialized hardware, complex attestation, and significant operational expertise not readily available in Zimbabwe.
- **Low throughput:** ~1,800 TPS limit — our Fabric-based Data Plane already exceeds this.

**Lesson for Zimbabwe:**
> The **Merkle tree receipt concept** can strengthen our Compliance Engine's audit reports without requiring SGX hardware. We do not need confidential computing — RBZ requires *transparency*, not secrecy.

---

### 2.4 Oracle Blockchain Platform

**Architecture:** Pre-assembled PaaS on Oracle Cloud Infrastructure (OCI). Hyperledger Fabric with REST proxy and App Builder.

**Relevant Strengths:**
- **REST proxy for synchronous transactions:** This is highly relevant. Zimbabwean developers are familiar with HTTP/REST, not gRPC/Fabric SDKs.
- **Blockchain App Builder:** Low-code chaincode generation from specification files — dramatically lowers barriers for local developers.
- **Rapid time-to-value:** Pre-assembled components reduce deployment time.

**Critical Weaknesses:**
- **OCI-only, no Zimbabwe region:** Complete vendor lock-in to foreign infrastructure.
- **Scaling limitations:** Current versions do not support storage or OCPU scaling post-deployment.
- **API/console incompatibility:** Exported files from console cannot be imported via REST APIs — creates operational friction.
- **No local integrations:** No USSD, EcoCash, or local agricultural ERP connectivity.

**Lesson for Zimbabwe:**
> Oracle's **REST proxy and simplified developer tooling** are exactly what our local developer community needs. We must implement REST-first APIs and chaincode scaffolding, but without Oracle's cloud lock-in or scaling limitations.

---

## 3. Comparative Capability Matrix

| Capability | IBM BP | AWS AMB | Azure ACL | Oracle OBP | **Our Requirement** | **Relevance** |
|-----------|--------|---------|-----------|------------|---------------------|---------------|
| **Base Technology** | Hyperledger Fabric | Hyperledger Fabric | CCF (Custom) | Hyperledger Fabric | Hyperledger Fabric | ✅ Correct choice |
| **Zimbabwe Data Sovereignty** | ⚠️ Self-hosted possible | ❌ AWS-only | ❌ Azure-only | ❌ OCI-only | ✅ **Mandatory** | ✅ Our core advantage |
| **Local Operations Team** | ❌ Requires K8s experts | ❌ AWS-managed only | ❌ Azure-managed only | ❌ OCI-managed only | ✅ **Local talent compatible** | ✅ Must remain simple |
| **Certificate Auto-Renewal** | ✅ Yes | ✅ Yes | ⚠️ Limited | ⚠️ Limited | ✅ Yes | ✅ Parity achieved |
| **REST Developer API** | ⚠️ Partial | ⚠️ Partial | ✅ REST | ✅ REST Proxy | 🔶 **Required** | 🔶 Gap to close |
| **Local Developer Tooling** | ⚠️ VS Code ext. | ❌ No | ❌ No | ✅ App Builder | 🔶 **Required** | 🔶 Gap to close |
| **Immutable Audit Journal** | ❌ No | ✅ QLDB | ⚠️ Merkle tree | ❌ No | 🔶 **RBZ requires this** | 🔶 Gap to close |
| **USSD / Mobile Money Integration** | ❌ No | ❌ No | ❌ No | ❌ No | ✅ **Mandatory for Zimbabwe** | ✅ Must build |
| **RBZ Regulatory Reporting** | ⚠️ Third-party | ⚠️ Third-party | ⚠️ Basic | ⚠️ Basic | ✅ **Built-in** | ✅ Competitive advantage |
| **Multi-Protocol (Ethereum/Corda)** | ❌ No | ⚠️ Partial | ❌ No | ❌ No | ❌ **Not required** | ❌ Out of scope |
| **Confidential Computing (TEE/SGX)** | ❌ No | ❌ No | ✅ Intel SGX | ❌ No | ❌ **Not required** | ❌ RBZ needs transparency |
| **Cross-Chain Bridges** | ❌ No | ❌ No | ❌ No | ❌ No | ❌ **Not required** | ❌ Out of scope |
| **Zero-Knowledge Proofs** | ❌ No | ❌ No | ❌ No | ❌ No | ❌ **Not required** | ❌ Overkill |
| **AI/ML Operations** | ❌ No | ❌ No | ❌ No | ❌ No | ❌ **Not required** | ❌ Overkill |
| **Tokenization / CBDC Engine** | ❌ No | ❌ No | ❌ No | ⚠️ Partial | ❌ **Not required now** | ❌ RBZ will lead CBDC if needed |
| **Edge / IoT Nodes** | ❌ No | ❌ No | ❌ No | ❌ No | ⚠️ **Future consideration** | ⚠️ Not now |

**Legend:** ✅ Required/Advantage  | ⚠️ Partial  | ❌ Not Needed/Out of Scope  | 🔶 Practical Gap to Close

---

## 4. Practical Improvement Opportunities for Zimbabwe

### 4.1 Simplified REST Gateway for Local Developers

**Current State:** API Gateway exposes gRPC/Protobuf interfaces. Tenant developers must understand Hyperledger Fabric SDKs, MSP identities, and endorsement policies — a steep learning curve for Zimbabwe's developer community.

**Competitive Inspiration:** Oracle's REST proxy enables standard HTTP/REST calls without Fabric SDK expertise.

**Practical Improvement:** Add a lightweight **REST Gateway** as a stateless layer in front of the API Gateway:

| Feature | Implementation | Why It Matters |
|---------|---------------|----------------|
| **Auto-generated REST API** | OpenAPI 3.0 spec generated from deployed chaincode metadata | Zimbabwean developers can use familiar Swagger/Postman tools |
| **JSON Request/Response** | HTTP POST/GET with JSON bodies instead of protobuf | No protobuf compilation or gRPC tooling needed |
| **Automatic Endorsement** | Gateway handles peer endorsement behind the scenes | Developers don't need to understand MSP policies |
| **Mobile-friendly** | Standard HTTP works on any device, including USSD gateways and feature phones | Critical for Zimbabwe's mobile-first economy |
| **Webhook Callbacks** | Async transaction completion via tenant-provided HTTP callback | Supports unreliable mobile networks |

**Security Boundary:** The REST Gateway is stateless. It translates HTTP to gRPC internally, passes through the Policy Engine, and forwards to the Bridge. It adds no new trust assumptions.

**What We Will NOT Build:** GraphQL Federation, WebSocket streaming, or complex API aggregation. These add operational burden without solving local problems.

---

### 4.2 Chaincode Templates & Local Developer Toolkit

**Current State:** Developers must write chaincode from scratch in Go/TypeScript/Java with full understanding of Fabric shim APIs.

**Competitive Inspiration:** Oracle Blockchain App Builder generates chaincode from specification files.

**Practical Improvement:** Provide a **Chaincode Starter Kit** with pre-built templates for common Zimbabwean use cases:

```
devtools/
├── templates/
│   ├── agricultural-provenance/     # Coffee/tea/tobacco traceability
│   ├── supply-chain-invoice/        # Purchase orders, delivery notes
│   ├── property-land-registry/      # Title deeds, transfers
│   ├── educational-credentials/     # Certificate issuance/verification
│   ├── healthcare-patient-record/   # Consent-based medical records
│   └── mobile-money-reconciliation/ # Transaction matching, settlement
├── cli/
│   └── baas-devtool                 # Simple CLI: init, test, package, deploy
└── docs/
    └── zimbabwe-developer-guide.md  # Local examples, ZWL currency handling
```

**Template Features:**
- Pre-built access control (tenant-scoped, role-based)
- Pre-built event emission for Compliance Engine mirroring
- Pre-built RBZ reporting hooks
- Unit test scaffolding with mock stub
- Sample `baaskernel` System Chaincode integration

**What We Will NOT Build:** A visual drag-and-drop App Builder. That requires significant frontend investment and maintenance. A well-documented CLI + template library achieves 80% of the benefit at 20% of the cost.

---

### 4.3 Immutable Ordering Journal for RBZ Auditability

**Current State:** The Orderer Cluster uses Raft with file-based WAL. The WAL is durable but not independently cryptographically verifiable by RBZ auditors without platform access.

**Competitive Inspiration:** AWS QLDB provides an immutable, cryptographically verifiable journal of all transactions.

**Practical Improvement:** Enhance the existing Raft WAL with **cryptographic checkpoint receipts**:

1. **Every 100 blocks**, the Orderer Cluster computes a **Merkle root hash** of the block sequence and signs it with the Orderer's identity key.
2. The **signed checkpoint** is stored in PostgreSQL (`orderer.checkpoints` table) and replicated to TelOne.
3. The Compliance Engine includes the latest checkpoint hash in every RBZ report footer.
4. RBZ auditors can verify report integrity by independently hashing the reported blocks and comparing against the signed checkpoint.

**Implementation:** This is a lightweight software-only enhancement. No new databases or hardware. Add a `CheckpointEmitter` sidecar to each orderer that computes Merkle roots using SHA-256 and writes to PostgreSQL via the Bridge.

**What We Will NOT Build:** A full QLDB replacement or separate journal database. That adds operational complexity we cannot support locally.

---

### 4.4 Bridge Resilience with Active-Active Replicas

**Current State:** The Bridge is a single point of administrative access. While transaction processing continues if the Bridge fails, governance operations halt.

**Practical Improvement:** Deploy **3 Bridge replicas** (one per site: Rackzar, TelOne, Third-Site) with simple round-robin load balancing:

- Each Bridge replica maintains independent mTLS connections to Data Plane components.
- If one replica fails, Kubernetes automatically routes traffic to healthy replicas.
- No sharding, no consistent hashing, no complex state transfer. Simple stateless replicas.
- PostgreSQL stores Bridge audit logs; replicas are interchangeable.

**What We Will NOT Build:** Tenant-affinity sharding, streaming multiplexing, or circuit breaker logic inside the Bridge. These are solutions to problems we do not have at Zimbabwe's scale. Simple replicas plus Kubernetes health checks suffice.

---

### 4.5 Self-Healing Control Plane Automation

**Current State:** Self-healing is partial. Manual runbooks exist but require SRE intervention.

**Practical Improvement:** Implement **Kubernetes-native self-healing** using existing tools, not new custom controllers:

| Failure Scenario | Automated Response | Tool |
|-----------------|-------------------|------|
| PostgreSQL primary failure | Automatic replica promotion | Patroni (already PostgreSQL standard) |
| Mirror lag > 5 blocks | Restart mirror consumer pod | Kubernetes liveness probe |
| Certificate expiry < 7 days | Alert + auto-renewal trigger | cert-manager + Vault Agent |
| Bridge pod failure | Kubernetes reschedules to healthy node | kube-scheduler + HPA |
| Peer pod failure | Automatic restart; catch-up from orderer | StatefulSet + readiness probe |
| Policy Engine latency spike | HPA scales replicas | Kubernetes HPA on CPU |

**What We Will NOT Build:** A custom "Platform SRE Controller" with CRDs. That is advanced Kubernetes operator development requiring specialist skills. Standard Kubernetes primitives (HPA, liveness probes, Patroni, cert-manager) solve our problems today.

---

### 4.6 RBZ Real-Time Regulatory Sandbox API

**Current State:** Compliance Engine generates periodic reports (daily/weekly/quarterly). RBZ must poll or wait for scheduled delivery.

**Practical Improvement:** Provide RBZ with a **dedicated read-only streaming endpoint**:

1. **RBZ Auditor Portal:** A simple web dashboard (read-only) showing:
   - Real-time transaction volume by tenant
   - Sanctions screening alerts
   - Certificate expiry timelines
   - Tenant status changes (ACTIVE/SUSPENDED/TERMINATED)

2. **Webhook Subscriptions:** RBZ registers HTTPS endpoints to receive push notifications for:
   - Tenant onboarding events
   - Policy violations (rate limits, sanctions matches)
   - Large-value transactions (threshold configurable by RBZ)

3. **Daily Digest API:** Simple REST endpoint returning pre-computed daily summaries in JSON/CSV format. No complex query languages.

**Security:** RBZ access uses dedicated X.509 certificates issued by TIS with `RBZ-Auditor` role. All access is read-only. All queries are logged and hash-chained.

**What We Will NOT Build:** Compliance-as-Code rule engines, natural language query interfaces, or automated suspension triggers without human review. RBZ requires human oversight, not algorithmic enforcement.

---

### 4.7 Local Systems Integration Adapters

**Current State:** Oracle Gateway supports external data injection but no pre-built adapters for Zimbabwean systems.

**Practical Improvement:** Build **pre-configured Oracle Gateway adapters** for common local integrations:

| System | Adapter | Use Case |
|--------|---------|----------|
| **EcoCash / OneMoney / Telecash** | Mobile Money Adapter | Confirm mobile money payments on-chain for agricultural purchases |
| **ZIMRA (Tax Authority)** | Customs Declaration Adapter | Import/export documentation anchored to blockchain |
| **NRB / Deeds Office** | Property Transfer Adapter | Land title transfer records synced to ledger |
| **MoHCC** | Health Insurance Adapter | Medical aid claims verification |
| **ZIMSEC** | Certificate Verification Adapter | Academic credential issuance and verification |
| **Local ERPs** | Generic CSV/JSON File Adapter | SAP B1, Pastel, QuickBooks transaction import |
| **USSD Gateways** | HTTP USSD Adapter | Feature-phone access to blockchain queries |

**Architecture:** Each adapter is a lightweight Python/Go microservice in the `oracle-gateway/adapters/` namespace. It polls or receives webhooks from the external system, formats data into Oracle Gateway payloads, and injects via the standard Bridge. Adapters are stateless; retry logic uses NATS JetStream.

**What We Will NOT Build:** Generic ETL pipelines, complex message transformation buses, or bidirectional sync engines. Each adapter is purpose-built, simple, and maintained independently.

---

### 4.8 Simplified Monitoring Dashboard for Local Operations

**Current State:** Observability stack uses Prometheus + Grafana + Jaeger + Loki — powerful but complex for a small local SRE team.

**Practical Improvement:** Build a **single-pane operations dashboard** optimized for local operators:

**Dashboard Sections:**
1. **Platform Health:** Green/Yellow/Red status for each service. No complex metrics graphs.
2. **Tenant Overview:** List of active tenants, transaction volumes, certificate expiry dates.
3. **RBZ Alerts:** Pending sanctions matches, large transactions awaiting review, compliance report status.
4. **Site Status:** Rackzar / TelOne / Third-Site connectivity and replication lag.
5. **Action Items:** Explicit list of required human actions (e.g., "Renew EcoCashMSP admin cert by 2026-05-15").

**Technology:** A simple web application (Go or Python) that queries Prometheus and PostgreSQL, rendering a static HTML dashboard. No JavaScript frameworks. Works on low-bandwidth connections.

**What We Will NOT Build:** Distributed tracing UIs, log analytics exploration, or multi-dimensional metric slicing. Local operators need actionable status, not investigative tooling.

---

### 4.9 Cost-Effective Storage Tiering for 7-Year Retention

**Current State:** 7-year retention is mandated. Current plan uses MinIO with compression but lacks explicit cost optimization.

**Practical Improvement:** Implement **practical storage tiering** using locally available infrastructure:

| Age | Tier | Storage | Compression | Access Time |
|-----|------|---------|-------------|-------------|
| 0–90 days | Hot | PostgreSQL primary + peer filesystem | None | Immediate |
| 90 days – 2 years | Warm | MinIO at TelOne (local object storage) | Snappy (Parquet) | Minutes |
| 2–7 years | Cold | Offline tape or WORM disk at Third-Site | Gzip | Hours (manual request) |

**Automation:** A nightly cron job (simple Go binary) moves data older than 90 days from PostgreSQL to Parquet files in MinIO. After 2 years, compliance officers manually approve transfer to cold storage.

**What We Will NOT Build:** Automated glacier-style cloud archival, cross-border replication, or AI-driven data lifecycle management. Zimbabwe has unreliable international bandwidth and strict data sovereignty — local tape/disk cold storage is appropriate.

---

### 4.10 Certificate Lifecycle Simplification & Offline Resilience

**Current State:** Certificate auto-renewal is automated but depends on Control Plane availability and HSM connectivity.

**Practical Improvement:** Ensure certificates can survive **extended offline periods** (common in Zimbabwe due to power/network instability):

1. **Extended Grace Periods:**
   - Human certificates: 60-day grace period after expiry (vs. current 30 days)
   - Service certificates: 14-day grace period (vs. current 7 days)

2. **Offline CRL Caching:**
   - Peers cache CRLs for 48 hours minimum.
   - If Bridge/CA is unreachable, peers continue using cached CRL rather than rejecting all new connections.

3. **Emergency Manual Renewal:**
   - Pre-generated offline renewal CSRs stored in physical safe at each site.
   - If HSM is unreachable for > 24 hours, manual renewal path exists using offline intermediate CA ceremony.

4. **Certificate Dashboard:**
   - Simple page showing all certificates sorted by expiry date.
   - 90-day, 60-day, 30-day warning levels with clear color coding.

**What We Will NOT Build:** Distributed HSM federation (3-of-5 multi-site), threshold BLS signatures, or automated HSM failover across continents. A single HSM with manual offline backup ceremony is appropriate for our scale and team size.

---

## 5. Implementation Roadmap Recommendations

| Phase | Timeline | Practical Improvements | Expected Outcome |
|-------|----------|----------------------|------------------|
| **Phase 2** (Production) | Months 4–6 | 4.1 REST Gateway, 4.2 Developer Toolkit, 4.4 Bridge Replicas, 4.10 Certificate Simplification | Local developers onboard in days; governance ops survive site outages |
| **Phase 3** (Scale) | Months 7–9 | 4.3 Immutable Ordering Journal, 4.5 Self-Healing Automation, 4.8 Operations Dashboard, 4.9 Storage Tiering | RBZ auditability strengthened; local SRE team manages platform independently |
| **Phase 4** (Enterprise) | Months 10–12 | 4.6 RBZ Sandbox API, 4.7 Local System Adapters (EcoCash, ZIMRA, NRB) | Full regulatory integration; Zimbabwean businesses connect existing systems |

**Recommended Immediate Actions (Next 30 Days):**
1. **ADR-006a:** Design REST Gateway OpenAPI contract — map 5 most common chaincode patterns to HTTP endpoints.
2. **ADR-006b:** Create 3 chaincode templates (agricultural provenance, supply chain invoice, mobile money reconciliation).
3. **ADR-006c:** Implement Merkle checkpoint emitter prototype — SHA-256 hash chain every 100 blocks, signed by orderer.

---

## 6. What We Will NOT Implement

The following features were analyzed and explicitly rejected as **inappropriate for Zimbabwe's sovereign BaaS**:

| Rejected Feature | Reason | Risk if Implemented |
|-----------------|--------|---------------------|
| **Multi-Protocol Support (Ethereum, Corda, etc.)** | Adds massive operational complexity. Zimbabwean businesses need one reliable ledger, not five. | Diverts engineering from reliability; requires protocol specialists not available locally |
| **Confidential Computing (Intel SGX / AMD SEV)** | Expensive specialized hardware; complex attestation; scarce local expertise. RBZ requires transparency, not secrecy. | Hardware procurement delays; operational fragility; no regulatory benefit |
| **Cross-Chain Interoperability Hub** | Zimbabwe has no need to bridge to Bitcoin, Ethereum, or foreign chains. CBDC will be RBZ-led if ever required. | Massive attack surface; smart contract bridge risks; no local use case |
| **Zero-Knowledge Proofs** | RBZ auditors need to *see* transaction data, not receive cryptographic proofs of properties. | Prevents regulatory oversight; computationally expensive; zero local demand |
| **AI/ML Operations Engine** | Statistical anomaly detection is unnecessary at our scale. Rule-based policy engine is sufficient and deterministic. | Non-deterministic behavior; model drift; requires data science expertise unavailable locally |
| **Tokenization / Digital Asset Engine** | CBDC is a central bank prerogative. Private tokens create regulatory ambiguity. | RBZ opposition; legal uncertainty; AML/KYC complexity |
| **Carbon-Aware Scheduling** | Zimbabwe's grid is already predominantly hydroelectric. Carbon accounting is not a regulatory priority. | Engineering distraction; no measurable benefit |
| **Edge Blockchain Nodes / IoT Gateways** | Interesting for future agricultural IoT, but adds operational complexity we cannot support today. | Unreliable field hardware; network partition handling; support burden |
| **Distributed Policy Engine (BFT Consensus)** | The existing single-node Rust Policy Engine with hot standby is simpler, faster, and sufficient. | BFT consensus latency; complexity; no threat model justification |
| **GraphQL / WebSocket APIs** | REST is sufficient for Zimbabwe's mobile-first, bandwidth-constrained environment. | Unnecessary complexity; caching challenges; limited local GraphQL expertise |
| **Visual Drag-and-Drop App Builder** | High frontend maintenance burden. CLI + templates achieve similar developer productivity at lower cost. | Frontend team dependency; vendor lock-in to UI framework |

---

## 7. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture; improvements extend this model |
| API Gateway | [../control-plane/07-api-gateway.md](../control-plane/07-api-gateway.md) | Improvement 4.1 extends this component |
| Policy Governance Engine | [../control-plane/04-policy-governance-engine.md](../control-plane/04-policy-governance-engine.md) | Improvement 4.4 modifies Bridge interaction |
| Oracle Gateway | [../control-plane/05-oracle-gateway.md](../control-plane/05-oracle-gateway.md) | Improvement 4.7 extends this component |
| Compliance Reporting Engine | [../control-plane/06-compliance-reporting-engine.md](../control-plane/06-compliance-reporting-engine.md) | Improvements 4.3, 4.6 extend this component |
| Orderer Cluster | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) | Improvement 4.3 modifies this component |
| Off-Chain State Mirror | [../data-plane/04-off-chain-state-mirror.md](../data-plane/04-off-chain-state-mirror.md) | Improvements 4.3, 4.6 leverage this component |
| Inter-Plane Communication | [../development/03-inter-plane-communication.md](../development/03-inter-plane-communication.md) | Improvement 4.4 extends this architecture |
| Disaster Recovery | [../development/06-disaster-recovery.md](../development/06-disaster-recovery.md) | Improvement 4.5 automates procedures from this document |
| Deployment Boundaries | [../development/05-deployment-boundaries.md](../development/05-deployment-boundaries.md) | Improvements 4.4, 4.5, 4.8 affect deployment topology |

---

*End of Document*
