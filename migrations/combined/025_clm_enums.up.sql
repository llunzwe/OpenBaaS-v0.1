-- CLM Enum Conversions and Enterprise Fields
-- ---------------------------------------------------------------------------
-- Packages: enum language + container fields
-- ---------------------------------------------------------------------------
ALTER TABLE clm.packages
    ADD COLUMN IF NOT EXISTS package_type package_type NOT NULL DEFAULT 'SOURCE_ARCHIVE',
    ADD COLUMN IF NOT EXISTS container_registry VARCHAR(256),
    ADD COLUMN IF NOT EXISTS container_repository VARCHAR(256),
    ADD COLUMN IF NOT EXISTS container_tag VARCHAR(64),
    ADD COLUMN IF NOT EXISTS container_digest BYTEA,
    ADD COLUMN IF NOT EXISTS cosign_signature BYTEA,
    ADD COLUMN IF NOT EXISTS sbom_format VARCHAR(16),
    ADD COLUMN IF NOT EXISTS sbom_hash BYTEA,
    ADD COLUMN IF NOT EXISTS slsa_level INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

ALTER TABLE clm.packages ALTER COLUMN language DROP DEFAULT;
ALTER TABLE clm.packages ALTER COLUMN language TYPE chaincode_language USING language::chaincode_language;
ALTER TABLE clm.packages ALTER COLUMN language SET DEFAULT 'go';

-- ---------------------------------------------------------------------------
-- Deployments: enum status + audit fields
-- ---------------------------------------------------------------------------
ALTER TABLE clm.deployments
    ADD COLUMN IF NOT EXISTS channel_id VARCHAR(64),
    ADD COLUMN IF NOT EXISTS committed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS committed_by TEXT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

ALTER TABLE clm.deployments ALTER COLUMN status DROP DEFAULT;
ALTER TABLE clm.deployments ALTER COLUMN status TYPE deployment_status USING status::deployment_status;
ALTER TABLE clm.deployments ALTER COLUMN status SET DEFAULT 'SUBMITTED';

-- ---------------------------------------------------------------------------
-- Approvals: enum approval_type + timestamp
-- ---------------------------------------------------------------------------
ALTER TABLE clm.approvals
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ADD COLUMN IF NOT EXISTS approval_type approval_type NOT NULL DEFAULT 'TENANT_ADMIN';

-- ---------------------------------------------------------------------------
-- Scan reports: severity counts + SBOM linkage
-- ---------------------------------------------------------------------------
ALTER TABLE clm.scan_reports
    ADD COLUMN IF NOT EXISTS critical_count INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS high_count INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS medium_count INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS low_count INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS scan_report_hash BYTEA,
    ADD COLUMN IF NOT EXISTS scanned_at TIMESTAMPTZ;

-- ---------------------------------------------------------------------------
-- Update package hash trigger
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION clm.compute_package_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM clm.packages
    WHERE id = NEW.id
      AND version_seq < NEW.version_seq
    ORDER BY version_seq DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.version, '') ||
        COALESCE(NEW.checksum, '') ||
        NEW.package_size::text ||
        COALESCE(NEW.language::text, '') ||
        COALESCE(NEW.package_type::text, '') ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.tenant_id, '') ||
        NEW.version_seq::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- ---------------------------------------------------------------------------
-- Update deployment hash trigger
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION clm.compute_deployment_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM clm.deployments
    WHERE id = NEW.id
      AND version_seq < NEW.version_seq
    ORDER BY version_seq DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.version, '') ||
        NEW.sequence::text ||
        COALESCE(NEW.status::text, '') ||
        COALESCE(NEW.package_checksum, '') ||
        COALESCE(NEW.committed_block, '') ||
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.channel_id, '') ||
        NEW.version_seq::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
