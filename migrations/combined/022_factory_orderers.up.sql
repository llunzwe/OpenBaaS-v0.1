-- Factory Orderer Endpoints
-- Dedicated table for Raft orderer topology (mirrors peer_topology pattern).

CREATE TABLE IF NOT EXISTS factory.orderer_endpoints (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id      UUID NOT NULL REFERENCES factory.channels(id),
    msp_id          VARCHAR(64) NOT NULL,
    host            VARCHAR(256) NOT NULL,
    port            INT NOT NULL,
    location        site_location NOT NULL DEFAULT 'Rackzar',
    raft_node_id    INT,
    is_leader       BOOLEAN NOT NULL DEFAULT false,
    tls_enabled     BOOLEAN NOT NULL DEFAULT true,
    tls_cert_hash   BYTEA,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',
    updated_at      TIMESTAMPTZ,
    updated_by      TEXT,

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_orderer_endpoints_channel ON factory.orderer_endpoints(channel_id, location);
CREATE INDEX IF NOT EXISTS idx_orderer_endpoints_leader ON factory.orderer_endpoints(channel_id, is_leader) WHERE is_leader = true;

-- Hash chain trigger
CREATE OR REPLACE FUNCTION factory.compute_orderer_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM factory.orderer_endpoints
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
        COALESCE(NEW.location::text, '') ||
        COALESCE(NEW.raft_node_id::text, '') ||
        NEW.is_leader::text ||
        NEW.tls_enabled::text ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS orderer_endpoints_hash_chain ON factory.orderer_endpoints;
CREATE TRIGGER orderer_endpoints_hash_chain
    BEFORE INSERT ON factory.orderer_endpoints
    FOR EACH ROW EXECUTE FUNCTION factory.compute_orderer_hash();

DROP TRIGGER IF EXISTS orderer_endpoints_prevent_update ON factory.orderer_endpoints;
CREATE TRIGGER orderer_endpoints_prevent_update
    BEFORE UPDATE ON factory.orderer_endpoints
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS orderer_endpoints_prevent_delete ON factory.orderer_endpoints;
CREATE TRIGGER orderer_endpoints_prevent_delete
    BEFORE DELETE ON factory.orderer_endpoints
    FOR EACH STATEMENT EXECUTE FUNCTION shared.prevent_delete();
