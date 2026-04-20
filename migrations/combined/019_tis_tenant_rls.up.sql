-- Row-Level Security for TIS
-- Enforces tenant isolation at the database layer.

-- ---------------------------------------------------------------------------
-- Enable RLS on TIS tables
-- ---------------------------------------------------------------------------
ALTER TABLE tis.tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.identities ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.revocations ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.hsm_ceremonies ENABLE ROW LEVEL SECURITY;

-- ---------------------------------------------------------------------------
-- Tenant isolation: users see only their own MSP data
-- ---------------------------------------------------------------------------
CREATE POLICY tenant_isolation ON tis.tenants
    FOR ALL
    USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY identity_tenant_isolation ON tis.identities
    FOR ALL
    USING (
        tenant_id IN (
            SELECT id FROM tis.tenants
            WHERE msp_id = current_setting('app.current_tenant', true)
        )
    );

CREATE POLICY revocation_tenant_isolation ON tis.revocations
    FOR ALL
    USING (
        identity_id IN (
            SELECT id FROM tis.identities
            WHERE tenant_id IN (
                SELECT id FROM tis.tenants
                WHERE msp_id = current_setting('app.current_tenant', true)
            )
        )
    );

CREATE POLICY hsm_tenant_isolation ON tis.hsm_ceremonies
    FOR ALL
    USING (
        tenant_id IN (
            SELECT id FROM tis.tenants
            WHERE msp_id = current_setting('app.current_tenant', true)
        )
    );

-- ---------------------------------------------------------------------------
-- Provider admin bypass
-- ---------------------------------------------------------------------------
CREATE POLICY provider_admin_bypass ON tis.tenants
    FOR ALL
    USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY provider_admin_identity_bypass ON tis.identities
    FOR ALL
    USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY provider_admin_revocation_bypass ON tis.revocations
    FOR ALL
    USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY provider_admin_hsm_bypass ON tis.hsm_ceremonies
    FOR ALL
    USING (current_setting('app.current_role', true) = 'baas_provider_admin');

-- ---------------------------------------------------------------------------
-- Force RLS for table owners (defense in depth)
-- ---------------------------------------------------------------------------
ALTER TABLE tis.tenants FORCE ROW LEVEL SECURITY;
ALTER TABLE tis.identities FORCE ROW LEVEL SECURITY;
ALTER TABLE tis.revocations FORCE ROW LEVEL SECURITY;
ALTER TABLE tis.hsm_ceremonies FORCE ROW LEVEL SECURITY;

-- ---------------------------------------------------------------------------
-- RLS on non-hash-chained contact tables
-- ---------------------------------------------------------------------------
ALTER TABLE tis.tenant_contacts ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.tenant_addresses ENABLE ROW LEVEL SECURITY;
ALTER TABLE tis.tenant_quotas ENABLE ROW LEVEL SECURITY;

CREATE POLICY contacts_tenant_isolation ON tis.tenant_contacts
    FOR ALL USING (
        tenant_id IN (
            SELECT id FROM tis.tenants
            WHERE msp_id = current_setting('app.current_tenant', true)
        )
    );

CREATE POLICY addresses_tenant_isolation ON tis.tenant_addresses
    FOR ALL USING (
        tenant_id IN (
            SELECT id FROM tis.tenants
            WHERE msp_id = current_setting('app.current_tenant', true)
        )
    );

CREATE POLICY quotas_tenant_isolation ON tis.tenant_quotas
    FOR ALL USING (
        tenant_id IN (
            SELECT id FROM tis.tenants
            WHERE msp_id = current_setting('app.current_tenant', true)
        )
    );

CREATE POLICY contacts_admin_bypass ON tis.tenant_contacts
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY addresses_admin_bypass ON tis.tenant_addresses
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY quotas_admin_bypass ON tis.tenant_quotas
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
