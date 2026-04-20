-- Migration: REST Gateway webhook subscriptions
-- Creates the shared.webhook_subscriptions table for async webhook notifications.

CREATE TABLE IF NOT EXISTS shared.webhook_subscriptions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     VARCHAR(64) NOT NULL,
    channel_id    VARCHAR(64),
    chaincode_id  VARCHAR(64),
    url           VARCHAR(512) NOT NULL,
    secret_hash   BYTEA,
    event_types   TEXT[] NOT NULL DEFAULT '{}',
    active        BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_webhook_subscriptions_tenant_active ON shared.webhook_subscriptions(tenant_id, active);
