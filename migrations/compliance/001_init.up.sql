-- Compliance Engine Schema Initialization
-- Regulatory Interface with cryptographic proofs

CREATE SCHEMA IF NOT EXISTS compliance;

-- ---------------------------------------------------------------------------
-- Reports: Regulatory-ready documents
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS compliance.reports (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(64) NOT NULL,
    report_type     VARCHAR(32) NOT NULL, -- DAILY_SUMMARY, SANCTIONS_LOG, etc.
    title           VARCHAR(256) NOT NULL,
    format          VARCHAR(8) NOT NULL DEFAULT 'json', -- pdf, csv, json
    content         BYTEA,
    attestation_hash BYTEA,
    generated_by    TEXT NOT NULL,
    period_start    TIMESTAMPTZ NOT NULL,
    period_end      TIMESTAMPTZ NOT NULL,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_reports_tenant ON compliance.reports(tenant_id, report_type, created_at);
CREATE INDEX IF NOT EXISTS idx_reports_period ON compliance.reports(period_start, period_end);

-- ---------------------------------------------------------------------------
-- Attestations: Blockchain-anchored report hashes
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS compliance.attestations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_id       UUID NOT NULL REFERENCES compliance.reports(id),
    report_hash     BYTEA NOT NULL,
    blockchain_tx_id VARCHAR(128),
    block_number    BIGINT,
    attested_at     TIMESTAMPTZ NOT NULL DEFAULT now(),

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_attestations_report ON compliance.attestations(report_id);

-- ---------------------------------------------------------------------------
-- Mirror Blocks: Read-only copy of committed blockchain blocks
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS compliance.mirror_blocks (
    block_number    BIGINT NOT NULL,
    channel_id      VARCHAR(64) NOT NULL,
    block_hash      VARCHAR(128) NOT NULL,
    transaction_count INT NOT NULL DEFAULT 0,
    valid_count     INT NOT NULL DEFAULT 0,
    invalid_count   INT NOT NULL DEFAULT 0,
    committed_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00',

    PRIMARY KEY (channel_id, block_number)
);

CREATE INDEX IF NOT EXISTS idx_mirror_blocks_channel ON compliance.mirror_blocks(channel_id, committed_at);

-- ---------------------------------------------------------------------------
-- Mirror Transactions: Read-only copy of committed transactions
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS compliance.mirror_transactions (
    id              VARCHAR(128) PRIMARY KEY,
    block_number    BIGINT NOT NULL,
    channel_id      VARCHAR(64) NOT NULL,
    chaincode_id    VARCHAR(64) NOT NULL,
    function        VARCHAR(128) NOT NULL,
    status          VARCHAR(16) NOT NULL,
    validation_code VARCHAR(32) NOT NULL,
    committed_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_mirror_tx_block ON compliance.mirror_transactions(block_number, channel_id);
CREATE INDEX IF NOT EXISTS idx_mirror_tx_chaincode ON compliance.mirror_transactions(chaincode_id, channel_id);

-- ---------------------------------------------------------------------------
-- Anomalies: Detected compliance anomalies
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS compliance.anomalies (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(64) NOT NULL,
    anomaly_type    VARCHAR(64) NOT NULL,
    description     TEXT NOT NULL,
    severity        VARCHAR(16) NOT NULL DEFAULT 'MEDIUM', -- LOW, MEDIUM, HIGH, CRITICAL
    resolved        BOOLEAN NOT NULL DEFAULT false,
    resolved_at     TIMESTAMPTZ,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_anomalies_tenant ON compliance.anomalies(tenant_id, severity, created_at);
CREATE INDEX IF NOT EXISTS idx_anomalies_unresolved ON compliance.anomalies(resolved, created_at);
