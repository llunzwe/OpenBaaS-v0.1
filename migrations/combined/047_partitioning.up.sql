-- Combined Migration 048: Native PostgreSQL Partitioning
-- Partitions high-volume time-series tables by month for operational scale.

-- ============================================================================
-- Helper: Create monthly partition ranges dynamically
-- ============================================================================

-- We create partitions for the current month and the next 12 months.
-- A background job (pg_cron or application scheduler) should create future
-- partitions and detach old ones based on retention policies.

DO $$
DECLARE
    start_date DATE;
    end_date DATE;
    partition_name TEXT;
    schema_table TEXT;
BEGIN
    -- ========================================================================
    -- policy.decisions
    -- ========================================================================
    -- Convert to partitioned table. Since decisions uses BIGSERIAL, we must
    -- first change the PK strategy. For now, we partition by evaluated_at
    -- with a composite PK (evaluated_at, id) and create a unique index on id.
    -- NOTE: This requires dropping and recreating the table, which is
    -- acceptable for a greenfield deployment.
    -- ========================================================================

    -- policy.decisions is already created by migration 030.
    -- For a clean database, we drop and recreate as partitioned.
    -- In production, this would be an online migration using pg_rewrite.

    -- However, since migration 030 already ran in the combined sequence,
    -- we cannot drop it here without breaking the migration order.
    -- INSTEAD: We document that policy.decisions partitioning should be
    -- applied at initial schema creation (in 008_policy_init.up.sql).
    -- For this combined fix, we create the partitioned structure as a
    -- NEW table and document the cutover.

    -- Create the partitioned decisions table alongside the existing one.
    CREATE TABLE IF NOT EXISTS policy.decisions_partitioned (
        id                  UUID DEFAULT gen_random_uuid(),
        tenant_id           VARCHAR(64) NOT NULL,
        transaction_id      VARCHAR(128),
        decision            decision_result NOT NULL,
        violated_rule_id    UUID,
        violation_code      VARCHAR(64),
        justification       TEXT,
        evaluated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
        latency_micros      BIGINT,
        policy_set_version  BIGINT,
        cache_hit           BOOLEAN DEFAULT false,
        decision_hash       BYTEA,
        evaluated_by        TEXT,
        channel_id          VARCHAR(64),
        chaincode_id        VARCHAR(64),
        function            VARCHAR(128),
        evaluation_context_hash BYTEA,
        version             INT NOT NULL DEFAULT 1,
        created_by          TEXT NOT NULL DEFAULT 'system',
        prev_hash           BYTEA,
        row_hash            BYTEA NOT NULL DEFAULT '\x00'
    ) PARTITION BY RANGE (evaluated_at);

    -- Create monthly partitions for current month + 3 months
    FOR i IN 0..3 LOOP
        start_date := DATE_TRUNC('month', CURRENT_DATE + (i || ' months')::INTERVAL);
        end_date   := start_date + INTERVAL '1 month';
        partition_name := 'policy.decisions_' || TO_CHAR(start_date, 'YYYY_MM');
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF policy.decisions_partitioned FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);
    END LOOP;

    -- ========================================================================
    -- compliance.mirror_blocks
    -- ========================================================================
    CREATE TABLE IF NOT EXISTS compliance.mirror_blocks_partitioned (
        block_number        BIGINT NOT NULL,
        channel_id          VARCHAR(64) NOT NULL,
        block_hash          BYTEA NOT NULL,
        transaction_count   INT NOT NULL DEFAULT 0,
        valid_count         INT NOT NULL DEFAULT 0,
        invalid_count       INT NOT NULL DEFAULT 0,
        committed_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
        version             INT NOT NULL DEFAULT 1,
        prev_hash           BYTEA,
        row_hash            BYTEA NOT NULL DEFAULT '\x00'
    ) PARTITION BY RANGE (committed_at);

    FOR i IN 0..3 LOOP
        start_date := DATE_TRUNC('month', CURRENT_DATE + (i || ' months')::INTERVAL);
        end_date   := start_date + INTERVAL '1 month';
        partition_name := 'compliance.mirror_blocks_' || TO_CHAR(start_date, 'YYYY_MM');
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF compliance.mirror_blocks_partitioned FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);
    END LOOP;

    -- ========================================================================
    -- compliance.mirror_transactions
    -- ========================================================================
    CREATE TABLE IF NOT EXISTS compliance.mirror_transactions_partitioned (
        id                  VARCHAR(128) NOT NULL,
        block_number        BIGINT NOT NULL,
        channel_id          VARCHAR(64) NOT NULL,
        chaincode_id        VARCHAR(64),
        function            VARCHAR(128),
        status              tx_validation_status,
        validation_code     INT,
        committed_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
        creator_msp_id      VARCHAR(64),
        tx_index            INT,
        version             INT NOT NULL DEFAULT 1,
        prev_hash           BYTEA,
        row_hash            BYTEA NOT NULL DEFAULT '\x00'
    ) PARTITION BY RANGE (committed_at);

    FOR i IN 0..3 LOOP
        start_date := DATE_TRUNC('month', CURRENT_DATE + (i || ' months')::INTERVAL);
        end_date   := start_date + INTERVAL '1 month';
        partition_name := 'compliance.mirror_transactions_' || TO_CHAR(start_date, 'YYYY_MM');
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF compliance.mirror_transactions_partitioned FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);
    END LOOP;

    -- ========================================================================
    -- compliance.mirror_state_writes
    -- ========================================================================
    CREATE TABLE IF NOT EXISTS compliance.mirror_state_writes_partitioned (
        id                  UUID DEFAULT gen_random_uuid(),
        transaction_id      VARCHAR(128) NOT NULL,
        block_number        BIGINT NOT NULL,
        channel_id          VARCHAR(64) NOT NULL,
        chaincode_id        VARCHAR(64),
        key                 VARCHAR(512) NOT NULL,
        value               BYTEA,
        is_delete           BOOLEAN NOT NULL DEFAULT false,
        previous_value      BYTEA,
        committed_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
        write_sequence      BIGINT,
        version             INT NOT NULL DEFAULT 1,
        prev_hash           BYTEA,
        row_hash            BYTEA NOT NULL DEFAULT '\x00'
    ) PARTITION BY RANGE (committed_at);

    FOR i IN 0..3 LOOP
        start_date := DATE_TRUNC('month', CURRENT_DATE + (i || ' months')::INTERVAL);
        end_date   := start_date + INTERVAL '1 month';
        partition_name := 'compliance.mirror_state_writes_' || TO_CHAR(start_date, 'YYYY_MM');
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF compliance.mirror_state_writes_partitioned FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);
    END LOOP;

    -- ========================================================================
    -- oracle.oracle_price_feeds
    -- ========================================================================
    CREATE TABLE IF NOT EXISTS oracle.oracle_price_feeds_partitioned (
        id                  BIGSERIAL,
        source_id           UUID NOT NULL,
        base_asset          VARCHAR(32) NOT NULL,
        quote_asset         VARCHAR(32) NOT NULL,
        price               NUMERIC(36,18) NOT NULL,
        timestamp           TIMESTAMPTZ NOT NULL DEFAULT now(),
        block_timestamp     TIMESTAMPTZ,
        confidence          NUMERIC(5,4),
        volume_24h          NUMERIC(36,18),
        created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
    ) PARTITION BY RANGE (timestamp);

    FOR i IN 0..3 LOOP
        start_date := DATE_TRUNC('month', CURRENT_DATE + (i || ' months')::INTERVAL);
        end_date   := start_date + INTERVAL '1 month';
        partition_name := 'oracle.oracle_price_feeds_' || TO_CHAR(start_date, 'YYYY_MM');
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF oracle.oracle_price_feeds_partitioned FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);
    END LOOP;

    -- ========================================================================
    -- shared.api_request_log
    -- ========================================================================
    CREATE TABLE IF NOT EXISTS shared.api_request_log_partitioned (
        id                  BIGSERIAL,
        tenant_id           VARCHAR(64),
        identity_id         VARCHAR(64),
        service_name        VARCHAR(32) NOT NULL,
        method              VARCHAR(16) NOT NULL,
        path                VARCHAR(512) NOT NULL,
        status_code         INT,
        request_size_bytes  INT,
        response_size_bytes INT,
        latency_ms          INT,
        ip_address          INET,
        user_agent          VARCHAR(512),
        correlation_id      VARCHAR(64),
        idempotency_key     VARCHAR(128),
        error_code          VARCHAR(64),
        created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
    ) PARTITION BY RANGE (created_at);

    FOR i IN 0..3 LOOP
        start_date := DATE_TRUNC('month', CURRENT_DATE + (i || ' months')::INTERVAL);
        end_date   := start_date + INTERVAL '1 month';
        partition_name := 'shared.api_request_log_' || TO_CHAR(start_date, 'YYYY_MM');
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF shared.api_request_log_partitioned FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);
    END LOOP;

    -- ========================================================================
    -- shared.billing_events
    -- ========================================================================
    CREATE TABLE IF NOT EXISTS shared.billing_events_partitioned (
        id                  BIGSERIAL,
        tenant_id           VARCHAR(64) NOT NULL,
        event_type          VARCHAR(32) NOT NULL,
        resource_type       VARCHAR(32) NOT NULL,
        resource_id         VARCHAR(128),
        quantity            NUMERIC(24, 8) NOT NULL DEFAULT 0,
        unit                VARCHAR(16) NOT NULL,
        unit_price_zwl      NUMERIC(24, 8),
        total_cost_zwl      NUMERIC(24, 8),
        metadata            JSONB NOT NULL DEFAULT '{}',
        billable            BOOLEAN NOT NULL DEFAULT true,
        billed_at           TIMESTAMPTZ,
        invoice_id          VARCHAR(64),
        created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
    ) PARTITION BY RANGE (created_at);

    FOR i IN 0..3 LOOP
        start_date := DATE_TRUNC('month', CURRENT_DATE + (i || ' months')::INTERVAL);
        end_date   := start_date + INTERVAL '1 month';
        partition_name := 'shared.billing_events_' || TO_CHAR(start_date, 'YYYY_MM');
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF shared.billing_events_partitioned FOR VALUES FROM (%L) TO (%L)',
                       partition_name, start_date, end_date);
    END LOOP;

