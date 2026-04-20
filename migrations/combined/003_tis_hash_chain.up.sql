-- TIS Hash Chain Triggers
-- Attaches hash-chain computation and update/delete prevention to TIS tables

-- ---------------------------------------------------------------------------
-- Tenants Hash Chain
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
        COALESCE(NEW.status, '') ||
        COALESCE(NEW.root_cert, '') ||
        COALESCE(NEW.intermediate_cert, '') ||
        COALESCE(NEW.tier, '') ||
        COALESCE(NEW.admin_email, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS tenants_hash_chain ON tis.tenants;
CREATE TRIGGER tenants_hash_chain
    BEFORE INSERT ON tis.tenants
    FOR EACH ROW
    EXECUTE FUNCTION tis.compute_tenant_hash();

DROP TRIGGER IF EXISTS tenants_prevent_update ON tis.tenants;
CREATE TRIGGER tenants_prevent_update
    BEFORE UPDATE ON tis.tenants
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS tenants_prevent_delete ON tis.tenants;
CREATE TRIGGER tenants_prevent_delete
    BEFORE DELETE ON tis.tenants
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Identities Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION tis.compute_identity_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM tis.identities
    WHERE tenant_id = NEW.tenant_id
      AND enrollment_id = NEW.enrollment_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id::text, '') ||
        COALESCE(NEW.enrollment_id, '') ||
        COALESCE(NEW.type, '') ||
        COALESCE(NEW.status, '') ||
        COALESCE(NEW.role, '') ||
        COALESCE(NEW.certificate_serial, '') ||
        COALESCE(NEW.certificate_pem, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS identities_hash_chain ON tis.identities;
CREATE TRIGGER identities_hash_chain
    BEFORE INSERT ON tis.identities
    FOR EACH ROW
    EXECUTE FUNCTION tis.compute_identity_hash();

DROP TRIGGER IF EXISTS identities_prevent_update ON tis.identities;
CREATE TRIGGER identities_prevent_update
    BEFORE UPDATE ON tis.identities
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS identities_prevent_delete ON tis.identities;
CREATE TRIGGER identities_prevent_delete
    BEFORE DELETE ON tis.identities
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Revocations Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION tis.compute_revocation_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM tis.revocations
    WHERE identity_id = NEW.identity_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.identity_id::text, '') ||
        COALESCE(NEW.serial_number, '') ||
        COALESCE(NEW.reason, '') ||
        COALESCE(NEW.case_number, '') ||
        COALESCE(encode(NEW.crl_hash, 'hex'), '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS revocations_hash_chain ON tis.revocations;
CREATE TRIGGER revocations_hash_chain
    BEFORE INSERT ON tis.revocations
    FOR EACH ROW
    EXECUTE FUNCTION tis.compute_revocation_hash();

DROP TRIGGER IF EXISTS revocations_prevent_update ON tis.revocations;
CREATE TRIGGER revocations_prevent_update
    BEFORE UPDATE ON tis.revocations
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS revocations_prevent_delete ON tis.revocations;
CREATE TRIGGER revocations_prevent_delete
    BEFORE DELETE ON tis.revocations
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- HSM Ceremonies Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION tis.compute_ceremony_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM tis.hsm_ceremonies
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.ceremony_type, '') ||
        COALESCE(NEW.tenant_id::text, '') ||
        array_to_string(NEW.participants, ',') ||
        COALESCE(NEW.outcome, '') ||
        COALESCE(encode(NEW.transcript_hash, 'hex'), '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS hsm_ceremonies_hash_chain ON tis.hsm_ceremonies;
CREATE TRIGGER hsm_ceremonies_hash_chain
    BEFORE INSERT ON tis.hsm_ceremonies
    FOR EACH ROW
    EXECUTE FUNCTION tis.compute_ceremony_hash();

DROP TRIGGER IF EXISTS hsm_ceremonies_prevent_update ON tis.hsm_ceremonies;
CREATE TRIGGER hsm_ceremonies_prevent_update
    BEFORE UPDATE ON tis.hsm_ceremonies
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS hsm_ceremonies_prevent_delete ON tis.hsm_ceremonies;
CREATE TRIGGER hsm_ceremonies_prevent_delete
    BEFORE DELETE ON tis.hsm_ceremonies
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_delete();
