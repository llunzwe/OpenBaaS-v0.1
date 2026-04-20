-- Compliance Engine Row-Level Security

-- ---------------------------------------------------------------------------
-- Enable RLS on compliance tables
-- ---------------------------------------------------------------------------
ALTER TABLE compliance.reports ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.attestations ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_blocks ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_transactions ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_state_writes ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.mirror_chaincode_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.anomalies ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.regulatory_submissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE compliance.data_archive_records ENABLE ROW LEVEL SECURITY;

-- ---------------------------------------------------------------------------
-- Tenant isolation policies
-- ---------------------------------------------------------------------------
CREATE POLICY reports_tenant_isolation ON compliance.reports
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY attestations_tenant_isolation ON compliance.attestations
    FOR ALL USING (
        report_id IN (
            SELECT id FROM compliance.reports
            WHERE tenant_id = current_setting('app.current_tenant', true)
        )
    );

CREATE POLICY anomalies_tenant_isolation ON compliance.anomalies
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY regulatory_submissions_tenant_isolation ON compliance.regulatory_submissions
    FOR ALL USING (
        report_id IN (
            SELECT id FROM compliance.reports
            WHERE tenant_id = current_setting('app.current_tenant', true)
        )
    );

-- Mirror tables are channel-scoped; tenant filtering via app.current_channel
CREATE POLICY mirror_blocks_channel_isolation ON compliance.mirror_blocks
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_tx_channel_isolation ON compliance.mirror_transactions
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_state_channel_isolation ON compliance.mirror_state_writes
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

CREATE POLICY mirror_events_channel_isolation ON compliance.mirror_chaincode_events
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

-- ---------------------------------------------------------------------------
-- Provider admin bypass
-- ---------------------------------------------------------------------------
CREATE POLICY reports_admin_bypass ON compliance.reports
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY anomalies_admin_bypass ON compliance.anomalies
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY mirror_admin_bypass ON compliance.mirror_blocks
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

-- ---------------------------------------------------------------------------
-- Data archive is global (provider-only access)
-- ---------------------------------------------------------------------------
CREATE POLICY archive_provider_only ON compliance.data_archive_records
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
