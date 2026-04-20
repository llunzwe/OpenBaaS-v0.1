-- Oracle Sequence Gap Tracking
-- Detects and resolves out-of-order or missing oracle sequences.

CREATE TABLE IF NOT EXISTS oracle.sequence_gaps (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id           UUID NOT NULL REFERENCES oracle.sources(id),
    channel_id          VARCHAR(64) NOT NULL,
    expected_sequence   BIGINT NOT NULL,
    actual_sequence     BIGINT NOT NULL,
    gap_size            BIGINT NOT NULL,
    status              gap_status NOT NULL DEFAULT 'OPEN',
    detected_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at         TIMESTAMPTZ,
    resolution_type     VARCHAR(32),
    resolution_tx_id    VARCHAR(128),

    prev_hash           BYTEA,
    row_hash            BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_sequence_gaps_source ON oracle.sequence_gaps(source_id, channel_id, status);
CREATE INDEX IF NOT EXISTS idx_sequence_gaps_open ON oracle.sequence_gaps(source_id, channel_id) WHERE status = 'OPEN';

-- Lightweight hash (not versioned per source, just per table insert order)
CREATE OR REPLACE FUNCTION oracle.compute_gap_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM oracle.sequence_gaps
    WHERE source_id = NEW.source_id
      AND channel_id = NEW.channel_id
      AND detected_at < NEW.detected_at
    ORDER BY detected_at DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.source_id::text, '') ||
        COALESCE(NEW.channel_id, '') ||
        NEW.expected_sequence::text ||
        NEW.actual_sequence::text ||
        NEW.gap_size::text ||
        COALESCE(NEW.status::text, '') ||
        COALESCE(NEW.resolution_type, '') ||
        COALESCE(NEW.resolution_tx_id, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS sequence_gaps_hash_chain ON oracle.sequence_gaps;
CREATE TRIGGER sequence_gaps_hash_chain
    BEFORE INSERT ON oracle.sequence_gaps
    FOR EACH ROW EXECUTE FUNCTION oracle.compute_gap_hash();

DROP TRIGGER IF EXISTS sequence_gaps_prevent_update ON oracle.sequence_gaps;
CREATE TRIGGER sequence_gaps_prevent_update
    BEFORE UPDATE ON oracle.sequence_gaps
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS sequence_gaps_prevent_delete ON oracle.sequence_gaps;
CREATE TRIGGER sequence_gaps_prevent_delete
    BEFORE DELETE ON oracle.sequence_gaps
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
