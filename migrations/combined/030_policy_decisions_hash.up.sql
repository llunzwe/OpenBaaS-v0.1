-- Policy Decisions Hash-Chain Fix
-- Decisions is a high-volume table that was missing proper hash-chain integrity.
-- We add version + hash columns and a trigger, preserving existing rows.

-- ---------------------------------------------------------------------------
-- Step 1: Add missing hash-chain columns
-- ---------------------------------------------------------------------------
ALTER TABLE policy.decisions
    ADD COLUMN IF NOT EXISTS version INT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS prev_hash BYTEA,
    ADD COLUMN IF NOT EXISTS row_hash BYTEA NOT NULL DEFAULT '\x00',
    ADD COLUMN IF NOT EXISTS created_by TEXT NOT NULL DEFAULT 'system';

-- ---------------------------------------------------------------------------
-- Step 2: Create hash-chain trigger for new inserts
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION policy.compute_decision_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM policy.decisions
    WHERE tenant_id = NEW.tenant_id
      AND transaction_id = NEW.transaction_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.transaction_id, '') ||
        COALESCE(NEW.decision::text, '') ||
        COALESCE(NEW.violated_rule_id::text, '') ||
        COALESCE(NEW.violation_code, '') ||
        COALESCE(NEW.justification, '') ||
        NEW.latency_micros::text ||
        NEW.policy_set_version::text ||
        NEW.cache_hit::text ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS decisions_hash_chain ON policy.decisions;
CREATE TRIGGER decisions_hash_chain
    BEFORE INSERT ON policy.decisions
    FOR EACH ROW EXECUTE FUNCTION policy.compute_decision_hash();

DROP TRIGGER IF EXISTS decisions_prevent_update ON policy.decisions;
CREATE TRIGGER decisions_prevent_update
    BEFORE UPDATE ON policy.decisions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS decisions_prevent_delete ON policy.decisions;
CREATE TRIGGER decisions_prevent_delete
    BEFORE DELETE ON policy.decisions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Step 3: Backfill row_hash for existing rows (best-effort single version)
-- ---------------------------------------------------------------------------
-- Temporarily drop prevent_update to allow backfill
DROP TRIGGER IF EXISTS decisions_prevent_update ON policy.decisions;

UPDATE policy.decisions
SET row_hash = digest(
    COALESCE(tenant_id, '') ||
    COALESCE(transaction_id, '') ||
    COALESCE(decision::text, '') ||
    COALESCE(violated_rule_id::text, '') ||
    COALESCE(violation_code, '') ||
    COALESCE(justification, '') ||
    latency_micros::text ||
    COALESCE(policy_set_version::text, '') ||
    cache_hit::text ||
    version::text ||
    COALESCE(created_by, ''),
    'sha256'
)
WHERE row_hash = '\x00';

-- Re-attach prevent_update trigger
CREATE TRIGGER decisions_prevent_update
    BEFORE UPDATE ON policy.decisions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();
