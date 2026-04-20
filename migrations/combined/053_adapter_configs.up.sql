-- Migration: 053_adapter_configs
-- Description: Oracle Gateway adapter configuration registry
-- Standards: ISO/IEC 27001 — configuration management

CREATE TABLE IF NOT EXISTS oracle.adapter_configs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    adapter_type    VARCHAR(64) NOT NULL,
    name            VARCHAR(128) NOT NULL,
    configuration   JSONB NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_adapter_configs_type ON oracle.adapter_configs(adapter_type, active);

-- RLS: service accounts manage; auditors read
ALTER TABLE oracle.adapter_configs ENABLE ROW LEVEL SECURITY;

CREATE POLICY adapter_configs_select_auditor ON oracle.adapter_configs
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso', 'oracle_adapter'));

CREATE POLICY adapter_configs_all_service ON oracle.adapter_configs
    FOR ALL USING (current_setting('app.current_role', true) IN ('service', 'baas_admin'));
