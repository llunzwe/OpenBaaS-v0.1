-- Factory RLS, CHECK Constraints, and Missing Indexes

-- ============================================================================
-- RLS
-- ============================================================================
ALTER TABLE factory.consortiums ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.organizations ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.channel_policies ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.channel_capabilities ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.system_channel ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.channel_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.channel_join_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.msp_configs ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.tls_ca_certificates ENABLE ROW LEVEL SECURITY;
ALTER TABLE factory.config_blocks ENABLE ROW LEVEL SECURITY;

CREATE POLICY organizations_tenant_isolation ON factory.organizations
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY channel_members_tenant_isolation ON factory.channel_members
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY join_requests_tenant_isolation ON factory.channel_join_requests
    FOR ALL USING (requester_msp_id = current_setting('app.current_tenant', true));

CREATE POLICY msp_configs_tenant_isolation ON factory.msp_configs
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY tls_ca_tenant_isolation ON factory.tls_ca_certificates
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

-- Provider admin bypass
CREATE POLICY organizations_admin_bypass ON factory.organizations
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY channel_members_admin_bypass ON factory.channel_members
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE factory.channels ADD CONSTRAINT chk_channels_id_format
    CHECK (channel_id ~ '^[a-z][a-z0-9.-]*$');

ALTER TABLE factory.peer_topology ADD CONSTRAINT chk_peer_topology_port
    CHECK (port > 0 AND port < 65536);

ALTER TABLE factory.orderer_endpoints ADD CONSTRAINT chk_orderer_port
    CHECK (port > 0 AND port < 65536);

ALTER TABLE factory.peer_topology ADD CONSTRAINT chk_peer_topology_role
    CHECK (role IN ('committing', 'anchor', 'endorsing', 'leader'));

ALTER TABLE factory.channels_current ADD CONSTRAINT chk_channels_current_status
    CHECK (status IN ('PENDING_GEN', 'GENESIS_CREATED', 'PEERS_JOINING', 'ANCHOR_PEERS_SETTING', 'ACTIVE', 'DEGRADED', 'FROZEN', 'FAILED', 'ARCHIVED'));

-- ============================================================================
-- Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_channels_channel_version ON factory.channels(channel_id, version DESC);
CREATE INDEX IF NOT EXISTS idx_channels_status_active ON factory.channels(status, created_at)
    WHERE status IN ('ACTIVE', 'DEGRADED');

CREATE INDEX IF NOT EXISTS idx_peer_topology_msp_channel ON factory.peer_topology(msp_id, channel_id);
CREATE INDEX IF NOT EXISTS idx_peer_topology_location ON factory.peer_topology(location, role);

CREATE INDEX IF NOT EXISTS idx_orderer_endpoints_leader ON factory.orderer_endpoints(channel_id, is_leader)
    WHERE is_leader = true;

CREATE INDEX IF NOT EXISTS idx_provisioning_tasks_running ON factory.provisioning_tasks(status, started_at)
    WHERE status IN ('PENDING', 'IN_PROGRESS', 'RETRYING');

CREATE INDEX IF NOT EXISTS idx_config_history_channel_hash ON factory.config_history(channel_id, new_config_hash);

CREATE INDEX IF NOT EXISTS idx_organizations_status ON factory.organizations(status, type);

CREATE INDEX IF NOT EXISTS idx_channel_policies_name ON factory.channel_policies(channel_id, policy_name);

CREATE INDEX IF NOT EXISTS idx_channel_capabilities_type ON factory.channel_capabilities(channel_id, capability_type);

CREATE INDEX IF NOT EXISTS idx_config_blocks_channel ON factory.config_blocks(channel_id, block_number DESC);
