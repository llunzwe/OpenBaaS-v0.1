-- Migration: 049_orderer_checkpoints
-- Description: Cryptographic checkpoint receipts for RBZ block sequence audit
-- Standards: ISO/IEC 27001 (audit integrity), RBZ Directive on DLT Record Keeping

CREATE SCHEMA IF NOT EXISTS orderer;

CREATE TABLE IF NOT EXISTS orderer.checkpoints (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    checkpoint_id       VARCHAR(128) NOT NULL UNIQUE,
    channel_id          VARCHAR(64) NOT NULL,
    start_block         BIGINT NOT NULL,
    end_block           BIGINT NOT NULL,
    merkle_root         BYTEA NOT NULL,
    previous_hash       BYTEA NOT NULL,
    orderer_signature   BYTEA NOT NULL,
    orderer_msp_id      VARCHAR(64) NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    row_hash            BYTEA NOT NULL DEFAULT '\x00',
    prev_hash           BYTEA
);

-- Index for auditor queries by channel and block range
CREATE INDEX IF NOT EXISTS idx_checkpoints_channel_end
    ON orderer.checkpoints(channel_id, end_block DESC);

-- Index for hash chain lookups
CREATE INDEX IF NOT EXISTS idx_checkpoints_prev_hash
    ON orderer.checkpoints(prev_hash) WHERE prev_hash IS NOT NULL;

-- Partial index for latest checkpoint per channel
CREATE INDEX IF NOT EXISTS idx_checkpoints_latest
    ON orderer.checkpoints(channel_id, end_block DESC)
    WHERE prev_hash IS NULL;

-- Audit trigger: compute row_hash on insert/update
CREATE OR REPLACE FUNCTION orderer.compute_checkpoint_row_hash()
RETURNS TRIGGER AS $$
BEGIN
    NEW.row_hash := digest(
        concat_ws('|',
            NEW.checkpoint_id::text,
            NEW.channel_id::text,
            NEW.start_block::text,
            NEW.end_block::text,
            encode(NEW.merkle_root, 'hex'),
            encode(NEW.previous_hash, 'hex'),
            NEW.orderer_msp_id::text,
            NEW.created_at::text
        ),
        'sha256'
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_checkpoint_row_hash ON orderer.checkpoints;
CREATE TRIGGER trg_checkpoint_row_hash
    BEFORE INSERT OR UPDATE ON orderer.checkpoints
    FOR EACH ROW
    EXECUTE FUNCTION orderer.compute_checkpoint_row_hash();

-- RLS: Only service accounts can modify; auditors can read
ALTER TABLE orderer.checkpoints ENABLE ROW LEVEL SECURITY;

CREATE POLICY checkpoints_select_auditor ON orderer.checkpoints
    FOR SELECT USING (current_setting('app.current_role', true) IN ('auditor', 'baas_admin', 'baas_ciso', 'regulator'));

CREATE POLICY checkpoints_all_service ON orderer.checkpoints
    FOR ALL USING (current_setting('app.current_role', true) IN ('service', 'baas_admin'));
