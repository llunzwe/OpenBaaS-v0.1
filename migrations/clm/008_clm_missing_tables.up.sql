-- CLM Missing Enterprise Tables
-- chaincode_definitions, chaincode_collections, chaincode_approval_status,
-- chaincode_builds, validation_parameters, package_storage, emergency_halt_policies

-- ============================================================================
-- Chaincode Definitions (Fabric 2.x Lifecycle)
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.chaincode_definitions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chaincode_name      VARCHAR(64) NOT NULL,
    sequence            BIGINT NOT NULL,
    version             VARCHAR(32) NOT NULL,
    endorsement_policy  BYTEA,
    collections         JSONB NOT NULL DEFAULT '[]',
    init_required       BOOLEAN NOT NULL DEFAULT false,
    validation_parameter BYTEA,
    channel_id          VARCHAR(64) NOT NULL,
    tenant_id           VARCHAR(64) NOT NULL,
    package_id          UUID REFERENCES clm.packages_current(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system',
    updated_at          TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_chaincode_definitions_unique ON clm.chaincode_definitions(channel_id, chaincode_name, sequence);
CREATE INDEX IF NOT EXISTS idx_chaincode_definitions_tenant ON clm.chaincode_definitions(tenant_id, created_at);

-- ============================================================================
-- Chaincode Collections (Private Data)
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.chaincode_collections (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chaincode_id        VARCHAR(64) NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    collection_name     VARCHAR(64) NOT NULL,
    member_org_policy   VARCHAR(256) NOT NULL,
    required_peer_count INT NOT NULL DEFAULT 0,
    maximum_peer_count  INT NOT NULL DEFAULT 0,
    block_to_live       BIGINT NOT NULL DEFAULT 0,
    member_only_read    BOOLEAN NOT NULL DEFAULT true,
    member_only_write   BOOLEAN NOT NULL DEFAULT true,
    endorsement_policy  BYTEA,
    tenant_id           VARCHAR(64) NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_chaincode_collections_unique ON clm.chaincode_collections(channel_id, chaincode_id, collection_name);

-- ============================================================================
-- Chaincode Approval Status (per-organization)
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.chaincode_approval_status (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment_id       UUID NOT NULL REFERENCES clm.deployments_current(id),
    chaincode_name      VARCHAR(64) NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    msp_id              VARCHAR(64) NOT NULL,
    approved            BOOLEAN NOT NULL DEFAULT false,
    approval_signature  BYTEA,
    approved_at         TIMESTAMPTZ,
    approved_by         TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_approval_status_unique ON clm.chaincode_approval_status(deployment_id, msp_id);
CREATE INDEX IF NOT EXISTS idx_approval_status_channel ON clm.chaincode_approval_status(channel_id, chaincode_name, approved);

-- ============================================================================
-- Chaincode Builds (External Builders)
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.chaincode_builds (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id      UUID NOT NULL REFERENCES clm.packages_current(id),
    build_id        VARCHAR(128) NOT NULL UNIQUE,
    builder_type    VARCHAR(16) NOT NULL DEFAULT 'docker',
    status          VARCHAR(16) NOT NULL DEFAULT 'PENDING',
    build_output    BYTEA,
    error_message   TEXT,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at    TIMESTAMPTZ,
    build_options   JSONB NOT NULL DEFAULT '{}',
    created_by      TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_chaincode_builds_package ON clm.chaincode_builds(package_id, status);
CREATE INDEX IF NOT EXISTS idx_chaincode_builds_status ON clm.chaincode_builds(status, started_at);

-- ============================================================================
-- Validation Parameters
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.validation_parameters (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    deployment_id       UUID NOT NULL REFERENCES clm.deployments_current(id),
    endorsement_policy  BYTEA NOT NULL,
    validation_parameter BYTEA NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE INDEX IF NOT EXISTS idx_validation_params_deployment ON clm.validation_parameters(deployment_id);

-- ============================================================================
-- Package Storage References
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.package_storage (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id          UUID NOT NULL REFERENCES clm.packages_current(id),
    storage_backend     VARCHAR(16) NOT NULL DEFAULT 'MINIO',
    bucket              VARCHAR(128) NOT NULL,
    object_key          VARCHAR(512) NOT NULL,
    object_hash         BYTEA NOT NULL,
    object_size         BIGINT NOT NULL,
    encryption_key_id   VARCHAR(64),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_package_storage_unique ON clm.package_storage(package_id, storage_backend);

-- ============================================================================
-- Emergency Halt Policies
-- ============================================================================
CREATE TABLE IF NOT EXISTS clm.emergency_halt_policies (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chaincode_id        VARCHAR(64) NOT NULL,
    channel_id          VARCHAR(64) NOT NULL,
    policy_name         VARCHAR(128) NOT NULL,
    cve_patterns        TEXT[] NOT NULL DEFAULT '{}',
    severity_threshold  VARCHAR(16) NOT NULL DEFAULT 'HIGH',
    auto_halt           BOOLEAN NOT NULL DEFAULT false,
    notify_channels     TEXT[] NOT NULL DEFAULT '{}',
    active              BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by          TEXT NOT NULL DEFAULT 'system'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_halt_policies_unique ON clm.emergency_halt_policies(channel_id, chaincode_id, policy_name);

-- ============================================================================
-- RLS
-- ============================================================================
ALTER TABLE clm.chaincode_definitions ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.chaincode_collections ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.chaincode_approval_status ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.chaincode_builds ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.validation_parameters ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.package_storage ENABLE ROW LEVEL SECURITY;
ALTER TABLE clm.emergency_halt_policies ENABLE ROW LEVEL SECURITY;

CREATE POLICY chaincode_definitions_tenant_isolation ON clm.chaincode_definitions
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY chaincode_collections_tenant_isolation ON clm.chaincode_collections
    FOR ALL USING (tenant_id = current_setting('app.current_tenant', true));

CREATE POLICY chaincode_approval_tenant_isolation ON clm.chaincode_approval_status
    FOR ALL USING (msp_id = current_setting('app.current_tenant', true));

CREATE POLICY chaincode_builds_tenant_isolation ON clm.chaincode_builds
    FOR ALL USING (package_id IN (SELECT id FROM clm.packages_current WHERE tenant_id = current_setting('app.current_tenant', true)));

CREATE POLICY validation_params_tenant_isolation ON clm.validation_parameters
    FOR ALL USING (deployment_id IN (SELECT id FROM clm.deployments_current WHERE tenant_id = current_setting('app.current_tenant', true)));

CREATE POLICY package_storage_tenant_isolation ON clm.package_storage
    FOR ALL USING (package_id IN (SELECT id FROM clm.packages_current WHERE tenant_id = current_setting('app.current_tenant', true)));

CREATE POLICY halt_policies_tenant_isolation ON clm.emergency_halt_policies
    FOR ALL USING (channel_id = current_setting('app.current_channel', true));

-- Admin bypass
CREATE POLICY chaincode_definitions_admin_bypass ON clm.chaincode_definitions
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
CREATE POLICY chaincode_collections_admin_bypass ON clm.chaincode_collections
    FOR ALL USING (current_setting('app.current_role', true) = 'baas_provider_admin');
