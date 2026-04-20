-- Factory Missing Enterprise Tables
-- consortiums, organizations, channel_policies, channel_capabilities, system_channel,
-- channel_members, channel_join_requests, msp_configs, tls_ca_certificates, config_blocks

-- ============================================================================
-- Consortiums
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.consortiums (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                VARCHAR(128) NOT NULL UNIQUE,
    member_msp_ids      TEXT[] NOT NULL DEFAULT '{}',
    policies            JSONB NOT NULL DEFAULT '{}',
    channel_creation_policy JSONB NOT NULL DEFAULT '{}',
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_consortiums_status ON factory.consortiums(status, created_at);

-- ============================================================================
-- Organizations
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.organizations (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    msp_id              VARCHAR(64) NOT NULL UNIQUE,
    name                VARCHAR(128) NOT NULL,
    msp_config_bytes    BYTEA,
    msp_config_hash     BYTEA,
    policies            JSONB NOT NULL DEFAULT '{}',
    anchor_peers        JSONB NOT NULL DEFAULT '[]',
    tls_root_cert       TEXT,
    tls_intermediate_cert TEXT,
    channel_id          UUID REFERENCES factory.channels_current(id),
    type                VARCHAR(16) NOT NULL DEFAULT 'APPLICATION', -- APPLICATION, ORDERER
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_organizations_msp ON factory.organizations(msp_id, status);
CREATE INDEX IF NOT EXISTS idx_organizations_channel ON factory.organizations(channel_id, type);

-- ============================================================================
-- Channel Policies
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channel_policies (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      UUID NOT NULL REFERENCES factory.channels_current(id),
    policy_name     VARCHAR(64) NOT NULL,
    policy_type     VARCHAR(16) NOT NULL, -- SIGNATURE, IMPLICIT_META
    policy_value    BYTEA NOT NULL,
    mod_policy      VARCHAR(64) NOT NULL DEFAULT 'Admins',
    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channel_policies_unique ON factory.channel_policies(channel_id, policy_name);

-- ============================================================================
-- Channel Capabilities
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channel_capabilities (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          UUID NOT NULL REFERENCES factory.channels_current(id),
    capability_type     VARCHAR(64) NOT NULL, -- "Channel", "Orderer", "Application"
    version             VARCHAR(16) NOT NULL,
    required            BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channel_capabilities_unique ON factory.channel_capabilities(channel_id, capability_type, version);

-- ============================================================================
-- System Channel
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.system_channel (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          VARCHAR(64) NOT NULL UNIQUE,
    genesis_block_hash  BYTEA NOT NULL,
    genesis_block_bytes BYTEA,
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

-- ============================================================================
-- Channel Members (many-to-many junction)
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channel_members (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      UUID NOT NULL REFERENCES factory.channels_current(id),
    organization_id UUID NOT NULL REFERENCES factory.organizations(id),
    msp_id          VARCHAR(64) NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    joined_at       TIMESTAMPTZ,
    joined_by       TEXT,
    removed_at      TIMESTAMPTZ,
    removed_by      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channel_members_unique ON factory.channel_members(channel_id, organization_id);
CREATE INDEX IF NOT EXISTS idx_channel_members_status ON factory.channel_members(channel_id, status);

-- ============================================================================
-- Channel Join Requests
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channel_join_requests (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          UUID NOT NULL REFERENCES factory.channels_current(id),
    requester_msp_id    VARCHAR(64) NOT NULL,
    target_msp_id       VARCHAR(64) NOT NULL,
    status              VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    proposal_bytes      BYTEA,
    approvals           JSONB NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at         TIMESTAMPTZ,
    resolved_by         TEXT,
    resolution_reason   TEXT
);

CREATE INDEX IF NOT EXISTS idx_join_requests_channel ON factory.channel_join_requests(channel_id, status);
CREATE INDEX IF NOT EXISTS idx_join_requests_target ON factory.channel_join_requests(target_msp_id, status);

-- ============================================================================
-- MSP Configs
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.msp_configs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    msp_id              VARCHAR(64) NOT NULL,
    channel_id          UUID REFERENCES factory.channels_current(id),
    config_bytes        BYTEA NOT NULL,
    config_hash         BYTEA NOT NULL,
    version             INT NOT NULL DEFAULT 1,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_msp_configs_msp ON factory.msp_configs(msp_id, version DESC);

-- ============================================================================
-- TLS CA Certificates
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.tls_ca_certificates (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    msp_id              VARCHAR(64) NOT NULL,
    channel_id          UUID REFERENCES factory.channels_current(id),
    certificate_pem     TEXT NOT NULL,
    certificate_hash    BYTEA NOT NULL,
    is_intermediate     BOOLEAN NOT NULL DEFAULT false,
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at          TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_tls_ca_msp ON factory.tls_ca_certificates(msp_id, is_intermediate);

-- ============================================================================
-- Config Blocks
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.config_blocks (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          UUID NOT NULL REFERENCES factory.channels_current(id),
    block_number        BIGINT NOT NULL,
    block_hash          BYTEA NOT NULL,
    block_bytes         BYTEA NOT NULL,
    config_hash         BYTEA NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_config_blocks_unique ON factory.config_blocks(channel_id, block_number);
