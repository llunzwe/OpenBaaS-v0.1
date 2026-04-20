-- Oracle Verification Failures and Outbound Queue

-- ---------------------------------------------------------------------------
-- Verification failures (consecutive signature / decode failures)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS oracle.verification_failures (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id           UUID NOT NULL REFERENCES oracle.sources(id),
    sequence            BIGINT NOT NULL,
    failure_type        failure_type NOT NULL,
    failure_details     TEXT,
    consecutive_count   INT NOT NULL DEFAULT 1,
    failed_at           TIMESTAMPTZ NOT NULL DEFAULT now(),

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_verification_failures_source ON oracle.verification_failures(source_id, failed_at);
CREATE INDEX IF NOT EXISTS idx_verification_failures_type ON oracle.verification_failures(failure_type, failed_at);

-- ---------------------------------------------------------------------------
-- Outbound request queue (Bridge -> external callbacks)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS oracle.outbound_requests (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          VARCHAR(64) NOT NULL,
    chaincode_id        VARCHAR(64) NOT NULL,
    transaction_id      VARCHAR(128) NOT NULL,
    callback_url        VARCHAR(512) NOT NULL,
    request_payload     BYTEA NOT NULL,
    request_signature   BYTEA,
    status              outbound_status NOT NULL DEFAULT 'PENDING',
    retry_count         INT NOT NULL DEFAULT 0,
    next_retry_at       TIMESTAMPTZ,
    delivered_at        TIMESTAMPTZ,
    delivery_confirmation BYTEA,
    latency_ms          BIGINT,

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_outbound_requests_status ON oracle.outbound_requests(status, next_retry_at);
CREATE INDEX IF NOT EXISTS idx_outbound_requests_tx ON oracle.outbound_requests(transaction_id);
CREATE INDEX IF NOT EXISTS idx_outbound_requests_pending ON oracle.outbound_requests(status, retry_count)
    WHERE status IN ('PENDING', 'FAILED');
