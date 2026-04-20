-- Oracle Dual-Table Pattern (Current-State Mirror)
-- Fixes FK integrity by providing stable single-row targets for hash-chained tables.

-- ============================================================================
-- Sources Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.sources_current AS
SELECT DISTINCT ON (id) *
FROM oracle.sources
ORDER BY id, version DESC;

ALTER TABLE oracle.sources_current ADD COLUMN IF NOT EXISTS tenant_id VARCHAR(64);

ALTER TABLE oracle.sources_current ADD PRIMARY KEY (id);
ALTER TABLE oracle.sources_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE oracle.sources_current ALTER COLUMN name SET NOT NULL;
ALTER TABLE oracle.sources_current ALTER COLUMN source_type SET NOT NULL;
ALTER TABLE oracle.sources_current ALTER COLUMN status SET NOT NULL;
ALTER TABLE oracle.sources_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE oracle.sources_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE oracle.sources_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE oracle.sources_current ALTER COLUMN row_hash SET NOT NULL;

CREATE OR REPLACE FUNCTION oracle.sync_sources_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO oracle.sources_current
    SELECT * FROM oracle.sources WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        name = EXCLUDED.name,
        endpoint = EXCLUDED.endpoint,
        source_type = EXCLUDED.source_type,
        public_key = EXCLUDED.public_key,
        status = EXCLUDED.status,
        signature_scheme = EXCLUDED.signature_scheme,
        rate_limit_per_second = EXCLUDED.rate_limit_per_second,
        last_heartbeat = EXCLUDED.last_heartbeat,
        registered_by = EXCLUDED.registered_by,
        description = EXCLUDED.description,
        authorized_channels = EXCLUDED.authorized_channels,
        authorized_chaincodes = EXCLUDED.authorized_chaincodes,
        version = EXCLUDED.version,
        created_at = EXCLUDED.created_at,
        created_by = EXCLUDED.created_by,
        updated_at = EXCLUDED.updated_at,
        updated_by = EXCLUDED.updated_by,
        prev_hash = EXCLUDED.prev_hash,
        row_hash = EXCLUDED.row_hash;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS sources_sync_current ON oracle.sources;
CREATE TRIGGER sources_sync_current
    AFTER INSERT ON oracle.sources
    FOR EACH ROW EXECUTE FUNCTION oracle.sync_sources_current();

-- ============================================================================
-- Fix FKs to use current tables
-- ============================================================================
ALTER TABLE oracle.sequence_ledgers DROP CONSTRAINT IF EXISTS sequence_ledgers_source_id_fkey;
ALTER TABLE oracle.sequence_ledgers ADD CONSTRAINT sequence_ledgers_source_id_fkey
    FOREIGN KEY (source_id) REFERENCES oracle.sources_current(id);

ALTER TABLE oracle.ingestion_log DROP CONSTRAINT IF EXISTS ingestion_log_source_id_fkey;
ALTER TABLE oracle.ingestion_log ADD CONSTRAINT ingestion_log_source_id_fkey
    FOREIGN KEY (source_id) REFERENCES oracle.sources_current(id);

ALTER TABLE oracle.sequence_gaps DROP CONSTRAINT IF EXISTS sequence_gaps_source_id_fkey;
ALTER TABLE oracle.sequence_gaps ADD CONSTRAINT sequence_gaps_source_id_fkey
    FOREIGN KEY (source_id) REFERENCES oracle.sources_current(id);

ALTER TABLE oracle.verification_failures DROP CONSTRAINT IF EXISTS verification_failures_source_id_fkey;
ALTER TABLE oracle.verification_failures ADD CONSTRAINT verification_failures_source_id_fkey
    FOREIGN KEY (source_id) REFERENCES oracle.sources_current(id);

-- ============================================================================
-- RLS
-- ============================================================================
ALTER TABLE oracle.sources_current ENABLE ROW LEVEL SECURITY;

CREATE POLICY sources_current_tenant_isolation ON oracle.sources_current
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY sources_current_admin_bypass ON oracle.sources_current
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

ALTER TABLE oracle.sources_current FORCE ROW LEVEL SECURITY;

-- ============================================================================
-- Fix RLS on price feeds and exchange rates (use sources_current for tenant lookup)
-- ============================================================================
DROP POLICY IF EXISTS oracle_price_feeds_global ON oracle.oracle_price_feeds;
CREATE POLICY oracle_price_feeds_tenant_isolation ON oracle.oracle_price_feeds
    FOR ALL USING (
        source_id IN (
            SELECT id FROM oracle.sources_current
            WHERE tenant_id IS NULL
               OR tenant_id = current_setting('app.current_tenant', true)
        )
    );

DROP POLICY IF EXISTS oracle_exchange_rates_tenant_isolation ON oracle.oracle_exchange_rates;
CREATE POLICY oracle_exchange_rates_tenant_isolation ON oracle.oracle_exchange_rates
    FOR ALL USING (
        source_id IN (
            SELECT id FROM oracle.sources_current
            WHERE tenant_id IS NULL
               OR tenant_id = current_setting('app.current_tenant', true)
        )
    );
