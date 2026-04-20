-- Oracle Gateway Performance Indexes

-- ---------------------------------------------------------------------------
-- Source operational indexes
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_sources_status_lookup
    ON oracle.sources(status, source_type, last_heartbeat);

-- ---------------------------------------------------------------------------
-- Ingestion log time-series
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_ingestion_log_time_series
    ON oracle.ingestion_log(source_id, created_at, status);

CREATE INDEX IF NOT EXISTS idx_ingestion_log_latency
    ON oracle.ingestion_log(latency_ms, created_at)
    WHERE latency_ms IS NOT NULL;

-- ---------------------------------------------------------------------------
-- Sequence ledger fast lookup
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_sequence_ledgers_lookup
    ON oracle.sequence_ledgers(source_id, channel_id, last_sequence);

-- ---------------------------------------------------------------------------
-- RLS on oracle tables
-- ---------------------------------------------------------------------------
ALTER TABLE oracle.sources ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.sequence_ledgers ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.ingestion_log ENABLE ROW LEVEL SECURITY;

CREATE POLICY sources_tenant_isolation ON oracle.sources
    FOR ALL USING (
        tenant_id IS NULL
        OR tenant_id = current_setting('app.current_tenant', true)
    );

CREATE POLICY sources_admin_bypass ON oracle.sources
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');

CREATE POLICY sequence_ledgers_tenant_isolation ON oracle.sequence_ledgers
    FOR ALL USING (
        source_id IN (
            SELECT id FROM oracle.sources
            WHERE authorized_channels @> ARRAY[current_setting('app.current_channel', true)]
        )
    );

CREATE POLICY ingestion_log_tenant_isolation ON oracle.ingestion_log
    FOR ALL USING (
        target_channel = current_setting('app.current_channel', true)
    );
