-- CLM SBOM and Expanded Security Attestation

-- ---------------------------------------------------------------------------
-- SBOM table
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS clm.sboms (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id      UUID NOT NULL REFERENCES clm.packages(id),
    format          VARCHAR(16) NOT NULL DEFAULT 'SPDX_JSON',
    sbom_data       JSONB NOT NULL,
    sbom_hash       BYTEA NOT NULL,
    generated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    generator_tool  VARCHAR(128) NOT NULL DEFAULT 'syft'
);

CREATE INDEX IF NOT EXISTS idx_sboms_package ON clm.sboms(package_id);

-- ---------------------------------------------------------------------------
-- Security attestation (detailed scan results)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS clm.security_attestations (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment_id       UUID NOT NULL REFERENCES clm.deployments(id),
    package_id          UUID NOT NULL REFERENCES clm.packages(id),
    determinism_passed  BOOLEAN NOT NULL DEFAULT false,
    forbidden_calls_passed BOOLEAN NOT NULL DEFAULT false,
    critical_count      INT NOT NULL DEFAULT 0,
    high_count          INT NOT NULL DEFAULT 0,
    medium_count        INT NOT NULL DEFAULT 0,
    low_count           INT NOT NULL DEFAULT 0,
    scanner_version     VARCHAR(32) NOT NULL,
    scanned_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    scan_report_hash    BYTEA,

    version_seq         INT NOT NULL DEFAULT 1,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system',

    prev_hash           BYTEA,
    row_hash            BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_security_attestations_deployment ON clm.security_attestations(deployment_id);
CREATE INDEX IF NOT EXISTS idx_security_attestations_package ON clm.security_attestations(package_id);

-- Hash chain trigger for security_attestations
CREATE OR REPLACE FUNCTION clm.compute_attestation_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM clm.security_attestations
    WHERE deployment_id = NEW.deployment_id
      AND version_seq < NEW.version_seq
    ORDER BY version_seq DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.deployment_id::text, '') ||
        COALESCE(NEW.package_id::text, '') ||
        NEW.determinism_passed::text ||
        NEW.forbidden_calls_passed::text ||
        NEW.critical_count::text ||
        NEW.high_count::text ||
        NEW.medium_count::text ||
        NEW.low_count::text ||
        COALESCE(NEW.scanner_version, '') ||
        NEW.version_seq::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS security_attestations_hash_chain ON clm.security_attestations;
CREATE TRIGGER security_attestations_hash_chain
    BEFORE INSERT ON clm.security_attestations
    FOR EACH ROW EXECUTE FUNCTION clm.compute_attestation_hash();

DROP TRIGGER IF EXISTS security_attestations_prevent_update ON clm.security_attestations;
CREATE TRIGGER security_attestations_prevent_update
    BEFORE UPDATE ON clm.security_attestations
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS security_attestations_prevent_delete ON clm.security_attestations;
CREATE TRIGGER security_attestations_prevent_delete
    BEFORE DELETE ON clm.security_attestations
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
