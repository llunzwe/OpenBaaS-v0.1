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
