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
