# Cost Management & Resource Optimization

> **Document Type:** Operational Specification  
> **Audience:** FinOps, SREs, Platform Engineering, Finance  
> **Document Version:** 1.0  
> **Last Updated:** 2026-04-18

---

## Table of Contents

1. [Overview](#1-overview)
2. [Resource Allocation Model](#2-resource-allocation-model)
3. [Tenant Cost Attribution](#3-tenant-cost-attribution)
4. [Showback / Chargeback](#4-showback--chargeback)
5. [Resource Optimization Strategies](#5-resource-optimization-strategies)
6. [Capacity Planning](#6-capacity-planning)
7. [Cross-References](#7-cross-references)

---

## 1. Overview

The Sovereign BaaS Kernel operates as a multi-tenant platform where compute, storage, and network resources are shared but must be fairly attributed. This document defines the cost attribution model, showback/chargeback methodology, and resource optimization strategies.

**Goal:** Provide transparent, auditable cost visibility per tenant while maintaining platform profitability and performance SLAs.

---

## 2. Resource Allocation Model

### 2.1 Per-Tenant Resource Quotas

Each tenant receives dedicated Kubernetes resources within the shared cluster:

```yaml
# Example tenant resource quota
tenant: EcoCashMSP
namespace: tenant-ecocash
quota:
  requests.cpu: "2000m"
  requests.memory: "4Gi"
  limits.cpu: "4000m"
  limits.memory: "8Gi"
  persistentvolumeclaims: "10"
  services.loadbalancers: "2"
```

### 2.2 Namespace Isolation

- Each tenant receives a **dedicated Kubernetes namespace** for chaincode containers
- Network policies prevent cross-tenant pod communication
- Resource quotas enforce CPU/memory limits per tenant

### 2.3 Storage Isolation

| Storage Type | Isolation Model | Justification |
|-------------|-----------------|---------------|
| **Peer ledger** | Separate directory per channel | Fabric native isolation |
| **CouchDB state** | Separate database per channel | `peerid_channelid` naming |
| **PostgreSQL** | Row-level security + schema separation | Compliance queries per tenant |
| **MinIO** | Separate bucket prefix per tenant | Archive segregation |

---

## 3. Tenant Cost Attribution

### 3.1 Cost Dimensions

| Dimension | Metric | Collection Method |
|-----------|--------|-------------------|
| **Compute** | vCPU-seconds, GB-seconds of memory | Kubernetes metrics-server + Prometheus |
| **Storage** | GB provisioned (hot), GB archived (warm/cold) | PostgreSQL size + MinIO bucket metrics |
| **Network** | Egress bytes, ingress bytes | CNI (Calico) flow logs |
| **Transactions** | Count of ordered transactions | Orderer block metrics |
| **Queries** | Count of API queries | API Gateway request metrics |
| **Observability** | Log volume, metric cardinality, trace spans | Loki + Prometheus + Jaeger |

### 3.2 Attribution Rules

```
Tenant Cost = 
    (Compute Usage × Compute Rate) +
    (Storage Hot × Hot Rate) +
    (Storage Warm × Warm Rate) +
    (Storage Cold × Cold Rate) +
    (Network Egress × Egress Rate) +
    (Transactions × Tx Rate) +
    (Queries × Query Rate) +
    (Observability Share × Platform Overhead)
```

### 3.3 Platform Overhead

Shared infrastructure costs are distributed proportionally:
- **Orderer cluster**: Split by transaction count per tenant
- **Bridge**: Split evenly across all active tenants
- **Monitoring/Logging**: Split by resource consumption ratio
- **Backup/DR**: Split by storage consumption ratio

---

## 4. Showback / Chargeback

### 4.1 Monthly Tenant Report

Each tenant receives a monthly cost report:

| Line Item | Usage | Rate | Cost (USD) |
|-----------|-------|------|------------|
| Compute (vCPU-hours) | 720 | $0.05/hr | $36.00 |
| Memory (GB-hours) | 2,880 | $0.02/hr | $57.60 |
| Hot Storage (GB) | 50 | $0.10/GB | $5.00 |
| Warm Storage (GB) | 200 | $0.03/GB | $6.00 |
| Cold Storage (GB) | 500 | $0.01/GB | $5.00 |
| Transactions | 1,000,000 | $0.0001/tx | $100.00 |
| API Queries | 5,000,000 | $0.00001/query | $50.00 |
| Platform Overhead | — | — | $25.00 |
| **Total** | | | **$284.60** |

### 4.2 Billing Tiers

| Tier | Monthly Min | Compute | Storage | Tx Rate | Support |
|------|-------------|---------|---------|---------|---------|
| **Starter** | $500 | Shared | 100 GB | $0.0002 | Business hours |
| **Growth** | $2,500 | Dedicated | 500 GB | $0.0001 | 24/7 |
| **Enterprise** | $10,000 | Dedicated + HA | 2 TB | $0.00005 | Dedicated TAM |

---

## 5. Resource Optimization Strategies

### 5.1 Right-Sizing

- Weekly review of tenant resource utilization vs. quota
- Recommend quota adjustments if utilization < 50% for 30 days
- Auto-scale peer count based on endorsement load

### 5.2 Storage Tiering Automation

```
Hot (0-90 days)     → PostgreSQL primary (auto)
Warm (90 days-1y)   → MinIO (auto, daily job)
Cold (1-3 years)    → MinIO replica (auto, daily job)
Frozen (3-7 years)  → WORM archive (manual approval)
```

### 5.3 Compute Optimization

| Strategy | Implementation | Expected Savings |
|----------|---------------|------------------|
| Spot instances for non-critical workloads | Compliance Engine mirror consumers | 30-50% |
| Horizontal Pod Autoscaler (HPA) | All stateless Control Plane services | 20-30% |
| Cluster autoscaling | Add/remove nodes based on demand | 15-25% |
| Chaincode container reuse | Keep warm containers for hot chaincodes | 10-20% |

### 5.4 Network Optimization

- Compression for inter-site replication (Zstd)
- Connection pooling for Oracle Gateway (max 10,000 concurrent)
- gRPC instead of REST for internal communication (lower overhead)

---

## 6. Capacity Planning

### 6.1 Small Deployment (10 Tenants)

| Component | Replicas | CPU Request | Memory Request | Storage |
|-----------|----------|-------------|----------------|---------|
| TIS | 2 | 500m | 1 GiB | 50 GB |
| Network Factory | 2 | 500m | 1 GiB | 50 GB |
| CLM | 2 | 500m | 1 GiB | 100 GB |
| Policy Engine | 3 | 1000m | 2 GiB | 20 GB |
| Oracle Gateway | 2 | 1000m | 2 GiB | 100 GB |
| Compliance Engine | 2 | 1000m | 4 GiB | 500 GB |
| Bridge | 2 | 500m | 512 MiB | 10 GB |
| Orderers | 5 | 2000m | 4 GiB | 1 TB |
| Peers | 6 | 2000m | 8 GiB | 2 TB |
| PostgreSQL | 2 | 2000m | 8 GiB | 1 TB |

### 6.2 Medium Deployment (100 Tenants)

| Component | Replicas | CPU Request | Memory Request | Storage |
|-----------|----------|-------------|----------------|---------|
| TIS | 3 | 1000m | 2 GiB | 200 GB |
| Network Factory | 3 | 1000m | 2 GiB | 200 GB |
| CLM | 3 | 1000m | 2 GiB | 500 GB |
| Policy Engine | 6 | 2000m | 4 GiB | 100 GB |
| Oracle Gateway | 4 | 2000m | 4 GiB | 500 GB |
| Compliance Engine | 4 | 2000m | 8 GiB | 5 TB |
| Bridge | 3 | 1000m | 1 GiB | 50 GB |
| Orderers | 5 | 4000m | 8 GiB | 5 TB |
| Peers | 20 | 4000m | 16 GiB | 10 TB |
| PostgreSQL | 3 | 4000m | 16 GiB | 5 TB |

### 6.3 Scaling Triggers

| Metric | Threshold | Action |
|--------|-----------|--------|
| Tenant count > 80% of current capacity plan | — | Initiate capacity expansion |
| Peer endorsement latency P99 > 500ms | > 10 min | Add peer replicas |
| PostgreSQL storage > 70% | — | Expand PV or archive data |
| Orderer block cutting latency > 5s | > 5 min | Add orderer nodes or tune batch size |
| API Gateway CPU > 70% | > 5 min | Scale HPA +2 replicas |

---

## 7. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Deployment Boundaries | [05-deployment-boundaries.md](05-deployment-boundaries.md) | Resource limits and container specs |
| Disaster Recovery | [06-disaster-recovery.md](06-disaster-recovery.md) | DR capacity requirements |
| Peer Cluster | [../data-plane/02-peer-cluster.md](../data-plane/02-peer-cluster.md) | Peer scaling and resource quotas |
| API Gateway | [../control-plane/07-api-gateway.md](../control-plane/07-api-gateway.md) | Gateway scaling and rate limiting |
