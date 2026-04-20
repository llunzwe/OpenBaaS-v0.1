# PostgreSQL Immutable Database Design

> **Document Type:** Database Design Specification  
> **Audience:** AI Development Agents, Database Engineers, Security Auditors  
> **Applies To:** All Control Plane Services  
> **Document Version:** 2.0

---

## Table of Contents

1. [Overview](#1-overview)
2. [Threat Model](#2-threat-model)
3. [Hash-Chained Tables](#3-hash-chained-tables)
4. [Audit Trigger Implementation](#4-audit-trigger-implementation)
5. [Cross-Plane Attestation](#5-cross-plane-attestation)
6. [Schema Design Standards](#6-schema-design-standards)
7. [Migration Standards](#7-migration-standards)
8. [Query Patterns](#8-query-patterns)
9. [Performance Considerations](#9-performance-considerations)
10. [Operational Procedures](#10-operational-procedures)
11. [Cross-References](#11-cross-references)

---

## 1. Overview

The Control Plane manages the identities, policies, and topologies that govern the entire BaaS platform. An attacker who compromises the Control Plane database could silently alter a tenant's certificate revocation status or modify a channel membership policy.

To prevent such tampering, the Control Plane database offers **non-repudiation** comparable to a blockchain ledger, but within a relational database environment.

Every mutable table that records critical governance state is implemented as an **append-only, hash-chained log**.

---

## 2. Threat Model

### 2.1 Threats Addressed

| Threat | Description | Mitigation |
|--------|-------------|------------|
| **Silent data modification** | DBA or attacker updates a row without detection | Hash chain makes tampering detectable |
| **Row deletion** | Attacker deletes incriminating records | Deletion prohibited; status transitions only |
| **Backdated changes** | Attacker inserts records with past timestamps | Server-side timestamp; hash chain ordering |
| **Unauthorized access** | Attacker reads sensitive governance data | Role-based access control; encryption at rest |
| **Audit log tampering** | Attacker modifies the audit trail itself | Hash-chained audit; cross-plane attestation |

### 2.2 Trust Assumptions

- The PostgreSQL server process is trusted (it executes triggers)
- The trigger code is immutable (deployed via migrations, version-controlled)
- The application layer cannot bypass triggers (uses standard INSERT only)
- The DBA can read data but cannot undetectably modify it (hash chain + attestation)

---

## 3. Hash-Chained Tables

### 3.1 Row Structure

Each row in a hash-chained table contains:

| Column Category | Columns | Purpose |
|-----------------|---------|---------|
| **Business payload** | Tenant identifier, certificate PEM, status, etc. | The actual data |
| **Metadata** | `version`, `created_at`, `created_by` | Audit metadata |
| **Cryptographic chain** | `prev_hash`, `row_hash` | Tamper-evident linkage |

### 3.2 Hash Computation

The `row_hash` is computed as:

```
row_hash = SHA-256(
    business_payload_fields
    + metadata_fields
    + prev_hash
)
```

Where `+` denotes concatenation of canonical string representations.

### 3.3 Update Procedure

When a logical record is updated, the system does **not** perform an in-place `UPDATE`. Instead:

1. Read the latest `row_hash` for that entity
2. Insert a **new row** with incremented `version`
3. Set `prev_hash` of the new row to the previous `row_hash`
4. Compute the new `row_hash` using the new payload and `prev_hash`
5. Verify the computed hash matches the supplied value (or reject if tampering detected)

### 3.4 Example: Tenant Table

```sql
CREATE TABLE tis.tenants (
    -- Business payload
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    msp_id          VARCHAR(64) NOT NULL UNIQUE,
    legal_name      VARCHAR(256) NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    root_cert       TEXT,
    intermediate_cert TEXT,

    -- Metadata
    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL,  -- SPIFFE ID of actor

    -- Cryptographic chain
    prev_hash       BYTEA,         -- NULL for first version
    row_hash        BYTEA NOT NULL -- SHA-256 chain hash
);

-- Index for efficient version chain queries
CREATE INDEX idx_tenants_msp_version ON tis.tenants(msp_id, version);
```

### 3.5 Audit Verification Query

Any auditor can verify the hash chain:

```sql
-- Verify complete chain for a tenant
WITH ordered_versions AS (
    SELECT id, msp_id, status, version, prev_hash, row_hash,
           created_at, created_by
    FROM tis.tenants
    WHERE msp_id = 'EcoCashMSP'
    ORDER BY version
),
verifications AS (
    SELECT
        v.version,
        v.row_hash,
        v.prev_hash,
        LAG(v.row_hash) OVER (ORDER BY v.version) AS expected_prev_hash,
        -- Recompute row_hash
        digest(
            v.msp_id || v.legal_name || v.status ||
            v.root_cert || v.intermediate_cert ||
            v.version::text || v.created_by ||
            COALESCE(v.prev_hash::text, ''),
            'sha256'
        ) AS computed_hash
    FROM ordered_versions v
)
SELECT
    version,
    CASE
        WHEN prev_hash IS DISTINCT FROM expected_prev_hash
            THEN 'CHAIN_BREAK'
        WHEN row_hash IS DISTINCT FROM computed_hash
            THEN 'HASH_MISMATCH'
        ELSE 'VALID'
    END AS verification_status
FROM verifications;
```

---

## 4. Audit Trigger Implementation

### 4.1 Generic Hash Chain Trigger

```sql
-- Generic trigger function for hash-chained tables
CREATE OR REPLACE FUNCTION tis.compute_row_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    computed_hash BYTEA;
    prev_row_hash BYTEA;
BEGIN
    -- Get previous row hash for this logical entity
    -- (assumes a unique business key exists)
    SELECT row_hash INTO prev_row_hash
    FROM tis.tenants
    WHERE msp_id = NEW.msp_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    -- Build canonical payload string
    -- NOTE: This must match exactly the verification logic
    payload_string :=
        COALESCE(NEW.msp_id, '') ||
        COALESCE(NEW.legal_name, '') ||
        COALESCE(NEW.status, '') ||
        COALESCE(NEW.root_cert, '') ||
        COALESCE(NEW.intermediate_cert, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    -- Compute SHA-256
    computed_hash := digest(payload_string, 'sha256');

    NEW.row_hash := computed_hash;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- Attach trigger (BEFORE INSERT ensures hash is always present)
CREATE TRIGGER tenants_hash_chain
    BEFORE INSERT ON tis.tenants
    FOR EACH ROW
    EXECUTE FUNCTION tis.compute_row_hash();
```

### 4.2 Update Prevention Trigger

In-place UPDATEs are prohibited on hash-chained tables:

```sql
CREATE OR REPLACE FUNCTION tis.prevent_update()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'In-place updates prohibited on hash-chained table. Use INSERT with new version instead.';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER tenants_prevent_update
    BEFORE UPDATE ON tis.tenants
    FOR EACH STATEMENT
    EXECUTE FUNCTION tis.prevent_update();
```

### 4.3 Delete Prevention Trigger

```sql
CREATE OR REPLACE FUNCTION tis.prevent_delete()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Deletes prohibited on hash-chained table. Use status transition instead.';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER tenants_prevent_delete
    BEFORE DELETE ON tis.tenants
    FOR EACH STATEMENT
    EXECUTE FUNCTION tis.prevent_delete();
```

---

## 5. Cross-Plane Attestation

Periodically, the latest `row_hash` of critical tables is written to the BaaS System Channel on the Data Plane via an `AUDIT` transaction. This anchors the Control Plane's state in an immutable blockchain.

### 5.1 Attestation Schedule

| Table | Frequency | Trigger |
|-------|-----------|---------|
| `tis.tenants` | Every 6 hours | Scheduled job |
| `tis.identities` | Every 6 hours | Scheduled job |
| `factory.channels` | Every 6 hours | Scheduled job |
| `clm.deployments` | Every 6 hours | Scheduled job |
| `policy.rules` | Every 1 hour | On rule change + scheduled |

### 5.2 Attestation Process

```sql
-- Collect latest row hashes
SELECT
    'tis.tenants' AS table_name,
    MAX(version) AS latest_version,
    MAX(row_hash) FILTER (WHERE version = (SELECT MAX(version) FROM tis.tenants)) AS latest_hash
UNION ALL
SELECT
    'tis.identities' AS table_name,
    MAX(version),
    MAX(row_hash)
FROM tis.identities;
```

```go
// Submit AUDIT transaction
attestationPayload := map[string]string{
    "tis.tenants":    hex.EncodeToString(tenantsHash),
    "tis.identities": hex.EncodeToString(identitiesHash),
    // ...
}
bridge.SubmitAuditTransaction(ctx, attestationPayload)
```

### 5.3 Verification After Restore

If the PostgreSQL database is destroyed and restored from backup:

1. Restore database from most recent backup
2. Run hash chain verification on all hash-chained tables
3. Compare latest row hashes against attested hashes on the blockchain
4. Any mismatch indicates tampering between backup and attestation
5. Investigate and re-apply legitimate changes if needed

---

## 6. Schema Design Standards

### 6.1 Naming Conventions

| Element | Convention | Example |
|---------|-----------|---------|
| Schema | Service abbreviation | `tis`, `factory`, `clm`, `policy`, `oracle`, `compliance` |
| Table | Plural, snake_case | `tenants`, `peer_topology`, `deployments` |
| Column | Singular, snake_case | `msp_id`, `created_at`, `row_hash` |
| Index | `idx_{table}_{columns}` | `idx_tenants_msp_version` |
| Trigger | `{table}_{action}` | `tenants_hash_chain` |
| Function | Schema prefix | `tis.compute_row_hash` |

### 6.2 Required Columns for Hash-Chained Tables

Every hash-chained table must include:

```sql
version         INT NOT NULL DEFAULT 1
created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
created_by      TEXT NOT NULL          -- SPIFFE ID of actor
prev_hash       BYTEA                  -- NULL for first version
row_hash        BYTEA NOT NULL         -- Computed by trigger
```

### 6.3 Schema Assignment by Service

| Schema | Service | Key Tables |
|--------|---------|------------|
| `tis` | TIS | `tenants`, `identities`, `revocations`, `hsm_ceremonies` |
| `factory` | Network Factory | `channels`, `peer_topology`, `provisioning_tasks`, `genesis_blocks` |
| `clm` | CLM | `packages`, `deployments`, `approvals`, `scan_reports` |
| `policy` | Policy Engine | `rules`, `policy_sets`, `decisions`, `exceptions` |
| `oracle` | Oracle Gateway | `sources`, `sequence_ledgers`, `ingestion_log` |
| `compliance` | Compliance Engine | `mirror_blocks`, `mirror_transactions`, `reports`, `attestations` |

---

## 7. Migration Standards

### 7.1 Migration File Format

```
migrations/{service}/
    001_init.sql
    002_hash_chain.sql
    003_add_column.sql
    004_add_index.sql
```

### 7.2 Migration Rules

| # | Rule | Rationale |
|---|------|-----------|
| 1 | Migrations are immutable after merge | Hash chain integrity depends on stable schema |
| 2 | Rollback migrations must be provided | Recovery from failed deployments |
| 3 | Migrations must be idempotent | Safe to re-run on retry |
| 4 | Long-running migrations must be online | No table locks on production data |
| 5 | All migrations must be backward compatible | Rolling deployments require compatibility |

### 7.3 Example Migration

```sql
-- migrations/tis/002_hash_chain.sql
-- Up
ALTER TABLE tis.tenants ADD COLUMN IF NOT EXISTS version INT NOT NULL DEFAULT 1;
ALTER TABLE tis.tenants ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE tis.tenants ADD COLUMN IF NOT EXISTS created_by TEXT NOT NULL DEFAULT 'system';
ALTER TABLE tis.tenants ADD COLUMN IF NOT EXISTS prev_hash BYTEA;
ALTER TABLE tis.tenants ADD COLUMN IF NOT EXISTS row_hash BYTEA;

CREATE OR REPLACE FUNCTION tis.compute_row_hash() RETURNS TRIGGER AS $$ ... $$ LANGUAGE plpgsql;

CREATE TRIGGER tenants_hash_chain BEFORE INSERT ON tis.tenants
    FOR EACH ROW EXECUTE FUNCTION tis.compute_row_hash();

CREATE TRIGGER tenants_prevent_update BEFORE UPDATE ON tis.tenants
    FOR EACH STATEMENT EXECUTE FUNCTION tis.prevent_update();

CREATE TRIGGER tenants_prevent_delete BEFORE DELETE ON tis.tenants
    FOR EACH STATEMENT EXECUTE FUNCTION tis.prevent_delete();

-- Down
DROP TRIGGER IF EXISTS tenants_hash_chain ON tis.tenants;
DROP TRIGGER IF EXISTS tenants_prevent_update ON tis.tenants;
DROP TRIGGER IF EXISTS tenants_prevent_delete ON tis.tenants;

ALTER TABLE tis.tenants DROP COLUMN IF EXISTS version;
ALTER TABLE tis.tenants DROP COLUMN IF EXISTS created_at;
ALTER TABLE tis.tenants DROP COLUMN IF EXISTS created_by;
ALTER TABLE tis.tenants DROP COLUMN IF EXISTS prev_hash;
ALTER TABLE tis.tenants DROP COLUMN IF EXISTS row_hash;
```

---

## 8. Query Patterns

### 8.1 Current State Query

```sql
-- Get current state (latest version) of a tenant
SELECT *
FROM tis.tenants
WHERE msp_id = 'EcoCashMSP'
ORDER BY version DESC
LIMIT 1;
```

### 8.2 History Query

```sql
-- Get complete history of a tenant
SELECT version, status, created_at, created_by, row_hash
FROM tis.tenants
WHERE msp_id = 'EcoCashMSP'
ORDER BY version;
```

### 8.3 Audit Report Query

```sql
-- All changes in a time range by a specific actor
SELECT *
FROM tis.tenants
WHERE created_by = 'spiffe://baas.zw/admin/john.doe'
  AND created_at BETWEEN '2026-04-01' AND '2026-04-30'
ORDER BY created_at;
```

### 8.4 Chain Verification Query

See Section 3.5 for the complete verification query.

---

## 9. Performance Considerations

| Concern | Mitigation |
|---------|-----------|
| **Storage growth** | Append-only tables grow faster; plan for partitioning by version range |
| **Query performance** | Always query with `ORDER BY version DESC LIMIT 1` for current state; index on `(entity_key, version)` |
| **Hash computation** | Trigger overhead is minimal (~0.1ms per INSERT) |
| **Attestation frequency** | Balance between security (more frequent) and cost (fewer transactions) |
| **Backup size** | Use PostgreSQL streaming base backup; hash chain enables incremental integrity verification |

### 9.1 Partitioning Strategy

For high-volume tables (e.g., `policy.decisions`), consider range partitioning:

> **Performance Note:** The `row_hash` computation in triggers may become a bottleneck on extremely high-volume tables (e.g., `policy.decisions` at > 10,000 inserts/second). Mitigation strategies:
> - Range partition by `created_at` to distribute insert load
> - Use a partial index on `(tenant_id, created_at)` for hotspot tenants
> - Consider batch INSERT with pre-computed hashes if trigger overhead becomes significant

```sql
CREATE TABLE policy.decisions (
    id BIGSERIAL,
    tenant_id VARCHAR(64) NOT NULL,
    tx_id VARCHAR(128) NOT NULL,
    decision VARCHAR(8) NOT NULL,
    rule_id UUID,
    created_at TIMESTAMPTZ NOT NULL,
    -- ...
    prev_hash BYTEA,
    row_hash BYTEA NOT NULL
) PARTITION BY RANGE (created_at);

CREATE TABLE policy.decisions_2026_q1 PARTITION OF policy.decisions
    FOR VALUES FROM ('2026-01-01') TO ('2026-04-01');

CREATE TABLE policy.decisions_2026_q2 PARTITION OF policy.decisions
    FOR VALUES FROM ('2026-04-01') TO ('2026-07-01');
```

---

## 10. Merkle Tree Optimization (Future)

### 10.1 Sparse Merkle Tree (SMT) for O(log n) Verification

The current hash-chain verification is **O(n)** — slow for large histories. A **Sparse Merkle Tree (SMT)** enables **O(log n)** verification with inclusion proofs.

| Approach | Verification Complexity | Proof Size | Implementation |
|----------|------------------------|------------|----------------|
| Hash chain (current) | O(n) | N/A | Trigger-based |
| Sparse Merkle Tree | O(log n) | 256–512 bytes | Application-layer |

**Proposed Schema Extension:**

```sql
-- Merkle root table for compact attestation
CREATE TABLE tis.merkle_roots (
    table_name VARCHAR(64) NOT NULL,
    root_hash BYTEA NOT NULL,
    leaf_count BIGINT NOT NULL,
    computed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    attestation_tx_id VARCHAR(128)
);

-- Store Merkle root in blockchain for compact attestation
-- Instead of attesting every row_hash, attest the Merkle root
```

**Benefits:**
- Monthly regulatory audits complete in minutes instead of hours
- Inclusion proofs allow auditors to verify specific records without scanning full history
- Merkle root is still attested on the BaaS System Channel

**Timeline:** Phase 2 (Production, Months 4–6)

## 11. Operational Procedures

### 10.1 Periodic Hash Verification

```bash
# Run weekly hash chain verification
psql -h $DB_HOST -U $DB_USER -d baas -f scripts/verify_hash_chains.sql

# Expected output: all rows show VALID
# Any CHAIN_BREAK or HASH_MISMATCH requires immediate investigation
```

### 10.2 Attestation Monitoring

```bash
# Verify latest attestation matches database state
./scripts/verify_attestation.sh --table tis.tenants --block-height latest
```

### 10.3 Disaster Recovery

1. Restore PostgreSQL from most recent backup
2. Run hash chain verification
3. Compare against blockchain attestations
4. Identify any gaps or mismatches
5. Re-apply legitimate changes from application logs if needed
6. Resume normal operations

---

## 11. Cross-References

| Document | Path | Description |
|----------|------|-------------|
| Hexagonal Architecture | [01-hexagonal-architecture.md](01-hexagonal-architecture.md) | Where repository adapters implement this pattern |
| Monorepo Structure | [02-monorepo-structure.md](02-monorepo-structure.md) | Where migrations are organized |
| Deployment Boundaries | [05-deployment-boundaries.md](05-deployment-boundaries.md) | PostgreSQL infrastructure topology |
| TIS | [../control-plane/01-tenant-identity-service.md](../control-plane/01-tenant-identity-service.md) | Primary consumer of hash-chained tenant/identity tables |
| Compliance Engine | [../control-plane/06-compliance-reporting-engine.md](../control-plane/06-compliance-reporting-engine.md) | Consumes hash-chained audit data |
