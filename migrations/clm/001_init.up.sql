-- CLM Schema Initialization
-- Chaincode Lifecycle Manager — Software Supply Chain Governor

CREATE SCHEMA IF NOT EXISTS clm;

-- ---------------------------------------------------------------------------
-- Packages: Submitted chaincode packages
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS clm.packages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chaincode_id    VARCHAR(64) NOT NULL,
    version         VARCHAR(32) NOT NULL,
    checksum        VARCHAR(64) NOT NULL, -- SHA-256
    package_size    BIGINT NOT NULL,
    language        VARCHAR(16) NOT NULL, -- go, javascript, java
    channel_id      VARCHAR(64),
    tenant_id       VARCHAR(64) NOT NULL,

    version_seq     INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_packages_chaincode ON clm.packages(chaincode_id, version);
CREATE INDEX IF NOT EXISTS idx_packages_tenant ON clm.packages(tenant_id, created_at);

-- ---------------------------------------------------------------------------
-- Deployments: Chaincode deployment lifecycle records
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS clm.deployments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chaincode_id    VARCHAR(64) NOT NULL,
    version         VARCHAR(32) NOT NULL,
    sequence        INT NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'SUBMITTED',
    package_checksum VARCHAR(64) NOT NULL,
    committed_block  VARCHAR(64),
    tenant_id        VARCHAR(64) NOT NULL,

    version_seq     INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_deployments_chaincode ON clm.deployments(chaincode_id, sequence);
CREATE INDEX IF NOT EXISTS idx_deployments_status ON clm.deployments(status, created_at);

-- ---------------------------------------------------------------------------
-- Approvals: Cryptographic approvals for chaincode commits
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS clm.approvals (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment_id   UUID NOT NULL REFERENCES clm.deployments(id),
    organization    VARCHAR(64) NOT NULL,
    approver_spiffe_id TEXT NOT NULL,
    signature       BYTEA NOT NULL,

    version_seq     INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_approvals_deployment ON clm.approvals(deployment_id, organization);

-- ---------------------------------------------------------------------------
-- Scan Reports: Static analysis results
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS clm.scan_reports (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id      UUID NOT NULL REFERENCES clm.packages(id),
    determinism_passed BOOLEAN NOT NULL DEFAULT false,
    forbidden_calls_passed BOOLEAN NOT NULL DEFAULT false,
    vulnerabilities TEXT[],
    scanner_version VARCHAR(32) NOT NULL,

    version_seq     INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_scan_reports_package ON clm.scan_reports(package_id);
