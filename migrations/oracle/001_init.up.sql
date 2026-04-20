-- Oracle Gateway Schema Initialization
-- Determinism Preserver for external data injection

CREATE SCHEMA IF NOT EXISTS oracle;

-- ---------------------------------------------------------------------------
-- Sources: Authorized external data providers
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS oracle.sources (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(128) NOT NULL,
    endpoint        VARCHAR(512) NOT NULL,
    source_type     VARCHAR(32) NOT NULL, -- payment, market_data, iot, kyc
    public_key      BYTEA NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_sources_type ON oracle.sources(source_type, status);

-- ---------------------------------------------------------------------------
-- Sequence Ledgers: Per-source sequence integrity tracking
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS oracle.sequence_ledgers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    last_sequence   BIGINT NOT NULL DEFAULT 0,
    last_payload_hash BYTEA NOT NULL,
    last_injected_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sequence_ledgers_source ON oracle.sequence_ledgers(source_id);

-- ---------------------------------------------------------------------------
-- Ingestion Log: Every oracle data injection attempt
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS oracle.ingestion_log (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    sequence        BIGINT NOT NULL,
    status          VARCHAR(16) NOT NULL, -- SUCCESS, FAILED, REJECTED
    failure_reason  TEXT,
    transaction_id  VARCHAR(128),
    payload_hash    BYTEA NOT NULL,
    target_channel  VARCHAR(64) NOT NULL,
    target_chaincode VARCHAR(64) NOT NULL,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_ingestion_log_source ON oracle.ingestion_log(source_id, sequence);
CREATE INDEX IF NOT EXISTS idx_ingestion_log_status ON oracle.ingestion_log(status, created_at);
CREATE INDEX IF NOT EXISTS idx_ingestion_log_tx ON oracle.ingestion_log(transaction_id);
