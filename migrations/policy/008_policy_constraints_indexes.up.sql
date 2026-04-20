-- Policy CHECK Constraints and Missing Indexes

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE policy.rules ADD CONSTRAINT chk_rules_priority_range
    CHECK (priority >= 0 AND priority <= 1000);

ALTER TABLE policy.exceptions ADD CONSTRAINT chk_exceptions_valid_window
    CHECK (valid_until > valid_from);

ALTER TABLE policy.sanctions_list_sources ADD CONSTRAINT chk_refresh_interval
    CHECK (refresh_interval_hours > 0);

ALTER TABLE policy.sanctions_match_log ADD CONSTRAINT chk_confidence_score
    CHECK (confidence_score >= 0 AND confidence_score <= 100);

-- ============================================================================
-- Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_decisions_tenant_evaluated ON policy.decisions(tenant_id, evaluated_at, decision);
CREATE INDEX IF NOT EXISTS idx_decisions_denied_lookup ON policy.decisions(tenant_id, violated_rule_id, evaluated_at)
    WHERE decision = 'DENY';
CREATE INDEX IF NOT EXISTS idx_decisions_tx_lookup ON policy.decisions(transaction_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_decisions_channel ON policy.decisions(channel_id, chaincode_id, evaluated_at);
CREATE INDEX IF NOT EXISTS idx_decisions_time_brin ON policy.decisions USING BRIN(evaluated_at);

CREATE INDEX IF NOT EXISTS idx_rules_active_priority ON policy.rules(tenant_id, active, priority DESC)
    WHERE active = true;
CREATE INDEX IF NOT EXISTS idx_rules_type ON policy.rules(tenant_id, rule_type, active);

CREATE INDEX IF NOT EXISTS idx_policy_sets_tenant ON policy.policy_sets(tenant_id, version DESC);

CREATE INDEX IF NOT EXISTS idx_exceptions_valid_window ON policy.exceptions(rule_id, valid_from, valid_until)
    WHERE active = true;
CREATE INDEX IF NOT EXISTS idx_exceptions_tenant ON policy.exceptions(tenant_id, valid_from, valid_until)
    WHERE active = true;

CREATE INDEX IF NOT EXISTS idx_sanctions_identifier ON policy.sanctions(identifier_hash, list_source, active)
    WHERE identifier_hash IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_sanctions_version ON policy.sanctions(list_source, list_version, active);
CREATE INDEX IF NOT EXISTS idx_sanctions_active_lookup ON policy.sanctions(identifier, list_source)
    WHERE active = true;

CREATE INDEX IF NOT EXISTS idx_rate_limit_cleanup ON policy.rate_limit_windows(window_end);

CREATE INDEX IF NOT EXISTS idx_value_ledger_recent ON policy.value_threshold_ledger(tenant_id, date DESC);

CREATE INDEX IF NOT EXISTS idx_sanctions_match_blocked ON policy.sanctions_match_log(blocked, matched_at)
    WHERE blocked = true;

CREATE INDEX IF NOT EXISTS idx_freeze_log_active ON policy.emergency_freeze_log(scope, scope_id, active)
    WHERE active = true;

-- GIN indexes for JSONB
CREATE INDEX IF NOT EXISTS idx_rules_configuration ON policy.rules USING GIN(configuration);
CREATE INDEX IF NOT EXISTS idx_evaluation_context_attrs ON policy.policy_evaluation_context USING GIN(creator_attributes);
