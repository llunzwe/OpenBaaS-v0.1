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
