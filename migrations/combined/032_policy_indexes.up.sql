-- Policy Engine Performance and Compliance Indexes

-- ---------------------------------------------------------------------------
-- Decision high-volume indexes
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_decisions_tenant_evaluated
    ON policy.decisions(tenant_id, evaluated_at, decision);

CREATE INDEX IF NOT EXISTS idx_decisions_denied_lookup
    ON policy.decisions(tenant_id, violated_rule_id, evaluated_at)
    WHERE decision = 'DENY';

-- ---------------------------------------------------------------------------
-- Rule operational indexes
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_rules_active_priority
    ON policy.rules(tenant_id, active, priority DESC)
    WHERE active = true;

-- ---------------------------------------------------------------------------
-- Exception validity window
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_exceptions_valid_window
    ON policy.exceptions(rule_id, valid_from, valid_until)
    WHERE active = true;

-- ---------------------------------------------------------------------------
-- RLS on policy tables
-- ---------------------------------------------------------------------------
ALTER TABLE policy.rules ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy.decisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy.exceptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy.policy_sets ENABLE ROW LEVEL SECURITY;

CREATE POLICY rules_tenant_isolation ON policy.rules
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY decisions_tenant_isolation ON policy.decisions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY exceptions_tenant_isolation ON policy.exceptions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY policy_sets_tenant_isolation ON policy.policy_sets
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

-- Provider admin bypass
CREATE POLICY rules_admin_bypass ON policy.rules
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY decisions_admin_bypass ON policy.decisions
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY exceptions_admin_bypass ON policy.exceptions
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY policy_sets_admin_bypass ON policy.policy_sets
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
