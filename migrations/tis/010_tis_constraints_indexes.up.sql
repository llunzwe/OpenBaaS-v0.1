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
