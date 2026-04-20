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
