-- Compliance Missing Enterprise Tables
-- mirror_private_data, mirror_transaction_endorsements, mirror_transaction_inputs,
-- mirror_block_metadata, mirror_key_history, compliance_rules, regulatory_frameworks

-- ============================================================================
-- Mirror Private Data
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_private_data (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id      VARCHAR(128) NOT NULL,
    block_number        BIGINT NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    chaincode_id        VARCHAR(64) NOT NULL,
    collection_name     VARCHAR(64) NOT NULL,
    key                 VARCHAR(512) NOT NULL,
    value               BYTEA,
    is_delete           BOOLEAN NOT NULL DEFAULT false,
    previous_value      BYTEA,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    collection_hash     BYTEA,

    prev_hash           BYTEA,
    row_hash            BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_mirror_private_tx ON compliance.mirror_private_data(transaction_id, collection_name);
CREATE INDEX IF NOT EXISTS idx_mirror_private_channel ON compliance.mirror_private_data(channel_id, chaincode_id, collection_name, key);
CREATE INDEX IF NOT EXISTS idx_mirror_private_time ON compliance.mirror_private_data(committed_at, channel_id);

-- Hash chain trigger
CREATE OR REPLACE FUNCTION compliance.compute_private_data_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_private_data
    WHERE channel_id = NEW.channel_id
      AND collection_name = NEW.collection_name
      AND block_number <= NEW.block_number
      AND committed_at < NEW.committed_at
    ORDER BY committed_at DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.transaction_id, '') ||
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.collection_name, '') ||
        COALESCE(NEW.key, '') ||
        COALESCE(encode(NEW.value, 'hex'), '') ||
        NEW.is_delete::text ||
        COALESCE(encode(NEW.collection_hash, 'hex'), '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS mirror_private_data_hash_chain ON compliance.mirror_private_data;
CREATE TRIGGER mirror_private_data_hash_chain
    BEFORE INSERT ON compliance.mirror_private_data
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_private_data_hash();

DROP TRIGGER IF EXISTS mirror_private_data_prevent_update ON compliance.mirror_private_data;
CREATE TRIGGER mirror_private_data_prevent_update
    BEFORE UPDATE ON compliance.mirror_private_data
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS mirror_private_data_prevent_delete ON compliance.mirror_private_data;
CREATE TRIGGER mirror_private_data_prevent_delete
    BEFORE DELETE ON compliance.mirror_private_data
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ============================================================================
-- Mirror Transaction Endorsements
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_transaction_endorsements (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id      VARCHAR(128) NOT NULL,
    block_number        BIGINT NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    endorser_msp_id     VARCHAR(64) NOT NULL,
    endorser_signature  BYTEA,
    response_payload    BYTEA,
    response_status     INT,
    response_message    TEXT,
    latency_ms          BIGINT,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mirror_endorsements_tx ON compliance.mirror_transaction_endorsements(transaction_id);
CREATE INDEX IF NOT EXISTS idx_mirror_endorsements_channel ON compliance.mirror_transaction_endorsements(channel_id, block_number);

-- ============================================================================
-- Mirror Transaction Inputs
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_transaction_inputs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id      VARCHAR(128) NOT NULL UNIQUE,
    block_number        BIGINT NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    chaincode_id        VARCHAR(64) NOT NULL,
    function            VARCHAR(128),
    args                JSONB NOT NULL DEFAULT '[]',
    transient_data_keys TEXT[] NOT NULL DEFAULT '{}',
    input_hash          BYTEA NOT NULL,
    creator_identity    BYTEA,
    creator_msp_id      VARCHAR(64),
    nonce               BYTEA,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mirror_inputs_tx ON compliance.mirror_transaction_inputs(transaction_id);
CREATE INDEX IF NOT EXISTS idx_mirror_inputs_channel ON compliance.mirror_transaction_inputs(channel_id, chaincode_id, function);

-- ============================================================================
-- Mirror Block Metadata
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_block_metadata (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    block_number        BIGINT NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    metadata_type       VARCHAR(32) NOT NULL, -- SIGNATURES, LAST_CONFIG, TRANSACTIONS_FILTER, ORDERER
    metadata_index      INT NOT NULL,
    metadata_value      BYTEA,
    metadata_hash       BYTEA,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE(block_number, channel_id, metadata_type, metadata_index)
);

CREATE INDEX IF NOT EXISTS idx_mirror_block_meta ON compliance.mirror_block_metadata(channel_id, block_number, metadata_type);

-- ============================================================================
-- Mirror Key History
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.mirror_key_history (
    id                  BIGSERIAL PRIMARY KEY,
    channel_id          VARCHAR(64) NOT NULL,
    chaincode_id        VARCHAR(64) NOT NULL,
    collection_name     VARCHAR(64) NOT NULL DEFAULT '',
    key                 VARCHAR(512) NOT NULL,
    value               BYTEA,
    version             BYTEA,
    transaction_id      VARCHAR(128) NOT NULL,
    block_number        BIGINT NOT NULL,
    is_delete           BOOLEAN NOT NULL DEFAULT false,
    committed_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mirror_key_history_lookup ON compliance.mirror_key_history(channel_id, chaincode_id, collection_name, key, block_number DESC);
CREATE INDEX IF NOT EXISTS idx_mirror_key_history_tx ON compliance.mirror_key_history(transaction_id);

-- ============================================================================
-- Compliance Rules
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.compliance_rules (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           VARCHAR(64),
    rule_name           VARCHAR(128) NOT NULL,
    rule_type           VARCHAR(32) NOT NULL, -- "STRUCTURING", "RAPID_MOVEMENT", "SANCTIONS", "CUSTOM"
    description         TEXT,
    configuration       JSONB NOT NULL DEFAULT '{}',
    severity            VARCHAR(16) NOT NULL DEFAULT 'MEDIUM',
    active              BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_compliance_rules_tenant ON compliance.compliance_rules(tenant_id, active);
CREATE INDEX IF NOT EXISTS idx_compliance_rules_type ON compliance.compliance_rules(rule_type, active);

-- ============================================================================
-- Regulatory Frameworks
-- ============================================================================
CREATE TABLE IF NOT EXISTS compliance.regulatory_frameworks (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                VARCHAR(16) NOT NULL UNIQUE,
    name                VARCHAR(128) NOT NULL,
    jurisdiction        VARCHAR(64) NOT NULL,
    description         TEXT,
    report_types        TEXT[] NOT NULL DEFAULT '{}',
    submission_methods  TEXT[] NOT NULL DEFAULT '{}',
    retention_years     INT NOT NULL DEFAULT 7,
    active              BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed regulatory frameworks
INSERT INTO compliance.regulatory_frameworks (code, name, jurisdiction, description, report_types, retention_years)
VALUES
    ('RBZ', 'Reserve Bank of Zimbabwe', 'Zimbabwe', 'Central banking and monetary policy regulations', ARRAY['DAILY_SUMMARY', 'BALANCE_ATTESTATION', 'AUDIT_TRAIL'], 7),
    ('ZIMRA', 'Zimbabwe Revenue Authority', 'Zimbabwe', 'Tax and customs regulations', ARRAY['AUDIT_TRAIL', 'CUSTOM'], 7),
    ('SEC', 'Securities and Exchange Commission', 'Zimbabwe', 'Securities trading regulations', ARRAY['DAILY_SUMMARY', 'SUSPICIOUS_ACTIVITY'], 10),
    ('PAC', 'Public Accounts Committee', 'Zimbabwe', 'Public financial accountability', ARRAY['AUDIT_TRAIL', 'SYSTEM_CHANNEL_GOVERNANCE'], 15),
    ('PDPA', 'Data Protection Act', 'Zimbabwe', 'Personal data protection regulations', ARRAY['IDENTITY_LIFECYCLE', 'AUDIT_TRAIL'], 7)
ON CONFLICT (code) DO NOTHING;

-- ============================================================================
-- Fix data_archive_records hash chain
-- ============================================================================
ALTER TABLE compliance.data_archive_records
    ADD COLUMN IF NOT EXISTS prev_hash BYTEA,
    ADD COLUMN IF NOT EXISTS row_hash BYTEA NOT NULL DEFAULT '\x00';

CREATE OR REPLACE FUNCTION compliance.compute_archive_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.data_archive_records
    WHERE table_name = NEW.table_name
      AND archived_at < NEW.archived_at
    ORDER BY archived_at DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.table_name, '') ||
        COALESCE(NEW.archive_start::text, '') ||
        COALESCE(NEW.archive_end::text, '') ||
        NEW.row_count::text ||
        COALESCE(NEW.minio_reference, '') ||
        COALESCE(encode(NEW.checksum, 'hex'), '') ||
        COALESCE(NEW.compression_format, '') ||
        NEW.original_size_bytes::text ||
        NEW.compressed_size_bytes::text ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS data_archive_hash_chain ON compliance.data_archive_records;
CREATE TRIGGER data_archive_hash_chain
    BEFORE INSERT ON compliance.data_archive_records
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_archive_hash();

DROP TRIGGER IF EXISTS data_archive_prevent_update ON compliance.data_archive_records;
CREATE TRIGGER data_archive_prevent_update
    BEFORE UPDATE ON compliance.data_archive_records
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS data_archive_prevent_delete ON compliance.data_archive_records;
CREATE TRIGGER data_archive_prevent_delete
    BEFORE DELETE ON compliance.data_archive_records
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ============================================================================
-- Fix mirror_blocks hash chain (use block_number instead of version)
-- ============================================================================
CREATE OR REPLACE FUNCTION compliance.compute_mirror_block_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_blocks
    WHERE channel_id = NEW.channel_id
      AND block_number < NEW.block_number
    ORDER BY block_number DESC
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

-- Re-attach trigger
DROP TRIGGER IF EXISTS mirror_blocks_hash_chain ON compliance.mirror_blocks;
CREATE TRIGGER mirror_blocks_hash_chain
    BEFORE INSERT ON compliance.mirror_blocks
    FOR EACH ROW EXECUTE FUNCTION compliance.compute_mirror_block_hash();

-- ============================================================================
-- Fix mirror_transactions hash chain (remove or use block_number ordering)
-- Since tx_id is unique, hash chain per channel+block makes more sense
-- ============================================================================
CREATE OR REPLACE FUNCTION compliance.compute_mirror_tx_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.mirror_transactions
    WHERE channel_id = NEW.channel_id
      AND block_number = NEW.block_number
      AND tx_index < NEW.tx_index
    ORDER BY tx_index DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.id, '') ||
        NEW.block_number::text ||
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.chaincode_id, '') ||
        COALESCE(NEW.function, '') ||
        COALESCE(NEW.status::text, '') ||
        COALESCE(NEW.validation_code, '') ||
        COALESCE(NEW.committed_at::text, '') ||
        COALESCE(NEW.creator_msp_id, '') ||
        COALESCE(NEW.tx_index::text, '') ||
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

-- ============================================================================
-- Fix mirror_state_writes hash chain (use serial instead of committed_at)
-- ============================================================================
ALTER TABLE compliance.mirror_state_writes ADD COLUMN IF NOT EXISTS write_sequence BIGSERIAL;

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
      AND write_sequence < NEW.write_sequence
    ORDER BY write_sequence DESC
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

-- ============================================================================
-- RLS on new tables
-- ============================================================================
ALTER TABLE compliance.mirror_private_data ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_transaction_endorsements ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_transaction_inputs ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_block_metadata ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_key_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.compliance_rules ENABLE ROW LEVEL SECURITY;

CREATE POLICY mirror_private_channel_isolation ON compliance.mirror_private_data
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_endorsements_channel_isolation ON compliance.mirror_transaction_endorsements
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_inputs_channel_isolation ON compliance.mirror_transaction_inputs
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_block_meta_channel_isolation ON compliance.mirror_block_metadata
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_key_history_channel_isolation ON compliance.mirror_key_history
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY compliance_rules_tenant_isolation ON compliance.compliance_rules
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));
