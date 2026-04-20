-- Combined Enterprise Enhancement Migration
-- Rolls up multiple source migrations into a single deployment.


-- >>> migrations/shared/004_outbox_pattern.up.sql
-- Shared Outbox Pattern
-- Enables exactly-once event publishing via transactional outbox.
-- Every service has its own outbox table for isolation.

-- ============================================================================
-- TIS Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_tis_outbox_unprocessed ON tis.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_tis_outbox_created ON tis.outbox(created_at)
    WHERE processed_at IS NULL;

-- ============================================================================
-- Factory Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_factory_outbox_unprocessed ON factory.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;

-- ============================================================================
-- CLM Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_clm_outbox_unprocessed ON clm.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;

-- ============================================================================
-- Policy Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS policy.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_policy_outbox_unprocessed ON policy.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;

-- ============================================================================
-- Oracle Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_oracle_outbox_unprocessed ON oracle.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;

-- ============================================================================
-- Compliance Outbox
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.outbox (
    id              BIGSERIAL PRIMARY KEY,
    topic           VARCHAR(256) NOT NULL,
    message_key     VARCHAR(256) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,
    error           TEXT,
    correlation_id  VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_compliance_outbox_unprocessed ON compliance.outbox(processed_at, retry_count)
    WHERE processed_at IS NULL;
-- <<< migrations/shared/004_outbox_pattern.up.sql


-- >>> migrations/shared/005_operational_tables.up.sql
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
-- <<< migrations/shared/005_operational_tables.up.sql


-- >>> migrations/tis/009_tis_missing_tables.up.sql
-- TIS Missing Enterprise Tables
-- certificate_templates, intermediate_cas, crl_distribution_points, api_keys,
-- access_tokens, mfa_enrollments, service_principals, identity_attributes,
-- identity_login_history, authentication_attempts

-- ============================================================================
-- Certificate Templates
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.certificate_templates (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID REFERENCES tis.tenants_current(id),
    name                    VARCHAR(128) NOT NULL,
    identity_type           identity_type NOT NULL,
    key_algorithm           VARCHAR(16) NOT NULL DEFAULT 'ECDSA_P384',
    signature_hash          VARCHAR(16) NOT NULL DEFAULT 'SHA_256',
    max_validity_days       INT NOT NULL DEFAULT 365,
    key_usage               TEXT[] NOT NULL DEFAULT '{}',
    extended_key_usage      TEXT[] NOT NULL DEFAULT '{}',
    require_san             BOOLEAN NOT NULL DEFAULT false,
    auto_renewal            BOOLEAN NOT NULL DEFAULT false,
    renewal_trigger_days    INT NOT NULL DEFAULT 30,
    require_hardware_token  BOOLEAN NOT NULL DEFAULT false,
    policy_oids             JSONB NOT NULL DEFAULT '{}',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_certificate_templates_tenant ON tis.certificate_templates(tenant_id, identity_type);

-- ============================================================================
-- Intermediate CAs
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.intermediate_cas (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               UUID NOT NULL REFERENCES tis.tenants_current(id),
    parent_ca_id            UUID REFERENCES tis.intermediate_cas(id),
    name                    VARCHAR(128) NOT NULL,
    certificate_serial      VARCHAR(128),
    certificate_pem         TEXT,
    crl_distribution_point  VARCHAR(512),
    crl_distribution_url    VARCHAR(512),
    next_crl_at             TIMESTAMPTZ,
    issued_certificate_count INT NOT NULL DEFAULT 0,
    revoked_certificate_count INT NOT NULL DEFAULT 0,
    key_algorithm           VARCHAR(16) NOT NULL DEFAULT 'ECDSA_P384',
    max_validity_days       INT NOT NULL DEFAULT 365,
    auto_renewal            BOOLEAN NOT NULL DEFAULT false,
    ca_config               JSONB NOT NULL DEFAULT '{}',
    status                  VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by              TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_intermediate_cas_tenant ON tis.intermediate_cas(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_intermediate_cas_parent ON tis.intermediate_cas(parent_ca_id);

-- ============================================================================
-- CRL Distribution Points
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.crl_distribution_points (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ca_id               UUID NOT NULL REFERENCES tis.intermediate_cas(id),
    tenant_id           UUID NOT NULL REFERENCES tis.tenants_current(id),
    url                 VARCHAR(512) NOT NULL,
    last_published_at   TIMESTAMPTZ,
    next_publish_at     TIMESTAMPTZ,
    crl_hash            BYTEA,
    revoked_count       INT NOT NULL DEFAULT 0,
    active              BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_crl_dp_ca ON tis.crl_distribution_points(ca_id, active);

-- ============================================================================
-- API Keys
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.api_keys (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tis.tenants_current(id),
    identity_id     UUID REFERENCES tis.identities_current(id),
    name            VARCHAR(128) NOT NULL,
    description     TEXT,
    key_prefix      VARCHAR(16) NOT NULL,
    key_hash        BYTEA NOT NULL,
    scopes          TEXT[] NOT NULL DEFAULT '{}',
    expires_at      TIMESTAMPTZ,
    last_used_at    TIMESTAMPTZ,
    active          BOOLEAN NOT NULL DEFAULT true,
    usage_count     BIGINT NOT NULL DEFAULT 0,
    ip_allowlist    VARCHAR(512),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',
    revoked_at      TIMESTAMPTZ,
    revoked_by      TEXT,
    revoke_reason   TEXT
);

CREATE INDEX IF NOT EXISTS idx_api_keys_tenant ON tis.api_keys(tenant_id, active);
CREATE INDEX IF NOT EXISTS idx_api_keys_identity ON tis.api_keys(identity_id, active);
CREATE INDEX IF NOT EXISTS idx_api_keys_prefix ON tis.api_keys(key_prefix, active);

-- ============================================================================
-- Access Tokens
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.access_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tis.tenants_current(id),
    identity_id     UUID REFERENCES tis.identities_current(id),
    token_hash      VARCHAR(256) NOT NULL,
    token_type      VARCHAR(16) NOT NULL DEFAULT 'Bearer',
    scopes          TEXT[] NOT NULL DEFAULT '{}',
    issued_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ NOT NULL,
    refreshed_at    TIMESTAMPTZ,
    issuer          VARCHAR(256),
    audience        VARCHAR(256),
    revoked         BOOLEAN NOT NULL DEFAULT false,
    revoked_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_access_tokens_hash ON tis.access_tokens(token_hash);
CREATE INDEX IF NOT EXISTS idx_access_tokens_identity ON tis.access_tokens(identity_id, revoked);
CREATE INDEX IF NOT EXISTS idx_access_tokens_expires ON tis.access_tokens(expires_at)
    WHERE revoked = false;

-- ============================================================================
-- MFA Enrollments
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.mfa_enrollments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    identity_id     UUID NOT NULL REFERENCES tis.identities_current(id),
    type            VARCHAR(16) NOT NULL, -- TOTP, WEBAUTHN, HARDWARE_TOKEN, SMS, EMAIL, BACKUP_CODES
    credential_id   BYTEA,
    name            VARCHAR(128) NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    verified        BOOLEAN NOT NULL DEFAULT false,
    enrolled_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at    TIMESTAMPTZ,
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mfa_enrollments_identity ON tis.mfa_enrollments(identity_id, active);

-- ============================================================================
-- Service Principals (Machine Identities)
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.service_principals (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tis.tenants_current(id),
    name            VARCHAR(128) NOT NULL,
    description     TEXT,
    client_id       VARCHAR(64) NOT NULL UNIQUE,
    client_secret_hash BYTEA NOT NULL,
    roles           TEXT[] NOT NULL DEFAULT '{}',
    scopes          TEXT[] NOT NULL DEFAULT '{}',
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ,
    created_by      TEXT NOT NULL DEFAULT 'system',
    attributes      JSONB NOT NULL DEFAULT '{}',
    revoked_at      TIMESTAMPTZ,
    revoked_by      TEXT,
    revoke_reason   TEXT
);

CREATE INDEX IF NOT EXISTS idx_service_principals_tenant ON tis.service_principals(tenant_id, active);
CREATE INDEX IF NOT EXISTS idx_service_principals_client ON tis.service_principals(client_id, active);

-- ============================================================================
-- Identity Attributes
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.identity_attributes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    identity_id     UUID NOT NULL REFERENCES tis.identities_current(id),
    attribute_key   VARCHAR(128) NOT NULL,
    attribute_value TEXT NOT NULL,
    issued_by       TEXT NOT NULL DEFAULT 'system',
    issued_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ,
    active          BOOLEAN NOT NULL DEFAULT true
);

CREATE INDEX IF NOT EXISTS idx_identity_attributes_identity ON tis.identity_attributes(identity_id, attribute_key, active);

-- ============================================================================
-- Identity Login History
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.identity_login_history (
    id                  BIGSERIAL PRIMARY KEY,
    identity_id         UUID NOT NULL REFERENCES tis.identities_current(id),
    tenant_id           UUID NOT NULL REFERENCES tis.tenants_current(id),
    login_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    ip_address          INET,
    user_agent          VARCHAR(512),
    success             BOOLEAN NOT NULL DEFAULT true,
    failure_reason      TEXT,
    mfa_type_used       VARCHAR(16),
    mfa_success         BOOLEAN,
    session_id          VARCHAR(128),
    geographic_region   VARCHAR(64),
    correlation_id      VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_login_history_identity ON tis.identity_login_history(identity_id, login_at);
CREATE INDEX IF NOT EXISTS idx_login_history_tenant ON tis.identity_login_history(tenant_id, login_at);
CREATE INDEX IF NOT EXISTS idx_login_history_time ON tis.identity_login_history USING BRIN(login_at);
CREATE INDEX IF NOT EXISTS idx_login_history_failed ON tis.identity_login_history(identity_id, success, login_at)
    WHERE success = false;

-- ============================================================================
-- Authentication Attempts
-- ============================================================================
CREATE TABLE IF NOT EXISTS tis.authentication_attempts (
    id                  BIGSERIAL PRIMARY KEY,
    identity_id         UUID REFERENCES tis.identities_current(id),
    tenant_id           UUID REFERENCES tis.tenants_current(id),
    method              VARCHAR(16) NOT NULL, -- certificate, api_key, oauth, mfa
    success             BOOLEAN NOT NULL DEFAULT true,
    failure_reason      TEXT,
    attempted_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    ip_address          INET,
    user_agent          VARCHAR(512),
    consecutive_failures INT NOT NULL DEFAULT 0,
    account_locked      BOOLEAN NOT NULL DEFAULT false,
    correlation_id      VARCHAR(64)
);

CREATE INDEX IF NOT EXISTS idx_auth_attempts_identity ON tis.authentication_attempts(identity_id, attempted_at);
CREATE INDEX IF NOT EXISTS idx_auth_attempts_failed ON tis.authentication_attempts(identity_id, success, attempted_at)
    WHERE success = false;
CREATE INDEX IF NOT EXISTS idx_auth_attempts_time ON tis.authentication_attempts USING BRIN(attempted_at);

-- ============================================================================
-- RLS on new tables
-- ============================================================================
ALTER TABLE tis.certificate_templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.intermediate_cas ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.crl_distribution_points ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.api_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.access_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.mfa_enrollments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.service_principals ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.identity_attributes ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.identity_login_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.authentication_attempts ENABLE ROW LEVEL SECURITY;

CREATE POLICY certificate_templates_tenant_isolation ON tis.certificate_templates
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

CREATE POLICY intermediate_cas_tenant_isolation ON tis.intermediate_cas
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

CREATE POLICY crl_dp_tenant_isolation ON tis.crl_distribution_points
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

CREATE POLICY api_keys_tenant_isolation ON tis.api_keys
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

CREATE POLICY access_tokens_tenant_isolation ON tis.access_tokens
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

CREATE POLICY mfa_enrollments_tenant_isolation ON tis.mfa_enrollments
    FOR ALL USING (identity_id IN (SELECT id FROM tis.identities_current WHERE tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true))));

CREATE POLICY service_principals_tenant_isolation ON tis.service_principals
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

CREATE POLICY identity_attributes_tenant_isolation ON tis.identity_attributes
    FOR ALL USING (identity_id IN (SELECT id FROM tis.identities_current WHERE tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true))));

CREATE POLICY login_history_tenant_isolation ON tis.identity_login_history
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

CREATE POLICY auth_attempts_tenant_isolation ON tis.authentication_attempts
    FOR ALL USING (tenant_id IN (SELECT id FROM tis.tenants_current WHERE msp_id = current_setting('app.current_tenant', true)));

-- Admin bypasses
CREATE POLICY certificate_templates_admin_bypass ON tis.certificate_templates
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY intermediate_cas_admin_bypass ON tis.intermediate_cas
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY api_keys_admin_bypass ON tis.api_keys
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY service_principals_admin_bypass ON tis.service_principals
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
-- <<< migrations/tis/009_tis_missing_tables.up.sql


-- >>> migrations/tis/010_tis_constraints_indexes.up.sql
-- TIS CHECK Constraints and Missing Indexes

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE tis.tenants ADD CONSTRAINT chk_tenants_msp_format
    CHECK (msp_id ~ '^[a-zA-Z0-9_-]+$');

ALTER TABLE tis.identities ADD CONSTRAINT chk_identities_enrollment_format
    CHECK (enrollment_id ~ '^[a-zA-Z0-9_-]+$');

ALTER TABLE tis.tenant_contacts ADD CONSTRAINT chk_contacts_email_format
    CHECK (email ~ '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$');

ALTER TABLE tis.intermediate_cas ADD CONSTRAINT chk_intermediate_cas_status
    CHECK (status IN ('ACTIVE', 'SUSPENDED', 'REVOKED', 'EXPIRED'));

ALTER TABLE tis.api_keys ADD CONSTRAINT chk_api_keys_expires_future
    CHECK (expires_at IS NULL OR expires_at > created_at);

ALTER TABLE tis.access_tokens ADD CONSTRAINT chk_access_tokens_expires_future
    CHECK (expires_at > issued_at);

-- ============================================================================
-- Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_tenants_msp_version ON tis.tenants(msp_id, version DESC);
CREATE INDEX IF NOT EXISTS idx_tenants_created_brin ON tis.tenants USING BRIN(created_at);

CREATE INDEX IF NOT EXISTS idx_identities_tenant_type ON tis.identities(tenant_id, type, status)
    WHERE status = 'ACTIVE';
CREATE INDEX IF NOT EXISTS idx_identities_serial_lookup ON tis.identities(certificate_serial, status)
    WHERE certificate_serial IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_revocations_serial_lookup ON tis.revocations(serial_number, created_at);

CREATE INDEX IF NOT EXISTS idx_tenant_contacts_type ON tis.tenant_contacts(tenant_id, contact_type);

CREATE INDEX IF NOT EXISTS idx_quota_history_tenant_created ON tis.quota_history(tenant_id, created_at);

CREATE INDEX IF NOT EXISTS idx_intermediate_cas_status ON tis.intermediate_cas(tenant_id, status, next_crl_at)
    WHERE status = 'ACTIVE';

CREATE INDEX IF NOT EXISTS idx_api_keys_expiring ON tis.api_keys(expires_at)
    WHERE active = true AND expires_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_access_tokens_revoked ON tis.access_tokens(revoked_at)
    WHERE revoked = true;

CREATE INDEX IF NOT EXISTS idx_mfa_enrollments_verified ON tis.mfa_enrollments(identity_id, verified)
    WHERE active = true;

CREATE INDEX IF NOT EXISTS idx_service_principals_expiring ON tis.service_principals(expires_at)
    WHERE active = true AND expires_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_identity_attributes_key ON tis.identity_attributes(identity_id, attribute_key, active);

CREATE INDEX IF NOT EXISTS idx_login_history_session ON tis.identity_login_history(session_id);

CREATE INDEX IF NOT EXISTS idx_auth_attempts_locked ON tis.authentication_attempts(account_locked, attempted_at)
    WHERE account_locked = true;
-- <<< migrations/tis/010_tis_constraints_indexes.up.sql


-- >>> migrations/factory/007_factory_current_tables.up.sql
-- Factory Dual-Table Pattern (Current-State Mirrors)
-- Fixes FK integrity by providing stable single-row targets for hash-chained tables.

-- ============================================================================
-- Channels Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channels_current AS
SELECT DISTINCT ON (id) *
FROM factory.channels
ORDER BY id, version DESC;

ALTER TABLE factory.channels_current ADD PRIMARY KEY (id);
ALTER TABLE factory.channels_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN channel_id SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN status SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN row_hash SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_channels_current_channel ON factory.channels_current(channel_id);

CREATE OR REPLACE FUNCTION factory.sync_channels_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO factory.channels_current
    SELECT * FROM factory.channels WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        channel_id = EXCLUDED.channel_id,
        consortium_name = EXCLUDED.consortium_name,
        member_msp_ids = EXCLUDED.member_msp_ids,
        endorsement_policy = EXCLUDED.endorsement_policy,
        status = EXCLUDED.status,
        genesis_block_hash = EXCLUDED.genesis_block_hash,
        data_residency_zone = EXCLUDED.data_residency_zone,
        capabilities = EXCLUDED.capabilities,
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

DROP TRIGGER IF EXISTS channels_sync_current ON factory.channels;
CREATE TRIGGER channels_sync_current
    AFTER INSERT ON factory.channels
    FOR EACH ROW EXECUTE FUNCTION factory.sync_channels_current();

-- ============================================================================
-- Provisioning Tasks Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.provisioning_tasks_current AS
SELECT DISTINCT ON (id) *
FROM factory.provisioning_tasks
ORDER BY id, version DESC;

ALTER TABLE factory.provisioning_tasks_current ADD PRIMARY KEY (id);
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN status SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN row_hash SET NOT NULL;

CREATE OR REPLACE FUNCTION factory.sync_provisioning_tasks_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO factory.provisioning_tasks_current
    SELECT * FROM factory.provisioning_tasks WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        channel_id = EXCLUDED.channel_id,
        operation_type = EXCLUDED.operation_type,
        status = EXCLUDED.status,
        idempotency_key = EXCLUDED.idempotency_key,
        error_message = EXCLUDED.error_message,
        retry_count = EXCLUDED.retry_count,
        last_retry_at = EXCLUDED.last_retry_at,
        started_at = EXCLUDED.started_at,
        completed_at = EXCLUDED.completed_at,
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

DROP TRIGGER IF EXISTS provisioning_tasks_sync_current ON factory.provisioning_tasks;
CREATE TRIGGER provisioning_tasks_sync_current
    AFTER INSERT ON factory.provisioning_tasks
    FOR EACH ROW EXECUTE FUNCTION factory.sync_provisioning_tasks_current();

-- ============================================================================
-- Fix FKs to use current tables
-- ============================================================================
-- Note: peer_topology references channels(id) which is unstable.
-- We add channel_uuid column and migrate, or we use channel_id string FK.
-- For now, we drop the invalid FK and enforce at application layer,
-- while documenting that channel_id string is the stable business key.

ALTER TABLE factory.peer_topology DROP CONSTRAINT IF EXISTS peer_topology_channel_id_fkey;
ALTER TABLE factory.genesis_blocks DROP CONSTRAINT IF EXISTS genesis_blocks_channel_id_fkey;
ALTER TABLE factory.provisioning_tasks DROP CONSTRAINT IF EXISTS provisioning_tasks_channel_id_fkey;
ALTER TABLE factory.config_history DROP CONSTRAINT IF EXISTS config_history_channel_id_fkey;

-- Add comment documenting the FK pattern
COMMENT ON TABLE factory.peer_topology IS
    'References factory.channels by business UUID (id column). Hash-chained table has multiple versions per id, so FK is enforced at application layer. Use factory.channels_current for stable FK targets if needed.';
-- <<< migrations/factory/007_factory_current_tables.up.sql


-- >>> migrations/factory/008_factory_missing_tables.up.sql
-- Factory Missing Enterprise Tables
-- consortiums, organizations, channel_policies, channel_capabilities, system_channel,
-- channel_members, channel_join_requests, msp_configs, tls_ca_certificates, config_blocks

-- ============================================================================
-- Consortiums
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.consortiums (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                VARCHAR(128) NOT NULL UNIQUE,
    member_msp_ids      TEXT[] NOT NULL DEFAULT '{}',
    policies            JSONB NOT NULL DEFAULT '{}',
    channel_creation_policy JSONB NOT NULL DEFAULT '{}',
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_consortiums_status ON factory.consortiums(status, created_at);

-- ============================================================================
-- Organizations
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.organizations (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    msp_id              VARCHAR(64) NOT NULL UNIQUE,
    name                VARCHAR(128) NOT NULL,
    msp_config_bytes    BYTEA,
    msp_config_hash     BYTEA,
    policies            JSONB NOT NULL DEFAULT '{}',
    anchor_peers        JSONB NOT NULL DEFAULT '[]',
    tls_root_cert       TEXT,
    tls_intermediate_cert TEXT,
    channel_id          UUID REFERENCES factory.channels_current(id),
    type                VARCHAR(16) NOT NULL DEFAULT 'APPLICATION', -- APPLICATION, ORDERER
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_organizations_msp ON factory.organizations(msp_id, status);
CREATE INDEX IF NOT EXISTS idx_organizations_channel ON factory.organizations(channel_id, type);

-- ============================================================================
-- Channel Policies
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channel_policies (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      UUID NOT NULL REFERENCES factory.channels_current(id),
    policy_name     VARCHAR(64) NOT NULL,
    policy_type     VARCHAR(16) NOT NULL, -- SIGNATURE, IMPLICIT_META
    policy_value    BYTEA NOT NULL,
    mod_policy      VARCHAR(64) NOT NULL DEFAULT 'Admins',
    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channel_policies_unique ON factory.channel_policies(channel_id, policy_name);

-- ============================================================================
-- Channel Capabilities
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channel_capabilities (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          UUID NOT NULL REFERENCES factory.channels_current(id),
    capability_type     VARCHAR(64) NOT NULL, -- "Channel", "Orderer", "Application"
    version             VARCHAR(16) NOT NULL,
    required            BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channel_capabilities_unique ON factory.channel_capabilities(channel_id, capability_type, version);

-- ============================================================================
-- System Channel
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.system_channel (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          VARCHAR(64) NOT NULL UNIQUE,
    genesis_block_hash  BYTEA NOT NULL,
    genesis_block_bytes BYTEA,
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

-- ============================================================================
-- Channel Members (many-to-many junction)
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channel_members (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      UUID NOT NULL REFERENCES factory.channels_current(id),
    organization_id UUID NOT NULL REFERENCES factory.organizations(id),
    msp_id          VARCHAR(64) NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    joined_at       TIMESTAMPTZ,
    joined_by       TEXT,
    removed_at      TIMESTAMPTZ,
    removed_by      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channel_members_unique ON factory.channel_members(channel_id, organization_id);
CREATE INDEX IF NOT EXISTS idx_channel_members_status ON factory.channel_members(channel_id, status);

-- ============================================================================
-- Channel Join Requests
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channel_join_requests (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          UUID NOT NULL REFERENCES factory.channels_current(id),
    requester_msp_id    VARCHAR(64) NOT NULL,
    target_msp_id       VARCHAR(64) NOT NULL,
    status              VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    proposal_bytes      BYTEA,
    approvals           JSONB NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at         TIMESTAMPTZ,
    resolved_by         TEXT,
    resolution_reason   TEXT
);

CREATE INDEX IF NOT EXISTS idx_join_requests_channel ON factory.channel_join_requests(channel_id, status);
CREATE INDEX IF NOT EXISTS idx_join_requests_target ON factory.channel_join_requests(target_msp_id, status);

-- ============================================================================
-- MSP Configs
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.msp_configs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    msp_id              VARCHAR(64) NOT NULL,
    channel_id          UUID REFERENCES factory.channels_current(id),
    config_bytes        BYTEA NOT NULL,
    config_hash         BYTEA NOT NULL,
    version             INT NOT NULL DEFAULT 1,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_msp_configs_msp ON factory.msp_configs(msp_id, version DESC);

-- ============================================================================
-- TLS CA Certificates
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.tls_ca_certificates (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    msp_id              VARCHAR(64) NOT NULL,
    channel_id          UUID REFERENCES factory.channels_current(id),
    certificate_pem     TEXT NOT NULL,
    certificate_hash    BYTEA NOT NULL,
    is_intermediate     BOOLEAN NOT NULL DEFAULT false,
    status              VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at          TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_tls_ca_msp ON factory.tls_ca_certificates(msp_id, is_intermediate);

-- ============================================================================
-- Config Blocks
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.config_blocks (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          UUID NOT NULL REFERENCES factory.channels_current(id),
    block_number        BIGINT NOT NULL,
    block_hash          BYTEA NOT NULL,
    block_bytes         BYTEA NOT NULL,
    config_hash         BYTEA NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_config_blocks_unique ON factory.config_blocks(channel_id, block_number);
-- <<< migrations/factory/008_factory_missing_tables.up.sql


-- >>> migrations/factory/009_factory_rls_constraints_indexes.up.sql
-- Factory RLS, CHECK Constraints, and Missing Indexes

-- ============================================================================
-- RLS
-- ============================================================================
ALTER TABLE factory.consortiums ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.organizations ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.channel_policies ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.channel_capabilities ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.system_channel ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.channel_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.channel_join_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.msp_configs ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.tls_ca_certificates ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.config_blocks ENABLE ROW LEVEL SECURITY;

CREATE POLICY organizations_tenant_isolation ON factory.organizations
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY channel_members_tenant_isolation ON factory.channel_members
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY join_requests_tenant_isolation ON factory.channel_join_requests
    FOR ALL USING (requester_msp_id = current_setting('app.current_tenant', true));

CREATE POLICY msp_configs_tenant_isolation ON factory.msp_configs
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY tls_ca_tenant_isolation ON factory.tls_ca_certificates
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

-- Provider admin bypass
CREATE POLICY organizations_admin_bypass ON factory.organizations
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY channel_members_admin_bypass ON factory.channel_members
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE factory.channels ADD CONSTRAINT chk_channels_id_format
    CHECK (channel_id ~ '^[a-z][a-z0-9.-]*$');

ALTER TABLE factory.peer_topology ADD CONSTRAINT chk_peer_topology_port
    CHECK (port > 0 AND port < 65536);

ALTER TABLE factory.orderer_endpoints ADD CONSTRAINT chk_orderer_port
    CHECK (port > 0 AND port < 65536);

ALTER TABLE factory.peer_topology ADD CONSTRAINT chk_peer_topology_role
    CHECK (role IN ('committing', 'anchor', 'endorsing', 'leader'));

ALTER TABLE factory.channels_current ADD CONSTRAINT chk_channels_current_status
    CHECK (status IN ('PENDING_GEN', 'GENESIS_CREATED', 'PEERS_JOINING', 'ANCHOR_PEERS_SETTING', 'ACTIVE', 'DEGRADED', 'FROZEN', 'FAILED', 'ARCHIVED'));

-- ============================================================================
-- Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_channels_channel_version ON factory.channels(channel_id, version DESC);
CREATE INDEX IF NOT EXISTS idx_channels_status_active ON factory.channels(status, created_at)
    WHERE status IN ('ACTIVE', 'DEGRADED');

CREATE INDEX IF NOT EXISTS idx_peer_topology_msp_channel ON factory.peer_topology(msp_id, channel_id);
CREATE INDEX IF NOT EXISTS idx_peer_topology_location ON factory.peer_topology(location, role);

CREATE INDEX IF NOT EXISTS idx_orderer_endpoints_leader ON factory.orderer_endpoints(channel_id, is_leader)
    WHERE is_leader = true;

CREATE INDEX IF NOT EXISTS idx_provisioning_tasks_running ON factory.provisioning_tasks(status, started_at)
    WHERE status IN ('PENDING', 'IN_PROGRESS', 'RETRYING');

CREATE INDEX IF NOT EXISTS idx_config_history_channel_hash ON factory.config_history(channel_id, new_config_hash);

CREATE INDEX IF NOT EXISTS idx_organizations_status ON factory.organizations(status, type);

CREATE INDEX IF NOT EXISTS idx_channel_policies_name ON factory.channel_policies(channel_id, policy_name);

CREATE INDEX IF NOT EXISTS idx_channel_capabilities_type ON factory.channel_capabilities(channel_id, capability_type);

CREATE INDEX IF NOT EXISTS idx_config_blocks_channel ON factory.config_blocks(channel_id, block_number DESC);
-- <<< migrations/factory/009_factory_rls_constraints_indexes.up.sql


-- >>> migrations/clm/007_clm_current_tables.up.sql
-- CLM Dual-Table Pattern (Current-State Mirrors)
-- Fixes FK integrity for deployments and packages.

-- ============================================================================
-- Deployments Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.deployments_current AS
SELECT DISTINCT ON (id) *
FROM clm.deployments
ORDER BY id, version_seq DESC;

ALTER TABLE clm.deployments_current ADD PRIMARY KEY (id);
ALTER TABLE clm.deployments_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE clm.deployments_current ALTER COLUMN chaincode_id SET NOT NULL;
ALTER TABLE clm.deployments_current ALTER COLUMN status SET NOT NULL;
ALTER TABLE clm.deployments_current ALTER COLUMN version_seq SET NOT NULL;
ALTER TABLE clm.deployments_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE clm.deployments_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE clm.deployments_current ALTER COLUMN row_hash SET NOT NULL;

CREATE OR REPLACE FUNCTION clm.sync_deployments_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO clm.deployments_current
    SELECT * FROM clm.deployments WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        chaincode_id = EXCLUDED.chaincode_id,
        version = EXCLUDED.version,
        sequence = EXCLUDED.sequence,
        status = EXCLUDED.status,
        package_checksum = EXCLUDED.package_checksum,
        committed_block = EXCLUDED.committed_block,
        tenant_id = EXCLUDED.tenant_id,
        channel_id = EXCLUDED.channel_id,
        committed_at = EXCLUDED.committed_at,
        committed_by = EXCLUDED.committed_by,
        version_seq = EXCLUDED.version_seq,
        created_at = EXCLUDED.created_at,
        created_by = EXCLUDED.created_by,
        updated_at = EXCLUDED.updated_at,
        updated_by = EXCLUDED.updated_by,
        prev_hash = EXCLUDED.prev_hash,
        row_hash = EXCLUDED.row_hash;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS deployments_sync_current ON clm.deployments;
CREATE TRIGGER deployments_sync_current
    AFTER INSERT ON clm.deployments
    FOR EACH ROW EXECUTE FUNCTION clm.sync_deployments_current();

-- ============================================================================
-- Packages Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.packages_current AS
SELECT DISTINCT ON (id) *
FROM clm.packages
ORDER BY id, version_seq DESC;

ALTER TABLE clm.packages_current ADD PRIMARY KEY (id);
ALTER TABLE clm.packages_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE clm.packages_current ALTER COLUMN chaincode_id SET NOT NULL;
ALTER TABLE clm.packages_current ALTER COLUMN version_seq SET NOT NULL;
ALTER TABLE clm.packages_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE clm.packages_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE clm.packages_current ALTER COLUMN row_hash SET NOT NULL;

CREATE OR REPLACE FUNCTION clm.sync_packages_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO clm.packages_current
    SELECT * FROM clm.packages WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        chaincode_id = EXCLUDED.chaincode_id,
        version = EXCLUDED.version,
        checksum = EXCLUDED.checksum,
        package_size = EXCLUDED.package_size,
        language = EXCLUDED.language,
        package_type = EXCLUDED.package_type,
        channel_id = EXCLUDED.channel_id,
        tenant_id = EXCLUDED.tenant_id,
        version_seq = EXCLUDED.version_seq,
        created_at = EXCLUDED.created_at,
        created_by = EXCLUDED.created_by,
        updated_at = EXCLUDED.updated_at,
        updated_by = EXCLUDED.updated_by,
        prev_hash = EXCLUDED.prev_hash,
        row_hash = EXCLUDED.row_hash;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS packages_sync_current ON clm.packages;
CREATE TRIGGER packages_sync_current
    AFTER INSERT ON clm.packages
    FOR EACH ROW EXECUTE FUNCTION clm.sync_packages_current();

-- ============================================================================
-- Fix FKs to use current tables
-- ============================================================================
ALTER TABLE clm.approvals DROP CONSTRAINT IF EXISTS approvals_deployment_id_fkey;
ALTER TABLE clm.scan_reports DROP CONSTRAINT IF EXISTS scan_reports_package_id_fkey;
ALTER TABLE clm.security_attestations DROP CONSTRAINT IF EXISTS security_attestations_deployment_id_fkey;
ALTER TABLE clm.security_attestations DROP CONSTRAINT IF EXISTS security_attestations_package_id_fkey;
ALTER TABLE clm.emergency_halts DROP CONSTRAINT IF EXISTS emergency_halts_deployment_id_fkey;
ALTER TABLE clm.emergency_halts DROP CONSTRAINT IF EXISTS emergency_halts_patch_deployment_id_fkey;

-- Add application-layer FK comments
COMMENT ON TABLE clm.approvals IS 'References clm.deployments by business UUID. Use clm.deployments_current for stable FK targets.';
COMMENT ON TABLE clm.scan_reports IS 'References clm.packages by business UUID. Use clm.packages_current for stable FK targets.';
-- <<< migrations/clm/007_clm_current_tables.up.sql


-- >>> migrations/clm/008_clm_missing_tables.up.sql
-- CLM Missing Enterprise Tables
-- chaincode_definitions, chaincode_collections, chaincode_approval_status,
-- chaincode_builds, validation_parameters, package_storage, emergency_halt_policies

-- ============================================================================
-- Chaincode Definitions (Fabric 2.x Lifecycle)
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.chaincode_definitions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chaincode_name      VARCHAR(64) NOT NULL,
    sequence            BIGINT NOT NULL,
    version             VARCHAR(32) NOT NULL,
    endorsement_policy  BYTEA,
    collections         JSONB NOT NULL DEFAULT '[]',
    init_required       BOOLEAN NOT NULL DEFAULT false,
    validation_parameter BYTEA,
    channel_id          VARCHAR(64) NOT NULL,
    tenant_id           VARCHAR(64) NOT NULL,
    package_id          UUID REFERENCES clm.packages_current(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system',
    updated_at          TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_chaincode_definitions_unique ON clm.chaincode_definitions(channel_id, chaincode_name, sequence);
CREATE INDEX IF NOT EXISTS idx_chaincode_definitions_tenant ON clm.chaincode_definitions(tenant_id, created_at);

-- ============================================================================
-- Chaincode Collections (Private Data)
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.chaincode_collections (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chaincode_id        VARCHAR(64) NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    collection_name     VARCHAR(64) NOT NULL,
    member_org_policy   VARCHAR(256) NOT NULL,
    required_peer_count INT NOT NULL DEFAULT 0,
    maximum_peer_count  INT NOT NULL DEFAULT 0,
    block_to_live       BIGINT NOT NULL DEFAULT 0,
    member_only_read    BOOLEAN NOT NULL DEFAULT true,
    member_only_write   BOOLEAN NOT NULL DEFAULT true,
    endorsement_policy  BYTEA,
    tenant_id           VARCHAR(64) NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_chaincode_collections_unique ON clm.chaincode_collections(channel_id, chaincode_id, collection_name);

-- ============================================================================
-- Chaincode Approval Status (per-organization)
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.chaincode_approval_status (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment_id       UUID NOT NULL REFERENCES clm.deployments_current(id),
    chaincode_name      VARCHAR(64) NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    msp_id              VARCHAR(64) NOT NULL,
    approved            BOOLEAN NOT NULL DEFAULT false,
    approval_signature  BYTEA,
    approved_at         TIMESTAMPTZ,
    approved_by         TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_approval_status_unique ON clm.chaincode_approval_status(deployment_id, msp_id);
CREATE INDEX IF NOT EXISTS idx_approval_status_channel ON clm.chaincode_approval_status(channel_id, chaincode_name, approved);

-- ============================================================================
-- Chaincode Builds (External Builders)
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.chaincode_builds (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id      UUID NOT NULL REFERENCES clm.packages_current(id),
    build_id        VARCHAR(128) NOT NULL UNIQUE,
    builder_type    VARCHAR(16) NOT NULL DEFAULT 'docker',
    status          VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    build_output    BYTEA,
    error_message   TEXT,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at    TIMESTAMPTZ,
    build_options   JSONB NOT NULL DEFAULT '{}',
    created_by      TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_chaincode_builds_package ON clm.chaincode_builds(package_id, status);
CREATE INDEX IF NOT EXISTS idx_chaincode_builds_status ON clm.chaincode_builds(status, started_at);

-- ============================================================================
-- Validation Parameters
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.validation_parameters (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment_id       UUID NOT NULL REFERENCES clm.deployments_current(id),
    endorsement_policy  BYTEA NOT NULL,
    validation_parameter BYTEA NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_validation_params_deployment ON clm.validation_parameters(deployment_id);

-- ============================================================================
-- Package Storage References
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.package_storage (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id          UUID NOT NULL REFERENCES clm.packages_current(id),
    storage_backend     VARCHAR(16) NOT NULL DEFAULT 'MINIO',
    bucket              VARCHAR(128) NOT NULL,
    object_key          VARCHAR(512) NOT NULL,
    object_hash         BYTEA NOT NULL,
    object_size         BIGINT NOT NULL,
    encryption_key_id   VARCHAR(64),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_package_storage_unique ON clm.package_storage(package_id, storage_backend);

-- ============================================================================
-- Emergency Halt Policies
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.emergency_halt_policies (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chaincode_id        VARCHAR(64) NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    policy_name         VARCHAR(128) NOT NULL,
    cve_patterns        TEXT[] NOT NULL DEFAULT '{}',
    severity_threshold  VARCHAR(16) NOT NULL DEFAULT 'HIGH',
    auto_halt           BOOLEAN NOT NULL DEFAULT false,
    notify_channels     TEXT[] NOT NULL DEFAULT '{}',
    active              BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_halt_policies_unique ON clm.emergency_halt_policies(channel_id, chaincode_id, policy_name);

-- ============================================================================
-- RLS
-- ============================================================================
ALTER TABLE clm.chaincode_definitions ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.chaincode_collections ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.chaincode_approval_status ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.chaincode_builds ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.validation_parameters ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.package_storage ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.emergency_halt_policies ENABLE ROW LEVEL SECURITY;

CREATE POLICY chaincode_definitions_tenant_isolation ON clm.chaincode_definitions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY chaincode_collections_tenant_isolation ON clm.chaincode_collections
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY chaincode_approval_tenant_isolation ON clm.chaincode_approval_status
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY chaincode_builds_tenant_isolation ON clm.chaincode_builds
    FOR ALL USING (package_id IN (SELECT id FROM clm.packages_current WHERE tenant_id = current_setting('app.current_tenant', true)));

CREATE POLICY validation_params_tenant_isolation ON clm.validation_parameters
    FOR ALL USING (deployment_id IN (SELECT id FROM clm.deployments_current WHERE tenant_id = current_setting('app.current_tenant', true)));

CREATE POLICY package_storage_tenant_isolation ON clm.package_storage
    FOR ALL USING (package_id IN (SELECT id FROM clm.packages_current WHERE tenant_id = current_setting('app.current_tenant', true)));

CREATE POLICY halt_policies_tenant_isolation ON clm.emergency_halt_policies
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

-- Admin bypass
CREATE POLICY chaincode_definitions_admin_bypass ON clm.chaincode_definitions
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY chaincode_collections_admin_bypass ON clm.chaincode_collections
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
-- <<< migrations/clm/008_clm_missing_tables.up.sql


-- >>> migrations/clm/009_clm_constraints_indexes.up.sql
-- CLM CHECK Constraints and Missing Indexes

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE clm.packages ADD CONSTRAINT chk_packages_size_positive
    CHECK (package_size > 0);

ALTER TABLE clm.packages ADD CONSTRAINT chk_packages_language_enum
    CHECK (language IN ('go', 'javascript', 'java', 'typescript'));

ALTER TABLE clm.deployments ADD CONSTRAINT chk_deployments_sequence_positive
    CHECK (sequence > 0);

ALTER TABLE clm.chaincode_collections ADD CONSTRAINT chk_collections_peer_count
    CHECK (required_peer_count >= 0 AND maximum_peer_count >= required_peer_count);

ALTER TABLE clm.chaincode_builds ADD CONSTRAINT chk_builds_type
    CHECK (builder_type IN ('docker', 'kubernetes', 'external'));

ALTER TABLE clm.emergency_halt_policies ADD CONSTRAINT chk_halt_severity
    CHECK (severity_threshold IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL'));

-- ============================================================================
-- Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_packages_chaincode_version ON clm.packages(chaincode_id, version);
CREATE INDEX IF NOT EXISTS idx_packages_tenant_status ON clm.packages(tenant_id, package_type, created_at);

CREATE INDEX IF NOT EXISTS idx_deployments_tenant_channel ON clm.deployments(tenant_id, channel_id, status);
CREATE INDEX IF NOT EXISTS idx_deployments_committed ON clm.deployments(committed_block, committed_at)
    WHERE committed_block IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_approvals_type ON clm.approvals(deployment_id, approval_type, approved_at);

CREATE INDEX IF NOT EXISTS idx_security_attestations_severity ON clm.security_attestations(critical_count, high_count)
    WHERE critical_count > 0 OR high_count > 0;

CREATE INDEX IF NOT EXISTS idx_emergency_halts_unresolved ON clm.emergency_halts(chaincode_id, created_at)
    WHERE resumed_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_sboms_format ON clm.sboms(format, generated_at);

CREATE INDEX IF NOT EXISTS idx_chaincode_definitions_name ON clm.chaincode_definitions(chaincode_name, channel_id, sequence DESC);

CREATE INDEX IF NOT EXISTS idx_chaincode_collections_name ON clm.chaincode_collections(channel_id, chaincode_id, collection_name);

CREATE INDEX IF NOT EXISTS idx_chaincode_builds_status ON clm.chaincode_builds(status, started_at)
    WHERE status IN ('PENDING', 'IN_PROGRESS');
-- <<< migrations/clm/009_clm_constraints_indexes.up.sql


-- >>> migrations/policy/007_policy_missing_tables.up.sql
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
-- <<< migrations/policy/007_policy_missing_tables.up.sql


-- >>> migrations/policy/008_policy_constraints_indexes.up.sql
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
-- <<< migrations/policy/008_policy_constraints_indexes.up.sql


-- >>> migrations/oracle/007_oracle_missing_tables.up.sql
-- Oracle Missing Enterprise Tables
-- oracle_payloads, oracle_consensus_votes, oracle_scheduled_jobs,
-- oracle_price_feeds, oracle_exchange_rates, oracle_source_health_checks,
-- webhook_subscriptions

-- ============================================================================
-- Oracle Payloads
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_payloads (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    sequence        BIGINT NOT NULL,
    payload_type    VARCHAR(32) NOT NULL,
    payload_data    BYTEA NOT NULL,
    payload_hash    BYTEA NOT NULL,
    signature       BYTEA,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT now(),
    correlation_id  VARCHAR(64),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_oracle_payloads_unique ON oracle.oracle_payloads(source_id, sequence);
CREATE INDEX IF NOT EXISTS idx_oracle_payloads_type ON oracle.oracle_payloads(source_id, payload_type, timestamp);

-- ============================================================================
-- Oracle Consensus Votes
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_consensus_votes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consensus_id    VARCHAR(64) NOT NULL,
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    payload_id      UUID NOT NULL REFERENCES oracle.oracle_payloads(id),
    vote_value      BYTEA NOT NULL,
    vote_hash       BYTEA NOT NULL,
    weight          INT NOT NULL DEFAULT 1,
    accepted        BOOLEAN,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_consensus_votes_consensus ON oracle.oracle_consensus_votes(consensus_id, accepted);
CREATE INDEX IF NOT EXISTS idx_consensus_votes_source ON oracle.oracle_consensus_votes(source_id, created_at);

-- ============================================================================
-- Oracle Scheduled Jobs
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_scheduled_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID REFERENCES oracle.sources(id),
    job_name        VARCHAR(128) NOT NULL,
    job_type        VARCHAR(32) NOT NULL, -- "CRON", "INTERVAL", "EVENT_DRIVEN"
    cron_expression VARCHAR(64),
    interval_seconds INT,
    payload_template JSONB NOT NULL DEFAULT '{}',
    target_channel  VARCHAR(64),
    target_chaincode VARCHAR(64),
    active          BOOLEAN NOT NULL DEFAULT true,
    last_run_at     TIMESTAMPTZ,
    last_run_status VARCHAR(16),
    next_run_at     TIMESTAMPTZ,
    run_count       INT NOT NULL DEFAULT 0,
    failure_count   INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_oracle_scheduled_active ON oracle.oracle_scheduled_jobs(next_run_at, active)
    WHERE active = true;

-- ============================================================================
-- Oracle Price Feeds
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_price_feeds (
    id              BIGSERIAL PRIMARY KEY,
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    base_asset      VARCHAR(16) NOT NULL,
    quote_asset     VARCHAR(16) NOT NULL,
    price           NUMERIC(36, 18) NOT NULL,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT now(),
    block_timestamp TIMESTAMPTZ,
    confidence      NUMERIC(5, 4) NOT NULL DEFAULT 1.0,
    volume_24h      NUMERIC(36, 18),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_price_feeds_pair ON oracle.oracle_price_feeds(base_asset, quote_asset, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_price_feeds_source ON oracle.oracle_price_feeds(source_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_price_feeds_time ON oracle.oracle_price_feeds USING BRIN(timestamp);

-- ============================================================================
-- Oracle Exchange Rates
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_exchange_rates (
    id              BIGSERIAL PRIMARY KEY,
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    from_currency   VARCHAR(3) NOT NULL,
    to_currency     VARCHAR(3) NOT NULL,
    rate            NUMERIC(36, 18) NOT NULL,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_exchange_rates_pair ON oracle.oracle_exchange_rates(from_currency, to_currency, timestamp DESC);

-- ============================================================================
-- Oracle Source Health Checks
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.source_health_checks (
    id              BIGSERIAL PRIMARY KEY,
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    status          VARCHAR(16) NOT NULL, -- HEALTHY, DEGRADED, UNREACHABLE
    latency_ms      BIGINT,
    error_message   TEXT,
    checked_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_health_checks_source ON oracle.source_health_checks(source_id, checked_at DESC);
CREATE INDEX IF NOT EXISTS idx_health_checks_status ON oracle.source_health_checks(status, checked_at)
    WHERE status != 'HEALTHY';

-- ============================================================================
-- Oracle Webhook Subscriptions
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.webhook_subscriptions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID REFERENCES oracle.sources(id),
    tenant_id       VARCHAR(64),
    name            VARCHAR(128) NOT NULL,
    url             VARCHAR(512) NOT NULL,
    secret_hash     BYTEA,
    event_types     TEXT[] NOT NULL DEFAULT '{}',
    active          BOOLEAN NOT NULL DEFAULT true,
    delivery_count  INT NOT NULL DEFAULT 0,
    failure_count   INT NOT NULL DEFAULT 0,
    last_delivered_at TIMESTAMPTZ,
    last_failure_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_oracle_webhooks_source ON oracle.webhook_subscriptions(source_id, active);
CREATE INDEX IF NOT EXISTS idx_oracle_webhooks_events ON oracle.webhook_subscriptions USING GIN(event_types);

-- ============================================================================
-- RLS
-- ============================================================================
ALTER TABLE oracle.oracle_payloads ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.oracle_consensus_votes ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.oracle_scheduled_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.oracle_price_feeds ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.oracle_exchange_rates ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.source_health_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.webhook_subscriptions ENABLE ROW LEVEL SECURITY;

CREATE POLICY oracle_payloads_channel_isolation ON oracle.oracle_payloads
    FOR ALL USING (source_id IN (SELECT id FROM oracle.sources WHERE authorized_channels @> ARRAY[current_setting('app.current_channel', true)]));

CREATE POLICY oracle_price_feeds_select_all ON oracle.oracle_price_feeds
    FOR SELECT USING (current_setting('app.current_role', true) IS NOT NULL AND current_setting('app.current_role', true) != '');

CREATE POLICY oracle_price_feeds_all_service ON oracle.oracle_price_feeds
    FOR ALL USING (current_setting('app.current_role', true) IN ('service', 'baas_admin', 'oracle_adapter'));

CREATE POLICY oracle_webhooks_tenant_isolation ON oracle.webhook_subscriptions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE oracle.sources ADD CONSTRAINT chk_sources_rate_limit
    CHECK (rate_limit_per_second > 0);

ALTER TABLE oracle.oracle_price_feeds ADD CONSTRAINT chk_price_confidence
    CHECK (confidence >= 0 AND confidence <= 1);

ALTER TABLE oracle.oracle_price_feeds ADD CONSTRAINT chk_price_positive
    CHECK (price >= 0);

-- ============================================================================
-- Global Sources (public feeds readable by all tenants)
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.global_sources (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(128) NOT NULL,
    endpoint        VARCHAR(512) NOT NULL,
    source_type     oracle_source_type NOT NULL DEFAULT 'payment',
    public_key      BYTEA,
    status          oracle_source_status NOT NULL DEFAULT 'ACTIVE',
    description     TEXT,
    authorized_channels TEXT[] NOT NULL DEFAULT '{}',
    authorized_chaincodes TEXT[] NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system'
);

ALTER TABLE oracle.global_sources ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.global_sources FORCE ROW LEVEL SECURITY;
CREATE POLICY global_sources_read_all ON oracle.global_sources FOR SELECT USING (current_setting('app.current_role', true) IS NOT NULL AND current_setting('app.current_role', true) != '');
CREATE POLICY global_sources_admin_write ON oracle.global_sources FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
-- <<< migrations/oracle/007_oracle_missing_tables.up.sql


-- >>> migrations/compliance/009_compliance_missing_tables.up.sql
-- Compliance Missing Enterprise Tables
-- mirror_private_data, mirror_transaction_endorsements, mirror_transaction_inputs,
-- mirror_block_metadata, mirror_key_history, compliance_rules, regulatory_frameworks

-- ============================================================================
-- Mirror Private Data
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_private_data (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id      VARCHAR(128) NOT NULL,
    block_number        BIGINT NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    chaincode_id        VARCHAR(64) NOT NULL,
    collection_name     VARCHAR(64) NOT NULL,
    key                 VARCHAR(512) NOT NULL,
    value               BYTEA,
    is_delete           BOOLEAN NOT NULL DEFAULT false,
    previous_value      BYTEA,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    collection_hash     BYTEA,

    prev_hash           BYTEA,
    row_hash            BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_mirror_private_tx ON compliance.mirror_private_data(transaction_id, collection_name);
CREATE INDEX IF NOT EXISTS idx_mirror_private_channel ON compliance.mirror_private_data(channel_id, chaincode_id, collection_name, key);
CREATE INDEX IF NOT EXISTS idx_mirror_private_time ON compliance.mirror_private_data(committed_at, channel_id);

-- Hash chain trigger
CREATE OR REPLACE FUNCTION compliance.compute_private_data_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_private_data
    WHERE channel_id = NEW.channel_id
      AND collection_name = NEW.collection_name
      AND block_number <= NEW.block_number
      AND committed_at < NEW.committed_at
    ORDER BY committed_at DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.transaction_id, '') ||
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.collection_name, '') ||
        COALESCE(NEW.key, '') ||
        COALESCE(encode(NEW.value, 'hex'), '') ||
        NEW.is_delete::text ||
        COALESCE(encode(NEW.collection_hash, 'hex'), '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS mirror_private_data_hash_chain ON compliance.mirror_private_data;
CREATE TRIGGER mirror_private_data_hash_chain
    BEFORE INSERT ON compliance.mirror_private_data
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_private_data_hash();

DROP TRIGGER IF EXISTS mirror_private_data_prevent_update ON compliance.mirror_private_data;
CREATE TRIGGER mirror_private_data_prevent_update
    BEFORE UPDATE ON compliance.mirror_private_data
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS mirror_private_data_prevent_delete ON compliance.mirror_private_data;
CREATE TRIGGER mirror_private_data_prevent_delete
    BEFORE DELETE ON compliance.mirror_private_data
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ============================================================================
-- Mirror Transaction Endorsements
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_transaction_endorsements (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id      VARCHAR(128) NOT NULL,
    block_number        BIGINT NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    endorser_msp_id     VARCHAR(64) NOT NULL,
    endorser_signature  BYTEA,
    response_payload    BYTEA,
    response_status     INT,
    response_message    TEXT,
    latency_ms          BIGINT,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mirror_endorsements_tx ON compliance.mirror_transaction_endorsements(transaction_id);
CREATE INDEX IF NOT EXISTS idx_mirror_endorsements_channel ON compliance.mirror_transaction_endorsements(channel_id, block_number);

-- ============================================================================
-- Mirror Transaction Inputs
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_transaction_inputs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id      VARCHAR(128) NOT NULL UNIQUE,
    block_number        BIGINT NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    chaincode_id        VARCHAR(64) NOT NULL,
    function            VARCHAR(128),
    args                JSONB NOT NULL DEFAULT '[]',
    transient_data_keys TEXT[] NOT NULL DEFAULT '{}',
    input_hash          BYTEA NOT NULL,
    creator_identity    BYTEA,
    creator_msp_id      VARCHAR(64),
    nonce               BYTEA,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mirror_inputs_tx ON compliance.mirror_transaction_inputs(transaction_id);
CREATE INDEX IF NOT EXISTS idx_mirror_inputs_channel ON compliance.mirror_transaction_inputs(channel_id, chaincode_id, function);

-- ============================================================================
-- Mirror Block Metadata
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_block_metadata (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    block_number        BIGINT NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    metadata_type       VARCHAR(32) NOT NULL, -- SIGNATURES, LAST_CONFIG, TRANSACTIONS_FILTER, ORDERER
    metadata_index      INT NOT NULL,
    metadata_value      BYTEA,
    metadata_hash       BYTEA,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE(block_number, channel_id, metadata_type, metadata_index)
);

CREATE INDEX IF NOT EXISTS idx_mirror_block_meta ON compliance.mirror_block_metadata(channel_id, block_number, metadata_type);

-- ============================================================================
-- Mirror Key History
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_key_history (
    id                  BIGSERIAL PRIMARY KEY,
    channel_id          VARCHAR(64) NOT NULL,
    chaincode_id        VARCHAR(64) NOT NULL,
    collection_name     VARCHAR(64) NOT NULL DEFAULT '',
    key                 VARCHAR(512) NOT NULL,
    value               BYTEA,
    version             BYTEA,
    transaction_id      VARCHAR(128) NOT NULL,
    block_number        BIGINT NOT NULL,
    is_delete           BOOLEAN NOT NULL DEFAULT false,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mirror_key_history_lookup ON compliance.mirror_key_history(channel_id, chaincode_id, collection_name, key, block_number DESC);
CREATE INDEX IF NOT EXISTS idx_mirror_key_history_tx ON compliance.mirror_key_history(transaction_id);

-- ============================================================================
-- Compliance Rules
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.compliance_rules (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           VARCHAR(64),
    rule_name           VARCHAR(128) NOT NULL,
    rule_type           VARCHAR(32) NOT NULL, -- "STRUCTURING", "RAPID_MOVEMENT", "SANCTIONS", "CUSTOM"
    description         TEXT,
    configuration       JSONB NOT NULL DEFAULT '{}',
    severity            VARCHAR(16) NOT NULL DEFAULT 'MEDIUM',
    active              BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_compliance_rules_tenant ON compliance.compliance_rules(tenant_id, active);
CREATE INDEX IF NOT EXISTS idx_compliance_rules_type ON compliance.compliance_rules(rule_type, active);

-- ============================================================================
-- Regulatory Frameworks
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.regulatory_frameworks (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                VARCHAR(16) NOT NULL UNIQUE,
    name                VARCHAR(128) NOT NULL,
    jurisdiction        VARCHAR(64) NOT NULL,
    description         TEXT,
    report_types        TEXT[] NOT NULL DEFAULT '{}',
    submission_methods  TEXT[] NOT NULL DEFAULT '{}',
    retention_years     INT NOT NULL DEFAULT 7,
    active              BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed regulatory frameworks
INSERT INTO compliance.regulatory_frameworks (code, name, jurisdiction, description, report_types, retention_years)
VALUES
    ('RBZ', 'Reserve Bank of Zimbabwe', 'Zimbabwe', 'Central banking and monetary policy regulations', ARRAY['DAILY_SUMMARY', 'BALANCE_ATTESTATION', 'AUDIT_TRAIL'], 7),
    ('ZIMRA', 'Zimbabwe Revenue Authority', 'Zimbabwe', 'Tax and customs regulations', ARRAY['AUDIT_TRAIL', 'CUSTOM'], 7),
    ('SEC', 'Securities and Exchange Commission', 'Zimbabwe', 'Securities trading regulations', ARRAY['DAILY_SUMMARY', 'SUSPICIOUS_ACTIVITY'], 10),
    ('PAC', 'Public Accounts Committee', 'Zimbabwe', 'Public financial accountability', ARRAY['AUDIT_TRAIL', 'SYSTEM_CHANNEL_GOVERNANCE'], 15),
    ('PDPA', 'Data Protection Act', 'Zimbabwe', 'Personal data protection regulations', ARRAY['IDENTITY_LIFECYCLE', 'AUDIT_TRAIL'], 7)
ON CONFLICT (code) DO NOTHING;

-- ============================================================================
-- Fix data_archive_records hash chain
-- ============================================================================
ALTER TABLE compliance.data_archive_records
    ADD COLUMN IF NOT EXISTS prev_hash BYTEA,
    ADD COLUMN IF NOT EXISTS row_hash BYTEA NOT NULL DEFAULT '\x00';

CREATE OR REPLACE FUNCTION compliance.compute_archive_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.data_archive_records
    WHERE table_name = NEW.table_name
      AND archived_at < NEW.archived_at
    ORDER BY archived_at DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.table_name, '') ||
        COALESCE(NEW.archive_start::text, '') ||
        COALESCE(NEW.archive_end::text, '') ||
        NEW.row_count::text ||
        COALESCE(NEW.minio_reference, '') ||
        COALESCE(encode(NEW.checksum, 'hex'), '') ||
        COALESCE(NEW.compression_format, '') ||
        NEW.original_size_bytes::text ||
        NEW.compressed_size_bytes::text ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS data_archive_hash_chain ON compliance.data_archive_records;
CREATE TRIGGER data_archive_hash_chain
    BEFORE INSERT ON compliance.data_archive_records
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_archive_hash();

DROP TRIGGER IF EXISTS data_archive_prevent_update ON compliance.data_archive_records;
CREATE TRIGGER data_archive_prevent_update
    BEFORE UPDATE ON compliance.data_archive_records
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS data_archive_prevent_delete ON compliance.data_archive_records;
CREATE TRIGGER data_archive_prevent_delete
    BEFORE DELETE ON compliance.data_archive_records
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ============================================================================
-- Fix mirror_blocks hash chain (use block_number instead of version)
-- ============================================================================
CREATE OR REPLACE FUNCTION compliance.compute_mirror_block_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_blocks
    WHERE channel_id = NEW.channel_id
      AND block_number < NEW.block_number
    ORDER BY block_number DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.block_hash, '') ||
        NEW.transaction_count::text ||
        NEW.valid_count::text ||
        NEW.invalid_count::text ||
        COALESCE(NEW.committed_at::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- Re-attach trigger
DROP TRIGGER IF EXISTS mirror_blocks_hash_chain ON compliance.mirror_blocks;
CREATE TRIGGER mirror_blocks_hash_chain
    BEFORE INSERT ON compliance.mirror_blocks
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_mirror_block_hash();

-- ============================================================================
-- Fix mirror_transactions hash chain (remove or use block_number ordering)
-- Since tx_id is unique, hash chain per channel+block makes more sense
-- ============================================================================
CREATE OR REPLACE FUNCTION compliance.compute_mirror_tx_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_transactions
    WHERE channel_id = NEW.channel_id
      AND block_number = NEW.block_number
      AND tx_index < NEW.tx_index
    ORDER BY tx_index DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.id, '') ||
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.function, '') ||
        COALESCE(NEW.status::text, '') ||
        COALESCE(NEW.validation_code, '') ||
        COALESCE(NEW.committed_at::text, '') ||
        COALESCE(NEW.creator_msp_id, '') ||
        COALESCE(NEW.tx_index::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS mirror_transactions_hash_chain ON compliance.mirror_transactions;
CREATE TRIGGER mirror_transactions_hash_chain
    BEFORE INSERT ON compliance.mirror_transactions
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_mirror_tx_hash();

-- ============================================================================
-- Fix mirror_state_writes hash chain (use serial instead of committed_at)
-- ============================================================================
ALTER TABLE compliance.mirror_state_writes ADD COLUMN IF NOT EXISTS write_sequence BIGSERIAL;

CREATE OR REPLACE FUNCTION compliance.compute_state_write_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_state_writes
    WHERE channel_id = NEW.channel_id
      AND block_number = NEW.block_number
      AND write_sequence < NEW.write_sequence
    ORDER BY write_sequence DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.transaction_id, '') ||
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.key, '') ||
        COALESCE(encode(NEW.value, 'hex'), '') ||
        NEW.is_delete::text ||
        COALESCE(encode(NEW.previous_value, 'hex'), '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS mirror_state_writes_hash_chain ON compliance.mirror_state_writes;
CREATE TRIGGER mirror_state_writes_hash_chain
    BEFORE INSERT ON compliance.mirror_state_writes
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_state_write_hash();

-- ============================================================================
-- RLS on new tables
-- ============================================================================
ALTER TABLE compliance.mirror_private_data ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_transaction_endorsements ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_transaction_inputs ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_block_metadata ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_key_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.compliance_rules ENABLE ROW LEVEL SECURITY;

CREATE POLICY mirror_private_channel_isolation ON compliance.mirror_private_data
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_endorsements_channel_isolation ON compliance.mirror_transaction_endorsements
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_inputs_channel_isolation ON compliance.mirror_transaction_inputs
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_block_meta_channel_isolation ON compliance.mirror_block_metadata
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_key_history_channel_isolation ON compliance.mirror_key_history
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY compliance_rules_tenant_isolation ON compliance.compliance_rules
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));
-- <<< migrations/compliance/009_compliance_missing_tables.up.sql


-- >>> migrations/compliance/010_compliance_constraints_indexes.up.sql
-- Compliance CHECK Constraints and Missing Indexes

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE compliance.reports ADD CONSTRAINT chk_reports_format
    CHECK (format IN ('pdf', 'csv', 'json', 'xlsx', 'parquet'));

ALTER TABLE compliance.reports ADD CONSTRAINT chk_reports_period
    CHECK (period_end > period_start);

ALTER TABLE compliance.mirror_blocks ADD CONSTRAINT chk_mirror_blocks_counts
    CHECK (transaction_count >= 0 AND valid_count >= 0 AND invalid_count >= 0);

ALTER TABLE compliance.anomalies ADD CONSTRAINT chk_anomalies_severity
    CHECK (severity IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL'));

ALTER TABLE compliance.data_archive_records ADD CONSTRAINT chk_archive_compression
    CHECK (compression_format IN ('zstd', 'gzip', 'lz4', 'brotli'));

ALTER TABLE compliance.data_archive_records ADD CONSTRAINT chk_archive_size
    CHECK (compressed_size_bytes <= original_size_bytes);

-- ============================================================================
-- Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_reports_period_format ON compliance.reports(tenant_id, period_start, period_end, format);
CREATE INDEX IF NOT EXISTS idx_reports_generated_brin ON compliance.reports USING BRIN(created_at);

CREATE INDEX IF NOT EXISTS idx_mirror_blocks_time_series ON compliance.mirror_blocks(channel_id, block_number);
CREATE INDEX IF NOT EXISTS idx_mirror_blocks_hash ON compliance.mirror_blocks(block_hash, channel_id);

CREATE INDEX IF NOT EXISTS idx_mirror_tx_creator ON compliance.mirror_transactions(creator_msp_id, channel_id, committed_at);
CREATE INDEX IF NOT EXISTS idx_mirror_tx_function ON compliance.mirror_transactions(chaincode_id, function, committed_at);

CREATE INDEX IF NOT EXISTS idx_mirror_state_key_lookup ON compliance.mirror_state_writes(channel_id, chaincode_id, key, committed_at);

CREATE INDEX IF NOT EXISTS idx_mirror_private_lookup ON compliance.mirror_private_data(channel_id, chaincode_id, collection_name, key);

CREATE INDEX IF NOT EXISTS idx_mirror_endorsements_msp ON compliance.mirror_transaction_endorsements(endorser_msp_id, channel_id);

CREATE INDEX IF NOT EXISTS idx_mirror_inputs_function ON compliance.mirror_transaction_inputs(chaincode_id, function);

CREATE INDEX IF NOT EXISTS idx_mirror_key_history_lookup ON compliance.mirror_key_history(channel_id, chaincode_id, key, block_number DESC);

CREATE INDEX IF NOT EXISTS idx_anomalies_unresolved_severity ON compliance.anomalies(tenant_id, severity, created_at)
    WHERE resolved = false;

CREATE INDEX IF NOT EXISTS idx_mirror_events_name ON compliance.mirror_chaincode_events(channel_id, event_name, committed_at);

CREATE INDEX IF NOT EXISTS idx_regulatory_submissions_status ON compliance.regulatory_submissions(status, submitted_at);

CREATE INDEX IF NOT EXISTS idx_data_archive_table ON compliance.data_archive_records(table_name, archive_start);

-- GIN indexes
CREATE INDEX IF NOT EXISTS idx_anomalies_evidence ON compliance.anomalies USING GIN(evidence);
CREATE INDEX IF NOT EXISTS idx_compliance_rules_config ON compliance.compliance_rules USING GIN(configuration);
-- <<< migrations/compliance/010_compliance_constraints_indexes.up.sql

