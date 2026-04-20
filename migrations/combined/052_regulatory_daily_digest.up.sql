-- Migration: 052_regulatory_daily_digest
-- Description: Daily digest aggregation table for regulatory audit reporting
-- Standards: ISO/IEC 27001 — audit record retention

CREATE TABLE IF NOT EXISTS shared.regulatory_daily_digest (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    digest_date     DATE NOT NULL UNIQUE,
    tenant_summary  JSONB NOT NULL,
    alert_summary   JSONB NOT NULL,
    cert_summary    JSONB NOT NULL,
    checkpoint_hash BYTEA,  -- from Improvement 4.3
    generated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_regulatory_digest_date ON shared.regulatory_daily_digest(digest_date DESC);

-- RLS: regulatory auditors read-only; service accounts write
ALTER TABLE shared.regulatory_daily_digest ENABLE ROW LEVEL SECURITY;

CREATE POLICY regulatory_digest_select_auditor ON shared.regulatory_daily_digest
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

CREATE POLICY regulatory_digest_all_service ON shared.regulatory_daily_digest
    FOR ALL USING (current_setting('app.current_role', true) IN ('service', 'baas_admin'));
