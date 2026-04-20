-- Policy Engine Enum Conversions and Enterprise Fields

-- ---------------------------------------------------------------------------
-- Rules: enum rule_type + structured config validation
-- ---------------------------------------------------------------------------
ALTER TABLE policy.rules
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

ALTER TABLE policy.rules ALTER COLUMN rule_type TYPE rule_type USING rule_type::rule_type;

-- ---------------------------------------------------------------------------
-- Decisions: enum decision + missing forensic columns
-- ---------------------------------------------------------------------------
ALTER TABLE policy.decisions
    ADD COLUMN IF NOT EXISTS policy_set_version BIGINT,
    ADD COLUMN IF NOT EXISTS cache_hit BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS decision_hash BYTEA,
    ADD COLUMN IF NOT EXISTS evaluated_by TEXT;

ALTER TABLE policy.decisions ALTER COLUMN decision TYPE decision_result USING decision::decision_result;

-- ---------------------------------------------------------------------------
-- Exceptions: add authorization signature and active flag
-- ---------------------------------------------------------------------------
ALTER TABLE policy.exceptions
    ADD COLUMN IF NOT EXISTS authorization_signature BYTEA,
    ADD COLUMN IF NOT EXISTS active BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

-- ---------------------------------------------------------------------------
-- Sanctions: add hash and versioning columns
-- ---------------------------------------------------------------------------
ALTER TABLE policy.sanctions
    ADD COLUMN IF NOT EXISTS identifier_hash BYTEA,
    ADD COLUMN IF NOT EXISTS list_version VARCHAR(32),
    ADD COLUMN IF NOT EXISTS listed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS delisted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

-- ---------------------------------------------------------------------------
-- Update rules hash trigger to include new fields
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION policy.compute_rule_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM policy.rules
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.rule_type::text, '') ||
        COALESCE(NEW.name, '') ||
        COALESCE(NEW.description, '') ||
        NEW.priority::text ||
        NEW.active::text ||
        COALESCE(NEW.configuration::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
