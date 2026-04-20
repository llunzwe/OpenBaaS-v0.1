-- Migration: 051_regulatory_webhooks
-- Description: Regulatory webhook subscriptions for audit push notifications
-- Standards: ISO/IEC 27001 — secure notification channels

CREATE TABLE IF NOT EXISTS shared.regulatory_webhook_subscriptions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscriber_id   VARCHAR(64) NOT NULL,  -- Auditor institution code
    url             VARCHAR(512) NOT NULL,
    event_types     TEXT[] NOT NULL,
    secret_hash     BYTEA NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_regulatory_webhooks_subscriber ON shared.regulatory_webhook_subscriptions(subscriber_id, active);
CREATE INDEX IF NOT EXISTS idx_regulatory_webhooks_event_types ON shared.regulatory_webhook_subscriptions USING gin(event_types);

-- RLS: regulatory auditors read; service accounts manage
ALTER TABLE shared.regulatory_webhook_subscriptions ENABLE ROW LEVEL SECURITY;

CREATE POLICY regulatory_webhooks_select_auditor ON shared.regulatory_webhook_subscriptions
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'regulator', 'baas_admin', 'baas_ciso'));

CREATE POLICY regulatory_webhooks_all_service ON shared.regulatory_webhook_subscriptions
    FOR ALL USING (current_setting('app.current_role', true) IN ('service', 'baas_admin'));
