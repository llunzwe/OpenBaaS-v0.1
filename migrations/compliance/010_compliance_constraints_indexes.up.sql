-- Compliance CHECK Constraints and Missing Indexes

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE compliance.reports ADD CONSTRAINT chk_reports_format
    CHECK (format IN ('pdf', 'csv', 'json', 'xlsx', 'parquet'));

ALTER TABLE compliance.reports ADD CONSTRAINT chk_reports_period
    CHECK (period_end > period_start);

ALTER TABLE compliance.mirror_blocks ADD CONSTRAINT chk_mirror_blocks_counts
    CHECK (transaction_count >= 0 AND valid_count >= 0 AND invalid_count >= 0);

ALTER TABLE compliance.anomalies ADD CONSTRAINT chk_anomalies_severity
    CHECK (severity IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL'));

ALTER TABLE compliance.data_archive_records ADD CONSTRAINT chk_archive_compression
    CHECK (compression_format IN ('zstd', 'gzip', 'lz4', 'brotli'));

ALTER TABLE compliance.data_archive_records ADD CONSTRAINT chk_archive_size
    CHECK (compressed_size_bytes <= original_size_bytes);

-- ============================================================================
-- Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_reports_period_format ON compliance.reports(tenant_id, period_start, period_end, format);
CREATE INDEX IF NOT EXISTS idx_reports_generated_brin ON compliance.reports USING BRIN(created_at);

CREATE INDEX IF NOT EXISTS idx_mirror_blocks_time_series ON compliance.mirror_blocks(channel_id, block_number);
CREATE INDEX IF NOT EXISTS idx_mirror_blocks_hash ON compliance.mirror_blocks(block_hash, channel_id);

CREATE INDEX IF NOT EXISTS idx_mirror_tx_creator ON compliance.mirror_transactions(creator_msp_id, channel_id, committed_at);
CREATE INDEX IF NOT EXISTS idx_mirror_tx_function ON compliance.mirror_transactions(chaincode_id, function, committed_at);

CREATE INDEX IF NOT EXISTS idx_mirror_state_key_lookup ON compliance.mirror_state_writes(channel_id, chaincode_id, key, committed_at);

CREATE INDEX IF NOT EXISTS idx_mirror_private_lookup ON compliance.mirror_private_data(channel_id, chaincode_id, collection_name, key);

CREATE INDEX IF NOT EXISTS idx_mirror_endorsements_msp ON compliance.mirror_transaction_endorsements(endorser_msp_id, channel_id);

CREATE INDEX IF NOT EXISTS idx_mirror_inputs_function ON compliance.mirror_transaction_inputs(chaincode_id, function);

CREATE INDEX IF NOT EXISTS idx_mirror_key_history_lookup ON compliance.mirror_key_history(channel_id, chaincode_id, key, block_number DESC);

CREATE INDEX IF NOT EXISTS idx_anomalies_unresolved_severity ON compliance.anomalies(tenant_id, severity, created_at)
    WHERE resolved = false;

CREATE INDEX IF NOT EXISTS idx_mirror_events_name ON compliance.mirror_chaincode_events(channel_id, event_name, committed_at);

CREATE INDEX IF NOT EXISTS idx_regulatory_submissions_status ON compliance.regulatory_submissions(status, submitted_at);

CREATE INDEX IF NOT EXISTS idx_data_archive_table ON compliance.data_archive_records(table_name, archive_start);

-- GIN indexes
CREATE INDEX IF NOT EXISTS idx_anomalies_evidence ON compliance.anomalies USING GIN(evidence);
CREATE INDEX IF NOT EXISTS idx_compliance_rules_config ON compliance.compliance_rules USING GIN(configuration);
