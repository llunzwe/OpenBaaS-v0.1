# ADR-003: Why PostgreSQL vs. Cassandra for Control Plane State

> **Status:** Accepted  
> **Date:** 2024-04-10  
> **Deciders:** Platform Architecture Team, Database Engineering  
> **Affected:** Control Plane — All Services; Off-Chain State Mirror

---

## Context

The Control Plane requires a durable, queryable store for:
- Tenant and identity records (with hash-chain integrity)
- Policy rules and decisions
- Chaincode deployment records
- Audit logs

The Off-Chain State Mirror also requires a relational store for analytical queries.

## Decision

Use **PostgreSQL 16+** as the primary database for all Control Plane services and the State Mirror.

## Consequences

### Positive
- **Complex queries** — SQL supports the joins, aggregations, and window functions required for compliance reporting and anomaly detection
- **ACID transactions** — Strong consistency for critical operations (tenant creation, certificate issuance)
- **Hash-chain support** — PL/pgSQL triggers enable append-only, tamper-evident tables
- **Materialized views** — Pre-computed aggregates for reporting (daily summaries, balance snapshots)
- **Rich ecosystem** — pgcrypto, partitioning, logical replication, point-in-time recovery
- **Single operational model** — One database technology to operate vs. multiple specialized stores
- **Compliance alignment** — Auditors understand PostgreSQL; simplifies regulatory reviews

### Negative
- **Write throughput limits** — Single-primary writes may bottleneck at extreme scale (mitigated by partitioning and read replicas)
- **Horizontal scaling complexity** — Sharding requires application-level coordination (mitigated by service-level schema separation)
- **Operational expertise required** — WAL management, vacuum tuning, index maintenance

## Alternatives Considered

| Alternative | Pros | Cons | Verdict |
|-------------|------|------|---------|
| **Cassandra** | Massive write throughput; native partitioning | Weak consistency; no ACID; complex CQL for analytics | Rejected — consistency and query complexity unacceptable |
| **MongoDB** | Flexible schema; good replication | No ACID transactions (historically); less mature for compliance | Rejected — relational integrity required |
| **CockroachDB** | Distributed SQL; horizontal scale | Higher operational complexity; overkill for current scale | Rejected — simpler to scale PostgreSQL vertically |
| **MySQL** | Widely known; good replication | Less mature analytical features; hash-chain triggers less elegant | Rejected — PostgreSQL feature set superior |

## Notes

- Range partitioning used for high-volume tables (e.g., `policy.decisions` by quarter)
- Streaming replication to TelOne for read scaling and DR
- WAL-G used for continuous WAL archiving to MinIO
- Materialized views refreshed concurrently to avoid table locks
