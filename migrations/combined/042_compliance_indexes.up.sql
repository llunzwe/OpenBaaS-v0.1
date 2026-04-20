-- Compliance Engine Performance Indexes

-- ---------------------------------------------------------------------------
-- Report operational lookups
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_reports_period_format
    ON compliance.reports(tenant_id, period_start, period_end, format);

CREATE INDEX IF NOT EXISTS idx_reports_generated_at_brin
    ON compliance.reports USING BRIN(created_at);

-- ---------------------------------------------------------------------------
-- Mirror block time-series
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_mirror_blocks_time_series
    ON compliance.mirror_blocks(channel_id, block_number);

CREATE INDEX IF NOT EXISTS idx_mirror_blocks_hash
    ON compliance.mirror_blocks(block_hash, channel_id);

-- ---------------------------------------------------------------------------
-- Mirror transaction operational
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_mirror_tx_creator
    ON compliance.mirror_transactions(creator_msp_id, channel_id, committed_at);

CREATE INDEX IF NOT EXISTS idx_mirror_tx_function
    ON compliance.mirror_transactions(chaincode_id, function, committed_at);

-- ---------------------------------------------------------------------------
-- Mirror state key lookup
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_mirror_state_key_lookup
    ON compliance.mirror_state_writes(channel_id, chaincode_id, key, committed_at);

-- ---------------------------------------------------------------------------
-- Anomaly unresolved lookup
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_anomalies_unresolved_severity
    ON compliance.anomalies(tenant_id, severity, created_at)
    WHERE resolved = false;

-- ---------------------------------------------------------------------------
-- Event name audit trail
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_mirror_events_name
    ON compliance.mirror_chaincode_events(channel_id, event_name, committed_at);
