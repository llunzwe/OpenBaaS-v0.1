-- Network Factory Hash Chain Triggers

-- ---------------------------------------------------------------------------
-- Channels Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION factory.compute_channel_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM factory.channels
    WHERE channel_id = NEW.channel_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.channel_id, '') ||
        COALESCE(NEW.consortium_name, '') ||
        array_to_string(NEW.member_msp_ids, ',') ||
        COALESCE(NEW.endorsement_policy, '') ||
        COALESCE(NEW.status, '') ||
        COALESCE(encode(NEW.genesis_block_hash, 'hex'), '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS channels_hash_chain ON factory.channels;
CREATE TRIGGER channels_hash_chain
    BEFORE INSERT ON factory.channels
    FOR EACH ROW EXECUTE FUNCTION factory.compute_channel_hash();

DROP TRIGGER IF EXISTS channels_prevent_update ON factory.channels;
CREATE TRIGGER channels_prevent_update
    BEFORE UPDATE ON factory.channels
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS channels_prevent_delete ON factory.channels;
CREATE TRIGGER channels_prevent_delete
    BEFORE DELETE ON factory.channels
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Peer Topology Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION factory.compute_peer_topology_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM factory.peer_topology
    WHERE channel_id = NEW.channel_id
      AND msp_id = NEW.msp_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.channel_id::text, '') ||
        COALESCE(NEW.msp_id, '') ||
        COALESCE(NEW.host, '') ||
        NEW.port::text ||
        COALESCE(NEW.location, '') ||
        COALESCE(NEW.role, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS peer_topology_hash_chain ON factory.peer_topology;
CREATE TRIGGER peer_topology_hash_chain
    BEFORE INSERT ON factory.peer_topology
    FOR EACH ROW EXECUTE FUNCTION factory.compute_peer_topology_hash();

DROP TRIGGER IF EXISTS peer_topology_prevent_update ON factory.peer_topology;
CREATE TRIGGER peer_topology_prevent_update
    BEFORE UPDATE ON factory.peer_topology
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS peer_topology_prevent_delete ON factory.peer_topology;
CREATE TRIGGER peer_topology_prevent_delete
    BEFORE DELETE ON factory.peer_topology
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Provisioning Tasks Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION factory.compute_task_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM factory.provisioning_tasks
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.channel_id::text, '') ||
        COALESCE(NEW.operation_type, '') ||
        COALESCE(NEW.status, '') ||
        COALESCE(NEW.idempotency_key, '') ||
        COALESCE(NEW.error_message, '') ||
        COALESCE(NEW.started_at::text, '') ||
        COALESCE(NEW.completed_at::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS provisioning_tasks_hash_chain ON factory.provisioning_tasks;
CREATE TRIGGER provisioning_tasks_hash_chain
    BEFORE INSERT ON factory.provisioning_tasks
    FOR EACH ROW EXECUTE FUNCTION factory.compute_task_hash();

DROP TRIGGER IF EXISTS provisioning_tasks_prevent_update ON factory.provisioning_tasks;
CREATE TRIGGER provisioning_tasks_prevent_update
    BEFORE UPDATE ON factory.provisioning_tasks
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS provisioning_tasks_prevent_delete ON factory.provisioning_tasks;
CREATE TRIGGER provisioning_tasks_prevent_delete
    BEFORE DELETE ON factory.provisioning_tasks
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();

-- ---------------------------------------------------------------------------
-- Genesis Blocks Hash Chain
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION factory.compute_genesis_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM factory.genesis_blocks
    WHERE channel_id = NEW.channel_id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.channel_id::text, '') ||
        COALESCE(encode(NEW.block_hash, 'hex'), '') ||
        COALESCE(encode(NEW.block_bytes, 'hex'), '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS genesis_blocks_hash_chain ON factory.genesis_blocks;
CREATE TRIGGER genesis_blocks_hash_chain
    BEFORE INSERT ON factory.genesis_blocks
    FOR EACH ROW EXECUTE FUNCTION factory.compute_genesis_hash();

DROP TRIGGER IF EXISTS genesis_blocks_prevent_update ON factory.genesis_blocks;
CREATE TRIGGER genesis_blocks_prevent_update
    BEFORE UPDATE ON factory.genesis_blocks
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS genesis_blocks_prevent_delete ON factory.genesis_blocks;
CREATE TRIGGER genesis_blocks_prevent_delete
    BEFORE DELETE ON factory.genesis_blocks
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
