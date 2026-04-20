# Chaos Engineering & Resilience Testing Protocols

> **Document Type:** Operational Specification  
> **Audience:** SREs, Platform Engineers, Security Team  
> **Document Version:** 1.0  
> **Last Updated:** 2026-04-18

---

## Table of Contents

1. [Overview](#1-overview)
2. [Testing Philosophy](#2-testing-philosophy)
3. [Test Categories](#3-test-categories)
4. [Automated Chaos Tests](#4-automated-chaos-tests)
5. [Synthetic Monitoring](#5-synthetic-monitoring)
6. [Failure Injection Tools](#6-failure-injection-tools)
7. [Safety Mechanisms](#7-safety-mechanisms)
8. [Metrics and Observability](#8-metrics-and-observability)
9. [Cross-References](#9-cross-references)

---

## 1. Overview

Chaos Engineering is the practice of intentionally injecting failures into production-like environments to validate resilience assumptions. The Sovereign BaaS Kernel treats chaos engineering as a **first-class operational practice** — not an afterthought.

**Goal:** Prove that the system behaves correctly under failure conditions before real failures occur.

---

## 2. Testing Philosophy

| Principle | Application |
|-----------|-------------|
| **Build resilience in, test it out** | Every component must have defined failure modes and automatic recovery |
| **Start in staging, graduate to production** | New chaos experiments run in staging for 4 weeks before production |
| **Minimize blast radius** | All production tests use canary tenants or synthetic traffic |
| **Automate everything** | Chaos tests run on schedule; manual execution only for new experiments |
| **Measure and improve** | Every test produces metrics; regressions block releases |

---

## 3. Test Categories

### 3.1 Infrastructure Failures

Tests that simulate hardware, network, or datacenter failures.

| Test | Description | Frequency | Blast Radius |
|------|-------------|-----------|--------------|
| **Node failure** | Randomly terminate VM / Kubernetes node | Weekly | Single pod |
| **Network partition** | Isolate one site from others | Monthly | One site |
| **Disk failure** | Fill disk to 100% or corrupt filesystem | Monthly | Single pod |
| **DNS failure** | Blackhole DNS resolution for dependencies | Monthly | Single service |
| **Clock skew** | Advance/retard system clock | Quarterly | Single node |

### 3.2 Application Failures

Tests that simulate software bugs or resource exhaustion.

| Test | Description | Frequency | Blast Radius |
|------|-------------|-----------|--------------|
| **Memory exhaustion** | Gradually increase memory usage | Weekly | Single pod |
| **CPU saturation** | Consume 100% CPU | Weekly | Single pod |
| **Goroutine leak** | Simulate unbounded goroutine growth | Monthly | Single pod |
| **Database connection leak** | Exhaust connection pool | Monthly | Single service |
| **Cache poisoning** | Inject invalid entries into Redis | Monthly | Single tenant cache |

### 3.3 Dependency Failures

Tests that simulate failures of external or internal dependencies.

| Test | Description | Frequency | Blast Radius |
|------|-------------|-----------|--------------|
| **PostgreSQL primary failover** | Force promotion of replica | Monthly | All Control Plane |
| **NATS JetStream outage** | Stop NATS server | Monthly | Cross-service events |
| **Vault unavailability** | Seal Vault temporarily | Monthly | Dynamic credentials |
| **MinIO unreachable** | Block MinIO network access | Monthly | Archive rotation |
| **HSM latency spike** | Inject 5s latency into PKCS#11 | Quarterly | Certificate operations |

### 3.4 Byzantine Failures

Tests that simulate malicious or misbehaving components.

| Test | Description | Frequency | Blast Radius |
|------|-------------|-----------|--------------|
| **Invalid transaction flood** | Submit malformed transactions | Quarterly | Policy Engine |
| **Certificate expiry simulation** | Deploy certificate with 1h TTL | Quarterly | Single service |
| **CRL distribution block** | Block CRL HTTP endpoint | Quarterly | Peer validation |
| **Oracle signature mismatch** | Submit payload with bad signature | Quarterly | Oracle Gateway |

---

## 4. Automated Chaos Tests

### 4.1 Orderer Kill Test

```yaml
# chaos-experiments/orderer-kill.yaml
apiVersion: chaos-mesh.org/v1alpha1
kind: PodChaos
metadata:
  name: orderer-kill-weekly
spec:
  action: pod-kill
  mode: one
  selector:
    namespaces: [data-plane]
    labelSelectors:
      app: orderer
  scheduler:
    cron: "0 2 * * 0"  # Every Sunday at 02:00
  duration: "30s"
```

**Expected Result:**
- Raft leader re-elected within 2 seconds
- Block cutting resumes within 5 seconds
- No transaction loss (RPO = 0)
- Alert fires; auto-resolves

### 4.2 Network Partition Test

```bash
# Simulate Rackzar ↔ TelOne partition
chaosctl network partition \
  --source-labels "site=rackzar" \
  --target-labels "site=telone" \
  --duration 5m \
  --namespace data-plane
```

**Expected Result:**
- TelOne + Third-Site maintain quorum (3/5)
- Rackzar orderers step down
- When partition heals, Rackzar rejoins as followers
- No divergent blocks

### 4.3 PostgreSQL Failover Test

```bash
# Force primary termination
kubectl delete pod postgres-primary-0 -n infrastructure --grace-period=0

# Expected:
# - TelOne replica promoted within 30 seconds
# - Services reconnect via DNS update
# - No data loss (streaming replication)
```

### 4.4 Oracle Latency Spike Test

```bash
# Inject 5s latency into Oracle Gateway egress
chaosctl network latency \
  --target-pod oracle-gateway \
  --latency 5000ms \
  --duration 3m \
  --namespace control-plane
```

**Expected Result:**
- Circuit breaker opens after threshold
- PagerDuty alert fires
- When latency removed, circuit closes automatically

---

## 5. Synthetic Monitoring

Synthetic transactions continuously probe critical paths and measure end-to-end latency.

### 5.1 Synthetic Transaction Generator

Every 60 seconds, inject a test payload into critical paths:

| Probe | Target | SLA | Alert Threshold |
|-------|--------|-----|-----------------|
| **Mobile money simulation** | Oracle Gateway (EcoCash endpoint) | < 2s end-to-end | > 1.5s for 3 consecutive probes |
| **Policy evaluation** | Policy Engine (sanctions check) | < 10ms | > 50ms for 5 consecutive probes |
| **Tenant onboarding** | TIS + Network Factory | < 10 minutes | > 15 minutes |
| **Certificate issuance** | TIS + CA | < 3 seconds | > 5 seconds |
| **Report generation** | Compliance Engine | < 5 minutes | > 10 minutes |
| **Mirror lag** | State Mirror | < 3 blocks | > 5 blocks |

### 5.2 Synthetic EcoCash Probe

```python
# Simplified synthetic probe
async def probe_ecocash_oracle():
    start = time.monotonic()
    response = await oracle_gateway.ingest(
        source_id="synthetic-ecocash",
        payload={"test": True, "amount": 1.00, "currency": "ZWL"},
        signature=sign_with_test_key(payload)
    )
    elapsed = time.monotonic() - start

    # Verify payload appears in Off-Chain Mirror within SLA
    await wait_for_mirror(tx_id=response.tx_id, timeout=2.0)

    if elapsed > 1.5:
        alert("Oracle latency probe exceeded 1.5s", elapsed=elapsed)

    return elapsed
```

---

## 6. Failure Injection Tools

| Tool | Purpose | Environment |
|------|---------|-------------|
| **Chaos Mesh** | Kubernetes-native chaos (pod kill, network partition, IO chaos) | Staging + Production |
| **Litmus** | Chaos workflows and experiment orchestration | Staging |
| **tc (traffic control)** | Network latency, packet loss, bandwidth limits | Production (careful) |
| **stress-ng** | CPU, memory, IO saturation | Staging |
| **Custom synthetic probes** | End-to-end path validation | Production (continuous) |

---

## 7. Safety Mechanisms

### 7.1 Abort Conditions

Any chaos experiment is **immediately aborted** if:
- Production transaction error rate exceeds 1%
- Raft quorum is lost for > 10 seconds
- PostgreSQL primary and replica both unreachable
- HSM becomes unresponsive
- Tenant-facing API latency P99 > 5 seconds

### 7.2 Canary Tenants

Production chaos experiments use **dedicated canary tenants**:
- `CanaryEcoCash` — simulates mobile money flow
- `CanaryZimTrans` — simulates cross-tenant transaction flow
- No real customer traffic routes through canary channels

### 7.3 Blackout Windows

Chaos experiments are **prohibited** during:
- RBZ regulatory reporting windows (month-end, quarter-end)
- Known high-volume events (payday, government disbursement days)
- Maintenance windows (unless explicitly part of maintenance)

---

## 8. Metrics and Observability

### 8.1 Chaos Experiment Metrics

| Metric | Type | Purpose |
|--------|------|---------|
| `chaos_experiments_total` | Counter | Total experiments run |
| `chaos_experiment_duration_seconds` | Histogram | Experiment duration |
| `chaos_recovery_time_seconds` | Histogram | Time to recover from injected failure |
| `chaos_aborts_total` | Counter | Experiments aborted due to safety trigger |
| `synthetic_probe_latency_seconds` | Histogram | End-to-end synthetic probe latency |
| `synthetic_probe_failures_total` | Counter | Synthetic probe failures |

### 8.2 Dashboards

1. **Chaos Engineering Dashboard**: Experiment schedule, results, recovery times
2. **Synthetic Monitoring Dashboard**: Probe latency trends, failure rates, SLA compliance
3. **Resilience Scorecard**: Monthly summary of MTTR, blast radius, test coverage

---

## 9. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Disaster Recovery | [06-disaster-recovery.md](06-disaster-recovery.md) | DR procedures validated by chaos tests |
| Deployment Boundaries | [05-deployment-boundaries.md](05-deployment-boundaries.md) | Infrastructure topology for test planning |
| Orderer Cluster | [../data-plane/01-orderer-cluster.md](../data-plane/01-orderer-cluster.md) | Raft failure scenarios |
| Peer Cluster | [../data-plane/02-peer-cluster.md](../data-plane/02-peer-cluster.md) | Peer failure scenarios |
| Oracle Gateway | [../control-plane/05-oracle-gateway.md](../control-plane/05-oracle-gateway.md) | Oracle latency and circuit breaker tests |
