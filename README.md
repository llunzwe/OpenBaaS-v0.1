# Sovereign BaaS Kernel

> Zimbabwe-focused Hyperledger Fabric Blockchain-as-a-Service (BaaS) platform, built for regulatory sovereignty, high availability, and enterprise-grade security.

## Overview

The Sovereign BaaS Kernel provides a complete Control Plane and Data Plane for deploying and managing permissioned blockchain networks based on Hyperledger Fabric. It is designed to meet the specific compliance, operational, and resilience requirements of financial and public-sector institutions in Zimbabwe and similar jurisdictions.

## Architecture

The system is divided into two planes:

- **Control Plane** — Manages tenants, identities, network topology, policies, chaincode lifecycle, compliance reporting, and oracle integrations. Services communicate via gRPC and NATS JetStream.
- **Data Plane** — Hosts the actual Hyperledger Fabric orderers, peers, certificate authorities, and an off-chain state mirror. The Bridge proxy connects the Control Plane to Fabric networks.

```
┌─────────────────────────────────────────────────────────────┐
│                        Control Plane                         │
│  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────────────┐  │
│  │ API GW  │ │   TIS   │ │ Network │ │      CLM        │  │
│  │ (gRPC+  │ │(Tenant  │ │ Factory │ │(Chaincode Mgr)  │  │
│  │  REST)  │ │Identity)│ │         │ │                 │  │
│  └────┬────┘ └────┬────┘ └────┬────┘ └─────────────────┘  │
│       │           │           │                             │
│  ┌────┴───────────┴───────────┴─────────────────────────┐  │
│  │              NATS JetStream (Events)                  │  │
│  └───────────────────────────────────────────────────────┘  │
│  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────────────┐  │
│  │ Policy  │ │ Oracle  │ │Compliance│ │  Audit Portal   │  │
│  │ Engine  │ │ Gateway │ │ Engine   │ │                 │  │
│  └─────────┘ └─────────┘ └─────────┘ └─────────────────┘  │
└──────────────────────────┬──────────────────────────────────┘
                           │ Bridge Proxy (gRPC + mTLS)
┌──────────────────────────┴──────────────────────────────────┐
│                        Data Plane                            │
│  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────────────┐  │
│  │ Orderer │ │  Peer   │ │    CA   │ │ Off-Chain       │  │
│  │ Cluster │ │ Cluster │ │         │ │ State Mirror    │  │
│  └─────────┘ └─────────┘ └─────────┘ └─────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## Quick Start

For local development, see [LOCALDEV.md](LOCALDEV.md).

```bash
# 1. Start infrastructure (PostgreSQL, NATS, Redis, Vault, MinIO)
make dev-up

# 2. Generate protobuf code
make proto-generate

# 3. Run database migrations
make migrate-all-up

# 4. Build all services
make build-all

# 5. Run tests
make test-all
```

## Service Directory

| Service | Language | Purpose |
|---------|----------|---------|
| `services/api-gateway` | Go | Unified gRPC/REST gateway, auth, and webhook management |
| `services/tis` | Go | Tenant Identity Service (MSPs, enrollments, SPIFFE) |
| `services/network-factory` | Go | Fabric network topology provisioning |
| `services/clm` | Go | Chaincode lifecycle management |
| `services/policy-engine` | Rust | Policy evaluation and governance enforcement |
| `services/oracle-gateway` | Go | External system adapters (EcoCash, ZIMRA, NRB, MOHCC, etc.) |
| `services/compliance` | Python | Regulatory reporting and audit trail generation |
| `services/bridge` | Go | Data Plane proxy and Fabric transaction relay |
| `services/audit-portal` | Go | Regulatory audit portal |
| `services/ops-dashboard` | Go | Operational metrics dashboard |

## Technology Stack

- **Consensus & Ledger**: Hyperledger Fabric (Raft ordering)
- **Languages**: Go, Rust, Python
- **Messaging**: NATS JetStream
- **Database**: PostgreSQL (Patroni HA)
- **Secrets**: HashiCorp Vault
- **Observability**: OpenTelemetry, Prometheus
- **Deployment**: Kubernetes, Docker Compose (local dev)
- **API**: gRPC + REST via protobuf

## Security & Compliance

- Tenant-scoped JWT authorization with HMAC validation
- SPIFFE workload identity enforcement
- mTLS between Control Plane and Data Plane
- Webhook payload signing and SSRF protections
- Comprehensive threat model: see `docs/security/threat-model.md`
- ADR-driven security audits (ADR-010, ADR-011)

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for details.
