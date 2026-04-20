-- Certificate Revocation List cache table for TIS
CREATE TABLE IF NOT EXISTS tis.crl_cache (
    msp_id       VARCHAR(64) PRIMARY KEY,
    crl_der      BYTEA NOT NULL,
    generated_at TIMESTAMPTZ NOT NULL,
    expires_at   TIMESTAMPTZ NOT NULL,
    cached_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_crl_cache_expires_at ON tis.crl_cache(expires_at);
