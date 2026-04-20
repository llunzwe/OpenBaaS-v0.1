-- Factory Enum Conversions and Enterprise Fields
-- Converts raw VARCHAR status fields to custom enum types.

-- ---------------------------------------------------------------------------
-- Channels: enum status + enterprise fields
-- ---------------------------------------------------------------------------
ALTER TABLE factory.channels
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT,
    ADD COLUMN IF NOT EXISTS data_residency_zone VARCHAR(32) DEFAULT 'ZW-EAST',
    ADD COLUMN IF NOT EXISTS capabilities JSONB DEFAULT '[]';

ALTER TABLE factory.channels ALTER COLUMN status DROP DEFAULT;
ALTER TABLE factory.channels ALTER COLUMN status TYPE channel_status USING status::channel_status;
ALTER TABLE factory.channels ALTER COLUMN status SET DEFAULT 'PENDING_GEN';

-- ---------------------------------------------------------------------------
-- Peer topology: enum role and location
-- ---------------------------------------------------------------------------
ALTER TABLE factory.peer_topology
    ADD COLUMN IF NOT EXISTS tls_enabled BOOLEAN DEFAULT true,
    ADD COLUMN IF NOT EXISTS tls_cert_hash BYTEA,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

ALTER TABLE factory.peer_topology ALTER COLUMN role DROP DEFAULT;
ALTER TABLE factory.peer_topology ALTER COLUMN role TYPE peer_role USING role::peer_role;
ALTER TABLE factory.peer_topology ALTER COLUMN role SET DEFAULT 'committing';
ALTER TABLE factory.peer_topology ALTER COLUMN location DROP DEFAULT;
ALTER TABLE factory.peer_topology ALTER COLUMN location TYPE site_location USING location::site_location;
ALTER TABLE factory.peer_topology ALTER COLUMN location SET DEFAULT 'Rackzar';

-- ---------------------------------------------------------------------------
-- Provisioning tasks: enum status + retry tracking
-- ---------------------------------------------------------------------------
ALTER TABLE factory.provisioning_tasks
    ADD COLUMN IF NOT EXISTS retry_count INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS last_retry_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

ALTER TABLE factory.provisioning_tasks ALTER COLUMN status DROP DEFAULT;
ALTER TABLE factory.provisioning_tasks ALTER COLUMN status TYPE provisioning_status USING status::provisioning_status;
ALTER TABLE factory.provisioning_tasks ALTER COLUMN status SET DEFAULT 'PENDING';

-- ---------------------------------------------------------------------------
-- Genesis blocks: minimal enterprise marker
-- ---------------------------------------------------------------------------
ALTER TABLE factory.genesis_blocks
    ADD COLUMN IF NOT EXISTS encryption_key_id VARCHAR(64);

-- ---------------------------------------------------------------------------
-- Update channel hash trigger to include new fields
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
        COALESCE(NEW.status::text, '') ||
        COALESCE(encode(NEW.genesis_block_hash, 'hex'), '') ||
        COALESCE(NEW.data_residency_zone, '') ||
        COALESCE(NEW.capabilities::text, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
