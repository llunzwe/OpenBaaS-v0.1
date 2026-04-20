# Certificate Authority (CA) Hierarchy

> **Component:** Data Plane — Cryptographic Identity Factory  
> **Technology:** Hyperledger Fabric CA  
> **Critical Path:** No (certificate operations are not on the transaction hot path)  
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
9. [Certificate Hierarchy Structure](#9-certificate-hierarchy-structure)
10. [Operational Characteristics](#10-operational-characteristics)
11. [Failure Scenarios](#11-failure-scenarios)
12. [Security Considerations](#12-security-considerations)
13. [Cross-References](#13-cross-references)

---

## 1. Purpose and Positioning

The CA Hierarchy is the **Cryptographic Identity Factory** of the Data Plane. While the Control Plane's TIS manages tenant identity metadata and lifecycle governance, the Data Plane CA nodes actually generate, sign, and revoke the X.509 certificates used for TLS and transaction signing.

**Position in Architecture:** The CA operates under governance from TIS but executes within the Data Plane boundary. Each tenant has a dedicated intermediate CA for complete isolation. The CA is not on the transaction hot path — certificates are issued during onboarding and renewal, not per-transaction.

---

## 2. Core Responsibilities

- Issue enrollment certificates (ECerts) for identities approved by TIS
- Issue transaction certificates (TCerts) for privacy-preserving transaction signing
- Publish Certificate Revocation Lists (CRLs) to peer trust stores
- Renew expiring certificates automatically before grace period expires
- Maintain secure separation between TLS certificates (transport security) and ECerts (identity/transaction signing)

---

## 3. Domain Model

### 3.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **Root CA** | The ultimate trust anchor, kept offline. | Self-signed certificate; private key in HSM; never online |
| **Intermediate CA** | Online signing authority per tenant. | Signed by Root CA; issues end-entity certificates; dedicated per tenant |
| **Enrollment Certificate (ECert)** | Identity certificate for users and nodes. | Contains role attributes; used for transaction signing; maps to MSP identity |
| **TLS Certificate** | Certificate for transport layer security. | Separate from ECert; used for gRPC and HTTPS connections |
| **Certificate Revocation List (CRL)** | Signed list of revoked certificates. | Distributed to peers; used to reject revoked identities |
| **Attribute Certificate** | Contains additional attributes beyond base certificate. | Used for ABAC (Attribute-Based Access Control) |

### 3.2 Certificate Attributes

| Attribute | Description | Used By |
|-----------|-------------|---------|
| `hf.EnrollmentID` | Unique enrollment identifier | All identities |
| `hf.Type` | Identity type (client, peer, orderer, admin, user) | Access control |
| `hf.Affiliation` | Organizational affiliation | RBAC decisions |
| `role` | Custom role designation | ABAC in chaincode |
| `org` | Organization membership | Channel membership |

---

## 4. Input Interfaces

| Input | Source | Description | Validation |
|-------|--------|-------------|------------|
| **Enrollment Request** | TIS (via Control Plane / Bridge) | Approved enrollment with attributes and role | TIS authorization token; attributes must match TIS record |
| **Revocation Directive** | TIS (via Control Plane / Bridge) | Identity to revoke with reason code | TIS signature verification; identity must exist and be active |
| **CRL Request** | Peer Cluster | Request for latest revocation list | Rate-limited; served over HTTP |
| **Re-enrollment Request** | Client (auto-triggered at 75% lifetime) | CSR for certificate renewal | Previous certificate must be valid; identity must be active |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **X.509 Certificate** | Requesting Identity (Client/Peer/Orderer) | Signed certificate with embedded attributes | PEM-encoded X.509 |
| **CRL** | Peer Cluster | Signed list of revoked certificates | DER-encoded CRL; available over HTTP endpoint |
| **Registration Confirmation** | TIS | Confirmation that enrollment succeeded with serial number | gRPC response to TIS |

---

## 6. Controls and Guarantees

### 6.1 Intermediate CA Isolation
Each tenant has a dedicated intermediate CA. Compromise of one tenant's CA does not affect others. Intermediate CAs run as separate organizations within the Fabric CA server.

### 6.2 Attribute Binding
Certificates contain immutable attributes (role, organization, affiliation) signed by the CA. Peers validate these during transaction submission. Attributes cannot be forged without compromising the CA.

### 6.3 HSM Integration
Private key operations (signing certificates, CRLs) occur within HSM boundaries. Keys never exist in process memory. The Fabric CA server uses PKCS#11 to communicate with the HSM.

### 6.4 Expiry Buffer
| Certificate Type | Validity | Auto-Renew Trigger | Grace Period |
|-----------------|----------|-------------------|--------------|
| Root CA | 10+ years | Manual ceremony only | N/A |
| Intermediate CA | 5 years | 6 months before expiry | 30 days |
| ECert (human) | 365 days | 75% of lifetime (day 274) | 30 days |
| ECert (service) | 90 days | 75% of lifetime (day 68) | 7 days |
| TLS certificate | 90-365 days | 75% of lifetime | 7-30 days |

### 6.5 CRL Distribution Model
CRLs are distributed using a **pull model**:
1. CA publishes CRL to internal HTTP endpoint: `https://ca.internal/crl/{msp_id}`
2. Peers poll the endpoint periodically (default: every 15 minutes)
3. Peers cache CRL locally
4. On revocation event, TIS pushes updated CRL via Bridge (within 5 minutes)

> **Bridge Acceleration:** While peers pull CRLs periodically as standard Fabric behavior, the Bridge actively **pushes** CRL updates on revocation events. This accelerates propagation from the default 15-minute poll cycle to < 5 minutes for critical revocations.

---

## 7. Data Managed

| Dataset | Storage | Retention | Access Pattern |
|---------|---------|-----------|----------------|
| **CA server configuration** | File system + PostgreSQL | Permanent | Read at startup |
| **Issued certificate database** | PostgreSQL | Permanent | Lookup by serial number, enrollment ID |
| **Revocation database** | PostgreSQL | Permanent (append-only) | CRL generation queries |
| **HSM session state** | HSM (in-memory) | Session lifetime | Cryptographic operations only |
| **HSM audit logs** | HSM + external SIEM | 7 years | Compliance audits |

---

## 8. Key Processes

### 8.1 Enrollment

```
[Client] → Generate key pair (ECDSA P-384)
                |
                v
        [Client] Create CSR (Certificate Signing Request)
                (includes public key + identity attributes)
                |
                v
        [Client] Submit enrollment request to CA
                (CSR + TIS authorization token + secret)
                |
                v
        [CA] Validate TIS authorization token
                (consult TIS via Bridge or validate signed token)
                |
                v
        [CA] Verify CSR format and key strength
                (ECDSA P-384 minimum; key usage correct)
                |
                v
        [CA/HSM] Sign certificate with intermediate CA key
                (embed attributes from TIS record)
                |
                v
        [CA] Store certificate in database
                (serial number, enrollment ID, attributes, expiry)
                |
                v
        [CA] Return certificate to client
                |
                v
        [CA] Notify TIS of successful enrollment
                (serial number, enrollment ID, expiry date)
```

### 8.2 Revocation

```
[TIS] → Revocation directive (serial number, reason code)
            |
            v
    [CA] Validate directive (TIS signature, authorization)
            |
            v
    [CA/HSM] Update revocation database
            (mark serial as revoked with timestamp and reason)
            |
            v
    [CA/HSM] Generate new CRL
            (includes all revoked certificates)
            |
            v
    [CA] Publish CRL to HTTP endpoint
            |
            v
    [Bridge] Distribute CRL to all channel peers
            |
            v
    [Peers] Update cached CRL
            (reject future transactions from revoked identity)
            |
            v
    [CA] Log revocation event
```

### 8.3 Re-enrollment (Automatic Renewal)

```
[Monitoring] → Detect certificate at 75% of lifetime
                    |
                    v
            [Client] Generate new key pair
                    |
                    v
            [Client] Create new CSR
                    |
                    v
            [Client] Submit re-enrollment with existing certificate
                    (proves identity without TIS involvement)
                    |
                    v
            [CA] Verify existing certificate is valid
                    (not expired, not revoked)
                    |
                    v
            [CA/HSM] Sign new certificate
                    (same attributes; new serial number; new expiry)
                    |
                    v
            [CA] Return new certificate
                    |
                    v
            [Client] Install new certificate; retire old
                    |
                    v
            [TIS] Update certificate inventory
```

### 8.4 CRL Distribution

| Trigger | Action | SLA |
|---------|--------|-----|
| Periodic generation | CA generates new CRL every 6 hours | N/A |
| Event-driven | CA generates within 5 minutes of revocation | 5 minutes max |
| Peer poll | Peers request CRL every 15 minutes | Served from cache |

---

## 9. Certificate Hierarchy Structure

```
                            +------------------+
                            |   Root CA        |
                            | (Offline HSM)    |
                            | 10+ year validity|
                            +------------------+
                                     |
                        +------------+------------+------------+
                        |            |            |            |
                        v            v            v            v
                   +--------+  +--------+  +--------+  +--------+
                   |EcoCash |  |ZimTrans|  |BaaSProv|  |Oracle  |
                   |Interm. |  |Interm. |  |Interm. |  |Interm. |
                   | 5 year |  | 5 year |  | 5 year |  | 5 year |
                   +--------+  +--------+  +--------+  +--------+
                        |            |            |            |
                   +----+----+  +----+----+  +----+----+  +----+----+
                   |         |  |         |  |         |  |         |
                   v         v  v         v  v         v  v         v
               ECerts    TLS  ECerts  TLS  ECerts  TLS  ECerts  TLS
               (users,   (trans- (users, (trans- (users, (trans- (users, (trans-
               peers,   port)  peers,  port) peers,  port) peers,  port)
               orderers)      orderers)      orderers)      orderers)
               90-365d        90-365d        90-365d        90-365d
```

### Certificate Fields

| Level | Subject CN | Key Usage | Extended Key Usage | Validity |
|-------|-----------|-----------|-------------------|----------|
| Root CA | `BaaS Sovereign Root CA` | cRLSign, keyCertSign | — | 10+ years |
| Intermediate | `{TenantName} Intermediate CA` | cRLSign, keyCertSign | — | 5 years |
| ECert | `{enrollment_id}` | Digital Signature | Client Auth, Code Signing | 90-365 days |
| TLS Cert | `{hostname}` | Digital Signature, Key Encipherment | Server Auth, Client Auth | 90-365 days |

---

## 10. Operational Characteristics

| Characteristic | Value | Notes |
|---------------|-------|-------|
| **Hot path** | No | Certificate operations occur during onboarding/renewal, not per-transaction |
| **CRL distribution** | Pull model | Peers poll CA HTTP endpoint for updates |
| **Intermediate CA isolation** | Separate process or org | Per-tenant isolation ensures compromise containment |
| **Root CA** | Offline | Certificate distributed at genesis; never changes |
| **Availability target** | 99.5% | Not on critical transaction path; short outages acceptable |
| **Enrollment latency** | P99 < 3 seconds | Includes HSM signing operation |
| **CRL generation latency** | P99 < 500ms | After revocation event |
| **Language/Runtime** | Go (Fabric CA is written in Go) | Uses PKCS#11 for HSM integration |

---

## 11. Failure Scenarios

| Failure | Impact | Automatic Recovery | Manual Intervention |
|---------|--------|-------------------|---------------------|
| CA node crash | Cannot issue new certificates | Existing certificates remain valid; CRLs cached | Restart CA node; HSM maintains keys |
| HSM failure | Cannot sign certificates or CRLs | Existing certificates valid; cached CRLs used | HSM failover; unseal backup HSM |
| Intermediate CA compromise | Affected tenant only | Revoke intermediate; issue new one from Root | Root CA ceremony to sign new intermediate |
| Root CA compromise | Catastrophic (entire platform) | — | Emergency root rotation; all certificates reissued |
| CRL distribution failure | Peers may have stale revocation list | TIS pushes CRL via Bridge on revocation | Diagnose HTTP endpoint; restore connectivity |
| Database corruption | Cannot issue new certificates | Restore from backup | Restore database; verify consistency |

---

## 12. Security Considerations

### 12.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **CA impersonation** | Spoofing | mTLS; HSM-bound signing keys; intermediate CA isolation |
| **Unauthorized certificate issuance** | Elevation of Privilege | TIS authorization token required; attribute binding |
| **CRL manipulation** | Tampering | HSM-signed CRLs; Bridge push + peer pull distribution |
| **Private key extraction** | Information Disclosure | HSM boundary (PKCS#11); keys never in process memory |
| **Certificate forgery** | Tampering | ECDSA P-384 minimum; SHA-256/384 enforcement; serial number uniqueness |

### 12.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Root CA private key | Offline HSM | Manual ceremony only |
| Intermediate CA keys | HSM (per-tenant isolation) | 5 years or on compromise |
| HSM PINs / credentials | Physical safe + Vault | 90 days |
| CA database encryption keys | Vault Transit | 90 days |

### 12.3 Audit Requirements (Regulatory Compliance)

- Every enrollment logged: serial number, CSR hash, attributes, TIS authorization reference
- Every revocation logged: serial number, reason, timestamp, new CRL hash, distribution confirmation
- Every CRL generation logged: serial numbers included, generation trigger, distribution endpoints
- All events retained 7 years in CA database and `tis.revocations` (hash-chained; attested on System Channel)

## 13. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| TIS | [../control-plane/01-tenant-identity-service.md](../control-plane/01-tenant-identity-service.md) | Governs CA operations; provides enrollment authorization |
| Peer Cluster | [02-peer-cluster.md](02-peer-cluster.md) | Consumes CRLs; validates certificates during transaction submission |
| Orderer Cluster | [01-orderer-cluster.md](01-orderer-cluster.md) | Uses TLS certificates for orderer-to-orderer communication |
| Inter-Plane Communication | [../development/03-inter-plane-communication.md](../development/03-inter-plane-communication.md) | TIS communicates with CA via Bridge |
