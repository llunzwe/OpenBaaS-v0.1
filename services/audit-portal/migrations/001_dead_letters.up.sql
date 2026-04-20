CREATE SCHEMA IF NOT EXISTS audit_portal;

CREATE TABLE IF NOT EXISTS audit_portal.dead_letters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id TEXT NOT NULL,
    url TEXT NOT NULL,
    event_type TEXT NOT NULL,
    payload BYTEA,
    reason TEXT NOT NULL,
    status_code INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    retry_count INT NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMPTZ
);
