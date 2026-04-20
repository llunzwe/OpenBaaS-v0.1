-- Policy Missing Enterprise Tables
-- rate_limit_windows, value_threshold_ledger, sanctions_list_sources,
-- sanctions_match_log, emergency_freeze_log, policy_evaluation_context

-- ============================================================================
-- Rate Limit Windows (sliding window implementation)
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.rate_limit_windows (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    identity_id     VARCHAR(64),
    rule_id         UUID NOT NULL REFERENCES policy.rules(id),
    scope_key       VARCHAR(256) NOT NULL,
    window_start    TIMESTAMPTZ NOT NULL,
    window_end      TIMESTAMPTZ NOT NULL,
    request_count   BIGINT NOT NULL DEFAULT 0,
    byte_count      BIGINT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_rate_limit_windows_lookup ON policy.rate_limit_windows(tenant_id, rule_id, scope_key, window_end);
CREATE INDEX IF NOT EXISTS idx_rate_limit_windows_cleanup ON policy.rate_limit_windows(window_end);

-- ============================================================================
-- Value Threshold Ledger (daily cumulative tracking)
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.value_threshold_ledger (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    rule_id         UUID NOT NULL REFERENCES policy.rules(id),
    identity_id     VARCHAR(64),
    currency_code   VARCHAR(3) NOT NULL,
    daily_total     BIGINT NOT NULL DEFAULT 0,
    date            DATE NOT NULL,
    last_updated    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_value_threshold_ledger_unique ON policy.value_threshold_ledger(tenant_id, rule_id, identity_id, currency_code, date);
CREATE INDEX IF NOT EXISTS idx_value_threshold_ledger_date ON policy.value_threshold_ledger(tenant_id, date DESC);

-- ============================================================================
-- Sanctions List Sources
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.sanctions_list_sources (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    list_source     VARCHAR(32) NOT NULL UNIQUE,
    list_name       VARCHAR(128) NOT NULL,
    list_category   VARCHAR(64) NOT NULL,
    url             VARCHAR(512),
    format          VARCHAR(16) NOT NULL DEFAULT 'CSV',
    refresh_interval_hours INT NOT NULL DEFAULT 24,
    last_imported_at TIMESTAMPTZ,
    last_import_status VARCHAR(16),
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sanctions_sources_active ON policy.sanctions_list_sources(active, last_imported_at);

-- ============================================================================
-- Sanctions Match Log
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.sanctions_match_log (
    id                  BIGSERIAL PRIMARY KEY,
    identifier          VARCHAR(256) NOT NULL,
    identifier_type     VARCHAR(32) NOT NULL,
    list_source         VARCHAR(32) NOT NULL,
    list_version        VARCHAR(32),
    matched_transaction_id VARCHAR(128),
    tenant_id           VARCHAR(64) NOT NULL,
    confidence_score    INT NOT NULL DEFAULT 0,
    match_type          VARCHAR(16) NOT NULL DEFAULT 'EXACT',
    matched_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    blocked             BOOLEAN NOT NULL DEFAULT false,
    rule_id             UUID REFERENCES policy.rules(id),
    metadata            JSONB NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_sanctions_match_tenant ON policy.sanctions_match_log(tenant_id, matched_at);
CREATE INDEX IF NOT EXISTS idx_sanctions_match_transaction ON policy.sanctions_match_log(matched_transaction_id);
CREATE INDEX IF NOT EXISTS idx_sanctions_match_identifier ON policy.sanctions_match_log(identifier, list_source);
CREATE INDEX IF NOT EXISTS idx_sanctions_match_time ON policy.sanctions_match_log USING BRIN(matched_at);

-- ============================================================================
-- Emergency Freeze Log
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.emergency_freeze_log (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    freeze_id       VARCHAR(64) NOT NULL UNIQUE,
    scope           VARCHAR(16) NOT NULL, -- tenant, channel, global, chaincode
    scope_id        VARCHAR(64) NOT NULL,
    reason          TEXT NOT NULL,
    authorized_by   TEXT NOT NULL,
    effective_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ,
    lifted_at       TIMESTAMPTZ,
    lifted_by       TEXT,
    lift_reason     TEXT,
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_freeze_log_scope ON policy.emergency_freeze_log(scope, scope_id, active);
CREATE INDEX IF NOT EXISTS idx_freeze_log_active ON policy.emergency_freeze_log(active, effective_at)
    WHERE active = true;

-- ============================================================================
-- Policy Evaluation Context (for replay and audit)
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.policy_evaluation_context (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               VARCHAR(64) NOT NULL,
    transaction_id          VARCHAR(128) NOT NULL,
    transaction_envelope    BYTEA,
    read_write_set          BYTEA,
    transient_map           JSONB NOT NULL DEFAULT '{}',
    proposal_response_payload BYTEA,
    endorsements            JSONB NOT NULL DEFAULT '[]',
    creator_certificate     TEXT,
    creator_msp_id          VARCHAR(64),
    creator_ou              VARCHAR(128),
    creator_department      VARCHAR(128),
    creator_attributes      JSONB NOT NULL DEFAULT '{}',
    channel_id              VARCHAR(64),
    chaincode_id            VARCHAR(64),
    function                VARCHAR(128),
    args                    JSONB NOT NULL DEFAULT '[]',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_evaluation_context_tx ON policy.policy_evaluation_context(transaction_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_evaluation_context_tenant ON policy.policy_evaluation_context(tenant_id, created_at);

-- ============================================================================
-- Fix decisions hash chain + partition support
-- ============================================================================
-- Add tenant_id to decisions if missing (should already exist)
-- Add channel_id, chaincode_id, function for analytics
ALTER TABLE policy.decisions ADD COLUMN IF NOT EXISTS channel_id VARCHAR(64);
ALTER TABLE policy.decisions ADD COLUMN IF NOT EXISTS chaincode_id VARCHAR(64);
ALTER TABLE policy.decisions ADD COLUMN IF NOT EXISTS function VARCHAR(128);
ALTER TABLE policy.decisions ADD COLUMN IF NOT EXISTS evaluated_by TEXT;
ALTER TABLE policy.decisions ADD COLUMN IF NOT EXISTS evaluation_context_hash BYTEA;

-- Update hash trigger to use per-tenant ordering instead of global
CREATE OR REPLACE FUNCTION policy.compute_decision_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM policy.decisions
    WHERE tenant_id = NEW.tenant_id
      AND id < NEW.id
    ORDER BY id DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.transaction_id, '') ||
        COALESCE(NEW.decision::text, '') ||
        COALESCE(NEW.violated_rule_id::text, '') ||
        COALESCE(NEW.violation_code, '') ||
        COALESCE(NEW.justification, '') ||
        NEW.latency_micros::text ||
        COALESCE(NEW.policy_set_version::text, '') ||
        NEW.cache_hit::text ||
        NEW.version::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.function, '') ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- ============================================================================
-- RLS on new tables
-- ============================================================================
ALTER TABLE policy.rate_limit_windows ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy.value_threshold_ledger ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy.sanctions_match_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy.emergency_freeze_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE policy.policy_evaluation_context ENABLE ROW LEVEL SECURITY;

CREATE POLICY rate_limit_tenant_isolation ON policy.rate_limit_windows
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY value_ledger_tenant_isolation ON policy.value_threshold_ledger
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY sanctions_match_tenant_isolation ON policy.sanctions_match_log
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY freeze_log_tenant_isolation ON policy.emergency_freeze_log
    FOR ALL USING (scope_id = current_setting('app.current_tenant', true));

CREATE POLICY evaluation_context_tenant_isolation ON policy.policy_evaluation_context
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

-- Admin bypass
CREATE POLICY sanctions_match_admin_bypass ON policy.sanctions_match_log
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY freeze_log_admin_bypass ON policy.emergency_freeze_log
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
