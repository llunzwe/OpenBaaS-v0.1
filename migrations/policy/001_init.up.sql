-- Policy Engine Schema Initialization
-- Admission Controller for transaction pre-screening

CREATE SCHEMA IF NOT EXISTS policy;

-- ---------------------------------------------------------------------------
-- Rules: Declarative policy statements
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS policy.rules (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(64) NOT NULL,
    rule_type       VARCHAR(16) NOT NULL, -- RATE_LIMIT, VALUE_THRESHOLD, etc.
    name            VARCHAR(128) NOT NULL,
    description     TEXT,
    priority        INT NOT NULL DEFAULT 100,
    active          BOOLEAN NOT NULL DEFAULT true,
    configuration   JSONB NOT NULL DEFAULT '{}',

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_rules_tenant ON policy.rules(tenant_id, active, priority DESC);
CREATE INDEX IF NOT EXISTS idx_rules_type ON policy.rules(rule_type, tenant_id);

-- ---------------------------------------------------------------------------
-- Policy Sets: Versioned collections of active rules
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS policy.policy_sets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       VARCHAR(64) NOT NULL,
    version         BIGINT NOT NULL,
    rule_ids        UUID[] NOT NULL,
    activated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    activated_by    TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_policy_sets_tenant_version ON policy.policy_sets(tenant_id, version DESC);

-- ---------------------------------------------------------------------------
-- Decisions: Evaluation results (high volume — consider partitioning)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS policy.decisions (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       VARCHAR(64) NOT NULL,
    transaction_id  VARCHAR(128) NOT NULL,
    decision        VARCHAR(8) NOT NULL, -- ALLOW or DENY
    violated_rule_id UUID,
    violation_code  VARCHAR(64),
    justification   TEXT,
    evaluated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    latency_micros  BIGINT NOT NULL DEFAULT 0,

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_decisions_tenant ON policy.decisions(tenant_id, evaluated_at);
CREATE INDEX IF NOT EXISTS idx_decisions_tx ON policy.decisions(transaction_id);
CREATE INDEX IF NOT EXISTS idx_decisions_denied ON policy.decisions(tenant_id, decision, evaluated_at);

-- ---------------------------------------------------------------------------
-- Exceptions: Temporary rule overrides
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS policy.exceptions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rule_id         UUID NOT NULL REFERENCES policy.rules(id),
    tenant_id       VARCHAR(64) NOT NULL,
    justification   TEXT NOT NULL,
    valid_from      TIMESTAMPTZ NOT NULL DEFAULT now(),
    valid_until     TIMESTAMPTZ NOT NULL,
    granted_by      TEXT NOT NULL,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_exceptions_rule ON policy.exceptions(rule_id, valid_until);
CREATE INDEX IF NOT EXISTS idx_exceptions_tenant ON policy.exceptions(tenant_id, valid_from, valid_until);

-- ---------------------------------------------------------------------------
-- Sanctions: Regulatory watchlist entries
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS policy.sanctions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    identifier      VARCHAR(256) NOT NULL,
    identifier_type VARCHAR(32) NOT NULL, -- name, account, passport, etc.
    list_source     VARCHAR(32) NOT NULL, -- OFAC, UN, RBZ, etc.
    list_category   VARCHAR(64) NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    metadata        JSONB NOT NULL DEFAULT '{}',

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sanctions_identifier ON policy.sanctions(identifier, identifier_type, list_source);
CREATE INDEX IF NOT EXISTS idx_sanctions_active ON policy.sanctions(active, list_source);
