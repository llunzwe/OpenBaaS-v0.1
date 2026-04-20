# Deployment and Operational Boundaries

> **Document Type:** Operational Specification  
> **Audience:** AI Development Agents, DevOps Engineers, SREs  
> **Document Version:** 2.0

---

## Table of Contents

1. [Infrastructure Topology](#1-infrastructure-topology)
2. [Container Packaging](#2-container-packaging)
3. [Configuration Management](#3-configuration-management)
4. [Observability Stack](#4-observability-stack)
5. [Health Checks](#5-health-checks)
6. [Deployment Rollout](#6-deployment-rollout)
7. [Backup and Recovery](#7-backup-and-recovery)
8. [Security Hardening](#8-security-hardening)
9. [Operational Runbooks](#9-operational-runbooks)
10. [Cross-References](#10-cross-references)

---

## 1. Infrastructure Topology

### 1.1 Physical Distribution

| Site | Location | Control Plane | Data Plane | Storage |
|------|----------|---------------|------------|---------|
| **Rackzar VPS** | Harare (Primary) | TIS, Network Factory, CLM, Policy Engine, Bridge | 2 Orderers, N Peers, 1 CA | PostgreSQL primary, MinIO primary |
| **TelOne Data Center** | Secondary | Oracle Gateway, Compliance Engine (read replicas) | 1 Orderer, N Peers, Mirror replica | PostgreSQL replica, MinIO replica |
| **Third-Site Tie-Breaker** | Disaster Recovery | None (DR only) | 2 Orderers (Raft quorum), DR peers | DR PostgreSQL, cold storage |

### 1.2 Kubernetes Namespaces

```
control-plane/          # Control Plane services
├── tis/
├── network-factory/
├── clm/
├── policy-engine/
├── oracle-gateway/
├── compliance/
└── bridge/             # Bridge is in both namespaces

data-plane/             # Data Plane components
├── orderer/            # 5 Raft nodes
├── peer/               # N peers per channel
├── ca/                 # Per-tenant intermediate CAs
└── couchdb/            # One per peer

infrastructure/         # Shared infrastructure
├── postgresql/         # Primary + replica
├── nats/               # JetStream cluster
├── vault/              # HSM integration
├── minio/              # Object storage
├── prometheus/         # Metrics
├── jaeger/             # Tracing
└── loki/               # Log aggregation
```

### 1.3 Network Policies

```yaml
# control-plane namespace: can only talk to bridge, messaging, database
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: control-plane-egress
  namespace: control-plane
spec:
  podSelector: {}
  policyTypes:
    - Egress
  egress:
    - to:
        - namespaceSelector:
            matchLabels: { name: bridge }
    - to:
        - namespaceSelector:
            matchLabels: { name: infrastructure }
      ports:
        - protocol: TCP
          port: 4222    # NATS
        - protocol: TCP
          port: 5432    # PostgreSQL
        - protocol: TCP
          port: 8200    # Vault
        - protocol: TCP
          port: 9090    # Prometheus

# data-plane namespace: only bridge can connect
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: data-plane-ingress
  namespace: data-plane
spec:
  podSelector: {}
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels: { name: bridge }
    - from:
        - namespaceSelector:
            matchLabels: { name: data-plane }   # Peer-to-peer, peer-to-orderer
    - from:
        - namespaceSelector:
            matchLabels: { name: infrastructure }  # Monitoring
```

---

## 2. Container Packaging

### 2.1 Container Standards

| Service | Base Image | Size Target | User | Capabilities |
|---------|-----------|-------------|------|--------------|
| Go services (TIS, Factory, CLM, Bridge) | `scratch` | < 20 MB | `nonroot` (65532) | None |
| Rust services (Policy, Oracle) | `scratch` | < 15 MB | `nonroot` (65532) | None |
| Python service (Compliance) | `python:3.12-slim-bookworm` | < 200 MB | `appuser` (1000) | None |
| Data Plane (Fabric) | `hyperledger/fabric-*:2.5` | As provided | `fabric` (1000) | `NET_BIND_SERVICE` |

### 2.2 Dockerfile Template (Go)

```dockerfile
# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /bin/service ./cmd/tis

# Runtime stage
FROM scratch
COPY --from=builder /bin/service /bin/service
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/bin/service"]
```

### 2.3 Dockerfile Template (Rust)

```dockerfile
# Build stage
FROM rust:1.75-alpine AS builder
RUN apk add --no-cache musl-dev openssl-dev
WORKDIR /app
COPY Cargo.toml Cargo.lock ./
COPY src ./src
RUN cargo build --release --target x86_64-unknown-linux-musl

# Runtime stage
FROM scratch
COPY --from=builder /app/target/x86_64-unknown-linux-musl/release/policy-engine /bin/
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/bin/policy-engine"]
```

---

## 3. Configuration Management

### 3.1 Configuration Sources

| Category | Source | Examples | Secret? |
|----------|--------|----------|---------|
| Non-sensitive | Environment variables | `LISTEN_ADDR`, `LOG_LEVEL`, `FEATURE_FLAGS` | No |
| Sensitive (static) | Kubernetes Secrets | `DB_PASSWORD`, `API_KEYS` | Yes |
| Sensitive (dynamic) | Vault Agent | `DB_CREDENTIALS`, `PKI_CERTIFICATES` | Yes |
| TLS | cert-manager / Vault | Service certificates, CA bundles | Yes |

### 3.2 Vault Integration Pattern

```yaml
# Vault Agent sidecar injects dynamic credentials
spec:
  containers:
    - name: tis
      env:
        - name: DB_PASSWORD
          value: /vault/secrets/db-password  # File written by Vault Agent
  volumes:
    - name: vault-secrets
      emptyDir: {}
```

### 3.3 Configuration Validation

All services validate configuration at startup and fail fast if required configuration is missing or invalid:

```go
// Example: TIS configuration validation
func (c *Config) Validate() error {
    if c.ListenAddr == "" {
        return fmt.Errorf("LISTEN_ADDR is required")
    }
    if c.DatabaseURL == "" {
        return fmt.Errorf("DATABASE_URL is required")
    }
    if c.VaultAddr == "" {
        return fmt.Errorf("VAULT_ADDR is required")
    }
    return nil
}
```

---

## 4. Observability Stack

### 4.1 Metrics (Prometheus)

| Dimension | Endpoint | Scraping |
|-----------|----------|----------|
| Service metrics | `:9090/metrics` | Every 15 seconds |
| Go runtime | `go_*` metrics | Automatic |
| Rust runtime | `rust_*` metrics (custom) | Via `prometheus` crate |
| Python runtime | `python_*` metrics (custom) | Via `prometheus-client` |
| Fabric metrics | `:9443/metrics` | Every 15 seconds |
| PostgreSQL | `postgres_exporter` | Every 15 seconds |

### 4.2 Key Metrics

| Metric | Type | Alert Threshold |
|--------|------|----------------|
| `request_duration_seconds` | Histogram | P99 > 100ms (Policy), > 2s (TIS) |
| `request_total` | Counter | Rate-based for capacity planning |
| `error_rate` | Counter | > 1% of total requests |
| `mirror_lag_blocks` | Gauge | > 5 blocks for > 2 minutes |
| `raft_leader` | Gauge | No leader for > 30 seconds |
| `certificate_expiry_days` | Gauge | < 30 days (warning), < 7 days (critical) |
| `oracle_injection_latency` | Histogram | P99 > 2 seconds |
| `policy_decision_latency` | Histogram | P99 > 10ms |

### 4.3 Logging (Loki)

| Layer | Format | Retention | Correlation |
|-------|--------|-----------|-------------|
| Control Plane | Structured JSON | 90 days hot, 1 year cold | `correlation_id` field |
| Data Plane | Structured JSON | 90 days hot, 1 year cold | `correlation_id` field |
| Bridge | Structured JSON | 90 days hot, 1 year cold | `correlation_id` + `bridge_crossing_id` |
| Infrastructure | Systemd journal | 30 days | N/A |

### 4.4 Tracing (Jaeger)

| Service | Instrumentation | Sampling |
|---------|----------------|----------|
| All gRPC | OpenTelemetry gRPC interceptor | 1% (production), 100% (staging) |
| HTTP (Oracle) | OpenTelemetry Axum middleware | 1% (production), 100% (staging) |
| PostgreSQL | OpenTelemetry SQL comment | Inherited from parent span |
| NATS | Manual span creation | Inherited from parent span |

### 4.5 Alerting (Prometheus Alertmanager → PagerDuty)

| Alert | Severity | Condition | Response |
|-------|----------|-----------|----------|
| `ServiceDown` | P1 | Service not responding for > 1 minute | Page on-call |
| `HighErrorRate` | P1 | Error rate > 5% for > 5 minutes | Page on-call |
| `HighLatency` | P2 | P99 latency > SLA for > 10 minutes | Page on-call |
| `MirrorLag` | P2 | Lag > 5 blocks for > 5 minutes | Notify team |
| `CertificateExpiry` | P2 | Certificate expires in < 30 days | Notify team |
| `RaftNoLeader` | P1 | No Raft leader for > 1 minute | Page on-call |
| `OracleSourceSuspended` | P2 | Any oracle source suspended | Notify team |
| `DiskSpaceLow` | P2 | Disk > 80% capacity | Notify team |

---

## 5. Health Checks

### 5.1 Health Check Endpoints

| Endpoint | Method | Purpose | Kubernetes Probe |
|----------|--------|---------|------------------|
| `/health/live` | GET | Process is running | `livenessProbe` |
| `/health/ready` | GET | Dependencies accessible | `readinessProbe` |
| `/health/startup` | GET | Initialization complete | `startupProbe` |

### 5.2 Kubernetes Probe Configuration

```yaml
livenessProbe:
  httpGet:
    path: /health/live
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 15
  timeoutSeconds: 5
  failureThreshold: 3

readinessProbe:
  httpGet:
    path: /health/ready
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 10
  timeoutSeconds: 5
  failureThreshold: 3

startupProbe:
  httpGet:
    path: /health/startup
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
  timeoutSeconds: 5
  failureThreshold: 30  # 150 seconds max startup time
```

### 5.3 Readiness Check Components

The readiness check verifies:
- Database connection (PostgreSQL)
- Message bus connection (NATS)
- Vault connectivity (if applicable)
- Required gRPC services reachable (via health checks)
- Sufficient disk space

---

## 6. Deployment Rollout

### 6.1 Rollout Strategy by Service

| Service | Strategy | Max Surge | Max Unavailable | Canary | Notes |
|---------|----------|-----------|-----------------|--------|-------|
| TIS | RollingUpdate | 1 | 0 | No | Single-writer for certificate issuance |
| Network Factory | RollingUpdate | 1 | 0 | No | State machine must not be interrupted |
| CLM | RollingUpdate | 1 | 0 | No | Deployment records must persist |
| Policy Engine | RollingUpdate | 2 | 1 | Optional | Hot path; cache warm-up required |
| Oracle Gateway | RollingUpdate | 2 | 1 | Optional | Hot path; sequence state must transfer |
| Compliance Engine | RollingUpdate | 1 | 0 | No | Mirror synchronization resumes |
| Bridge | RollingUpdate | 1 | 0 | No | Single point of administrative access |

### 6.2 Deployment Procedure

```
1. CI/CD pipeline builds new container image
        |
        v
2. Image pushed to Harbor registry
        |
        v
3. Helm chart updated with new image tag
        |
        v
4. RollingUpdate begins:
   a. New pod starts; passes readiness checks
   b. Old pod receives SIGTERM; graceful shutdown
   c. Old pod terminates after max grace period
        |
        v
5. Post-deployment verification:
   a. Health checks pass
   b. Key metrics within normal ranges
   c. Smoke tests pass
        |
        v
6. Rollback trigger (if any check fails):
   a. Helm rollback to previous revision
   b. Alert on-call engineer
```

### 6.3 Graceful Shutdown

All services handle SIGTERM:

```go
// Go example
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

<-quit

// Graceful shutdown
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// 1. Stop accepting new requests
server.GracefulStop()

// 2. Finish in-flight requests
// 3. Close database connections
db.Close()

// 4. Flush any pending events/metrics
// 5. Exit
```

---

## 7. Backup and Recovery

### 7.1 Backup Schedule

| Data | Frequency | Retention | Method |
|------|-----------|-----------|--------|
| PostgreSQL | Continuous (WAL archiving) + Daily base backup | 30 days | pg_basebackup + WAL-G |
| Ledger files | Daily | 30 days | rsync to MinIO |
| CouchDB state | Daily | 30 days | couchdb-dump to MinIO |
| Raft WAL | Continuous | 10 segments | etcd Raft snapshot |
| Configuration | Every change | Git history | GitOps |
| HSM keys | On ceremony | Permanent | Offline backup ceremony |

### 7.2 Recovery Procedures

| Scenario | Recovery Time | Procedure |
|----------|--------------|-----------|
| PostgreSQL primary failure | < 5 minutes | Promote replica; update DNS |
| PostgreSQL corruption | < 30 minutes | Restore from base backup + replay WAL |
| Single peer failure | < 10 minutes | Restart peer; catch-up from orderer |
| Single orderer failure | < 2 minutes | Automatic leader election |
| Full site loss (Rackzar) | < 1 hour | Activate TelOne + Third-Site; promote replicas |
| HSM key loss | Days | Root CA ceremony; reissue all intermediates |

### 7.3 Disaster Recovery Runbook

```
DISASTER: Complete Rackzar site loss

1. PAGE on-call team immediately
2. Update DNS to point to TelOne endpoints
3. Promote TelOne PostgreSQL replica to primary
4. Activate Third-Site orderers (now quorum = 3 at Third-Site)
5. Verify Raft consensus resumes (new leader elected)
6. Verify all channels are operational
7. Scale up TelOne peer capacity
8. Notify tenants of degraded service
9. Begin Rackzar recovery procedures
10. Post-incident review within 24 hours
```

---

## 8. Security Hardening

### 8.1 Container Security

| Control | Implementation |
|---------|---------------|
| Non-root user | All containers run as non-root (UID > 10000) |
| Read-only root filesystem | `readOnlyRootFilesystem: true` |
| No privilege escalation | `allowPrivilegeEscalation: false` |
| Dropped capabilities | All capabilities dropped; `NET_BIND_SERVICE` only where needed |
| No host network | `hostNetwork: false` |
| No host PID | `hostPID: false` |
| Resource limits | CPU and memory limits defined for all containers |
| Security scanning | Trivy scan on every build; critical CVEs block deployment |

### 8.2 Pod Security Standards

```yaml
apiVersion: v1
kind: Pod
spec:
  securityContext:
    runAsNonRoot: true
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: service
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities:
          drop:
            - ALL
```

### 8.3 Network Security

| Layer | Control |
|-------|---------|
| Inter-pod | Kubernetes NetworkPolicies (default deny) |
| Inter-namespace | Explicit allow rules only |
| External ingress | Cloud load balancer + WAF |
| External egress | NAT gateway; explicit allow rules |
| Service mesh | mTLS between all services (SPIFFE/SPIRE) |
| Data Plane | mTLS using Fabric MSP identities |

---

## 9. Operational Runbooks

### 9.1 Certificate Renewal

```
WHEN: Certificate expiry alert fires (< 30 days)

1. Identify certificate type (ECert, TLS, intermediate CA)
2. For auto-renewable certificates:
   a. Verify auto-renewal is configured
   b. Monitor renewal process
   c. Auto-renewal triggers 30 days before expiry
   d. Rolling restart of affected services with new certificate
   e. Verify no connection errors during rotation
3. For manual certificates:
   a. Generate new CSR
   b. Submit to CA for signing
   c. Deploy new certificate
   d. Verify services restart with new certificate
4. Update monitoring to clear alert
```

**Blast Radius Control:** Certificate rotation is performed service-by-service with canary validation:
- Rotate 1 pod → verify health → rotate next pod
- If health check fails, halt rotation and alert on-call
- Max parallel rotations: 1 per service to limit blast radius

### 9.2 Raft Leader Election Issues

```
WHEN: RaftNoLeader alert fires

1. Check network connectivity between orderer nodes
   ping, telnet to Raft ports
2. Check orderer logs for election events
3. If network partition:
   a. Identify partition cause
   b. Restore network connectivity
   c. Verify leader election completes
4. If node failure:
   a. Restart failed node
   b. Verify it rejoins cluster
   c. Verify log replication resumes
5. If quorum lost:
   a. Assess which nodes are available
   b. If 2/5 available: bring back at least 1 more node
   c. Verify quorum restored
```

### 9.3 Mirror Lag Resolution

```
WHEN: MirrorLag alert fires

1. Check peer connectivity from mirror service
   gRPC health check to peer
2. Check mirror service logs for errors
3. If peer issue:
   a. Restart peer Deliver service if needed
   b. Verify stream resumes
4. If mirror issue:
   a. Check PostgreSQL health
   b. Check disk space
   c. Restart mirror consumer if needed
5. Verify lag decreases to < 3 blocks
```

### 9.4 Oracle Source Suspension

```
WHEN: OracleSourceSuspended alert fires

1. Identify suspended source and failure reason
2. Check source endpoint health (HTTP probe)
3. Check verification logs for failure pattern
4. If source issue:
   a. Contact source operator
   b. Verify source signature key hasn't changed
5. If key rotation:
   a. Update registered public key
   b. Reactivate source
6. If persistent failures:
   a. Keep source suspended
   b. Notify tenant of degraded oracle service
   c. Escalate to platform engineering
```

---

## 10. Capacity Planning

### 10.1 Resource Requests/Limits by Deployment Size

| Component | Small (10 tenants) | Medium (100 tenants) | Large (500 tenants) |
|-----------|-------------------|----------------------|---------------------|
| TIS replicas | 2 | 3 | 5 |
| Network Factory replicas | 2 | 3 | 5 |
| CLM replicas | 2 | 3 | 5 |
| Policy Engine replicas | 3 | 6 | 12 |
| Oracle Gateway replicas | 2 | 4 | 8 |
| Compliance Engine replicas | 2 | 4 | 6 |
| Bridge replicas | 2 | 3 | 5 |
| PostgreSQL CPU | 2000m | 4000m | 8000m |
| PostgreSQL Memory | 8 GiB | 16 GiB | 32 GiB |
| Orderer nodes | 5 | 5 | 7 |
| Peer nodes | 6 | 20 | 50 |

### 10.2 Auto-Scaling Configuration

| Service | HPA Metric | Target | Max Replicas |
|---------|-----------|--------|--------------|
| API Gateway | CPU | 70% | 20 |
| Policy Engine | CPU + Custom (queue depth) | 70% / depth > 1000 | 15 |
| Oracle Gateway | CPU + Custom (connection count) | 70% / > 8000 | 10 |
| Compliance Engine | CPU | 70% | 6 |
| Peer Cluster | Custom (endorsement latency) | P99 < 500ms | 50 |

### 10.3 Self-Healing Automation

| Condition | Automated Action |
|-----------|-----------------|
| Gossip partition detected | Automatic peer restart; reconnect to orderer |
| Mirror lag > 5 blocks for > 2 min | Restart mirror consumer pod; resume from checkpoint |
| Certificate expiry < 30 days | Trigger auto-renewal workflow; notify on failure |
| CRL distribution failure > 15 min | Retry Bridge CRL push; escalate if persistent |
| Oracle source verification failure 3x | Suspend source; open PagerDuty incident |
| Policy Engine P99 > 100ms for > 30s | Circuit breaker opens; API Gateway queues requests |

## 11. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Hexagonal Architecture | [01-hexagonal-architecture.md](01-hexagonal-architecture.md) | Architecture pattern for services |
| Monorepo Structure | [02-monorepo-structure.md](02-monorepo-structure.md) | Build system and CI/CD |
| Inter-Plane Communication | [03-inter-plane-communication.md](03-inter-plane-communication.md) | Network policies and communication |
| PostgreSQL Immutable Design | [04-postgresql-immutable-design.md](04-postgresql-immutable-design.md) | Database operational procedures |
| Disaster Recovery | [06-disaster-recovery.md](06-disaster-recovery.md) | DR procedures and RTO/RPO targets |
| Chaos Engineering | [08-chaos-engineering.md](08-chaos-engineering.md) | Resilience testing protocols |
