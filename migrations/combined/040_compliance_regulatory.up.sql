-- Compliance Regulatory Submissions and Data Archive

-- ---------------------------------------------------------------------------
-- Regulatory submissions tracking
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS compliance.regulatory_submissions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_id           UUID NOT NULL REFERENCES compliance.reports(id),
    regulator_code      VARCHAR(16) NOT NULL,
    submission_method   VARCHAR(32) NOT NULL DEFAULT 'API',
    submitted_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    acknowledgement_id  VARCHAR(128),
    status              submission_status NOT NULL DEFAULT 'PENDING',
    rejection_reason    TEXT,
    acknowledged_at     TIMESTAMPTZ,

    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_regulatory_submissions_report ON compliance.regulatory_submissions(report_id);
CREATE INDEX IF NOT EXISTS idx_regulatory_submissions_status ON compliance.regulatory_submissions(status, submitted_at);
CREATE INDEX IF NOT EXISTS idx_regulatory_submissions_regulator ON compliance.regulatory_submissions(regulator_code, status);

-- ---------------------------------------------------------------------------
-- Data archive records (cold storage tracking)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS compliance.data_archive_records (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    table_name          VARCHAR(128) NOT NULL,
    archive_start       TIMESTAMPTZ NOT NULL,
    archive_end         TIMESTAMPTZ NOT NULL,
    row_count           BIGINT NOT NULL,
    minio_reference     VARCHAR(512) NOT NULL,
    checksum            BYTEA NOT NULL,
    archived_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    archived_by         TEXT NOT NULL DEFAULT 'system',
    compression_format  VARCHAR(16) NOT NULL DEFAULT 'zstd',
    original_size_bytes BIGINT NOT NULL,
    compressed_size_bytes BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_archive_records_table ON compliance.data_archive_records(table_name, archive_start);
CREATE INDEX IF NOT EXISTS idx_archive_records_time ON compliance.data_archive_records(archived_at);

-- ---------------------------------------------------------------------------
-- Mirror health tracking (per-channel lag monitoring)
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS compliance.mirror_health (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id          VARCHAR(64) NOT NULL UNIQUE,
    last_mirrored_block BIGINT NOT NULL DEFAULT 0,
    current_ledger_block BIGINT NOT NULL DEFAULT 0,
    lag_blocks          BIGINT NOT NULL DEFAULT 0,
    last_synced_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    healthy             BOOLEAN NOT NULL DEFAULT true,
    checked_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mirror_health_unhealthy ON compliance.mirror_health(channel_id) WHERE healthy = false;
