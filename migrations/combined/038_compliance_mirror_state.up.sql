-- Compliance Mirror State Writes
-- Tracks every key-value state write from chaincode execution for audit replay.

CREATE TABLE IF NOT EXISTS compliance.mirror_state_writes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id  VARCHAR(128) NOT NULL,
    block_number    BIGINT NOT NULL,
    channel_id      VARCHAR(64) NOT NULL,
    chaincode_id    VARCHAR(64) NOT NULL,
    key             VARCHAR(512) NOT NULL,
    value           BYTEA,
    is_delete       BOOLEAN NOT NULL DEFAULT false,
    previous_value  BYTEA,
    committed_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_mirror_state_tx ON compliance.mirror_state_writes(transaction_id, key);
CREATE INDEX IF NOT EXISTS idx_mirror_state_channel ON compliance.mirror_state_writes(channel_id, chaincode_id, key);
CREATE INDEX IF NOT EXISTS idx_mirror_state_time ON compliance.mirror_state_writes(committed_at, channel_id);

-- Hash chain trigger (per channel + block_number ordering)
CREATE OR REPLACE FUNCTION compliance.compute_state_write_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_state_writes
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
        COALESCE(NEW.key, '') ||
        COALESCE(encode(NEW.value, 'hex'), '') ||
        NEW.is_delete::text ||
        COALESCE(encode(NEW.previous_value, 'hex'), '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS mirror_state_writes_hash_chain ON compliance.mirror_state_writes;
CREATE TRIGGER mirror_state_writes_hash_chain
    BEFORE INSERT ON compliance.mirror_state_writes
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_state_write_hash();

DROP TRIGGER IF EXISTS mirror_state_writes_prevent_update ON compliance.mirror_state_writes;
CREATE TRIGGER mirror_state_writes_prevent_update
    BEFORE UPDATE ON compliance.mirror_state_writes
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS mirror_state_writes_prevent_delete ON compliance.mirror_state_writes;
CREATE TRIGGER mirror_state_writes_prevent_delete
    BEFORE DELETE ON compliance.mirror_state_writes
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
