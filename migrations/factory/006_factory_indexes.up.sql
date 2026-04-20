-- Factory Performance Indexes

-- ---------------------------------------------------------------------------
-- Channel operational lookups
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_channels_status_active
    ON factory.channels(status, created_at)
    WHERE status IN ('ACTIVE', 'DEGRADED', 'FROZEN');

CREATE INDEX IF NOT EXISTS idx_channels_consortium ON factory.channels(consortium_name, status);

-- ---------------------------------------------------------------------------
-- Peer topology operational lookups
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_peer_topology_msp ON factory.peer_topology(msp_id, channel_id);
CREATE INDEX IF NOT EXISTS idx_peer_topology_location ON factory.peer_topology(location, role);

-- ---------------------------------------------------------------------------
-- Provisioning task performance
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_provisioning_tasks_running
    ON factory.provisioning_tasks(status, started_at)
    WHERE status IN ('PENDING', 'IN_PROGRESS', 'RETRYING');

-- ---------------------------------------------------------------------------
-- Orderer leader lookup
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_orderer_leaders
    ON factory.orderer_endpoints(channel_id, msp_id, is_leader)
    WHERE is_leader = true;
