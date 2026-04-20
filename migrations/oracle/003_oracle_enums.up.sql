-- Oracle Gateway Enum Conversions and Enterprise Fields

-- ---------------------------------------------------------------------------
-- Sources: enum status + signature scheme + rate limiting
-- ---------------------------------------------------------------------------
ALTER TABLE oracle.sources
    ADD COLUMN IF NOT EXISTS tenant_id VARCHAR(64),
    ADD COLUMN IF NOT EXISTS signature_scheme VARCHAR(16) DEFAULT 'HMAC_SHA256',
    ADD COLUMN IF NOT EXISTS rate_limit_per_second BIGINT NOT NULL DEFAULT 10,
    ADD COLUMN IF NOT EXISTS last_heartbeat TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS registered_by TEXT NOT NULL DEFAULT 'system',
    ADD COLUMN IF NOT EXISTS description TEXT,
    ADD COLUMN IF NOT EXISTS authorized_channels TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS authorized_chaincodes TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

ALTER TABLE oracle.sources ALTER COLUMN status DROP DEFAULT;
ALTER TABLE oracle.sources ALTER COLUMN status TYPE oracle_source_status USING status::oracle_source_status;
ALTER TABLE oracle.sources ALTER COLUMN status SET DEFAULT 'ACTIVE';
ALTER TABLE oracle.sources ALTER COLUMN source_type DROP DEFAULT;
ALTER TABLE oracle.sources ALTER COLUMN source_type TYPE oracle_source_type USING source_type::oracle_source_type;
ALTER TABLE oracle.sources ALTER COLUMN source_type SET DEFAULT 'payment';

-- ---------------------------------------------------------------------------
-- Sequence ledgers: add gap tracking column
-- ---------------------------------------------------------------------------
ALTER TABLE oracle.sequence_ledgers
    ADD COLUMN IF NOT EXISTS channel_id VARCHAR(64),
    ADD COLUMN IF NOT EXISTS gap_count BIGINT NOT NULL DEFAULT 0;

-- ---------------------------------------------------------------------------
-- Ingestion log: enum status + latency tracking
-- ---------------------------------------------------------------------------
ALTER TABLE oracle.ingestion_log
    ADD COLUMN IF NOT EXISTS latency_ms BIGINT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ;

ALTER TABLE oracle.ingestion_log ALTER COLUMN status DROP DEFAULT;
ALTER TABLE oracle.ingestion_log ALTER COLUMN status TYPE ingestion_status USING status::ingestion_status;
ALTER TABLE oracle.ingestion_log ALTER COLUMN status SET DEFAULT 'SUCCESS';

-- ---------------------------------------------------------------------------
-- Update sources hash trigger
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
        COALESCE(NEW.source_type::text, '') ||
        COALESCE(encode(NEW.public_key, 'hex'), '') ||
        COALESCE(NEW.status::text, '') ||
        COALESCE(NEW.signature_scheme, '') ||
        NEW.rate_limit_per_second::text ||
        COALESCE(NEW.registered_by, '') ||
        COALESCE(NEW.description, '') ||
        array_to_string(NEW.authorized_channels, ',') ||
        array_to_string(NEW.authorized_chaincodes, ',') ||
        COALESCE(NEW.tenant_id, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
