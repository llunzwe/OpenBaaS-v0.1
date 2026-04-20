# Disaster Recovery & Business Continuity (DR/BCP)

> **Document Type:** Operational Specification  
> **Audience:** SREs, DevOps Engineers, Security Team, CISO  
> **Document Version:** 1.0  
> **Last Updated:** 2026-04-18

---

## Table of Contents

1. [Overview](#1-overview)
2. [RTO/RPO Targets](#2-rtorpo-targets)
3. [Scenario-Based Recovery Procedures](#3-scenario-based-recovery-procedures)
4. [Ledger Archival Strategy](#4-ledger-archival-strategy)
5. [Cross-Region Replication](#5-cross-region-replication)
6. [Chaos Engineering](#6-chaos-engineering)
7. [DR Testing Schedule](#7-dr-testing-schedule)
8. [Runbook Automation](#8-runbook-automation)
9. [Security Considerations](#9-security-considerations)
10. [Cross-References](#10-cross-references)

---

## 1. Overview

The Sovereign BaaS Kernel is designed to survive site-level failures without data loss or prolonged outage. This document defines explicit Recovery Time Objectives (RTO) and Recovery Point Objectives (RPO) for every critical failure scenario, along with step-by-step recovery procedures.

**Key Principle:** The Data Plane (Raft consensus) is self-healing for node-level failures. The Control Plane relies on PostgreSQL replication and automated failover. Human intervention is required only for catastrophic scenarios (complete site loss, HSM failure, root CA compromise).

---

## 2. RTO/RPO Targets

| Scenario | RTO | RPO | Strategy | Critical Path? |
|----------|-----|-----|----------|----------------|
| Single Orderer failure | 2 minutes | 0 | Automatic Raft failover | Yes |
| Complete Rackzar loss | 60 minutes | < 5 minutes | TelOne promotion + Third-Site activation | Yes |
| PostgreSQL primary failure | 5 minutes | 0 | Promote replica; update DNS | No |
| PostgreSQL corruption | 30 minutes | < 1 minute | WAL replay from replica | No |
| HSM catastrophic failure | 4 hours | 0 | Offline Root CA ceremony | No |
| Split-brain (network partition) | Manual | — | Automatic via Raft term increments | Yes |
| Single Peer failure | 10 minutes | 0 | Restart peer; catch-up from orderer | Yes |
| CouchDB crash | 10 minutes | 0 | Restart CouchDB; peer reconnects | Yes |
| Bridge failure | 5 minutes | 0 | Auto-restart; emergency direct access | No |
| Certificate Authority node crash | 15 minutes | 0 | Restart CA; HSM maintains keys | No |
| Mirror consumer crash | 5 minutes | < 3 blocks | Resume from checkpoint | No |
| Oracle Gateway failure | 2 minutes | < 5 seconds | Hot standby takeover | Yes |
| Policy Engine failure | 2 minutes | 0 | Rolling restart; cache warm-up | Yes |
| Compliance Engine failure | 30 minutes | < 5 blocks | Resume mirror from checkpoint | No |

---

## 3. Scenario-Based Recovery Procedures

### 3.1 Complete Rackzar Site Loss

**Trigger:** Rackzar data center becomes unreachable (power, network, or physical disaster).

**Impact:** 2 of 5 orderers offline; all primary Control Plane services offline; PostgreSQL primary offline.

**Recovery Steps:**

```
1. PAGE on-call team immediately (PagerDuty P1)
2. Update DNS to point API Gateway endpoints to TelOne
3. Promote TelOne PostgreSQL replica to primary:
   a. pg_ctl promote on TelOne replica
   b. Update application connection strings (ConfigMap reload)
4. Activate Third-Site orderers:
   a. Verify Third-Site nodes have quorum (3/5 with TelOne)
   b. Trigger leader election if needed
   c. Verify all channels resume block cutting
5. Scale up TelOne peer capacity:
   a. Add additional peer pods to handle read load
   b. Verify endorsement policy satisfaction
6. Activate TelOne Control Plane services:
   a. Start Policy Engine replicas (cache warm-up from PostgreSQL)
   b. Start Oracle Gateway (resume sequence ledgers from DB)
   c. Start TIS, Network Factory, CLM (stateless; immediate)
7. Verify Raft consensus health:
   a. Check leader stability
   b. Verify block cutting resumes across all channels
8. Notify tenants of degraded service:
   a. Status page update
   b. Direct email to tenant admins
9. Begin Rackzar recovery procedures:
   a. Coordinate with Rackzar ops for root cause
   b. Prepare for fail-back once Rackzar is restored
10. Post-incident review within 24 hours
```

**Fail-Back Procedure:**
- Once Rackzar is restored, re-establish PostgreSQL streaming replication
- Rejoin Rackzar orderers to Raft cluster as followers
- Gradually shift read traffic back to Rackzar
- Update DNS to primary endpoints

---

### 3.2 HSM Catastrophic Failure

**Trigger:** HSM becomes unresponsive or is physically destroyed.

**Impact:** Cannot sign new certificates or CRLs; certificate issuance halts.

**Recovery Steps:**

```
1. PAGE security team + CISO immediately
2. Switch to backup HSM (if configured in HA pair)
3. If backup HSM also unavailable:
   a. Initiate offline Root CA ceremony
   b. Retrieve Root CA key shards from secure physical locations
   c. Assemble 2-of-3 threshold to sign new intermediate CA
   d. Generate new intermediate CA certificates
   e. Update Fabric CA configuration
4. Re-issue all intermediate CA certificates
5. Verify existing certificates remain valid (they do not require HSM for validation)
6. Resume certificate issuance
7. Document incident for RBZ audit
```

**RTO Justification:** 4 hours accounts for physical key shard retrieval and multi-party ceremony.

---

### 3.3 Split-Brain (Network Partition)

**Trigger:** Network partition separates Rackzar from TelOne + Third-Site.

**Impact:** Potential for divergent consensus if both sides continue independently.

**Recovery Steps:**

```
1. Raft automatically handles partition:
   a. Majority side (TelOne + Third-Site = 3/5) continues
   b. Minority side (Rackzar = 2/5) steps down; stops cutting blocks
2. Monitor for term increments on majority side
3. When partition heals:
   a. Minority nodes automatically rejoin as followers
   b. Log replication resumes
   c. No manual intervention required in most cases
4. If partition persists > 30 minutes:
   a. Investigate network root cause
   b. Consider manual removal of partitioned nodes (last resort)
```

---

### 3.4 PostgreSQL Corruption

**Trigger:** Database corruption detected via hash chain verification failure or PostgreSQL crash.

**Recovery Steps:**

```
1. Immediately stop writes to corrupted primary
2. Promote clean replica (TelOne) to primary
3. From promoted replica, perform point-in-time recovery:
   a. Identify last clean WAL segment
   b. Replay WAL up to corruption point
4. Run hash chain verification on recovered data
5. Compare latest row hashes against blockchain attestations
6. If mismatch detected:
   a. Investigate for tampering
   b. Re-apply legitimate changes from application logs if needed
7. Re-establish replication topology
```

---

## 4. Ledger Archival Strategy

All ledger data must be retained for **7 years** to satisfy Zimbabwean regulatory requirements.

| Age | Tier | Storage | Compression | Encryption | Retrieval |
|-----|------|---------|-------------|------------|-----------|
| 0–90 days | Hot | Peer file system + PostgreSQL mirror | None | Disk encryption | Immediate |
| 90 days – 1 year | Warm | MinIO (TelOne) | Snappy (Parquet) | At-rest | Seconds |
| 1–3 years | Cold | MinIO (TelOne replica) | Snappy + Gzip | AES-256-GCM | Minutes |
| 3–7 years | Frozen | Write-Once Media (WORM) | Gzip | AES-256-GCM | Hours |

### Frozen Tier (Glacier-Style)

After 3 years:
- Data is moved to write-once media (WORM) in Harare vault
- Cryptographic verification required before retrieval
- Automated legal hold management for ongoing investigations
- Retrieval requires dual authorization (compliance officer + CISO)

---

## 5. Cross-Region Replication

### 5.1 Replication Lag Thresholds

| Replication Type | Acceptable Lag | Alert Threshold | Action |
|-----------------|----------------|-----------------|--------|
| PostgreSQL streaming | < 100ms | > 500ms for > 2 min | Investigate network; alert SRE |
| MinIO object sync | < 5 seconds | > 30 seconds | Check MinIO cluster health |
| NATS JetStream | < 1 second | > 5 seconds | Check NATS cluster health |
| Peer block replication | < 3 blocks | > 5 blocks for > 2 min | Investigate peer/orderer connectivity |

### 5.2 Replication Topology

```
Rackzar (Primary)
    ├── PostgreSQL primary
    ├── MinIO primary
    ├── NATS leader
    └── Peers + Orderers (2)

TelOne (Secondary)
    ├── PostgreSQL replica (streaming)
    ├── MinIO replica (async)
    ├── NATS follower
    └── Peers + Orderer (1)

Third-Site (Tie-Breaker / DR)
    ├── PostgreSQL DR replica (async)
    ├── MinIO cold storage
    ├── NATS observer
    └── Orderers (2) — Raft quorum only
```

---

## 6. Chaos Engineering

Periodic failure injection tests validate resilience assumptions.

| Test | Frequency | Scope | Expected Result |
|------|-----------|-------|-----------------|
| **Orderer kill** | Weekly | Random orderer pod deletion | Raft re-elects leader; consensus continues |
| **Peer kill** | Weekly | Random peer pod deletion | Gossip redistributes; client retries succeed |
| **Network partition** | Monthly | Simulate Rackzar ↔ TelOne partition | Minority steps down; majority continues |
| **PostgreSQL failover** | Monthly | Force primary promotion | Replica promoted; services reconnect |
| **Bridge failure** | Monthly | Bridge pod deletion | Control Plane governance halts; Data Plane continues |
| **Oracle latency spike** | Monthly | Inject 5s latency to Oracle Gateway | Circuit breaker opens; alerts fire |
| **Certificate expiry** | Quarterly | Deploy test cert with 1h validity | Auto-renewal triggers; alert clears |
| **Full site failover** | Quarterly | Complete Rackzar traffic shift | TelOne handles all traffic; RTO < 60 min |

**Chaos Engineering Tools:**
- Kubernetes: `chaos-mesh` or `litmus` for pod/network chaos
- Network: `tc` (traffic control) for latency/packet loss injection
- Application: Custom synthetic transaction generators

---

## 7. DR Testing Schedule

| Test Type | Frequency | Participants | Documentation |
|-----------|-----------|--------------|---------------|
| Tabletop exercise | Monthly | SRE, CISO, Compliance Officer | Scenario walkthrough; no live systems |
| Component failover test | Weekly | SRE | Automated chaos tests |
| Full site failover drill | Quarterly | SRE, Platform Engineering, Security | Live traffic shift to TelOne |
| HSM ceremony rehearsal | Annually | CISO, Security Team, HSM vendor | Offline key shard assembly practice |
| RBZ compliance drill | Annually | Compliance, SRE, RBZ liaison | Regulatory report generation under DR conditions |

---

## 8. Runbook Automation

### 8.1 Auto-Scaling

| Trigger | Action | Service |
|---------|--------|---------|
| NATS queue depth > 10,000 messages | Scale HPA +2 replicas | Policy Engine, Oracle Gateway |
| CPU > 70% for > 5 minutes | Scale HPA +1 replica | All stateless services |
| Memory > 80% for > 5 minutes | Scale HPA +1 replica | Compliance Engine, Mirror |
| Custom metric: endorsement latency > 500ms | Add peer pods | Peer Cluster |

### 8.2 Self-Healing

| Condition | Automated Action |
|-----------|-----------------|
| Gossip partition detected | Automatic peer restart; reconnect to orderer |
| Mirror lag > 5 blocks for > 2 min | Restart mirror consumer pod; resume from checkpoint |
| Certificate expiry < 30 days | Trigger auto-renewal workflow; notify if failure |
| CRL distribution failure > 15 min | Retry Bridge CRL push; escalate if persistent |
| Oracle source verification failure 3x | Suspend source; open PagerDuty incident |

---

## 9. Security Considerations

### 9.1 DR Access Controls

- Emergency direct access to Data Plane requires **offline credentials** stored in physical safe
- Break-glass procedures require **CISO + SRE lead** dual authorization
- All emergency access is **time-boxed** (max 4 hours) and **fully audited**

### 9.2 Data Sovereignty During DR

- Even during complete Rackzar loss, **no data leaves Zimbabwe**
- TelOne and Third-Site are both within Zimbabwe
- Cross-border replication is **physically impossible** (hardware-level egress filtering)

### 9.3 Audit Requirements

All DR events are logged:
- Failover triggers, manual interventions, recovery completion
- Hash-chained in `dr.audit_log` schema
- Attested on BaaS System Channel within 1 hour of event resolution
- Retention: 7 years

---

## 10. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Two-Plane Model | [../architecture/01-two-plane-model.md](../architecture/01-two-plane-model.md) | Architecture foundation |
| Deployment Boundaries | [05-deployment-boundaries.md](05-deployment-boundaries.md) | Infrastructure topology and network policies |
| Orderer Cluster | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) | Raft consensus failure scenarios |
| Peer Cluster | [../data-plane/02-peer-cluster.md](../data-plane/02-peer-cluster.md) | Peer failure and recovery |
| Certificate Authority | [../data-plane/03-certificate-authority.md](../data-plane/03-certificate-authority.md) | CA and HSM failure procedures |
| Chaos Engineering | [08-chaos-engineering.md](08-chaos-engineering.md) | Detailed chaos test protocols |
