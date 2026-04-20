-- TIS Schema Initialization
-- Tenant Identity Service — Root of Trust

CREATE SCHEMA IF NOT EXISTS tis;

-- ---------------------------------------------------------------------------
-- Tenants: Append-only, hash-chained ledger of tenant organizations
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.tenants (
    -- Business payload
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    msp_id          VARCHAR(64) NOT NULL UNIQUE,
    legal_name      VARCHAR(256) NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    root_cert       TEXT,
    intermediate_cert TEXT,
    tier            VARCHAR(32) NOT NULL DEFAULT 'standard',
    admin_email     VARCHAR(256) NOT NULL,

    -- Metadata
    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    -- Cryptographic chain
    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_tenants_msp_current ON tis.tenants(msp_id, version DESC);
CREATE INDEX IF NOT EXISTS idx_tenants_status ON tis.tenants(status, created_at);

-- ---------------------------------------------------------------------------
-- Identities: Append-only, hash-chained ledger of enrolled principals
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.identities (
    -- Business payload
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tis.tenants(id),
    enrollment_id   VARCHAR(256) NOT NULL,
    type            VARCHAR(16) NOT NULL DEFAULT 'CLIENT',
    status          VARCHAR(16) NOT NULL DEFAULT 'ENROLLING',
    role            VARCHAR(64) NOT NULL DEFAULT 'user',
    certificate_serial VARCHAR(128),
    certificate_pem TEXT,

    -- Metadata
    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    -- Cryptographic chain
    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_identities_enrollment_current ON tis.identities(tenant_id, enrollment_id, version DESC);
CREATE INDEX IF NOT EXISTS idx_identities_status ON tis.identities(status, created_at);
CREATE INDEX IF NOT EXISTS idx_identities_serial ON tis.identities(certificate_serial);

-- ---------------------------------------------------------------------------
-- Revocations: Permanent record of certificate revocations
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.revocations (
    -- Business payload
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    identity_id     UUID NOT NULL REFERENCES tis.identities(id),
    serial_number   VARCHAR(128) NOT NULL,
    reason          VARCHAR(32) NOT NULL,
    case_number     VARCHAR(64),
    crl_hash        BYTEA,

    -- Metadata
    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    -- Cryptographic chain
    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

CREATE INDEX IF NOT EXISTS idx_revocations_identity ON tis.revocations(identity_id, created_at);
CREATE INDEX IF NOT EXISTS idx_revocations_serial ON tis.revocations(serial_number);

-- ---------------------------------------------------------------------------
-- HSM Ceremonies: Record of key ceremonies
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tis.hsm_ceremonies (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ceremony_type   VARCHAR(32) NOT NULL,
    tenant_id       UUID REFERENCES tis.tenants(id),
    participants    TEXT[] NOT NULL,
    outcome         VARCHAR(16) NOT NULL,
    transcript_hash BYTEA NOT NULL,

    version         INT NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by      TEXT NOT NULL DEFAULT 'system',

    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL DEFAULT '\x00'
);

-- Role-based access control
GRANT SELECT, INSERT, UPDATE ON tis.tenants TO baas_app;
GRANT SELECT, INSERT, UPDATE ON tis.identities TO baas_app;
GRANT SELECT, INSERT, UPDATE ON tis.revocations TO baas_app;
GRANT SELECT, INSERT, UPDATE ON tis.hsm_ceremonies TO baas_app;
GRANT SELECT ON tis.tenants TO baas_auditor;
GRANT SELECT ON tis.identities TO baas_auditor;
GRANT SELECT ON tis.revocations TO baas_auditor;
GRANT SELECT ON tis.hsm_ceremonies TO baas_auditor;
