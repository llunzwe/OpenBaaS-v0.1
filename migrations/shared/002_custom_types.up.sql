-- PostgreSQL Custom Enum Types
-- Replaces raw VARCHAR status fields with type-safe enumerations across all schemas.
-- Must run before per-service enum-conversion migrations.

-- ============================================================================
-- TIS
-- ============================================================================
DO $$ BEGIN CREATE TYPE tenant_status AS ENUM ('PENDING', 'ACTIVE', 'SUSPENDED', 'TERMINATED'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE identity_status AS ENUM ('ENROLLING', 'ACTIVE', 'RENEWING', 'REVOKED', 'ARCHIVED', 'SUSPENDED'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE identity_type AS ENUM ('CLIENT', 'PEER', 'ORDERER', 'ADMIN', 'USER', 'SERVICE', 'ORACLE', 'AUDITOR'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;

-- ============================================================================
-- Factory
-- ============================================================================
DO $$ BEGIN CREATE TYPE channel_status AS ENUM (
    'PENDING_GEN', 'GENESIS_CREATED', 'PEERS_JOINING', 'ANCHOR_PEERS_SETTING',
    'ACTIVE', 'DEGRADED', 'FROZEN', 'FAILED', 'ARCHIVED'
); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE peer_role AS ENUM ('committing', 'anchor', 'endorsing', 'leader'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE site_location AS ENUM ('Rackzar', 'TelOne', 'Third-Site'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE provisioning_status AS ENUM ('PENDING', 'IN_PROGRESS', 'COMPLETED', 'FAILED', 'RETRYING'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;

-- ============================================================================
-- CLM
-- ============================================================================
DO $$ BEGIN CREATE TYPE deployment_status AS ENUM (
    'SUBMITTED', 'SCANNING', 'PENDING_APPROVAL', 'APPROVED_TENANT',
    'APPROVED_SECURITY', 'COMMITTED', 'REJECTED', 'HALTED', 'DEPRECATED'
); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE chaincode_language AS ENUM ('go', 'javascript', 'java', 'typescript'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE package_type AS ENUM ('SOURCE_ARCHIVE', 'CONTAINER_IMAGE'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE approval_type AS ENUM ('TENANT_ADMIN', 'SECURITY_OFFICER', 'AUTO_CI'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;

-- ============================================================================
-- Policy
-- ============================================================================
DO $$ BEGIN CREATE TYPE rule_type AS ENUM (
    'RATE_LIMIT', 'VALUE_THRESHOLD', 'GEOGRAPHIC', 'TEMPORAL',
    'SANCTIONS', 'PAYLOAD_SIZE', 'COUNTERPARTY', 'FUNCTION'
); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE decision_result AS ENUM ('ALLOW', 'DENY'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;

-- ============================================================================
-- Oracle
-- ============================================================================
DO $$ BEGIN CREATE TYPE oracle_source_status AS ENUM ('ACTIVE', 'SUSPENDED', 'REVOKED', 'PENDING_VERIFICATION'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE oracle_source_type AS ENUM ('payment', 'market_data', 'iot', 'kyc', 'weather', 'legal'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE ingestion_status AS ENUM ('SUCCESS', 'FAILED', 'REJECTED', 'DUPLICATE', 'OUT_OF_ORDER'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE gap_status AS ENUM ('OPEN', 'RESOLVED', 'SOURCE_SUSPENDED'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE failure_type AS ENUM ('SIGNATURE_INVALID', 'EXPIRED', 'REPLAY', 'PAYLOAD_TOO_LARGE', 'DECODE_ERROR'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE outbound_status AS ENUM ('PENDING', 'DISPATCHED', 'DELIVERED', 'FAILED', 'CANCELLED'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;

-- ============================================================================
-- Compliance
-- ============================================================================
DO $$ BEGIN CREATE TYPE report_type AS ENUM (
    'DAILY_SUMMARY', 'SANCTIONS_LOG', 'BALANCE_ATTESTATION', 'AUDIT_TRAIL',
    'CUSTOM', 'IDENTITY_LIFECYCLE', 'CHAINCODE_DEPLOYMENT_AUDIT',
    'SYSTEM_CHANNEL_GOVERNANCE', 'SUSPICIOUS_ACTIVITY'
); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE report_format AS ENUM ('pdf', 'csv', 'json', 'xlsx', 'parquet'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE tx_validation_status AS ENUM ('VALID', 'INVALID'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE anomaly_severity AS ENUM ('LOW', 'MEDIUM', 'HIGH', 'CRITICAL'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE anomaly_type AS ENUM (
    'STRUCTURING', 'RAPID_MOVEMENT', 'SANCTIONS_MATCH', 'ROUND_TRIP',
    'UNUSUAL_HOURS', 'POLICY_VIOLATION_BURST', 'ORACLE_SEQUENCE_GAP',
    'MIRROR_LAG', 'RATE_LIMIT_BURST', 'CERTIFICATE_EXPIRY_IMMINENT'
); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN CREATE TYPE submission_status AS ENUM ('PENDING', 'SUBMITTED', 'ACKNOWLEDGED', 'REJECTED'); EXCEPTION WHEN duplicate_object THEN NULL; END $$;
