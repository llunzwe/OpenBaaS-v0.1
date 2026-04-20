-- Shared Outbox Pattern
-- Enables exactly-once event publishing via transactional outbox.
-- Every service has its own outbox table for isolation.

-- ============================================================================
-- TIS Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_tis_outbox_unprocessed ON tis.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_tis_outbox_created ON tis.outbox(created_at)
    WHERE processed_at IS NULL;

-- ============================================================================
-- Factory Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_factory_outbox_unprocessed ON factory.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;

-- ============================================================================
-- CLM Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_clm_outbox_unprocessed ON clm.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;

-- ============================================================================
-- Policy Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_policy_outbox_unprocessed ON policy.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;

-- ============================================================================
-- Oracle Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_oracle_outbox_unprocessed ON oracle.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;

-- ============================================================================
-- Compliance Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_compliance_outbox_unprocessed ON compliance.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;
