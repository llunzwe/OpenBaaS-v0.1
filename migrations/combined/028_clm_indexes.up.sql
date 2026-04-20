-- CLM Performance and Compliance Indexes

-- ---------------------------------------------------------------------------
-- Deployment operational lookups
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_deployments_tenant_status
    ON clm.deployments(tenant_id, status, created_at);

CREATE INDEX IF NOT EXISTS idx_deployments_channel
    ON clm.deployments(channel_id, chaincode_id, status);

-- ---------------------------------------------------------------------------
-- Package audit trail
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_packages_chaincode_lang
    ON clm.packages(chaincode_id, language, created_at);

-- ---------------------------------------------------------------------------
-- Security attestation lookup
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_security_attestations_severity
    ON clm.security_attestations(critical_count, high_count)
    WHERE critical_count > 0 OR high_count > 0;

-- ---------------------------------------------------------------------------
-- Emergency halt active lookup
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_emergency_halts_unresolved
    ON clm.emergency_halts(chaincode_id, created_at)
    WHERE resumed_at IS NULL;

-- ---------------------------------------------------------------------------
-- Approval coverage
-- ---------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_approvals_type
    ON clm.approvals(deployment_id, approval_type, approved_at);
