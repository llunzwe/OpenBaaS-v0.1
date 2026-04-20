-- Compliance Engine Enum Conversions and Enterprise Fields

-- ---------------------------------------------------------------------------
-- Reports: enum type and format + encryption marker
-- ---------------------------------------------------------------------------
ALTER TABLE compliance.reports
    ADD COLUMN IF NOT EXISTS generation_duration_ms BIGINT,
    ADD COLUMN IF NOT EXISTS encryption_key_id VARCHAR(64),
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

ALTER TABLE compliance.reports ALTER COLUMN report_type DROP DEFAULT;
ALTER TABLE compliance.reports ALTER COLUMN report_type TYPE report_type USING report_type::report_type;
ALTER TABLE compliance.reports ALTER COLUMN report_type SET DEFAULT 'DAILY_SUMMARY';
ALTER TABLE compliance.reports ALTER COLUMN format DROP DEFAULT;
ALTER TABLE compliance.reports ALTER COLUMN format TYPE report_format USING format::report_format;
ALTER TABLE compliance.reports ALTER COLUMN format SET DEFAULT 'json';

-- ---------------------------------------------------------------------------
-- Attestations: add attested_by
-- ---------------------------------------------------------------------------
ALTER TABLE compliance.attestations
    ADD COLUMN IF NOT EXISTS attested_by TEXT NOT NULL DEFAULT 'system';

-- ---------------------------------------------------------------------------
-- Mirror transactions: enum status
-- ---------------------------------------------------------------------------
ALTER TABLE compliance.mirror_transactions
    ADD COLUMN IF NOT EXISTS creator_msp_id VARCHAR(64),
    ADD COLUMN IF NOT EXISTS tx_index INT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ;

ALTER TABLE compliance.mirror_transactions ALTER COLUMN status DROP DEFAULT;
ALTER TABLE compliance.mirror_transactions ALTER COLUMN status TYPE tx_validation_status USING status::tx_validation_status;
ALTER TABLE compliance.mirror_transactions ALTER COLUMN status SET DEFAULT 'VALID';

-- ---------------------------------------------------------------------------
-- Anomalies: enum type and severity + evidence JSONB
-- ---------------------------------------------------------------------------
ALTER TABLE compliance.anomalies
    ADD COLUMN IF NOT EXISTS anomaly_type anomaly_type,
    ADD COLUMN IF NOT EXISTS evidence JSONB DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS detected_by TEXT NOT NULL DEFAULT 'system',
    ADD COLUMN IF NOT EXISTS resolution_notes TEXT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_by TEXT;

ALTER TABLE compliance.anomalies ALTER COLUMN severity DROP DEFAULT;
ALTER TABLE compliance.anomalies ALTER COLUMN severity TYPE anomaly_severity USING severity::anomaly_severity;
ALTER TABLE compliance.anomalies ALTER COLUMN severity SET DEFAULT 'MEDIUM';

-- ---------------------------------------------------------------------------
-- Update reports hash trigger
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION compliance.compute_report_hash()
RETURNS TRIGGER AS $$
DECLARE
    payload_string TEXT;
    prev_row_hash BYTEA;
BEGIN
    SELECT row_hash INTO prev_row_hash
    FROM compliance.reports
    WHERE id = NEW.id
      AND version < NEW.version
    ORDER BY version DESC
    LIMIT 1;

    NEW.prev_hash := prev_row_hash;

    payload_string :=
        COALESCE(NEW.tenant_id, '') ||
        COALESCE(NEW.report_type::text, '') ||
        COALESCE(NEW.title, '') ||
        COALESCE(NEW.format::text, '') ||
        COALESCE(encode(NEW.content, 'hex'), '') ||
        COALESCE(encode(NEW.attestation_hash, 'hex'), '') ||
        COALESCE(NEW.generated_by, '') ||
        COALESCE(NEW.period_start::text, '') ||
        COALESCE(NEW.period_end::text, '') ||
        COALESCE(NEW.generation_duration_ms::text, '') ||
        COALESCE(NEW.encryption_key_id, '') ||
        NEW.version::text ||
        COALESCE(NEW.created_by, '') ||
        COALESCE(encode(NEW.prev_hash, 'hex'), '');

    NEW.row_hash := digest(payload_string, 'sha256');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;
