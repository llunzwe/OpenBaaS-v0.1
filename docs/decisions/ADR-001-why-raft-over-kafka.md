# ADR-001: Why Raft over Kafka for Transaction Ordering

> **Status:** Accepted  
> **Date:** 2024-03-15  
> **Deciders:** Platform Architecture Team, SRE Lead  
> **Affected:** Data Plane — Orderer Cluster

---

## Context

Hyperledger Fabric supports two ordering mechanisms:
1. **Kafka/Zookeeper** (deprecated in Fabric 2.x)
2. **Raft** (etcd/Raft, the recommended approach)

We needed to select the consensus mechanism for the Sovereign BaaS Kernel's orderer cluster.

## Decision

Use **etcd/Raft** (solo consensus type `etcdraft`) for all ordering services.

## Consequences

### Positive
- **No external dependencies** — Raft is embedded in the orderer; no Kafka/Zookeeper cluster to manage
- **Simpler operations** — Single binary, single configuration; reduces operational complexity
- **Faster failover** — Leader election completes in < 2 seconds vs. Kafka controller election which can take 10-30 seconds
- **Crash fault tolerance** — Tolerates minority node failures without human intervention
- **Fabric-native** — Officially supported and recommended by Hyperledger; better long-term support
- **Zimbabwe infrastructure alignment** — Fewer moving parts reduce risk in environments with limited local Kubernetes expertise

### Negative
- **Not Byzantine fault tolerant** — Malicious orderer nodes can disrupt consensus (mitigated by strict identity controls and network policies)
- **Disk-intensive** — Raft WAL requires fast, durable storage (mitigated by NVMe SSDs and WAL archiving)
- **Single leader bottleneck** — All writes go through the leader (mitigated by batching and efficient block cutting)

## Alternatives Considered

| Alternative | Pros | Cons | Verdict |
|-------------|------|------|---------|
| **Kafka/Zookeeper** | Mature ecosystem; higher throughput in some scenarios | External dependency; complex ops; deprecated in Fabric 2.x | Rejected — deprecated and operationally heavy |
| **BFT Smart** | Byzantine fault tolerance | Not integrated with Fabric; research prototype | Rejected — immature for production |
| **PBFT** | Byzantine fault tolerance | O(n²) message complexity; poor scalability | Rejected — too complex for 5-node cluster |

## Notes

- Cluster size fixed at 5 nodes (3 sites) to tolerate 2 simultaneous failures
- Snapshot frequency: every 10,000 blocks (justified by ~10 GB WAL target)
- Heartbeat interval: 1 second; election timeout: 2 seconds
