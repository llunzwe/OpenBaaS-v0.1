pub mod oracle_source;
pub mod sequence_ledger;
pub mod ingestion_log;
pub mod outbound;
pub mod verification_failure;

use thiserror::Error;

#[derive(Debug, Error)]
pub enum DomainError {
    #[error("Source not found: {0}")]
    SourceNotFound(String),
    #[error("Invalid configuration: {0}")]
    InvalidConfiguration(String),
    #[error("Repository error: {0}")]
    RepositoryError(String),
    #[error("Validation error: {0}")]
    ValidationError(String),
    #[error("Sequence gap not found: {0}")]
    GapNotFound(String),
    #[error("Outbound request not found: {0}")]
    OutboundNotFound(String),
    #[error("Rate limit exceeded for source: {0}")]
    RateLimitExceeded(String),
    #[error("Signature verification failed: {0}")]
    SignatureVerificationFailed(String),
}
