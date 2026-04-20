-- Network Factory Schema Initialization
-- Topology Orchestrator for Hyperledger Fabric infrastructure

CREATE SCHEMA IF NOT EXISTS factory;

-- ---------------------------------------------------------------------------
-- Channels: Ledger provisioning records
-- ---------------------------------------------------------------------------
CREATE TABLE factory.channels (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      VARCHAR(64) NOT NULL UNIQUE,
    consortium_name VARCHAR(128) NOT NULL,
    member_msp_ids  TEXT[] NOT NULL,
    endorsement_policy TEXT NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'PENDING_GEN',
    genesis_block_hash BYTEA,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE UNIQUE INDEX idx_channels_channel_current ON factory.channels(channel_id, version DESC);
CREATE INDEX idx_channels_status ON factory.channels(status, created_at);

-- ---------------------------------------------------------------------------
-- Peer Topology: Geographical and logical placement of peers
-- ---------------------------------------------------------------------------
CREATE TABLE factory.peer_topology (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      UUID NOT NULL REFERENCES factory.channels(id),
    msp_id          VARCHAR(64) NOT NULL,
    host            VARCHAR(256) NOT NULL,
    port            INT NOT NULL,
    location        VARCHAR(32) NOT NULL, -- Rackzar, TelOne, Third-Site
    role            VARCHAR(16) NOT NULL DEFAULT 'committing', -- anchor, committing, endorsing

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX idx_peer_topology_channel ON factory.peer_topology(channel_id, role);

-- ---------------------------------------------------------------------------
-- Provisioning Tasks: Durable state machine for channel creation
-- ---------------------------------------------------------------------------
CREATE TABLE factory.provisioning_tasks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      UUID REFERENCES factory.channels(id),
    operation_type  VARCHAR(32) NOT NULL, -- CREATE_CHANNEL, ADD_PEER, UPDATE_CONFIG
    status          VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    idempotency_key VARCHAR(64) NOT NULL UNIQUE,
    error_message   TEXT,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at    TIMESTAMPTZ,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX idx_provisioning_tasks_status ON factory.provisioning_tasks(status, started_at);
CREATE INDEX idx_provisioning_tasks_idempotency ON factory.provisioning_tasks(idempotency_key);

-- ---------------------------------------------------------------------------
-- Genesis Blocks: Immutable archive of channel genesis blocks
-- ---------------------------------------------------------------------------
CREATE TABLE factory.genesis_blocks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      UUID NOT NULL REFERENCES factory.channels(id),
    block_hash      BYTEA NOT NULL,
    block_bytes     BYTEA NOT NULL,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE UNIQUE INDEX idx_genesis_blocks_channel ON factory.genesis_blocks(channel_id);
