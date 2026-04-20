-- Dual-Table Pattern for Hash-Chained Ledger FK Integrity
--
-- Problem: Append-only hash-chained tables store every version as a new row
-- with the same business UUID. PostgreSQL FK constraints require a stable,
-- single-row target for the referenced key.
--
-- Solution: For each hash-chained entity, maintain a companion *_current
-- table that always contains exactly one row per entity (the latest version).
-- All FKs from other tables point to *_current. The history table remains
-- append-only and hash-chained with no FK constraints.
--
-- Services: TIS (tenants, identities). Pattern can be extended to Factory,
-- CLM, Policy, Oracle, Compliance as needed.

-- ============================================================================
-- TIS Tenants
-- ============================================================================

-- Step 1: Create tenants_current from latest history rows
CREATE TABLE IF NOT EXISTS tis.tenants_current AS
SELECT DISTINCT ON (id) *
FROM tis.tenants
ORDER BY id, version DESC;

ALTER TABLE tis.tenants_current ADD PRIMARY KEY (id);
ALTER TABLE tis.tenants_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE tis.tenants_current ALTER COLUMN msp_id SET NOT NULL;
ALTER TABLE tis.tenants_current ALTER COLUMN legal_name SET NOT NULL;
ALTER TABLE tis.tenants_current ALTER COLUMN status SET NOT NULL;
ALTER TABLE tis.tenants_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE tis.tenants_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE tis.tenants_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE tis.tenants_current ALTER COLUMN row_hash SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_tenants_current_msp ON tis.tenants_current(msp_id);

-- Step 2: Sync trigger — upsert current table on every history insert
CREATE OR REPLACE FUNCTION tis.sync_tenants_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO tis.tenants_current
    SELECT * FROM tis.tenants WHERE row_id = NEW.row_id
    ON CONFLICT (id) DO UPDATE SET
        msp_id = EXCLUDED.msp_id,
        legal_name = EXCLUDED.legal_name,
        status = EXCLUDED.status,
        root_cert = EXCLUDED.root_cert,
        intermediate_cert = EXCLUDED.intermediate_cert,
        tier = EXCLUDED.tier,
        admin_email = EXCLUDED.admin_email,
        registration_number = EXCLUDED.registration_number,
        tax_id = EXCLUDED.tax_id,
        industry_sector = EXCLUDED.industry_sector,
        legal_framework = EXCLUDED.legal_framework,
        country_code = EXCLUDED.country_code,
        data_residency_zone = EXCLUDED.data_residency_zone,
        authorized_capital_zwl = EXCLUDED.authorized_capital_zwl,
        paid_up_capital_zwl = EXCLUDED.paid_up_capital_zwl,
        suspension_expires_at = EXCLUDED.suspension_expires_at,
        suspension_reason = EXCLUDED.suspension_reason,
        data_retention_days = EXCLUDED.data_retention_days,
        two_factor_enforced = EXCLUDED.two_factor_enforced,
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

DROP TRIGGER IF EXISTS tenants_sync_current ON tis.tenants;
CREATE TRIGGER tenants_sync_current
    AFTER INSERT ON tis.tenants
    FOR EACH ROW EXECUTE FUNCTION tis.sync_tenants_current();

-- Step 3: Add FKs from non-hash-chained contact tables to tenants_current
ALTER TABLE tis.tenant_contacts
    ADD CONSTRAINT fk_tenant_contacts_tenant
    FOREIGN KEY (tenant_id) REFERENCES tis.tenants_current(id);

ALTER TABLE tis.tenant_addresses
    ADD CONSTRAINT fk_tenant_addresses_tenant
    FOREIGN KEY (tenant_id) REFERENCES tis.tenants_current(id);

ALTER TABLE tis.tenant_quotas
    ADD CONSTRAINT fk_tenant_quotas_tenant
    FOREIGN KEY (tenant_id) REFERENCES tis.tenants_current(id);

-- ============================================================================
-- TIS Identities
-- ============================================================================

-- Step 1: Create identities_current from latest history rows
CREATE TABLE IF NOT EXISTS tis.identities_current AS
SELECT DISTINCT ON (id) *
FROM tis.identities
ORDER BY id, version DESC;

ALTER TABLE tis.identities_current ADD PRIMARY KEY (id);
ALTER TABLE tis.identities_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE tis.identities_current ALTER COLUMN tenant_id SET NOT NULL;
ALTER TABLE tis.identities_current ALTER COLUMN enrollment_id SET NOT NULL;
ALTER TABLE tis.identities_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE tis.identities_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE tis.identities_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE tis.identities_current ALTER COLUMN row_hash SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_identities_current_enrollment ON tis.identities_current(tenant_id, enrollment_id);

-- Step 2: Sync trigger
CREATE OR REPLACE FUNCTION tis.sync_identities_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO tis.identities_current
    SELECT * FROM tis.identities WHERE row_id = NEW.row_id
    ON CONFLICT (id) DO UPDATE SET
        tenant_id = EXCLUDED.tenant_id,
        enrollment_id = EXCLUDED.enrollment_id,
        type = EXCLUDED.type,
        status = EXCLUDED.status,
        role = EXCLUDED.role,
        certificate_serial = EXCLUDED.certificate_serial,
        certificate_pem = EXCLUDED.certificate_pem,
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

DROP TRIGGER IF EXISTS identities_sync_current ON tis.identities;
CREATE TRIGGER identities_sync_current
    AFTER INSERT ON tis.identities
    FOR EACH ROW EXECUTE FUNCTION tis.sync_identities_current();

-- Step 3: Add FK from revocations to identities_current
ALTER TABLE tis.revocations
    ADD CONSTRAINT fk_revocations_identity
    FOREIGN KEY (identity_id) REFERENCES tis.identities_current(id);

-- ============================================================================
-- Documentation
-- ============================================================================
COMMENT ON TABLE tis.tenants_current IS
    'Mutable current-state mirror of tis.tenants. Serves as the FK target for all tenant references. Updated automatically by trigger on tis.tenants insert.';

COMMENT ON TABLE tis.identities_current IS
    'Mutable current-state mirror of tis.identities. Serves as the FK target for all identity references. Updated automatically by trigger on tis.identities insert.';
