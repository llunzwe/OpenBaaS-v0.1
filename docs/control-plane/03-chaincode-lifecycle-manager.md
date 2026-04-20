# Chaincode Lifecycle Manager (CLM)

> **Component:** Control Plane — Software Supply Chain Governor  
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
10. [Deployment Record State Machine](#10-deployment-record-state-machine)
11. [Operational Characteristics](#11-operational-characteristics)
12. [API Reference](#12-api-reference)
13. [Security Considerations](#13-security-considerations)
14. [Cross-References](#14-cross-references)

---

## 1. Purpose and Positioning

The CLM is the **Software Supply Chain Governor** for all smart contracts deployed on the platform. It ensures that only audited, deterministic, and approved chaincode executes on tenant channels. It bridges tenant development workflows with the immutable requirements of distributed ledger execution.

**Position in Architecture:** CLM consumes `ChannelActivated` events from the Network Factory and manages the complete chaincode lifecycle from submission through deployment. It is the **only service** authorized to install, approve, and commit chaincode on tenant channels.

---

## 2. Domain Model

### 2.1 Core Concepts

| Concept | Description | Key Properties |
|---------|-------------|----------------|
| **ChaincodePackage** | A versioned unit of deployable logic. | Identified by name, version, cryptographic content hash; contains source code or container image reference |
| **DeploymentRecord** | Tracks the full lifecycle of a chaincode version. | Immutable provenance chain from submission through every approval to final commitment |
| **Approval** | A cryptographically signed statement from an organization. | Both tenant admin and BaaS security officer must approve before commit |
| **SecurityAttestation** | Structured report from static analysis. | Determinism checks, forbidden system calls, vulnerability findings |

### 2.2 Value Objects

| Value Object | Description | Constraints |
|-------------|-------------|-------------|
| `ChaincodeID` | Unique chaincode identifier | Format: `[a-z][a-z0-9_-]{2,64}`; DNS label compatible |
| `PackageChecksum` | SHA-256 of chaincode package | Computed at submission; immutable for life of package |
| `SequenceNumber` | Monotonic version counter | Starts at 1; increments with each definition update |
| `ContainerImageDigest` | Content-addressable image reference | SHA-256 digest from Harbor registry |

### 2.3 Domain Events

| Event | Publisher | Subscribers | Payload |
|-------|-----------|-------------|---------|
| `PackageSubmitted` | CLM | Static Analysis Service | Package hash, chaincode ID, tenant ID |
| `ScanCompleted` | CLM | Tenant Developer, Security Team | Scan report with pass/fail |
| `ApprovalReceived` | CLM | CLM (workflow) | Organization, chaincode definition |
| `ChaincodeCommitted` | CLM | Policy Engine, Compliance Engine | Chaincode definition, block number |
| `EmergencyHalt` | CLM | All services | Chaincode ID, vulnerability description |

---

## 3. Responsibilities

- Accept chaincode packages from tenant developers via secure upload
- Perform static analysis: determinism checks, forbidden system call detection, and resource limit validation
- Manage the Fabric 2.x chaincode lifecycle: **package → install → approve → commit → initialize**
- Enforce the **dual-approval policy**: both tenant admin and BaaS Provider security officer must approve before commit
- Maintain an immutable registry of all chaincode versions, checksums, and deployment audit trails
- Orchestrate zero-downtime chaincode upgrades using blue-green deployment patterns

---

## 4. Input Interfaces

| Input | Source | Description | Validation |
|-------|--------|-------------|------------|
| **Chaincode Package** | Tenant Developer / API | Source code archive (`.tar.gz`) or pre-built container image reference | Max 50MB; supported languages (Go, JavaScript, Java); virus scan |
| **Security Approval** | BaaS Provider Security Team | Signed attestation that chaincode has passed review | Must be from authorized security officer; expires after 7 days |
| **Tenant Approval** | Tenant Admin | Signed approval to deploy specific version on their channel | Must be from tenant admin MSP; matches chaincode ID and version |
| **Rollback Request** | Tenant Admin / Policy Engine | Request to revert to previous chaincode version | Previous version must exist and be in ACTIVE state |

---

## 5. Output Interfaces

| Output | Destination | Description | Format |
|--------|-------------|-------------|--------|
| **Installation Request** | Data Plane (Peer Cluster) | Chaincode package bytes or Harbor registry pull specification | Fabric `lifecycle.InstallChaincode` |
| **Approval Transaction** | Data Plane (Orderer Cluster) | Organization approval for chaincode definition | Fabric `lifecycle.ApproveChaincodeDefinitionForMyOrg` |
| **Commit Transaction** | Data Plane (Orderer Cluster) | Channel-wide chaincode definition commit | Fabric `lifecycle.CommitChaincodeDefinition` |
| **Deployment Record** | Compliance Engine | Version, checksum, approvers, timestamp, block number of commit | Structured JSON + hash-chained row |
| **Rejection Notice** | Tenant Developer | Security scan failures, non-determinism detection, policy violations | Detailed report with remediation guidance |

---

## 6. Controls and Guarantees

### 6.1 Determinism Enforcement
Chaincode must produce **identical read/write sets** given identical inputs across **1,000 fuzzing iterations**. Non-deterministic chaincode is automatically rejected.

**Determinism Check Methodology:**
1. Execute chaincode against a snapshot of world state
2. Record read-write set
3. Re-execute 1,000 times with varying system call interposition
4. Compare all read-write sets bit-for-bit
5. Any divergence = FAIL

### 6.2 Resource Quotas
| Resource | Limit | Enforcement |
|----------|-------|-------------|
| RAM per chaincode container | 512 MB | cgroup memory.limit_in_bytes |
| CPU per chaincode container | 0.5 vCPU | cgroup cpu.cfs_quota_us |
| Package size | 50 MB | Upload validation |
| Container image size | 500 MB | Harbor registry policy |

> **Note on Sandboxing:** In production, chaincode containers execute inside **Kata Containers** (lightweight VMs) or **gVisor** to provide kernel-level isolation. This prevents container escape in multi-tenant environments. The performance penalty (~5–10%) is acceptable for the security boundary gained.

```yaml
# Chaincode execution limits per tenant
chaincode_limits:
  cpu: "500m"
  memory: "512Mi"
  storage: "1Gi"
  execution_timeout: "30s"
```

### 6.3 Forbidden Patterns
The static analyzer rejects chaincode containing:
- `math/rand`, `crypto/rand` usage (non-deterministic)
- `time.Now()`, `time.Sleep()` (wall-clock dependency)
- Network system calls (`socket`, `connect`, `send`)
- File system writes outside `/tmp`
- `os.Exit()`, `panic()` (uncontrolled termination)
- `reflect` package usage (dynamic behavior)

### 6.4 Dual-Approval Policy
Before a chaincode definition can be committed, **both** approvals must be recorded:
- **Tenant Admin Approval** — The tenant's authorized administrator
- **BaaS Security Officer Approval** — The platform's security team

Neither can be bypassed. Both are cryptographically signed and hash-chained.

### 6.5 Supply Chain Security
The CLM enforces software supply chain integrity:
- **SLSA Level 3 compliance** — All chaincode packages and container images must meet SLSA Level 3 requirements
- **Sigstore/Cosign integration** — Container images are signed with Cosign; signatures verified before deployment
- **SBOM generation** — Software Bill of Materials generated for every chaincode package and stored in PostgreSQL
- **Dependency scanning** — OWASP dependency-check and `govulncheck` / `npm audit` run in CI pipeline; critical CVEs block deployment

### 6.6 Emergency Pause
The BaaS Provider can instantaneously halt a specific chaincode across all channels **without tenant consent** if a critical vulnerability is detected:
- Endorsement policy is updated to require an impossible combination of signatures
- All future invocations are blocked at endorsement time
- Existing committed transactions remain on the ledger (immutable)
- Tenant is notified within 1 minute via all configured channels

### 6.7 Immutable Registry
Once a package is submitted, it **cannot be modified**. Any change requires a new version with a new sequence number. This provides a complete provenance chain from source to deployment.

### 6.8 Emergency Rollback
In addition to the emergency pause, the CLM supports **instant rollback** to the previous chaincode version without a full redeployment cycle:
1. Blue-green deployment maintains the previous version in `STANDBY` state
2. Circuit breaker pattern enables rapid reversion if a vulnerability is detected post-commit
3. Rollback completes in < 30 seconds and does not require new approvals

---

## 7. Data Managed

| Dataset | Schema | Retention | Access Pattern |
|---------|--------|-----------|----------------|
| **Chaincode registry** | `clm.packages` | Permanent | Read-heavy; lookup by name+version |
| **Security scan reports** | `clm.scan_reports` | Permanent | Compliance queries; rare reads |
| **Approval ledger** | `clm.approvals` | Permanent (append-only) | Audit queries by chaincode definition |
| **Deployment history** | `clm.deployments` | Permanent (append-only) | Rollback reference; compliance |
| **Container image manifest** | `clm.container_images` | Until image deletion from Harbor | Deployment-time lookup |

---

## 8. Key Processes

### 8.1 Package Submission

```
[Developer] → Upload chaincode package (source archive or image ref)
                    |
                    v
            [CLM] Virus scan (ClamAV)
                    |
                    v
            [CLM] Extract metadata (language, dependencies, entry point)
                    |
                    v
            [CLM] Compute SHA-256 checksum
                    |
                    v
            [CLM] Store in Harbor registry (if container image)
                    |
                    v
            [CLM] Persist package record (hash-chained)
                    |
                    v
            [CLM] Trigger static analysis (async)
                    |
                    v
            [NATS] Publish PackageSubmitted event
```

### 8.2 Static Analysis

```
[CLM] → Submit package to Static Analysis Service (sidecar)
            |
            v
    [Sidecar] Compile chaincode in sandbox
            |
            v
    [Sidecar] Run determinism fuzzing (1,000 iterations)
            |
            v
    [Sidecar] Scan for forbidden patterns
            |
            v
    [Sidecar] Run vulnerability scan (govulncheck, npm audit, etc.)
            |
            v
    [Sidecar] Verify resource limits
            |
            v
    [CLM] Receive scan report
            |
            +-- PASS --> Route to tenant admin for approval
            |
            +-- FAIL --> Send rejection notice to developer with details
```

### 8.3 Governance Approval

```
[Scan Passed]
        |
        v
[CLM] Route to tenant admin
        |
        v
[Tenant Admin] Review scan report, approve/reject
        |
        v
[CLM] Record tenant approval (signed, hash-chained)
        |
        v
[CLM] Route to BaaS Security Officer
        |
        v
[Security Officer] Review scan report, approve/reject
        |
        v
[CLM] Record security approval (signed, hash-chained)
        |
        v
[CLM] Check dual-approval threshold met
        |
        v
    +-- Both approved --> Proceed to lifecycle execution
    |
    +-- Either rejected --> Halt deployment, notify developer
```

### 8.4 Lifecycle Execution

```
[Both Approvals Received]
            |
            v
    [CLM] Install chaincode on all channel peers (via Bridge)
            |
            v
    [CLM] Collect organization-level approvals
            (each org approves the chaincode definition)
            |
            v
    [CLM] Commit definition to the channel (via Bridge)
            |
            v
    [Data Plane] Definition committed to ledger
            |
            v
    [CLM] Initialize chaincode state (if init required)
            |
            v
    [CLM] Verify readiness (query committed definition)
            |
            v
    [CLM] Update deployment record to ACTIVE
            |
            v
    [NATS] Publish ChaincodeCommitted event
```

### 8.5 Emergency Response

```
[Vulnerability Alert] (from security monitoring or external advisory)
            |
            v
    [CLM] Identify affected chaincode versions
            |
            v
    [CLM] Update endorsement policy to impossible condition
            (blocks all future invocations)
            |
            v
    [CLM] Halt across all channels simultaneously
            |
            v
    [CLM] Send emergency notification to all affected tenants
            (SMS, email, webhook within 1 minute)
            |
            v
    [CLM] Create incident record for compliance
            |
            v
    [NATS] Publish EmergencyHalt event
            |
            v
    [Developer] Submit patched version
            |
            v
    [CLM] Fast-track scan and approval for patch
            |
            v
    [CLM] Deploy patched version, restore endorsement policy
```

---

## 9. Hexagonal Architecture

### 9.1 Layer Structure

| Layer | Components | Technology | Visibility |
|-------|-----------|------------|------------|
| **Domain** | `ChaincodePackage` aggregate, `Approval`, `DeploymentRecord`, `SecurityScanReport`, `DeterminismAnalyser` | Pure Go | No external dependencies |
| **Ports** | `PackageRepository`, `DeploymentRepository`, `LifecycleClient`, `StaticAnalysisService`, `RegistryClient`, `AuditLogger` | Go interfaces | Declared in domain |
| **Application** | `SubmitPackageHandler`, `ApproveForOrgHandler`, `CommitDefinitionHandler`, `DualApprovalWorkflow`, `EmergencyIntervention` | Go | Orchestrates domain objects |
| **Adapters** | PostgreSQL repository, Harbor registry adapter, gRPC Bridge client, Static analysis sidecar, gRPC server | PostgreSQL, Harbor, gRPC, Sandboxed processes | Depends on domain |

### 9.2 Port Definitions

```go
// PackageRepository — stores chaincode packages and metadata
type PackageRepository interface {
    Save(ctx context.Context, pkg *ChaincodePackage) error
    FindByChecksum(ctx context.Context, checksum string) (*ChaincodePackage, error)
    FindByID(ctx context.Context, id PackageID) (*ChaincodePackage, error)
}

// DeploymentRepository — tracks deployment lifecycle
type DeploymentRepository interface {
    Save(ctx context.Context, record *DeploymentRecord) error
    FindByID(ctx context.Context, id DeploymentID) (*DeploymentRecord, error)
    FindByChaincode(ctx context.Context, channelID ChannelID, chaincodeID ChaincodeID) ([]*DeploymentRecord, error)
    RecordApproval(ctx context.Context, deploymentID DeploymentID, approval *Approval) error
}

// LifecycleClient — Fabric chaincode lifecycle operations
type LifecycleClient interface {
    InstallChaincode(ctx context.Context, peers []PeerEndpoint, pkg *ChaincodePackage) ([]InstallResult, error)
    ApproveForOrg(ctx context.Context, channelID ChannelID, definition ChaincodeDefinition, org MSPIdentifier) error
    CommitDefinition(ctx context.Context, channelID ChannelID, definition ChaincodeDefinition) error
    QueryInstalled(ctx context.Context, peer PeerEndpoint) ([]InstalledChaincode, error)
}

// StaticAnalysisService — security scanning pipeline
type StaticAnalysisService interface {
    Analyze(ctx context.Context, pkg *ChaincodePackage) (*SecurityScanReport, error)
}

// RegistryClient — container image registry
type RegistryClient interface {
    PushImage(ctx context.Context, image ContainerImage) (*ImageDigest, error)
    PullSpec(ctx context.Context, digest ImageDigest) (ImagePullSpec, error)
}
```

### 9.3 Adapter Implementations

| Adapter | Port | Technology | Notes |
|---------|------|------------|-------|
| `PostgreSQLPackageRepository` | `PackageRepository` | PostgreSQL 16+ | Hash-chained; schema `clm` |
| `PostgreSQLDeploymentRepository` | `DeploymentRepository` | PostgreSQL 16+ | Enforces dual-approval invariant at DB level |
| `HarborRegistryAdapter` | `RegistryClient` | Harbor 2.x | Private registry with vulnerability scanning |
| `StaticAnalysisSidecar` | `StaticAnalysisService` | Sandboxed process | Isolated from CLM main process |
| `BridgeLifecycleClient` | `LifecycleClient` | gRPC via Bridge | Uses `CLMAdmin@BaaSProviderMSP` identity |
| `CLMGRPCServer` | API exposure | gRPC + protobuf | mTLS; tenant and security officer roles |

---

## 10. Deployment Record State Machine

```
                    [Package Upload]
                            |
                            v
                    +---------------+
                    |  SUBMITTED    | ← Package received, checksum computed
                    +---------------+
                            |
                            v
                    +---------------+
                    |   SCANNING    | ← Static analysis in progress
                    +---------------+
                            | Scan result
                    +-------+-------+
                    |               |
                    v               v
            +---------+     +---------+
            |  FAILED |     | PENDING |
            |  (scan) |     | APPROVAL|
            +---------+     +---------+
                                |
                    +-----------+-----------+
                    |                       |
                    v                       v
            +---------+             +---------+
            |APPROVED |             | REJECTED|
            | (tenant)|             | (either)|
            +---------+             +---------+
                    |
                    v
            +---------+
            |APPROVED |
            |(security)|
            +---------+
                    |
                    v
            +---------+
            | INSTALLING  | ← Installing on peers
            +---------+
                    |
                    v
            +---------+
            |  ACTIVE     | ← Committed and ready
            +---------+
                    |
            +-------+-------+
            |               |
            v               v
    +---------+     +---------+
    |  HALTED |     |DEPRECATED|
    | (emerg.)|     |(upgrade) |
    +---------+     +---------+
```

---

## 11. Operational Characteristics

| Characteristic | Value | Rationale |
|---------------|-------|-----------|
| **Immutability** | Chaincode immutable after commit | New versions use incremented sequence numbers |
| **Blocking analysis** | Security scan gates deployment | Fails determinism = automatic rejection |
| **Provenance** | Complete chain from submission to commitment | Forensic reconstruction capability |
| **Availability target** | 99.5% | Not on critical transaction path |
| **Latency SLA (scan)** | P99 < 5 minutes | Determinism fuzzing is compute-intensive |
| **Latency SLA (deploy)** | P99 < 3 minutes | After approvals received |
| **Emergency halt** | < 30 seconds | Endorsement policy update is fast |
| **Language** | Go 1.22+ | Tightly coupled with Fabric protobuf structures |

---

## 12. API Reference

```protobuf
// api/control/clm/v1/service.proto

service ChaincodeLifecycleManager {
    // Package submission
    rpc SubmitPackage(SubmitPackageRequest) returns (SubmitPackageResponse);
    rpc GetPackage(GetPackageRequest) returns (GetPackageResponse);

    // Approval workflow
    rpc SubmitApproval(SubmitApprovalRequest) returns (SubmitApprovalResponse);
    rpc GetDeployment(GetDeploymentRequest) returns (GetDeploymentResponse);

    // Lifecycle execution
    rpc CommitDefinition(CommitDefinitionRequest) returns (CommitDefinitionResponse);

    // Emergency
    rpc EmergencyHalt(EmergencyHaltRequest) returns (EmergencyHaltResponse);
    rpc ResumeChaincode(ResumeChaincodeRequest) returns (ResumeChaincodeResponse);

    // Query
    rpc ListDeployments(ListDeploymentsRequest) returns (ListDeploymentsResponse);
}
```

---

## 13. Security Considerations

### 13.1 Threat Model (STRIDE)

| Threat | Category | Mitigation |
|--------|----------|------------|
| **Malicious chaincode deployment** | Elevation of Privilege | Dual-approval (tenant + security); static analysis; determinism checks |
| **Chaincode tampering** | Tampering | Immutable registry; SHA-256 checksum; content-addressable images |
| **Supply chain compromise** | Tampering | SLSA Level 3; Cosign signing; SBOM generation; dependency scanning |
| **Container escape** | Elevation of Privilege | Kata Containers / gVisor; cgroup limits; non-root execution |
| **Rollback to vulnerable version** | Tampering | Emergency halt endorsement policy; immutable deployment history |

### 13.2 Secrets Management

| Secret | Storage | Rotation Frequency |
|--------|---------|-------------------|
| Harbor registry credentials | Vault | 90 days |
| Chaincode signing keys | Vault + HSM | 90 days |
| Static analysis service token | Kubernetes Secret | 90 days |

### 13.3 Audit Requirements (Regulatory Compliance)

- Every package submission logged: checksum, uploader identity, scan result, timestamp
- Every approval logged: approver identity, chaincode definition, signature
- Every deployment logged: block number, committer identity, definition hash
- Emergency halt events logged with immediate RBZ notification
- All events retained 7 years in `clm.deployments` (hash-chained; attested on System Channel)

## 14. Cross-References

| Document | Path | Relationship |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Parent architecture document |
| Network Factory | [02-network-factory-service.md](02-network-factory-service.md) | Consumes ChannelActivated events |
| Policy Engine | [04-policy-governance-engine.md](04-policy-governance-engine.md) | Receives ChaincodeCommitted for policy binding |
| Compliance Engine | [06-compliance-reporting-engine.md](06-compliance-reporting-engine.md) | Receives deployment records for audit |
| Peer Cluster | [../data-plane/02-peer-cluster.md](../data-plane/02-peer-cluster.md) | Installs chaincode on peers |
| Orderer Cluster | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) | Commits chaincode definitions |
