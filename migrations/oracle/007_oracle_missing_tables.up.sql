-- Oracle Missing Enterprise Tables
-- oracle_payloads, oracle_consensus_votes, oracle_scheduled_jobs,
-- oracle_price_feeds, oracle_exchange_rates, oracle_source_health_checks,
-- webhook_subscriptions

-- ============================================================================
-- Oracle Payloads
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_payloads (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    sequence        BIGINT NOT NULL,
    payload_type    VARCHAR(32) NOT NULL,
    payload_data    BYTEA NOT NULL,
    payload_hash    BYTEA NOT NULL,
    signature       BYTEA,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT now(),
    correlation_id  VARCHAR(64),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_oracle_payloads_unique ON oracle.oracle_payloads(source_id, sequence);
CREATE INDEX IF NOT EXISTS idx_oracle_payloads_type ON oracle.oracle_payloads(source_id, payload_type, timestamp);

-- ============================================================================
-- Oracle Consensus Votes
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_consensus_votes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consensus_id    VARCHAR(64) NOT NULL,
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    payload_id      UUID NOT NULL REFERENCES oracle.oracle_payloads(id),
    vote_value      BYTEA NOT NULL,
    vote_hash       BYTEA NOT NULL,
    weight          INT NOT NULL DEFAULT 1,
    accepted        BOOLEAN,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_consensus_votes_consensus ON oracle.oracle_consensus_votes(consensus_id, accepted);
CREATE INDEX IF NOT EXISTS idx_consensus_votes_source ON oracle.oracle_consensus_votes(source_id, created_at);

-- ============================================================================
-- Oracle Scheduled Jobs
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_scheduled_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID REFERENCES oracle.sources(id),
    job_name        VARCHAR(128) NOT NULL,
    job_type        VARCHAR(32) NOT NULL, -- "CRON", "INTERVAL", "EVENT_DRIVEN"
    cron_expression VARCHAR(64),
    interval_seconds INT,
    payload_template JSONB NOT NULL DEFAULT '{}',
    target_channel  VARCHAR(64),
    target_chaincode VARCHAR(64),
    active          BOOLEAN NOT NULL DEFAULT true,
    last_run_at     TIMESTAMPTZ,
    last_run_status VARCHAR(16),
    next_run_at     TIMESTAMPTZ,
    run_count       INT NOT NULL DEFAULT 0,
    failure_count   INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_oracle_scheduled_active ON oracle.oracle_scheduled_jobs(next_run_at, active)
    WHERE active = true;

-- ============================================================================
-- Oracle Price Feeds
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_price_feeds (
    id              BIGSERIAL PRIMARY KEY,
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    base_asset      VARCHAR(16) NOT NULL,
    quote_asset     VARCHAR(16) NOT NULL,
    price           NUMERIC(36, 18) NOT NULL,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT now(),
    block_timestamp TIMESTAMPTZ,
    confidence      NUMERIC(5, 4) NOT NULL DEFAULT 1.0,
    volume_24h      NUMERIC(36, 18),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_price_feeds_pair ON oracle.oracle_price_feeds(base_asset, quote_asset, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_price_feeds_source ON oracle.oracle_price_feeds(source_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_price_feeds_time ON oracle.oracle_price_feeds USING BRIN(timestamp);

-- ============================================================================
-- Oracle Exchange Rates
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.oracle_exchange_rates (
    id              BIGSERIAL PRIMARY KEY,
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    from_currency   VARCHAR(3) NOT NULL,
    to_currency     VARCHAR(3) NOT NULL,
    rate            NUMERIC(36, 18) NOT NULL,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_exchange_rates_pair ON oracle.oracle_exchange_rates(from_currency, to_currency, timestamp DESC);

-- ============================================================================
-- Oracle Source Health Checks
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.source_health_checks (
    id              BIGSERIAL PRIMARY KEY,
    source_id       UUID NOT NULL REFERENCES oracle.sources(id),
    status          VARCHAR(16) NOT NULL, -- HEALTHY, DEGRADED, UNREACHABLE
    latency_ms      BIGINT,
    error_message   TEXT,
    checked_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_health_checks_source ON oracle.source_health_checks(source_id, checked_at DESC);
CREATE INDEX IF NOT EXISTS idx_health_checks_status ON oracle.source_health_checks(status, checked_at)
    WHERE status != 'HEALTHY';

-- ============================================================================
-- Oracle Webhook Subscriptions
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.webhook_subscriptions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID REFERENCES oracle.sources(id),
    tenant_id       VARCHAR(64),
    name            VARCHAR(128) NOT NULL,
    url             VARCHAR(512) NOT NULL,
    secret_hash     BYTEA,
    event_types     TEXT[] NOT NULL DEFAULT '{}',
    active          BOOLEAN NOT NULL DEFAULT true,
    delivery_count  INT NOT NULL DEFAULT 0,
    failure_count   INT NOT NULL DEFAULT 0,
    last_delivered_at TIMESTAMPTZ,
    last_failure_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_oracle_webhooks_source ON oracle.webhook_subscriptions(source_id, active);
CREATE INDEX IF NOT EXISTS idx_oracle_webhooks_events ON oracle.webhook_subscriptions USING GIN(event_types);

-- ============================================================================
-- RLS
-- ============================================================================
ALTER TABLE oracle.oracle_payloads ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.oracle_consensus_votes ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.oracle_scheduled_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.oracle_price_feeds ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.oracle_exchange_rates ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.source_health_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.webhook_subscriptions ENABLE ROW LEVEL SECURITY;

CREATE POLICY oracle_payloads_channel_isolation ON oracle.oracle_payloads
    FOR ALL USING (source_id IN (SELECT id FROM oracle.sources WHERE authorized_channels @> ARRAY[current_setting('app.current_channel', true)]));

CREATE POLICY oracle_price_feeds_global ON oracle.oracle_price_feeds
    FOR ALL USING (current_setting('app.current_role', true) IN ('service', 'baas_admin', 'oracle_adapter'));

CREATE POLICY oracle_webhooks_tenant_isolation ON oracle.webhook_subscriptions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE oracle.sources ADD CONSTRAINT chk_sources_rate_limit
    CHECK (rate_limit_per_second > 0);

ALTER TABLE oracle.oracle_price_feeds ADD CONSTRAINT chk_price_confidence
    CHECK (confidence >= 0 AND confidence <= 1);

ALTER TABLE oracle.oracle_price_feeds ADD CONSTRAINT chk_price_positive
    CHECK (price >= 0);

-- ============================================================================
-- Global Sources (public feeds readable by all tenants)
-- ============================================================================
CREATE TABLE IF NOT EXISTS oracle.global_sources (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(128) NOT NULL,
    endpoint        VARCHAR(512) NOT NULL,
    source_type     oracle_source_type NOT NULL DEFAULT 'payment',
    public_key      BYTEA,
    status          oracle_source_status NOT NULL DEFAULT 'ACTIVE',
    description     TEXT,
    authorized_channels TEXT[] NOT NULL DEFAULT '{}',
    authorized_chaincodes TEXT[] NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system'
);

ALTER TABLE oracle.global_sources ENABLE ROW LEVEL SECURITY;
ALTER TABLE oracle.global_sources FORCE ROW LEVEL SECURITY;
CREATE POLICY global_sources_read_all ON oracle.global_sources FOR SELECT USING (current_setting('app.current_role', true) IS NOT NULL AND current_setting('app.current_role', true) != '');
CREATE POLICY global_sources_admin_write ON oracle.global_sources FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