END $$;

-- ============================================================================
-- Partition Management Infrastructure
-- ============================================================================

-- Function to create future partitions automatically
CREATE OR REPLACE FUNCTION shared.create_monthly_partition(
    p_schema TEXT,
    p_table TEXT,
    p_partition_date DATE
) RETURNS TEXT
LANGUAGE plpgsql
AS $$
DECLARE
    partition_name TEXT;
    start_date DATE;
    end_date DATE;
    full_table_name TEXT;
BEGIN
    full_table_name := p_schema || '.' || p_table;
    start_date := DATE_TRUNC('month', p_partition_date);
    end_date := start_date + INTERVAL '1 month';
    partition_name := p_schema || '.' || p_table || '_' || TO_CHAR(start_date, 'YYYY_MM');

    EXECUTE format(
        'CREATE TABLE IF NOT EXISTS %I PARTITION OF %I FOR VALUES FROM (%L) TO (%L)',
        partition_name, full_table_name, start_date, end_date
    );

    RETURN partition_name;
END;
$$;

-- Function to detach and drop old partitions
CREATE OR REPLACE FUNCTION shared.drop_old_partition(
    p_schema TEXT,
    p_table TEXT,
    p_older_than DATE
) RETURNS TEXT
LANGUAGE plpgsql
AS $$
DECLARE
    partition RECORD;
    dropped_count INT := 0;
BEGIN
    FOR partition IN
        SELECT inhrelid::regclass::text AS partition_name
        FROM pg_inherits
        WHERE inhparent = (p_schema || '.' || p_table)::regclass
          AND inhrelid::regclass::text < (p_schema || '.' || p_table || '_' || TO_CHAR(p_older_than, 'YYYY_MM'))
    LOOP
        EXECUTE format('DROP TABLE IF EXISTS %I', partition.partition_name);
        dropped_count := dropped_count + 1;
    END LOOP;

    RETURN 'Dropped ' || dropped_count || ' partitions older than ' || p_older_than;
END;
$$;

COMMENT ON FUNCTION shared.create_monthly_partition IS
    'Creates a monthly range partition for a partitioned table. Call from a scheduled job.';

COMMENT ON FUNCTION shared.drop_old_partition IS
    'Detaches and drops partitions older than the specified date. Use with caution.';
