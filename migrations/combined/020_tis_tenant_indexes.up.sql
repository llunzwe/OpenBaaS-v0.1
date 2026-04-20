-- TIS Performance and Compliance Indexes
-- ---------------------------------------------------------------------------
-- Covering index for regulatory reporting queries
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_tenants_regulatory_lookup
    ON tis.tenants(country_code, industry_sector, status)
    WHERE registration_number IS NOT NULL;

-- ---------------------------------------------------------------------------
-- Partial index for active tenant operational lookups
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_tenants_active_only
    ON tis.tenants(msp_id, tier)
    WHERE status = 'ACTIVE';

-- ---------------------------------------------------------------------------
-- BRIN index for time-range archival queries on large tables
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_tenants_created_brin
    ON tis.tenants USING BRIN(created_at);

CREATE INDEX IF NOT EXISTS idx_identities_created_brin
    ON tis.identities USING BRIN(created_at);

-- ---------------------------------------------------------------------------
-- GIN index for metadata / JSONB fields (future-proofing)
-- ---------------------------------------------------------------------------
-- Note: tis.tenants does not yet have a metadata JSONB column.
-- When one is added, uncomment:
-- CREATE INDEX IF NOT EXISTS idx_tenants_metadata_gin ON tis.tenants USING GIN(metadata);

-- ---------------------------------------------------------------------------
-- Identity lookup by serial number (CRL / certificate verification path)
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_identities_serial_lookup
    ON tis.identities(certificate_serial, status)
    WHERE certificate_serial IS NOT NULL;

-- ---------------------------------------------------------------------------
-- Revocation lookup by serial number (fast CRL generation)
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_revocations_serial_lookup
    ON tis.revocations(serial_number, created_at);

-- ---------------------------------------------------------------------------
-- HSM ceremony audit trail
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_hsm_ceremonies_tenant
    ON tis.hsm_ceremonies(tenant_id, ceremony_type, created_at);
