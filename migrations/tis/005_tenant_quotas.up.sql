-- Tenant Resource Quotas and Tier Definitions
-- ---------------------------------------------------------------------------
-- Quota profiles per tenant (mutable current-state table)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.tenant_quotas (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID NOT NULL UNIQUE,
    max_peers               INT NOT NULL DEFAULT 2,
    max_channels            INT NOT NULL DEFAULT 1,
    max_chaincodes          INT NOT NULL DEFAULT 5,
    max_identities          INT NOT NULL DEFAULT 10,
    storage_gb_quota        INT NOT NULL DEFAULT 50,
    tx_per_second_limit     INT NOT NULL DEFAULT 10,
    api_calls_per_minute    INT NOT NULL DEFAULT 100,
    max_oracle_sources      INT NOT NULL DEFAULT 2,
    max_concurrent_evaluations INT NOT NULL DEFAULT 50,
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by              TEXT NOT NULL DEFAULT 'system'
);

COMMENT ON TABLE tis.tenant_quotas IS
    'Current-state quota table for FK targets and fast lookups. Mutable.';

CREATE INDEX IF NOT EXISTS idx_tenant_quotas_lookup ON tis.tenant_quotas(tenant_id);

-- ---------------------------------------------------------------------------
-- Quota history (append-only audit of every change)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.quota_history (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID NOT NULL,
    max_peers               INT NOT NULL,
    max_channels            INT NOT NULL,
    max_chaincodes          INT NOT NULL,
    max_identities          INT NOT NULL,
    storage_gb_quota        INT NOT NULL,
    tx_per_second_limit     INT NOT NULL,
    api_calls_per_minute    INT NOT NULL,
    max_oracle_sources      INT NOT NULL,
    max_concurrent_evaluations INT NOT NULL,
    changed_by              TEXT NOT NULL,
    change_reason           TEXT,
    prev_hash               BYTEA,
    row_hash                BYTEA NOT NULL DEFAULT '\x00',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_quota_history_tenant ON tis.quota_history(tenant_id, created_at);

-- Hash-chain trigger for quota_history
CREATE OR REPLACE FUNCTION tis.compute_quota_history_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM tis.quota_history
    WHERE tenant_id = NEW.tenant_id
      AND created_at < NEW.created_at
    ORDER BY created_at DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id::text, '') ||
        NEW.max_peers::text ||
        NEW.max_channels::text ||
        NEW.max_chaincodes::text ||
        NEW.max_identities::text ||
        NEW.storage_gb_quota::text ||
        NEW.tx_per_second_limit::text ||
        NEW.api_calls_per_minute::text ||
        NEW.max_oracle_sources::text ||
        NEW.max_concurrent_evaluations::text ||
        COALESCE(NEW.changed_by, '') ||
        COALESCE(NEW.change_reason, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS quota_history_hash_chain ON tis.quota_history;
CREATE TRIGGER quota_history_hash_chain
    BEFORE INSERT ON tis.quota_history
    FOR EACH ROW EXECUTE FUNCTION tis.compute_quota_history_hash();

DROP TRIGGER IF EXISTS quota_history_prevent_update ON tis.quota_history;
CREATE TRIGGER quota_history_prevent_update
    BEFORE UPDATE ON tis.quota_history
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS quota_history_prevent_delete ON tis.quota_history;
CREATE TRIGGER quota_history_prevent_delete
    BEFORE DELETE ON tis.quota_history
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Tier definitions (template quotas)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.tier_definitions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tier_name               VARCHAR(32) NOT NULL UNIQUE,
    max_peers               INT NOT NULL DEFAULT 2,
    max_channels            INT NOT NULL DEFAULT 1,
    max_chaincodes          INT NOT NULL DEFAULT 5,
    max_identities          INT NOT NULL DEFAULT 10,
    storage_gb_quota        INT NOT NULL DEFAULT 50,
    tx_per_second_limit     INT NOT NULL DEFAULT 10,
    api_calls_per_minute    INT NOT NULL DEFAULT 100,
    max_oracle_sources      INT NOT NULL DEFAULT 2,
    max_concurrent_evaluations INT NOT NULL DEFAULT 50,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed tier definitions
INSERT INTO tis.tier_definitions
    (tier_name, max_peers, max_channels, max_chaincodes, max_identities,
     storage_gb_quota, tx_per_second_limit, api_calls_per_minute,
     max_oracle_sources, max_concurrent_evaluations)
VALUES
    ('STARTER',      2, 1,  5,  10,  50,   10,  100,  2,  50),
    ('STANDARD',     4, 2, 10,  50, 200,   50,  500,  5, 200),
    ('PREMIUM',      8, 4, 25, 200, 500,  200, 2000, 10, 500),
    ('ENTERPRISE',  16, 8, 50, 500, 2000, 1000, 10000, 25, 2000),
    ('SOVEREIGN',   32, 16, 100, 1000, 10000, 5000, 50000, 50, 10000)
ON CONFLICT (tier_name) DO NOTHING;
