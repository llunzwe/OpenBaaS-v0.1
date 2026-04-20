-- Policy Engine Hash Chain Triggers

-- ---------------------------------------------------------------------------
-- Rules Hash Chain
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
        COALESCE(NEW.rule_type, '') ||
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

DROP TRIGGER IF EXISTS rules_hash_chain ON policy.rules;
CREATE TRIGGER rules_hash_chain
    BEFORE INSERT ON policy.rules
    FOR EACH ROW EXECUTE FUNCTION policy.compute_rule_hash();

DROP TRIGGER IF EXISTS rules_prevent_update ON policy.rules;
CREATE TRIGGER rules_prevent_update
    BEFORE UPDATE ON policy.rules
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS rules_prevent_delete ON policy.rules;
CREATE TRIGGER rules_prevent_delete
    BEFORE DELETE ON policy.rules
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Policy Sets Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION policy.compute_policy_set_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM policy.policy_sets
    WHERE tenant_id = NEW.tenant_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id, '') ||
        NEW.version::text ||
        array_to_string(NEW.rule_ids::text[], ',') ||
        COALESCE(NEW.activated_at::text, '') ||
        COALESCE(NEW.activated_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS policy_sets_hash_chain ON policy.policy_sets;
CREATE TRIGGER policy_sets_hash_chain
    BEFORE INSERT ON policy.policy_sets
    FOR EACH ROW EXECUTE FUNCTION policy.compute_policy_set_hash();

DROP TRIGGER IF EXISTS policy_sets_prevent_update ON policy.policy_sets;
CREATE TRIGGER policy_sets_prevent_update
    BEFORE UPDATE ON policy.policy_sets
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS policy_sets_prevent_delete ON policy.policy_sets;
CREATE TRIGGER policy_sets_prevent_delete
    BEFORE DELETE ON policy.policy_sets
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Decisions Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION policy.compute_decision_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM policy.decisions
    ORDER BY id DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.transaction_id, '') ||
        COALESCE(NEW.decision, '') ||
        COALESCE(NEW.violated_rule_id::text, '') ||
        COALESCE(NEW.violation_code, '') ||
        COALESCE(NEW.justification, '') ||
        COALESCE(NEW.evaluated_at::text, '') ||
        NEW.latency_micros::text ||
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
-- Exceptions Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION policy.compute_exception_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM policy.exceptions
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.rule_id::text, '') ||
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.justification, '') ||
        COALESCE(NEW.valid_from::text, '') ||
        COALESCE(NEW.valid_until::text, '') ||
        COALESCE(NEW.granted_by, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS exceptions_hash_chain ON policy.exceptions;
CREATE TRIGGER exceptions_hash_chain
    BEFORE INSERT ON policy.exceptions
    FOR EACH ROW EXECUTE FUNCTION policy.compute_exception_hash();

DROP TRIGGER IF EXISTS exceptions_prevent_update ON policy.exceptions;
CREATE TRIGGER exceptions_prevent_update
    BEFORE UPDATE ON policy.exceptions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS exceptions_prevent_delete ON policy.exceptions;
CREATE TRIGGER exceptions_prevent_delete
    BEFORE DELETE ON policy.exceptions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Sanctions Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION policy.compute_sanctions_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM policy.sanctions
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.identifier, '') ||
        COALESCE(NEW.identifier_type, '') ||
        COALESCE(NEW.list_source, '') ||
        COALESCE(NEW.list_category, '') ||
        NEW.active::text ||
        COALESCE(NEW.metadata::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS sanctions_hash_chain ON policy.sanctions;
CREATE TRIGGER sanctions_hash_chain
    BEFORE INSERT ON policy.sanctions
    FOR EACH ROW EXECUTE FUNCTION policy.compute_sanctions_hash();

DROP TRIGGER IF EXISTS sanctions_prevent_update ON policy.sanctions;
CREATE TRIGGER sanctions_prevent_update
    BEFORE UPDATE ON policy.sanctions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS sanctions_prevent_delete ON policy.sanctions;
CREATE TRIGGER sanctions_prevent_delete
    BEFORE DELETE ON policy.sanctions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
