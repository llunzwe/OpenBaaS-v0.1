-- Shared Operational Tables
-- Cross-service infrastructure for idempotency, sagas, scheduling, notifications, etc.

-- ============================================================================
-- Idempotency Keys
-- ============================================================================
CREATE TABLE IF NOT EXISTS shared.idempotency_keys (
    idempotency_key     VARCHAR(128) PRIMARY KEY,
    service             VARCHAR(32) NOT NULL,
    request_hash        BYTEA NOT NULL,
    response_payload    BYTEA,
    status              VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at        TIMESTAMPTZ,
    correlation_id      VARCHAR(64),
    tenant_id           VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_idempotency_expires ON shared.idempotency_keys(expires_at);
CREATE INDEX IF NOT EXISTS idx_idempotency_service ON shared.idempotency_keys(service, status, created_at);
CREATE INDEX IF NOT EXISTS idx_idempotency_tenant ON shared.idempotency_keys(tenant_id, created_at);

-- ============================================================================
-- Saga / Workflow State
-- ============================================================================
CREATE TABLE IF NOT EXISTS shared.saga_state (
    saga_id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    saga_type           VARCHAR(64) NOT NULL,
    status              VARCHAR(16) NOT NULL DEFAULT 'RUNNING',
    current_step        INT NOT NULL DEFAULT 0,
    total_steps         INT NOT NULL DEFAULT 0,
    steps               JSONB NOT NULL DEFAULT '[]',
    context             JSONB NOT NULL DEFAULT '{}',
    compensation_context JSONB NOT NULL DEFAULT '{}',
    error_message       TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at        TIMESTAMPTZ,
    tenant_id           VARCHAR(64),
    correlation_id      VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_saga_status ON shared.saga_state(status, saga_type, created_at);
CREATE INDEX IF NOT EXISTS idx_saga_tenant ON shared.saga_state(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_saga_correlation ON shared.saga_state(correlation_id);

-- ============================================================================
-- Scheduled Jobs / Cron Tasks
-- ============================================================================
CREATE TABLE IF NOT EXISTS shared.scheduled_jobs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_name            VARCHAR(128) NOT NULL UNIQUE,
    job_type            VARCHAR(64) NOT NULL,
    cron_expression     VARCHAR(64),
    payload             JSONB NOT NULL DEFAULT '{}',
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    last_run_at         TIMESTAMPTZ,
    last_run_status     VARCHAR(16),
    last_run_error      TEXT,
    next_run_at         TIMESTAMPTZ,
    run_count           INT NOT NULL DEFAULT 0,
    failure_count       INT NOT NULL DEFAULT 0,
    timeout_seconds     INT NOT NULL DEFAULT 300,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system',
    tenant_id           VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_scheduled_jobs_next_run ON shared.scheduled_jobs(next_run_at, status)
    WHERE status = 'ACTIVE';
CREATE INDEX IF NOT EXISTS idx_scheduled_jobs_tenant ON shared.scheduled_jobs(tenant_id, job_type);

-- ============================================================================
-- Notification Queue
-- ============================================================================
CREATE TABLE IF NOT EXISTS shared.notification_queue (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           VARCHAR(64),
    notification_type   VARCHAR(32) NOT NULL, -- "EMAIL", "SMS", "WEBHOOK", "SLACK"
    recipient           VARCHAR(256) NOT NULL,
    subject             VARCHAR(512),
    body                TEXT,
    payload             JSONB NOT NULL DEFAULT '{}',
    priority            INT NOT NULL DEFAULT 100,
    status              VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    retry_count         INT NOT NULL DEFAULT 0,
    max_retries         INT NOT NULL DEFAULT 3,
    next_retry_at       TIMESTAMPTZ,
    sent_at             TIMESTAMPTZ,
    delivered_at        TIMESTAMPTZ,
    error_message       TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    correlation_id      VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_notification_pending ON shared.notification_queue(status, next_retry_at, priority)
    WHERE status IN ('PENDING', 'FAILED');
CREATE INDEX IF NOT EXISTS idx_notification_tenant ON shared.notification_queue(tenant_id, status, created_at);

-- ============================================================================
-- Webhook Subscriptions
-- ============================================================================
CREATE TABLE IF NOT EXISTS shared.webhook_subscriptions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           VARCHAR(64) NOT NULL,
    name                VARCHAR(128) NOT NULL,
    url                 VARCHAR(512) NOT NULL,
    secret_hash         BYTEA,
    event_types         TEXT[] NOT NULL DEFAULT '{}',
    channel_id          VARCHAR(64),
    chaincode_id        VARCHAR(64),
    active              BOOLEAN NOT NULL DEFAULT true,
    delivery_count      INT NOT NULL DEFAULT 0,
    failure_count       INT NOT NULL DEFAULT 0,
    last_delivered_at   TIMESTAMPTZ,
    last_failure_at     TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_webhook_tenant ON shared.webhook_subscriptions(tenant_id, active);
CREATE INDEX IF NOT EXISTS idx_webhook_events ON shared.webhook_subscriptions USING GIN(event_types);

-- ============================================================================
-- API Request Log
-- ============================================================================
CREATE TABLE IF NOT EXISTS shared.api_request_log (
    id                  BIGSERIAL PRIMARY KEY,
    tenant_id           VARCHAR(64),
    identity_id         VARCHAR(64),
    service_name        VARCHAR(32) NOT NULL,
    method              VARCHAR(16) NOT NULL,
    path                VARCHAR(512) NOT NULL,
    status_code         INT,
    request_size_bytes  INT,
    response_size_bytes INT,
    latency_ms          INT,
    ip_address          INET,
    user_agent          VARCHAR(512),
    correlation_id      VARCHAR(64),
    idempotency_key     VARCHAR(128),
    error_code          VARCHAR(64),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_api_log_tenant ON shared.api_request_log(tenant_id, created_at);
CREATE INDEX IF NOT EXISTS idx_api_log_service ON shared.api_request_log(service_name, status_code, created_at);
CREATE INDEX IF NOT EXISTS idx_api_log_correlation ON shared.api_request_log(correlation_id);
CREATE INDEX IF NOT EXISTS idx_api_log_time ON shared.api_request_log USING BRIN(created_at);

-- ============================================================================
-- Billing / Metering Events
-- ============================================================================
CREATE TABLE IF NOT EXISTS shared.billing_events (
    id                  BIGSERIAL PRIMARY KEY,
    tenant_id           VARCHAR(64) NOT NULL,
    event_type          VARCHAR(32) NOT NULL, -- "TRANSACTION", "STORAGE", "API_CALL", "COMPUTE"
    resource_type       VARCHAR(32) NOT NULL, -- "CHANNEL", "CHAINCODE", "IDENTITY", "STORAGE_GB"
    resource_id         VARCHAR(128),
    quantity            NUMERIC(24, 8) NOT NULL DEFAULT 0,
    unit                VARCHAR(16) NOT NULL, -- "COUNT", "BYTE", "MILLISECOND", "GB_HOUR"
    unit_price_zwl      NUMERIC(24, 8),
    total_cost_zwl      NUMERIC(24, 8),
    metadata            JSONB NOT NULL DEFAULT '{}',
    billable            BOOLEAN NOT NULL DEFAULT true,
    billed_at           TIMESTAMPTZ,
    invoice_id          VARCHAR(64),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_billing_tenant ON shared.billing_events(tenant_id, event_type, created_at);
CREATE INDEX IF NOT EXISTS idx_billing_unbilled ON shared.billing_events(tenant_id, billable, created_at)
    WHERE billable = true AND billed_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_billing_invoice ON shared.billing_events(invoice_id);
CREATE INDEX IF NOT EXISTS idx_billing_time ON shared.billing_events USING BRIN(created_at);

-- ============================================================================
-- Data Retention Policies
-- ============================================================================
CREATE TABLE IF NOT EXISTS shared.data_retention_policies (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           VARCHAR(64),
    policy_name         VARCHAR(128) NOT NULL,
    target_schema       VARCHAR(32) NOT NULL,
    target_table        VARCHAR(64) NOT NULL,
    retention_days      INT NOT NULL,
    archive_before_delete BOOLEAN NOT NULL DEFAULT true,
    archive_storage     VARCHAR(16) NOT NULL DEFAULT 'MINIO',
    active              BOOLEAN NOT NULL DEFAULT true,
    last_executed_at    TIMESTAMPTZ,
    last_executed_status VARCHAR(16),
    next_execution_at   TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_retention_active ON shared.data_retention_policies(active, next_execution_at)
    WHERE active = true;

-- ============================================================================
-- Row-Level Security
-- ============================================================================
ALTER TABLE shared.idempotency_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE shared.saga_state ENABLE ROW LEVEL SECURITY;
ALTER TABLE shared.scheduled_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE shared.notification_queue ENABLE ROW LEVEL SECURITY;
ALTER TABLE shared.webhook_subscriptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE shared.api_request_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE shared.billing_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE shared.data_retention_policies ENABLE ROW LEVEL SECURITY;
ALTER TABLE shared.audit_log ENABLE ROW LEVEL SECURITY;

ALTER TABLE shared.idempotency_keys FORCE ROW LEVEL SECURITY;
ALTER TABLE shared.saga_state FORCE ROW LEVEL SECURITY;
ALTER TABLE shared.scheduled_jobs FORCE ROW LEVEL SECURITY;
ALTER TABLE shared.notification_queue FORCE ROW LEVEL SECURITY;
ALTER TABLE shared.webhook_subscriptions FORCE ROW LEVEL SECURITY;
ALTER TABLE shared.api_request_log FORCE ROW LEVEL SECURITY;
ALTER TABLE shared.billing_events FORCE ROW LEVEL SECURITY;
ALTER TABLE shared.data_retention_policies FORCE ROW LEVEL SECURITY;
ALTER TABLE shared.audit_log FORCE ROW LEVEL SECURITY;

-- Tenant Isolation Policies
CREATE POLICY idempotency_keys_tenant_isolation ON shared.idempotency_keys
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY saga_state_tenant_isolation ON shared.saga_state
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY scheduled_jobs_tenant_isolation ON shared.scheduled_jobs
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY notification_queue_tenant_isolation ON shared.notification_queue
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY webhook_subscriptions_tenant_isolation ON shared.webhook_subscriptions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY api_request_log_tenant_isolation ON shared.api_request_log
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY billing_events_tenant_isolation ON shared.billing_events
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY data_retention_policies_tenant_isolation ON shared.data_retention_policies
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY audit_log_tenant_isolation ON shared.audit_log
    FOR ALL USING (tenant_id IS NULL OR tenant_id = current_setting('app.current_tenant', true));

-- Admin Bypass Policies
CREATE POLICY idempotency_keys_admin_bypass ON shared.idempotency_keys
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY saga_state_admin_bypass ON shared.saga_state
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY scheduled_jobs_admin_bypass ON shared.scheduled_jobs
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY notification_queue_admin_bypass ON shared.notification_queue
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY webhook_subscriptions_admin_bypass ON shared.webhook_subscriptions
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY api_request_log_admin_bypass ON shared.api_request_log
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY billing_events_admin_bypass ON shared.billing_events
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY data_retention_policies_admin_bypass ON shared.data_retention_policies
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY audit_log_admin_bypass ON shared.audit_log
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
