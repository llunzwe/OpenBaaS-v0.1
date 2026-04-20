pub mod decisions;
pub mod evaluate;
pub mod exceptions;
pub mod freeze;
pub mod metrics;
pub mod policy_sets;
pub mod rules;
pub mod sanctions;

use thiserror::Error;

#[derive(Debug, Error)]
pub enum ApplicationError {
    #[error("Domain error: {0}")]
    Domain(#[from] crate::domain::DomainError),
    #[error("Not found: {0}")]
    NotFound(String),
    #[error("Validation error: {0}")]
    Validation(String),
    #[error("Internal error: {0}")]
    Internal(String),
    #[error("Unauthorized: {0}")]
    Unauthorized(String),
}
