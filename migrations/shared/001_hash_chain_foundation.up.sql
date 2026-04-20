-- Sovereign BaaS Kernel — Hash Chain Foundation
-- This migration establishes the cryptographic primitives and trigger templates
-- used by all Control Plane services for tamper-evident PostgreSQL ledgers.

-- Enable cryptographic extensions
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create shared schema
CREATE SCHEMA IF NOT EXISTS shared;

-- ---------------------------------------------------------------------------
-- Generic Hash Chain Trigger Template
-- Services specialize this by creating their own trigger functions
-- that concatenate their specific business payload fields.
-- ---------------------------------------------------------------------------

-- Generic function to prevent in-place UPDATEs on hash-chained tables
CREATE OR REPLACE FUNCTION shared.prevent_update()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'In-place updates prohibited on hash-chained table %.% . Use INSERT with new version instead.',
        TG_TABLE_SCHEMA, TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

-- Generic function to prevent DELETEs on hash-chained tables
CREATE OR REPLACE FUNCTION shared.prevent_delete()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Deletes prohibited on hash-chained table %.% . Use status transition instead.',
        TG_TABLE_SCHEMA, TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

-- ---------------------------------------------------------------------------
-- Helper function to compute canonical SHA-256 hash
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION shared.canonical_sha256(payload TEXT)
RETURNS BYTEA AS $$
BEGIN
    RETURN digest(payload, 'sha256');
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- ---------------------------------------------------------------------------
-- Audit log table (cross-service, stored in shared schema)
-- Every service writes here for operations that don't fit service-specific tables
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS shared.audit_log (
    id              BIGSERIAL PRIMARY KEY,
    service         VARCHAR(32) NOT NULL,
    table_name      VARCHAR(64) NOT NULL,
    entity_id       TEXT NOT NULL,
    action          VARCHAR(16) NOT NULL, -- INSERT, STATUS_CHANGE
    actor           TEXT NOT NULL, -- SPIFFE ID
    payload_hash    BYTEA NOT NULL,
    tenant_id       VARCHAR(64),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    prev_hash       BYTEA,
    row_hash        BYTEA NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_log_service ON shared.audit_log(service, created_at);
CREATE INDEX IF NOT EXISTS idx_audit_log_entity ON shared.audit_log(entity_id, created_at);

-- Audit log hash chain trigger
CREATE OR REPLACE FUNCTION shared.compute_audit_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM shared.audit_log
    ORDER BY id DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.service, '') ||
        COALESCE(NEW.table_name, '') ||
        COALESCE(NEW.entity_id, '') ||
        COALESCE(NEW.action, '') ||
        COALESCE(NEW.actor, '') ||
        COALESCE(encode(NEW.payload_hash, 'hex'), '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

DROP TRIGGER IF EXISTS audit_log_hash_chain ON shared.audit_log;
CREATE TRIGGER audit_log_hash_chain
    BEFORE INSERT ON shared.audit_log
    FOR EACH ROW
    EXECUTE FUNCTION shared.compute_audit_hash();

DROP TRIGGER IF EXISTS audit_log_prevent_update ON shared.audit_log;
CREATE TRIGGER audit_log_prevent_update
    BEFORE UPDATE ON shared.audit_log
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_update();

DROP TRIGGER IF EXISTS audit_log_prevent_delete ON shared.audit_log;
CREATE TRIGGER audit_log_prevent_delete
    BEFORE DELETE ON shared.audit_log
    FOR EACH STATEMENT
    EXECUTE FUNCTION shared.prevent_delete();

-- Role-based access control
GRANT SELECT, INSERT, UPDATE ON shared.audit_log TO baas_app;
GRANT SELECT ON shared.audit_log TO baas_auditor;
GRANT USAGE ON SEQUENCE shared.audit_log_id_seq TO baas_app;
