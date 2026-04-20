-- Compliance Engine Hash Chain Triggers

-- ---------------------------------------------------------------------------
-- Reports Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION compliance.compute_report_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.reports
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.report_type, '') ||
        COALESCE(NEW.title, '') ||
        COALESCE(NEW.format, '') ||
        COALESCE(encode(NEW.content, 'hex'), '') ||
        COALESCE(encode(NEW.attestation_hash, 'hex'), '') ||
        COALESCE(NEW.generated_by, '') ||
        COALESCE(NEW.period_start::text, '') ||
        COALESCE(NEW.period_end::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS reports_hash_chain ON compliance.reports;
CREATE TRIGGER reports_hash_chain
    BEFORE INSERT ON compliance.reports
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_report_hash();

DROP TRIGGER IF EXISTS reports_prevent_update ON compliance.reports;
CREATE TRIGGER reports_prevent_update
    BEFORE UPDATE ON compliance.reports
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS reports_prevent_delete ON compliance.reports;
CREATE TRIGGER reports_prevent_delete
    BEFORE DELETE ON compliance.reports
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Attestations Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION compliance.compute_attestation_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.attestations
    WHERE report_id = NEW.report_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.report_id::text, '') ||
        COALESCE(encode(NEW.report_hash, 'hex'), '') ||
        COALESCE(NEW.blockchain_tx_id, '') ||
        COALESCE(NEW.block_number::text, '') ||
        COALESCE(NEW.attested_at::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS attestations_hash_chain ON compliance.attestations;
CREATE TRIGGER attestations_hash_chain
    BEFORE INSERT ON compliance.attestations
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_attestation_hash();

DROP TRIGGER IF EXISTS attestations_prevent_update ON compliance.attestations;
CREATE TRIGGER attestations_prevent_update
    BEFORE UPDATE ON compliance.attestations
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS attestations_prevent_delete ON compliance.attestations;
CREATE TRIGGER attestations_prevent_delete
    BEFORE DELETE ON compliance.attestations
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Mirror Blocks Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION compliance.compute_mirror_block_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_blocks
    WHERE channel_id = NEW.channel_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.block_hash, '') ||
        NEW.transaction_count::text ||
        NEW.valid_count::text ||
        NEW.invalid_count::text ||
        COALESCE(NEW.committed_at::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS mirror_blocks_hash_chain ON compliance.mirror_blocks;
CREATE TRIGGER mirror_blocks_hash_chain
    BEFORE INSERT ON compliance.mirror_blocks
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_mirror_block_hash();

DROP TRIGGER IF EXISTS mirror_blocks_prevent_update ON compliance.mirror_blocks;
CREATE TRIGGER mirror_blocks_prevent_update
    BEFORE UPDATE ON compliance.mirror_blocks
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS mirror_blocks_prevent_delete ON compliance.mirror_blocks;
CREATE TRIGGER mirror_blocks_prevent_delete
    BEFORE DELETE ON compliance.mirror_blocks
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Mirror Transactions Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION compliance.compute_mirror_tx_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_transactions
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.id, '') ||
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.function, '') ||
        COALESCE(NEW.status, '') ||
        COALESCE(NEW.validation_code, '') ||
        COALESCE(NEW.committed_at::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS mirror_transactions_hash_chain ON compliance.mirror_transactions;
CREATE TRIGGER mirror_transactions_hash_chain
    BEFORE INSERT ON compliance.mirror_transactions
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_mirror_tx_hash();

DROP TRIGGER IF EXISTS mirror_transactions_prevent_update ON compliance.mirror_transactions;
CREATE TRIGGER mirror_transactions_prevent_update
    BEFORE UPDATE ON compliance.mirror_transactions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS mirror_transactions_prevent_delete ON compliance.mirror_transactions;
CREATE TRIGGER mirror_transactions_prevent_delete
    BEFORE DELETE ON compliance.mirror_transactions
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Anomalies Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION compliance.compute_anomaly_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.anomalies
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.anomaly_type, '') ||
        COALESCE(NEW.description, '') ||
        COALESCE(NEW.severity, '') ||
        NEW.resolved::text ||
        COALESCE(NEW.resolved_at::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS anomalies_hash_chain ON compliance.anomalies;
CREATE TRIGGER anomalies_hash_chain
    BEFORE INSERT ON compliance.anomalies
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_anomaly_hash();

DROP TRIGGER IF EXISTS anomalies_prevent_update ON compliance.anomalies;
CREATE TRIGGER anomalies_prevent_update
    BEFORE UPDATE ON compliance.anomalies
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS anomalies_prevent_delete ON compliance.anomalies;
CREATE TRIGGER anomalies_prevent_delete
    BEFORE DELETE ON compliance.anomalies
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
