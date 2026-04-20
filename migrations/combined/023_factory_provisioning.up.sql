-- Factory Provisioning Steps and Config History
-- Granular step tracking for long-running provisioning operations.

-- ---------------------------------------------------------------------------
-- Provisioning steps (sub-tasks)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS factory.provisioning_steps (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id         UUID NOT NULL REFERENCES factory.provisioning_tasks(id),
    step_name       VARCHAR(64) NOT NULL,
    status          provisioning_status NOT NULL DEFAULT 'PENDING',
    error_message   TEXT,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at    TIMESTAMPTZ,
    retry_count     INT NOT NULL DEFAULT 0,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_provisioning_steps_task ON factory.provisioning_steps(task_id, status);

-- ---------------------------------------------------------------------------
-- Channel config history (append-only audit of every config change)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS factory.config_history (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          UUID NOT NULL REFERENCES factory.channels(id),
    config_type         VARCHAR(32) NOT NULL,
    previous_config_hash BYTEA,
    new_config_hash     BYTEA NOT NULL,
    block_number        BIGINT,
    approver_msp_ids    TEXT[] NOT NULL DEFAULT '{}',
    applied_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    applied_by          TEXT NOT NULL DEFAULT 'system',

    prev_hash           BYTEA,
    row_hash            BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_config_history_channel ON factory.config_history(channel_id, applied_at);

-- Hash chain trigger for config_history
CREATE OR REPLACE FUNCTION factory.compute_config_history_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM factory.config_history
    WHERE channel_id = NEW.channel_id
      AND applied_at < NEW.applied_at
    ORDER BY applied_at DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.channel_id::text, '') ||
        COALESCE(NEW.config_type, '') ||
        COALESCE(encode(NEW.previous_config_hash, 'hex'), '') ||
        COALESCE(encode(NEW.new_config_hash, 'hex'), '') ||
        COALESCE(NEW.block_number::text, '') ||
        array_to_string(NEW.approver_msp_ids, ',') ||
        COALESCE(NEW.applied_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS config_history_hash_chain ON factory.config_history;
CREATE TRIGGER config_history_hash_chain
    BEFORE INSERT ON factory.config_history
    FOR EACH ROW EXECUTE FUNCTION factory.compute_config_history_hash();

DROP TRIGGER IF EXISTS config_history_prevent_update ON factory.config_history;
CREATE TRIGGER config_history_prevent_update
    BEFORE UPDATE ON factory.config_history
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS config_history_prevent_delete ON factory.config_history;
CREATE TRIGGER config_history_prevent_delete
    BEFORE DELETE ON factory.config_history
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
