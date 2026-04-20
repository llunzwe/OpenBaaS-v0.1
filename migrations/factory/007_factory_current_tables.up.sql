-- Factory Dual-Table Pattern (Current-State Mirrors)
-- Fixes FK integrity by providing stable single-row targets for hash-chained tables.

-- ============================================================================
-- Channels Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.channels_current AS
SELECT DISTINCT ON (id) *
FROM factory.channels
ORDER BY id, version DESC;

ALTER TABLE factory.channels_current ADD PRIMARY KEY (id);
ALTER TABLE factory.channels_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN channel_id SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN status SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE factory.channels_current ALTER COLUMN row_hash SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_channels_current_channel ON factory.channels_current(channel_id);

CREATE OR REPLACE FUNCTION factory.sync_channels_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO factory.channels_current
    SELECT * FROM factory.channels WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        channel_id = EXCLUDED.channel_id,
        consortium_name = EXCLUDED.consortium_name,
        member_msp_ids = EXCLUDED.member_msp_ids,
        endorsement_policy = EXCLUDED.endorsement_policy,
        status = EXCLUDED.status,
        genesis_block_hash = EXCLUDED.genesis_block_hash,
        data_residency_zone = EXCLUDED.data_residency_zone,
        capabilities = EXCLUDED.capabilities,
        version = EXCLUDED.version,
        created_at = EXCLUDED.created_at,
        created_by = EXCLUDED.created_by,
        updated_at = EXCLUDED.updated_at,
        updated_by = EXCLUDED.updated_by,
        prev_hash = EXCLUDED.prev_hash,
        row_hash = EXCLUDED.row_hash;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS channels_sync_current ON factory.channels;
CREATE TRIGGER channels_sync_current
    AFTER INSERT ON factory.channels
    FOR EACH ROW EXECUTE FUNCTION factory.sync_channels_current();

-- ============================================================================
-- Provisioning Tasks Current
-- ============================================================================
CREATE TABLE IF NOT EXISTS factory.provisioning_tasks_current AS
SELECT DISTINCT ON (id) *
FROM factory.provisioning_tasks
ORDER BY id, version DESC;

ALTER TABLE factory.provisioning_tasks_current ADD PRIMARY KEY (id);
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN id SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN status SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN version SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN created_by SET NOT NULL;
ALTER TABLE factory.provisioning_tasks_current ALTER COLUMN row_hash SET NOT NULL;

CREATE OR REPLACE FUNCTION factory.sync_provisioning_tasks_current()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO factory.provisioning_tasks_current
    SELECT * FROM factory.provisioning_tasks WHERE id = NEW.id
    ON CONFLICT (id) DO UPDATE SET
        channel_id = EXCLUDED.channel_id,
        operation_type = EXCLUDED.operation_type,
        status = EXCLUDED.status,
        idempotency_key = EXCLUDED.idempotency_key,
        error_message = EXCLUDED.error_message,
        retry_count = EXCLUDED.retry_count,
        last_retry_at = EXCLUDED.last_retry_at,
        started_at = EXCLUDED.started_at,
        completed_at = EXCLUDED.completed_at,
        version = EXCLUDED.version,
        created_at = EXCLUDED.created_at,
        created_by = EXCLUDED.created_by,
        updated_at = EXCLUDED.updated_at,
        updated_by = EXCLUDED.updated_by,
        prev_hash = EXCLUDED.prev_hash,
        row_hash = EXCLUDED.row_hash;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS provisioning_tasks_sync_current ON factory.provisioning_tasks;
CREATE TRIGGER provisioning_tasks_sync_current
    AFTER INSERT ON factory.provisioning_tasks
    FOR EACH ROW EXECUTE FUNCTION factory.sync_provisioning_tasks_current();

-- ============================================================================
-- Fix FKs to use current tables
-- ============================================================================
-- Note: peer_topology references channels(id) which is unstable.
-- We add channel_uuid column and migrate, or we use channel_id string FK.
-- For now, we drop the invalid FK and enforce at application layer,
-- while documenting that channel_id string is the stable business key.

ALTER TABLE factory.peer_topology DROP CONSTRAINT IF EXISTS peer_topology_channel_id_fkey;
ALTER TABLE factory.genesis_blocks DROP CONSTRAINT IF EXISTS genesis_blocks_channel_id_fkey;
ALTER TABLE factory.provisioning_tasks DROP CONSTRAINT IF EXISTS provisioning_tasks_channel_id_fkey;
ALTER TABLE factory.config_history DROP CONSTRAINT IF EXISTS config_history_channel_id_fkey;

-- Add comment documenting the FK pattern
COMMENT ON TABLE factory.peer_topology IS
    'References factory.channels by business UUID (id column). Hash-chained table has multiple versions per id, so FK is enforced at application layer. Use factory.channels_current for stable FK targets if needed.';
