-- CLM Hash Chain Triggers

-- ---------------------------------------------------------------------------
-- Packages Hash Chain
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
        COALESCE(NEW.language, '') ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.tenant_id, '') ||
        NEW.version_seq::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS packages_hash_chain ON clm.packages;
CREATE TRIGGER packages_hash_chain
    BEFORE INSERT ON clm.packages
    FOR EACH ROW EXECUTE FUNCTION clm.compute_package_hash();

DROP TRIGGER IF EXISTS packages_prevent_update ON clm.packages;
CREATE TRIGGER packages_prevent_update
    BEFORE UPDATE ON clm.packages
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS packages_prevent_delete ON clm.packages;
CREATE TRIGGER packages_prevent_delete
    BEFORE DELETE ON clm.packages
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Deployments Hash Chain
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
        COALESCE(NEW.status, '') ||
        COALESCE(NEW.package_checksum, '') ||
        COALESCE(NEW.committed_block, '') ||
        COALESCE(NEW.tenant_id, '') ||
        NEW.version_seq::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS deployments_hash_chain ON clm.deployments;
CREATE TRIGGER deployments_hash_chain
    BEFORE INSERT ON clm.deployments
    FOR EACH ROW EXECUTE FUNCTION clm.compute_deployment_hash();

DROP TRIGGER IF EXISTS deployments_prevent_update ON clm.deployments;
CREATE TRIGGER deployments_prevent_update
    BEFORE UPDATE ON clm.deployments
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS deployments_prevent_delete ON clm.deployments;
CREATE TRIGGER deployments_prevent_delete
    BEFORE DELETE ON clm.deployments
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Approvals Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION clm.compute_approval_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM clm.approvals
    WHERE deployment_id = NEW.deployment_id
      AND organization = NEW.organization
      AND version_seq < NEW.version_seq
    ORDER BY version_seq DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.deployment_id::text, '') ||
        COALESCE(NEW.organization, '') ||
        COALESCE(NEW.approver_spiffe_id, '') ||
        COALESCE(encode(NEW.signature, 'hex'), '') ||
        NEW.version_seq::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS approvals_hash_chain ON clm.approvals;
CREATE TRIGGER approvals_hash_chain
    BEFORE INSERT ON clm.approvals
    FOR EACH ROW EXECUTE FUNCTION clm.compute_approval_hash();

DROP TRIGGER IF EXISTS approvals_prevent_update ON clm.approvals;
CREATE TRIGGER approvals_prevent_update
    BEFORE UPDATE ON clm.approvals
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS approvals_prevent_delete ON clm.approvals;
CREATE TRIGGER approvals_prevent_delete
    BEFORE DELETE ON clm.approvals
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Scan Reports Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION clm.compute_scan_report_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM clm.scan_reports
    WHERE package_id = NEW.package_id
      AND version_seq < NEW.version_seq
    ORDER BY version_seq DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.package_id::text, '') ||
        NEW.determinism_passed::text ||
        NEW.forbidden_calls_passed::text ||
        array_to_string(NEW.vulnerabilities, ',') ||
        COALESCE(NEW.scanner_version, '') ||
        NEW.version_seq::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS scan_reports_hash_chain ON clm.scan_reports;
CREATE TRIGGER scan_reports_hash_chain
    BEFORE INSERT ON clm.scan_reports
    FOR EACH ROW EXECUTE FUNCTION clm.compute_scan_report_hash();

DROP TRIGGER IF EXISTS scan_reports_prevent_update ON clm.scan_reports;
CREATE TRIGGER scan_reports_prevent_update
    BEFORE UPDATE ON clm.scan_reports
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS scan_reports_prevent_delete ON clm.scan_reports;
CREATE TRIGGER scan_reports_prevent_delete
    BEFORE DELETE ON clm.scan_reports
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
