-- Policy Sanctions List Hash-Chain and Index Improvements

-- ---------------------------------------------------------------------------
-- Update sanctions hash trigger to include new fields
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION policy.compute_sanctions_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM policy.sanctions
    WHERE identifier = NEW.identifier
      AND identifier_type = NEW.identifier_type
      AND list_source = NEW.list_source
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.identifier, '') ||
        COALESCE(NEW.identifier_type, '') ||
        COALESCE(NEW.list_source, '') ||
        COALESCE(NEW.list_category, '') ||
        COALESCE(NEW.list_version, '') ||
        NEW.active::text ||
        COALESCE(encode(NEW.identifier_hash, 'hex'), '') ||
        COALESCE(NEW.metadata::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- Re-attach trigger (it was already attached in 002_hash_chain but we updated the function)
DROP TRIGGER IF EXISTS sanctions_hash_chain ON policy.sanctions;
CREATE TRIGGER sanctions_hash_chain
    BEFORE INSERT ON policy.sanctions
    FOR EACH ROW EXECUTE FUNCTION policy.compute_sanctions_hash();

-- ---------------------------------------------------------------------------
-- Covering index for fast sanctions lookups
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_sanctions_hash_lookup
    ON policy.sanctions(identifier_hash, list_source, active)
    WHERE identifier_hash IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_sanctions_version
    ON policy.sanctions(list_source, list_version, active);
