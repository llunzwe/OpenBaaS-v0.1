-- Combined Enterprise Enhancement Migration
-- Rolls up multiple source migrations into a single deployment.


-- >>> migrations/policy/009_policy_current_tables.up.sql
-- Policy Dual-Table Pattern (Current-State Mirrors)
-- Fixes FK integrity by providing stable single-row targets for hash-chained tables.

-- ============================================================================
-- Rules Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.rules_current AS
SELECT DISTINCT ON (id) *
FROM policy.rules
ORDER BY id, version DESC;

ALTER TABLE policy.rules_current ADD PRIMARY KEY (id);
ALTER TABLE policy.rules_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE policy.rules_current ALTER COLUMN tenant_id SET NOT NULL;
ALTER TABLE policy.rules_current ALTER COLUMN rule_type SET NOT NULL;
ALTER TABLE policy.rules_current ALTER COLUMN name SET NOT NULL;
ALTER TABLE policy.rules_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE policy.rules_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE policy.rules_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE policy.rules_current ALTER COLUMN row_hash SET NOT NULL;

CREATE OR REPLACE FUNCTION policy.sync_rules_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO policy.rules_current
    SELECT * FROM policy.rules WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        tenant_id = EXCLUDED.tenant_id,
        rule_type = EXCLUDED.rule_type,
        name = EXCLUDED.name,
        description = EXCLUDED.description,
        priority = EXCLUDED.priority,
        active = EXCLUDED.active,
        configuration = EXCLUDED.configuration,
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

DROP TRIGGER IF EXISTS rules_sync_current ON policy.rules;
CREATE TRIGGER rules_sync_current
    AFTER INSERT ON policy.rules
    FOR EACH ROW EXECUTE FUNCTION policy.sync_rules_current();

-- ============================================================================
-- RLS Policies
-- ============================================================================
ALTER TABLE policy.rules_current ENABLE ROW LEVEL SECURITY;

CREATE POLICY rules_current_tenant_isolation ON policy.rules_current
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY rules_current_admin_bypass ON policy.rules_current
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

ALTER TABLE policy.rules_current FORCE ROW LEVEL SECURITY;

-- ============================================================================
-- Fix FKs to use current tables
-- ============================================================================
ALTER TABLE policy.exceptions DROP CONSTRAINT IF EXISTS exceptions_rule_id_fkey;
ALTER TABLE policy.exceptions ADD CONSTRAINT exceptions_rule_id_fkey
    FOREIGN KEY (rule_id) REFERENCES policy.rules_current(id);

ALTER TABLE policy.sanctions_match_log DROP CONSTRAINT IF EXISTS sanctions_match_log_rule_id_fkey;
ALTER TABLE policy.sanctions_match_log ADD CONSTRAINT sanctions_match_log_rule_id_fkey
    FOREIGN KEY (rule_id) REFERENCES policy.rules_current(id);
-- <<< migrations/policy/009_policy_current_tables.up.sql


-- >>> migrations/oracle/008_oracle_current_tables.up.sql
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
-- <<< migrations/oracle/008_oracle_current_tables.up.sql


-- >>> migrations/compliance/011_compliance_current_tables.up.sql
-- Compliance Dual-Table Pattern (Current-State Mirrors)
-- Fixes FK integrity by providing stable single-row targets for hash-chained tables.

-- ============================================================================
-- Reports Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.reports_current AS
SELECT DISTINCT ON (id) *
FROM compliance.reports
ORDER BY id, version DESC;

ALTER TABLE compliance.reports_current ADD PRIMARY KEY (id);
ALTER TABLE compliance.reports_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE compliance.reports_current ALTER COLUMN tenant_id SET NOT NULL;
ALTER TABLE compliance.reports_current ALTER COLUMN report_type SET NOT NULL;
ALTER TABLE compliance.reports_current ALTER COLUMN title SET NOT NULL;
ALTER TABLE compliance.reports_current ALTER COLUMN format SET NOT NULL;
ALTER TABLE compliance.reports_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE compliance.reports_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE compliance.reports_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE compliance.reports_current ALTER COLUMN row_hash SET NOT NULL;

CREATE OR REPLACE FUNCTION compliance.sync_reports_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO compliance.reports_current
    SELECT * FROM compliance.reports WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        tenant_id = EXCLUDED.tenant_id,
        report_type = EXCLUDED.report_type,
        title = EXCLUDED.title,
        format = EXCLUDED.format,
        content = EXCLUDED.content,
        attestation_hash = EXCLUDED.attestation_hash,
        generated_by = EXCLUDED.generated_by,
        period_start = EXCLUDED.period_start,
        period_end = EXCLUDED.period_end,
        generation_duration_ms = EXCLUDED.generation_duration_ms,
        encryption_key_id = EXCLUDED.encryption_key_id,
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

DROP TRIGGER IF EXISTS reports_sync_current ON compliance.reports;
CREATE TRIGGER reports_sync_current
    AFTER INSERT ON compliance.reports
    FOR EACH ROW EXECUTE FUNCTION compliance.sync_reports_current();

-- ============================================================================
-- Fix FKs to use current tables
-- ============================================================================
ALTER TABLE compliance.attestations DROP CONSTRAINT IF EXISTS attestations_report_id_fkey;
ALTER TABLE compliance.attestations ADD CONSTRAINT attestations_report_id_fkey FOREIGN KEY (report_id) REFERENCES compliance.reports_current(id);

-- ============================================================================
-- RLS policies
-- ============================================================================
ALTER TABLE compliance.reports_current ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.reports_current FORCE ROW LEVEL SECURITY;

CREATE POLICY reports_current_tenant_isolation ON compliance.reports_current
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY reports_current_admin_bypass ON compliance.reports_current
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
-- <<< migrations/compliance/011_compliance_current_tables.up.sql

