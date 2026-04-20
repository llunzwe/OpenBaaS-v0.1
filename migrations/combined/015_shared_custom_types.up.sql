-- PostgreSQL Custom Enum Types
-- Replaces raw VARCHAR status fields with type-safe enumerations across all schemas.
-- Must run before per-service enum-conversion migrations.

-- ============================================================================
-- TIS
-- ============================================================================
CREATE TYPE tenant_status AS ENUM ('PENDING', 'ACTIVE', 'SUSPENDED', 'TERMINATED');
CREATE TYPE identity_status AS ENUM ('ENROLLING', 'ACTIVE', 'RENEWING', 'REVOKED', 'ARCHIVED', 'SUSPENDED');
CREATE TYPE identity_type AS ENUM ('CLIENT', 'PEER', 'ORDERER', 'ADMIN', 'USER', 'SERVICE', 'ORACLE', 'AUDITOR');

-- ============================================================================
-- Factory
-- ============================================================================
CREATE TYPE channel_status AS ENUM (
    'PENDING_GEN', 'GENESIS_CREATED', 'PEERS_JOINING', 'ANCHOR_PEERS_SETTING',
    'ACTIVE', 'DEGRADED', 'FROZEN', 'FAILED', 'ARCHIVED'
);
CREATE TYPE peer_role AS ENUM ('committing', 'anchor', 'endorsing', 'leader');
CREATE TYPE site_location AS ENUM ('Rackzar', 'TelOne', 'Third-Site');
CREATE TYPE provisioning_status AS ENUM ('PENDING', 'IN_PROGRESS', 'COMPLETED', 'FAILED', 'RETRYING');

-- ============================================================================
-- CLM
-- ============================================================================
CREATE TYPE deployment_status AS ENUM (
    'SUBMITTED', 'SCANNING', 'PENDING_APPROVAL', 'APPROVED_TENANT',
    'APPROVED_SECURITY', 'COMMITTED', 'REJECTED', 'HALTED', 'DEPRECATED'
);
CREATE TYPE chaincode_language AS ENUM ('go', 'javascript', 'java', 'typescript');
CREATE TYPE package_type AS ENUM ('SOURCE_ARCHIVE', 'CONTAINER_IMAGE');
CREATE TYPE approval_type AS ENUM ('TENANT_ADMIN', 'SECURITY_OFFICER', 'AUTO_CI');

-- ============================================================================
-- Policy
-- ============================================================================
CREATE TYPE rule_type AS ENUM (
    'RATE_LIMIT', 'VALUE_THRESHOLD', 'GEOGRAPHIC', 'TEMPORAL',
    'SANCTIONS', 'PAYLOAD_SIZE', 'COUNTERPARTY', 'FUNCTION'
);
CREATE TYPE decision_result AS ENUM ('ALLOW', 'DENY');

-- ============================================================================
-- Oracle
-- ============================================================================
CREATE TYPE oracle_source_status AS ENUM ('ACTIVE', 'SUSPENDED', 'REVOKED', 'PENDING_VERIFICATION');
CREATE TYPE oracle_source_type AS ENUM ('payment', 'market_data', 'iot', 'kyc', 'weather', 'legal');
CREATE TYPE ingestion_status AS ENUM ('SUCCESS', 'FAILED', 'REJECTED', 'DUPLICATE', 'OUT_OF_ORDER');
CREATE TYPE gap_status AS ENUM ('OPEN', 'RESOLVED', 'SOURCE_SUSPENDED');
CREATE TYPE failure_type AS ENUM ('SIGNATURE_INVALID', 'EXPIRED', 'REPLAY', 'PAYLOAD_TOO_LARGE', 'DECODE_ERROR');
CREATE TYPE outbound_status AS ENUM ('PENDING', 'DISPATCHED', 'DELIVERED', 'FAILED', 'CANCELLED');

-- ============================================================================
-- Compliance
-- ============================================================================
CREATE TYPE report_type AS ENUM (
    'DAILY_SUMMARY', 'SANCTIONS_LOG', 'BALANCE_ATTESTATION', 'AUDIT_TRAIL',
    'CUSTOM', 'IDENTITY_LIFECYCLE', 'CHAINCODE_DEPLOYMENT_AUDIT',
    'SYSTEM_CHANNEL_GOVERNANCE', 'SUSPICIOUS_ACTIVITY'
);
CREATE TYPE report_format AS ENUM ('pdf', 'csv', 'json', 'xlsx', 'parquet');
CREATE TYPE tx_validation_status AS ENUM ('VALID', 'INVALID');
CREATE TYPE anomaly_severity AS ENUM ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL');
CREATE TYPE anomaly_type AS ENUM (
    'STRUCTURING', 'RAPID_MOVEMENT', 'SANCTIONS_MATCH', 'ROUND_TRIP',
    'UNUSUAL_HOURS', 'POLICY_VIOLATION_BURST', 'ORACLE_SEQUENCE_GAP',
    'MIRROR_LAG', 'RATE_LIMIT_BURST', 'CERTIFICATE_EXPIRY_IMMINENT'
);
CREATE TYPE submission_status AS ENUM ('PENDING', 'SUBMITTED', 'ACKNOWLEDGED', 'REJECTED');
