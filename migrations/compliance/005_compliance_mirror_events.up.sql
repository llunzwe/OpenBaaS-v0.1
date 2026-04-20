-- Compliance Mirror Chaincode Events
-- Captures every chaincode event emitted for compliance anomaly detection.

CREATE TABLE IF NOT EXISTS compliance.mirror_chaincode_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id  VARCHAR(128) NOT NULL,
    block_number    BIGINT NOT NULL,
    channel_id      VARCHAR(64) NOT NULL,
    chaincode_id    VARCHAR(64) NOT NULL,
    event_name      VARCHAR(128) NOT NULL,
    payload         BYTEA,
    payload_hash    BYTEA NOT NULL,
    committed_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_mirror_events_tx ON compliance.mirror_chaincode_events(transaction_id);
CREATE INDEX IF NOT EXISTS idx_mirror_events_channel ON compliance.mirror_chaincode_events(channel_id, chaincode_id, event_name);
CREATE INDEX IF NOT EXISTS idx_mirror_events_time ON compliance.mirror_chaincode_events(committed_at, channel_id);

-- Hash chain trigger
CREATE OR REPLACE FUNCTION compliance.compute_event_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_chaincode_events
    WHERE channel_id = NEW.channel_id
      AND block_number = NEW.block_number
      AND committed_at < NEW.committed_at
    ORDER BY committed_at DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.transaction_id, '') ||
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.event_name, '') ||
        COALESCE(encode(NEW.payload, 'hex'), '') ||
        COALESCE(encode(NEW.payload_hash, 'hex'), '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS mirror_chaincode_events_hash_chain ON compliance.mirror_chaincode_events;
CREATE TRIGGER mirror_chaincode_events_hash_chain
    BEFORE INSERT ON compliance.mirror_chaincode_events
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_event_hash();

DROP TRIGGER IF EXISTS mirror_chaincode_events_prevent_update ON compliance.mirror_chaincode_events;
CREATE TRIGGER mirror_chaincode_events_prevent_update
    BEFORE UPDATE ON compliance.mirror_chaincode_events
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS mirror_chaincode_events_prevent_delete ON compliance.mirror_chaincode_events;
CREATE TRIGGER mirror_chaincode_events_prevent_delete
    BEFORE DELETE ON compliance.mirror_chaincode_events
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
