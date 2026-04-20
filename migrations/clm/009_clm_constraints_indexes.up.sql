-- CLM CHECK Constraints and Missing Indexes

-- ============================================================================
-- CHECK Constraints
-- ============================================================================
ALTER TABLE clm.packages ADD CONSTRAINT chk_packages_size_positive
    CHECK (package_size > 0);

ALTER TABLE clm.packages ADD CONSTRAINT chk_packages_language_enum
    CHECK (language IN ('go', 'javascript', 'java', 'typescript'));

ALTER TABLE clm.deployments ADD CONSTRAINT chk_deployments_sequence_positive
    CHECK (sequence > 0);

ALTER TABLE clm.chaincode_collections ADD CONSTRAINT chk_collections_peer_count
    CHECK (required_peer_count >= 0 AND maximum_peer_count >= required_peer_count);

ALTER TABLE clm.chaincode_builds ADD CONSTRAINT chk_builds_type
    CHECK (builder_type IN ('docker', 'kubernetes', 'external'));

ALTER TABLE clm.emergency_halt_policies ADD CONSTRAINT chk_halt_severity
    CHECK (severity_threshold IN ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL'));

-- ============================================================================
-- Missing Indexes
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_packages_chaincode_version ON clm.packages(chaincode_id, version);
CREATE INDEX IF NOT EXISTS idx_packages_tenant_status ON clm.packages(tenant_id, package_type, created_at);

CREATE INDEX IF NOT EXISTS idx_deployments_tenant_channel ON clm.deployments(tenant_id, channel_id, status);
CREATE INDEX IF NOT EXISTS idx_deployments_committed ON clm.deployments(committed_block, committed_at)
    WHERE committed_block IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_approvals_type ON clm.approvals(deployment_id, approval_type, approved_at);

CREATE INDEX IF NOT EXISTS idx_security_attestations_severity ON clm.security_attestations(critical_count, high_count)
    WHERE critical_count > 0 OR high_count > 0;

CREATE INDEX IF NOT EXISTS idx_emergency_halts_unresolved ON clm.emergency_halts(chaincode_id, created_at)
    WHERE resumed_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_sboms_format ON clm.sboms(format, generated_at);

CREATE INDEX IF NOT EXISTS idx_chaincode_definitions_name ON clm.chaincode_definitions(chaincode_name, channel_id, sequence DESC);

CREATE INDEX IF NOT EXISTS idx_chaincode_collections_name ON clm.chaincode_collections(channel_id, chaincode_id, collection_name);

CREATE INDEX IF NOT EXISTS idx_chaincode_builds_status ON clm.chaincode_builds(status, started_at)
    WHERE status IN ('PENDING', 'IN_PROGRESS');
