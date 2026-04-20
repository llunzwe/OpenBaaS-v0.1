# Tenant Identity Service (TIS)

> **Component:** Control Plane — Root of Trust  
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
10. [State Machine](#10-state-machine)
11. [Operational Characteristics](#11-operational-characteristics)
12. [API Reference](#12-api-reference)
13. [Security Considerations](#13-security-considerations)
14. [Cross-References](#14-cross-references)

---

## 1. Purpose and Positioning

TIS is the **Root of Trust** for the entire platform. It is the sole authority responsible for establishing the cryptographic identity of every tenant, administrator, service account, and node in the system. Without TIS, no other module can function, because all authentication and authorization ultimately derives from identities issued by this service.

TIS manages the full lifecycle of digital identity:
- Creating and destroying tenant organizations
- Issuing, binding, and revoking X.509 identities
- Defining Membership Service Provider (MSP) hierarchies
- Enforcing the cryptographic lifecycle of credentials

**Position in Architecture:** TIS is the first service invoked during tenant onboarding and the service consulted before any identity-sensitive operation. All other Control Plane services depend on TIS for identity verification.

---

## 2. Domain Model

The domain layer of TIS revolves around three core aggregates:

### 2.1 Core Aggregates

| Aggregate | Description | Key Invariants |
|-----------|-------------|----------------|
| **Tenant** | A legal or logical entity operating within the BaaS platform. Possesses a unique MSP identifier, a cryptographic certificate hierarchy, and a lifecycle status. The tenant is the boundary of data isolation. | MSP ID globally unique; status follows state machine (PENDING → ACTIVE → SUSPENDED → TERMINATED) |
| **Identity** | A cryptographic principal bound to a tenant. An X.509 certificate pair with embedded attributes that determine what actions it may perform. | ECDSA P-384 minimum; max validity 365 days (clients), 90 days (services) |
| **Credential Lifecycle** | A state machine governing phases from enrollment through active use, renewal, revocation, and archival. | Revocation is permanent and provable; all transitions logged |

### 2.2 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `MSPIdentifier` | Unique tenant identifier in Fabric format | Format: `[A-Z][a-zA-Z0-9]*MSP`; max 64 chars |
| `CertificatePEM` | X.509 certificate in PEM encoding | ECDSA P-384; SHA-256 signature; CN matches enrollment ID |
| `SPIFFEID` | Service identity URI | Format: `spiffe://baas.zw/{namespace}/{service}` |
| `RevocationReason` | Standardized revocation cause | CESSATION_OF_OPERATION, AFFILIATION_CHANGED, SUPERSEDED, KEY_COMPROMISE |

### 2.3 Domain Events

| Event | Publisher | Subscribers | Payload |
|-------|-----------|-------------|---------|
| `TenantCreated` | TIS | Network Factory, Compliance Engine | Tenant ID, MSP ID, root certificate |
| `IdentityEnrolled` | TIS | Policy Engine | Identity record with certificate attributes |
| `IdentityRevoked` | TIS | Policy Engine, Compliance Engine, Data Plane CA | Revocation record with CRL |
| `CertificateRenewed` | TIS | Data Plane CA | New certificate with updated expiry |

---

## 3. Responsibilities

- Generate unique MSP identifiers for each tenant (e.g., `EcoCashMSP`, `ZimTransMSP`)
- Maintain the distinction between human identities (administrators, auditors, clients) and service identities (peers, orderers, oracle adapters)
- Enforce certificate policies: key algorithm constraints (ECDSA P-384 minimum), maximum validity periods, and revocation obligations
- Distribute MSP bundles (cryptographic folder structures) to other Control Plane services upon authenticated request
- Maintain a revocation registry that publishes Certificate Revocation Lists (CRLs) to the Data Plane on-demand

---

## 4. Input Interfaces

| Input | Source | Description | Validation |
|-------|--------|-------------|------------|
| **Tenant Registration Request** | API Gateway / Web Console | Legal entity details, authorized administrator identity, requested tier | Legal entity verification; unique MSP ID check; four-eyes principle |
| **Identity Enrollment Request** | API Gateway / CLM / Network Factory | Tenant ID, enrollment ID (e.g., `admin@tenant`), role designation | Tenant must be ACTIVE; enrollment ID unique within tenant; role must be defined |
| **Revocation Request** | Policy Engine or TIS Admin | Identity to revoke, reason code, regulatory case number | Requester must have REVOKE permission on target tenant; reason code required |
| **CRL Distribution Request** | Data Plane (CA nodes) | Request for latest CRL to update peer trust stores | Authenticated via Bridge; rate-limited |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Tenant Record** | Network Factory, PostgreSQL | MSP ID, root certificate, intermediate certificate, status | Protobuf + hash-chained row |
| **Identity Bundle** | Requesting Service | Encrypted package containing ECert, private key reference, metadata | Encrypted tarball (AES-256-GCM) |
| **MSP Tarball** | Network Factory, CLM | Standard Fabric MSP folder structure | `.tar.gz` (admincerts, cacerts, tlscacerts, keystore, signcerts) |
| **CRL Artifact** | Data Plane CA Hierarchy | Signed revocation list | DER-encoded CRL + PEM distribution |
| **Domain Events** | NATS JetStream | Asynchronous notifications of tenant/identity changes | CloudEvents format |

---

## 6. Controls and Guarantees

### 6.1 Four-Eyes Principle
Tenant creation requires **two distinct BaaS Provider administrators** to sign the operation cryptographically. No single individual can unilaterally create a new tenant.

### 6.2 HSM Binding
Root CA private key exists only within Hardware Security Module boundaries. Intermediate CA keys are sharded using **threshold cryptography** (e.g., 2-of-3 multisig).

### 6.2.1 HSM Integration Considerations
The Vault PKI adapter uses Vault's **PKCS#11 backend** to communicate with the HSM. In non-production environments where HSMs are unavailable, Vault falls back to **Shamir Secret Sharing** for key unsealing. This fallback is **prohibited in production** and blocked by CI policy checks.

### 6.3 Rotation Mandate
| Identity Type | Max Validity | Auto-Renew Trigger | Grace Period |
|--------------|-------------|-------------------|--------------|
| Human (client) | 365 days | 75% of lifetime (day 274) | 30 days |
| Service (peer/orderer) | 90 days | 75% of lifetime (day 68) | 7 days |

### 6.4 Audit Immutability
Every enrollment and revocation is:
1. Written to the PostgreSQL audit log (hash-chained table)
2. Attested on the BaaS System Channel via the `AUDIT` primitive
3. Distributed to all Compliance Engine instances

### 6.5 Certificate Policy Enforcement
| Constraint | Minimum Standard | Enforcement |
|-----------|-----------------|-------------|
| Key algorithm | ECDSA P-384 | Hard reject at enrollment time |
| Signature hash | SHA-256 or SHA-384 | Hard reject at enrollment time |
| Key usage | Digital Signature, Key Encipherment | Enforced in certificate template |
| Subject Alternative Name | SPIFFE URI for services | Required for all service identities |

---

## 7. Data Managed

| Dataset | Schema | Retention | Access Pattern |
|---------|--------|-----------|----------------|
| **Tenant registry** | `tis.tenants` | Permanent | Read-heavy after creation |
| **Identity directory** | `tis.identities` | Permanent | Read-heavy; revocation updates append-only |
| **Active certificate inventory** | `tis.certificates` | Until expiry + 7 years | Frequent lookups by serial number |
| **Revocation ledger** | `tis.revocations` | Permanent (append-only) | Periodic CRL generation reads |
| **HSM key metadata** | `tis.hsm_keys` | Permanent | Read at startup only |
| **Audit log** | `tis.audit_log` | 7 years (append-only) | Compliance queries |

---

## 8. Key Processes

### 8.1 Tenant Onboarding

```
[API Gateway] → Legal entity verification
                    ↓
            [TIS] Generate MSP Identifier (uniqueness check)
                    ↓
            [HSM] Create Intermediate CA key pair (sharded)
                    ↓
            [TIS] Persist tenant aggregate (hash-chained)
                    ↓
            [Bridge] Submit AUDIT transaction to System Channel
                    ↓
            [NATS] Publish TenantCreated event
                    ↓
            [Network Factory] (async) Channel provisioning triggered
```

**Idempotency:** Duplicate requests with the same legal entity identifier return the existing tenant record without creating a new intermediate CA.

### 8.2 Identity Enrollment

```
[Requester] → Enrollment request (tenant_id, enrollment_id, role, CSR)
                    ↓
            [TIS] Validate tenant status (must be ACTIVE)
                    ↓
            [TIS] Validate role is defined for tenant
                    ↓
            [HSM/Vault] Sign certificate with intermediate CA key
                    ↓
            [TIS] Persist identity aggregate (hash-chained)
                    ↓
            [TIS] Generate identity bundle (encrypted)
                    ↓
            [Bridge] Submit AUDIT transaction
                    ↓
            [NATS] Publish IdentityEnrolled event
                    ↓
            [Requester] Return identity bundle
```

### 8.3 Identity Revocation

```
[Admin/Policy Engine] → Revocation request (identity_id, reason, case_number)
                            ↓
                    [TIS] Validate authorization (REVOCER role or Policy Engine)
                            ↓
                    [TIS] Update identity status → REVOKED (append-only row)
                            ↓
                    [HSM/Vault] Generate new CRL entry
                            ↓
                    [TIS] Persist revocation record (hash-chained)
                            ↓
                    [Bridge] Distribute CRL to Data Plane CA nodes
                            ↓
                    [Bridge] Submit AUDIT transaction
                            ↓
                    [NATS] Publish IdentityRevoked event
                            ↓
                    [Policy Engine] Invalidate cached permissions
                            ↓
                    [Compliance Engine] Flag for reporting
```

**Time Constraint:** CRL must be published to all peers within 5 minutes of revocation event.

### 8.4 CRL Publication

| Trigger | Frequency | SLA |
|---------|-----------|-----|
| Periodic | Every 6 hours | N/A |
| Event-driven | Within 5 minutes of revocation | 5 minutes max |
| On-demand | Per request from Data Plane CA | 1 second |

---

## 9. Hexagonal Architecture

### 9.1 Layer Structure

| Layer | Components | Technology | Visibility |
|-------|-----------|------------|------------|
| **Domain** | `Tenant` aggregate, `Identity` aggregate, `CredentialLifecycle` state machine, domain events | Pure Go | No external dependencies |
| **Ports** | `TenantRepository`, `IdentityRepository`, `CryptographicAuthority`, `AuditLogger` | Go interfaces | Declared in domain; implemented by adapters |
| **Application** | `CreateTenantHandler`, `EnrollIdentityHandler`, `RevokeIdentityHandler`, `BundleRetrievalHandler` | Go | Uses domain objects and ports |
| **Adapters** | PostgreSQL repository, Vault PKI adapter, NATS JetStream publisher, gRPC server | PostgreSQL, Vault, NATS, gRPC | Depends on domain |
| **Infrastructure** | Wire configuration, `main.go`, health endpoints, metrics | Go | Wires adapters to ports |

### 9.2 Port Definitions

```go
// TenantRepository — persistence for tenant aggregates
type TenantRepository interface {
    Save(ctx context.Context, tenant *Tenant) error
    FindByID(ctx context.Context, id TenantID) (*Tenant, error)
    FindByMSPID(ctx context.Context, mspID MSPIdentifier) (*Tenant, error)
    ExistsByMSPID(ctx context.Context, mspID MSPIdentifier) (bool, error)
    UpdateStatus(ctx context.Context, id TenantID, status TenantStatus, actor SPIFFEID) error
}

// IdentityRepository — persistence for identity aggregates
type IdentityRepository interface {
    Save(ctx context.Context, identity *Identity) error
    FindByID(ctx context.Context, id IdentityID) (*Identity, error)
    FindBySerialNumber(ctx context.Context, serial string) (*Identity, error)
    FindByEnrollmentID(ctx context.Context, tenantID TenantID, enrollmentID string) (*Identity, error)
    ListByTenant(ctx context.Context, tenantID TenantID, status *IdentityStatus) ([]*Identity, error)
}

// CryptographicAuthority — abstraction over certificate operations
type CryptographicAuthority interface {
    GenerateIntermediateCA(ctx context.Context, mspID MSPIdentifier) (*CertificateHierarchy, error)
    SignCertificate(ctx context.Context, csr CertificateSigningRequest, template CertificateTemplate) (*Certificate, error)
    RevokeCertificate(ctx context.Context, serialNumber string, reason RevocationReason) (*RevocationEntry, error)
    GenerateCRL(ctx context.Context, mspID MSPIdentifier) (*CRL, error)
}

// AuditLogger — immutable audit trail
type AuditLogger interface {
    LogEvent(ctx context.Context, event AuditEvent) error
    QueryEvents(ctx context.Context, filter AuditFilter) ([]AuditEvent, error)
}
```

### 9.3 Adapter Implementations

| Adapter | Port | Technology | Notes |
|---------|------|------------|-------|
| `PostgreSQLTenantRepository` | `TenantRepository` | PostgreSQL 16+ | Hash-chained table; schema `tis` |
| `PostgreSQLIdentityRepository` | `IdentityRepository` | PostgreSQL 16+ | Hash-chained table; indexes on serial, enrollment_id |
| `VaultPKIAdapter` | `CryptographicAuthority` | HashiCorp Vault PKI secrets engine | Root key never leaves HSM |
| `NATSJetStreamPublisher` | Event bus | NATS 2.x with JetStream | At-least-once delivery |
| `TISGRPCServer` | API exposure | gRPC + protobuf | mTLS termination; SPIFFE validation |

---

## 10. State Machine

### 10.1 Tenant Lifecycle

```
                    [Tenant Registration]
                            |
                            v
                    +---------------+
                    |    PENDING    | ← Awaiting legal verification
                    +---------------+
                            | Two administrators sign
                            v
                    +---------------+
                    |    ACTIVE     | ← Normal operating state
                    +---------------+
                            | Violation or non-payment
                            v
                    +---------------+
                    |  SUSPENDED    | ← Transactions blocked
                    +---------------+
                            | Resolution or expiry
                            v
                    +---------------+
                    |  TERMINATED   | ← Final state; data retained
                    +---------------+
```

**Transitions:**
- `PENDING → ACTIVE`: Requires two distinct admin signatures + legal verification complete
- `ACTIVE → SUSPENDED`: Automated (payment failure) or manual (regulatory order)
- `SUSPENDED → ACTIVE`: Manual review + approval from BaaS Provider CISO
- `ACTIVE → TERMINATED`: Manual (tenant request) or automated (90-day suspension)
- `SUSPENDED → TERMINATED`: Automated after 90 days

### 10.2 Identity Lifecycle

```
                    [Enrollment Request]
                            |
                            v
                    +---------------+
                    |   ENROLLING   | ← Background verification
                    +---------------+
                            | Verification passed
                            v
                    +---------------+
                    |    ACTIVE     | ← Certificate valid and usable
                    +---------------+
                            | 75% lifetime reached
                            v
                    +---------------+
                    |   RENEWING    | ← Auto-renewal in progress
                    +---------------+
                            | Renewal complete
                            v
                    +---------------+
                    |    ACTIVE     | ← New certificate issued
                    +---------------+
                            | Revocation requested
                            v
                    +---------------+
                    |   REVOKED     | ← Permanently invalid
                    +---------------+
                            |
                            v
                    +---------------+
                    |   ARCHIVED    | ← Retained for 7 years
                    +---------------+
```

---

## 11. Operational Characteristics

| Characteristic | Value | Rationale |
|---------------|-------|-----------|
| **Write pattern** | Single-writer for certificate issuance | Prevents serial number collisions |
| **Read consistency** | Eventual consistency for read replicas | Enrollment queries may reflect slight delay |
| **Revocation consistency** | Strongly consistent | Revocation must be visible immediately |
| **Availability target** | 99.9% | Not on critical transaction path |
| **Latency SLA (enrollment)** | P99 < 2 seconds | Includes Vault signing operation |
| **Latency SLA (revocation)** | P99 < 500ms | Must be fast for security response |
| **Throughput target** | 100 enrollments/minute | Sufficient for batch onboarding |
| **Language** | Go 1.22+ | Excellent `crypto/x509` support; straightforward concurrency |

---

## 12. API Reference

### 12.1 gRPC Service Definition

```protobuf
// api/control/tis/v1/service.proto

service TenantIdentityService {
    // Tenant lifecycle
    rpc CreateTenant(CreateTenantRequest) returns (CreateTenantResponse);
    rpc GetTenant(GetTenantRequest) returns (GetTenantResponse);
    rpc ListTenants(ListTenantsRequest) returns (ListTenantsResponse);
    rpc UpdateTenantStatus(UpdateTenantStatusRequest) returns (UpdateTenantStatusResponse);

    // Identity lifecycle
    rpc EnrollIdentity(EnrollIdentityRequest) returns (EnrollIdentityResponse);
    rpc GetIdentity(GetIdentityRequest) returns (GetIdentityResponse);
    rpc ListIdentities(ListIdentitiesRequest) returns (ListIdentitiesResponse);
    rpc RevokeIdentity(RevokeIdentityRequest) returns (RevokeIdentityResponse);

    // MSP bundle
    rpc GetMSPTarball(GetMSPTarballRequest) returns (GetMSPTarballResponse);

    // CRL
    rpc GetCRL(GetCRLRequest) returns (GetCRLResponse);
}
```

### 12.2 Request Context

Every request includes a `RequestContext` message:
```protobuf
message RequestContext {
    string correlation_id = 1;  // UUID v7
    string spiffe_id = 2;       // Caller identity
    google.protobuf.Timestamp timestamp = 3;
    string tenant_id = 4;       // Optional tenant scope
}
```

---

## 13. Security Considerations

### 13.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Fake tenant creation** | Spoofing | Four-eyes principle; legal entity verification |
| **Certificate forgery** | Tampering | HSM signing; ECDSA P-384 minimum; SHA-256/384 enforcement |
| **Unauthorized revocation** | Elevation of Privilege | REVOKE role required; Policy Engine authorization |
| **CRL suppression** | Denial of Service | Bridge push + peer pull dual distribution |
| **Key extraction** | Information Disclosure | HSM boundary; threshold cryptography; no key in process memory |

### 13.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Root CA private key | HSM (offline) | Manual ceremony only |
| Intermediate CA keys | HSM (sharded 2-of-3) | Every 5 years or on compromise |
| Enrollment certificates | Vault PKI | 365 days (humans), 90 days (services) |
| CRL signing key | HSM | Same as intermediate CA |

### 13.3 Audit Requirements (Regulatory Compliance)

- Every enrollment logged: serial number, enrollment ID, attributes, actor SPIFFE ID
- Every revocation logged: serial number, reason, case number, actor identity, new CRL hash
- Tenant lifecycle transitions logged with cryptographic signatures of both administrators
- All events retained 7 years in `tis.audit_log` (hash-chained; attested on System Channel)

## 14. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| Hexagonal Architecture | [../development/01-hexagonal-architecture.md](../development/01-hexagonal-architecture.md) | Architecture pattern reference |
| PostgreSQL Immutable Design | [../development/04-postgresql-immutable-design.md](../development/04-postgresql-immutable-design.md) | Hash-chained table implementation |
| Network Factory | [02-network-factory-service.md](02-network-factory-service.md) | Consumes TenantCreated events |
| Policy Engine | [04-policy-governance-engine.md](04-policy-governance-engine.md) | Consumes IdentityRevoked events |
| Compliance Engine | [06-compliance-reporting-engine.md](06-compliance-reporting-engine.md) | Consumes all audit events |
| Orderer Cluster | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) | Receives CRLs via Bridge |
| Certificate Authority | [../data-plane/03-certificate-authority.md](../data-plane/03-certificate-authority.md) | Data Plane CA operates under TIS governance |
