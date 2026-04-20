-- CLM Emergency Halt and Rollback Records

-- ---------------------------------------------------------------------------
-- Emergency halt records
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS clm.emergency_halts (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment_id           UUID NOT NULL REFERENCES clm.deployments(id),
    chaincode_id            VARCHAR(64) NOT NULL,
    halted_by               TEXT NOT NULL,
    halt_reason             TEXT NOT NULL,
    cve_ids                 TEXT[] NOT NULL DEFAULT '{}',
    endorsement_policy_updated_to BYTEA,
    notification_sent_at    TIMESTAMPTZ,
    notification_channels   TEXT[] NOT NULL DEFAULT '{}',
    resumed_at              TIMESTAMPTZ,
    resumed_by              TEXT,
    patch_deployment_id     UUID REFERENCES clm.deployments(id),

    version_seq             INT NOT NULL DEFAULT 1,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by              TEXT NOT NULL DEFAULT 'system',

    prev_hash               BYTEA,
    row_hash                BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_emergency_halts_chaincode ON clm.emergency_halts(chaincode_id, created_at);
CREATE INDEX IF NOT EXISTS idx_emergency_halts_active ON clm.emergency_halts(chaincode_id) WHERE resumed_at IS NULL;

-- Hash chain trigger
CREATE OR REPLACE FUNCTION clm.compute_halt_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM clm.emergency_halts
    WHERE deployment_id = NEW.deployment_id
      AND version_seq < NEW.version_seq
    ORDER BY version_seq DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.deployment_id::text, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.halted_by, '') ||
        COALESCE(NEW.halt_reason, '') ||
        array_to_string(NEW.cve_ids, ',') ||
        COALESCE(encode(NEW.endorsement_policy_updated_to, 'hex'), '') ||
        COALESCE(NEW.resumed_by, '') ||
        COALESCE(NEW.patch_deployment_id::text, '') ||
        NEW.version_seq::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS emergency_halts_hash_chain ON clm.emergency_halts;
CREATE TRIGGER emergency_halts_hash_chain
    BEFORE INSERT ON clm.emergency_halts
    FOR EACH ROW EXECUTE FUNCTION clm.compute_halt_hash();

DROP TRIGGER IF EXISTS emergency_halts_prevent_update ON clm.emergency_halts;
CREATE TRIGGER emergency_halts_prevent_update
    BEFORE UPDATE ON clm.emergency_halts
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS emergency_halts_prevent_delete ON clm.emergency_halts;
CREATE TRIGGER emergency_halts_prevent_delete
    BEFORE DELETE ON clm.emergency_halts
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Add RLS to non-hash-chained SBOM table
-- ---------------------------------------------------------------------------
ALTER TABLE clm.sboms ENABLE ROW LEVEL SECURITY;

CREATE POLICY sboms_tenant_isolation ON clm.sboms
    FOR ALL USING (
        package_id IN (
            SELECT id FROM clm.packages
            WHERE tenant_id = current_setting('app.current_tenant', true)
        )
    );
