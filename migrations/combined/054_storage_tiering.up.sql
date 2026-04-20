-- Migration: 054_storage_tiering
-- Description: Hot/warm/cold storage tiering for 7-year retention
-- Standards: ISO/IEC 27001 (data retention), regulatory record-keeping directives

CREATE TYPE storage_tier AS ENUM ('hot', 'warm', 'cold');

CREATE TABLE IF NOT EXISTS shared.storage_tier_registry (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    table_name      VARCHAR(128) NOT NULL,
    partition_key   VARCHAR(64) NOT NULL,
    partition_value VARCHAR(64) NOT NULL,
    tier            storage_tier NOT NULL DEFAULT 'hot',
    location        VARCHAR(512) NOT NULL,  -- PostgreSQL table or MinIO path
    compressed_size BIGINT,
    original_size   BIGINT,
    moved_at        TIMESTAMPTZ,
    moved_by        TEXT,
    checksum        BYTEA,
    retention_until DATE NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Index for tier-based archival queries
CREATE INDEX IF NOT EXISTS idx_storage_tier_registry_tier_retention
    ON shared.storage_tier_registry(tier, retention_until);

-- Index for table-level restore queries
CREATE INDEX IF NOT EXISTS idx_storage_tier_registry_table_partition
    ON shared.storage_tier_registry(table_name, partition_value);

-- Partial index: hot data (fast lookup)
CREATE INDEX IF NOT EXISTS idx_storage_tier_registry_hot
    ON shared.storage_tier_registry(table_name, partition_value)
    WHERE tier = 'hot';

-- RLS: service accounts full access; auditors read-only
ALTER TABLE shared.storage_tier_registry ENABLE ROW LEVEL SECURITY;

CREATE POLICY storage_tier_registry_select_auditor ON shared.storage_tier_registry
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso'));

CREATE POLICY storage_tier_registry_all_service ON shared.storage_tier_registry
    FOR ALL USING (current_setting('app.current_role', true) IN ('service', 'baas_admin'));
