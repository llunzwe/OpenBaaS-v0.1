-- Oracle Gateway Hash Chain Triggers

-- ---------------------------------------------------------------------------
-- Sources Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION oracle.compute_source_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM oracle.sources
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.name, '') ||
        COALESCE(NEW.endpoint, '') ||
        COALESCE(NEW.source_type, '') ||
        COALESCE(encode(NEW.public_key, 'hex'), '') ||
        COALESCE(NEW.status, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS sources_hash_chain ON oracle.sources;
CREATE TRIGGER sources_hash_chain
    BEFORE INSERT ON oracle.sources
    FOR EACH ROW EXECUTE FUNCTION oracle.compute_source_hash();

DROP TRIGGER IF EXISTS sources_prevent_update ON oracle.sources;
CREATE TRIGGER sources_prevent_update
    BEFORE UPDATE ON oracle.sources
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS sources_prevent_delete ON oracle.sources;
CREATE TRIGGER sources_prevent_delete
    BEFORE DELETE ON oracle.sources
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Sequence Ledgers Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION oracle.compute_sequence_ledger_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM oracle.sequence_ledgers
    WHERE source_id = NEW.source_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.source_id::text, '') ||
        NEW.last_sequence::text ||
        COALESCE(encode(NEW.last_payload_hash, 'hex'), '') ||
        COALESCE(NEW.last_injected_at::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS sequence_ledgers_hash_chain ON oracle.sequence_ledgers;
CREATE TRIGGER sequence_ledgers_hash_chain
    BEFORE INSERT ON oracle.sequence_ledgers
    FOR EACH ROW EXECUTE FUNCTION oracle.compute_sequence_ledger_hash();

DROP TRIGGER IF EXISTS sequence_ledgers_prevent_update ON oracle.sequence_ledgers;
CREATE TRIGGER sequence_ledgers_prevent_update
    BEFORE UPDATE ON oracle.sequence_ledgers
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS sequence_ledgers_prevent_delete ON oracle.sequence_ledgers;
CREATE TRIGGER sequence_ledgers_prevent_delete
    BEFORE DELETE ON oracle.sequence_ledgers
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Ingestion Log Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION oracle.compute_ingestion_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM oracle.ingestion_log
    WHERE source_id = NEW.source_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.source_id::text, '') ||
        NEW.sequence::text ||
        COALESCE(NEW.status, '') ||
        COALESCE(NEW.failure_reason, '') ||
        COALESCE(NEW.transaction_id, '') ||
        COALESCE(encode(NEW.payload_hash, 'hex'), '') ||
        COALESCE(NEW.target_channel, '') ||
        COALESCE(NEW.target_chaincode, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS ingestion_log_hash_chain ON oracle.ingestion_log;
CREATE TRIGGER ingestion_log_hash_chain
    BEFORE INSERT ON oracle.ingestion_log
    FOR EACH ROW EXECUTE FUNCTION oracle.compute_ingestion_hash();

DROP TRIGGER IF EXISTS ingestion_log_prevent_update ON oracle.ingestion_log;
CREATE TRIGGER ingestion_log_prevent_update
    BEFORE UPDATE ON oracle.ingestion_log
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS ingestion_log_prevent_delete ON oracle.ingestion_log;
CREATE TRIGGER ingestion_log_prevent_delete
    BEFORE DELETE ON oracle.ingestion_log
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
