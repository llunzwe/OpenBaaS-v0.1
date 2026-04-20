pub mod decision;
pub mod exception;
pub mod policy_set;
pub mod rule;

use thiserror::Error;

#[derive(Debug, Error)]
pub enum DomainError {
    #[error("Rule not found: {0}")]
    RuleNotFound(String),
    #[error("Invalid configuration: {0}")]
    InvalidConfiguration(String),
    #[error("Repository error: {0}")]
    RepositoryError(String),
    #[error("Validation error: {0}")]
    ValidationError(String),
    #[error("Decision not found: {0}")]
    DecisionNotFound(String),
    #[error("Exception not found: {0}")]
    ExceptionNotFound(String),
    #[error("Freeze already active for scope {0}:{1}")]
    FreezeAlreadyExists(String, String),
    #[error("Freeze not found: {0}")]
    FreezeNotFound(String),
    #[error("Sanctions search error: {0}")]
    SanctionsError(String),
}
