# ADR-004: Why Kubernetes Is Not Used for Data Plane Components

> **Status:** Accepted  
> **Date:** 2024-04-12  
> **Deciders:** Platform Architecture Team, SRE Lead, Fabric SMEs  
> **Affected:** Data Plane — Orderer Cluster, Peer Cluster, Certificate Authority

---

## Context

The Control Plane services run in Kubernetes (stateless, horizontally scalable). We considered whether Data Plane components (Fabric orderers, peers, CAs) should also run in Kubernetes.

## Decision

Data Plane components run on **dedicated VMs / bare metal** with Docker Compose or systemd, **not** in Kubernetes.

## Consequences

### Positive
- **Fabric stability** — Fabric orderers and peers are designed for long-running processes with stable hostnames and persistent local storage; Kubernetes pod mobility conflicts with this model
- **Ledger persistence** — Blockchain ledger files require stable, high-performance local storage; Kubernetes ephemeral volumes are unsuitable
- **Consensus safety** — Raft node identities are bound to stable endpoints; pod rescheduling changes identities and disrupts quorum
- **Operational simplicity** — Data Plane ops engineers use Fabric-native tooling (cryptogen, configtxgen, peer CLI)
- **Performance** — No Kubernetes networking overhead for gossip protocol and Deliver streams

### Negative
- **Operational divergence** — Two deployment models (K8s for CP, VMs for DP) require distinct expertise
- **Slower scaling** — Adding peers requires VM provisioning vs. `kubectl scale`
- **Monitoring complexity** — Two observability stacks (Prometheus for K8s, node_exporter for VMs)

## Kubernetes Anti-Patterns for Fabric

| Fabric Requirement | Kubernetes Behavior | Conflict |
|-------------------|---------------------|----------|
| Stable node identity (TLS certs bound to hostname) | Pod rescheduling changes hostname | Certificate mismatch |
| Persistent local ledger storage | Pods are ephemeral | Data loss on eviction |
| Gossip protocol with long-lived TCP connections | Service mesh sidecars intercept and timeout | Gossip partition |
| Raft WAL on fast local disk | Network-attached storage latency | Consensus slowdown |

## Deployment Model

| Plane | Orchestration | Rationale |
|-------|--------------|-----------|
| **Control Plane** | Kubernetes | Stateless services; auto-scaling; rolling updates |
| **Data Plane** | VMs + Docker/systemd | Stateful; stable identities; Fabric-native ops |
| **Bridge** | Kubernetes (special namespace) | Connects both planes; single pod with dual network access |

## Notes

- VMs provisioned via Terraform (declarative infrastructure)
- Configuration managed via Ansible (idempotent playbooks)
- Monitoring unified via Prometheus node_exporter + Fabric metrics endpoints
- Backup via VM snapshots + ledger file rsync to MinIO
