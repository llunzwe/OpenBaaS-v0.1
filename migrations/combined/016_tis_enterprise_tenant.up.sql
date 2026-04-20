-- TIS Enterprise Tenant Fields
-- Adds regulatory and enterprise identity columns to the hash-chained tenant ledger.
-- Also updates the hash-chain trigger to include new fields.

-- ---------------------------------------------------------------------------
-- Step 1: Add enterprise columns to tis.tenants
-- ---------------------------------------------------------------------------
ALTER TABLE tis.tenants
    ADD COLUMN IF NOT EXISTS registration_number VARCHAR(64),
    ADD COLUMN IF NOT EXISTS tax_id VARCHAR(64),
    ADD COLUMN IF NOT EXISTS industry_sector VARCHAR(32),
    ADD COLUMN IF NOT EXISTS legal_framework VARCHAR(32),
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(2) DEFAULT 'ZW',
    ADD COLUMN IF NOT EXISTS data_residency_zone VARCHAR(32) DEFAULT 'ZW-EAST',
    ADD COLUMN IF NOT EXISTS authorized_capital_zwl NUMERIC(24, 4),
    ADD COLUMN IF NOT EXISTS paid_up_capital_zwl NUMERIC(24, 4),
    ADD COLUMN IF NOT EXISTS suspension_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS suspension_reason TEXT,
    ADD COLUMN IF NOT EXISTS data_retention_days INT DEFAULT 2555, -- 7 years
    ADD COLUMN IF NOT EXISTS two_factor_enforced BOOLEAN DEFAULT false,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

-- ---------------------------------------------------------------------------
-- Step 2: Convert status to enum type
-- ---------------------------------------------------------------------------
ALTER TABLE tis.tenants ALTER COLUMN status DROP DEFAULT;
ALTER TABLE tis.tenants ALTER COLUMN status DROP DEFAULT;
ALTER TABLE tis.tenants ALTER COLUMN status TYPE tenant_status USING status::tenant_status;
ALTER TABLE tis.tenants ALTER COLUMN status SET DEFAULT 'PENDING';
ALTER TABLE tis.tenants ALTER COLUMN status SET DEFAULT 'PENDING';

-- ---------------------------------------------------------------------------
-- Step 3: Regulatory lookup indexes
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_tenants_registration_number ON tis.tenants(registration_number) WHERE registration_number IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_tenants_tax_id ON tis.tenants(tax_id) WHERE tax_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_tenants_country_industry ON tis.tenants(country_code, industry_sector, status);

-- ---------------------------------------------------------------------------
-- Step 4: Update hash-chain trigger to include new fields
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION tis.compute_tenant_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM tis.tenants
    WHERE msp_id = NEW.msp_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.msp_id, '') ||
        COALESCE(NEW.legal_name, '') ||
        COALESCE(NEW.status::text, '') ||
        COALESCE(NEW.root_cert, '') ||
        COALESCE(NEW.intermediate_cert, '') ||
        COALESCE(NEW.tier, '') ||
        COALESCE(NEW.admin_email, '') ||
        COALESCE(NEW.registration_number, '') ||
        COALESCE(NEW.tax_id, '') ||
        COALESCE(NEW.industry_sector, '') ||
        COALESCE(NEW.legal_framework, '') ||
        COALESCE(NEW.country_code, '') ||
        COALESCE(NEW.data_residency_zone, '') ||
        COALESCE(NEW.authorized_capital_zwl::text, '') ||
        COALESCE(NEW.paid_up_capital_zwl::text, '') ||
        COALESCE(NEW.suspension_reason, '') ||
        COALESCE(NEW.data_retention_days::text, '') ||
        COALESCE(NEW.two_factor_enforced::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
