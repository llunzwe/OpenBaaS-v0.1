use crate::application::ApplicationError;
use crate::domain::exception::ExceptionGrant;
use crate::ports::{ExceptionRepository, Pagination, PaginationResponse};
use chrono::Utc;
use std::sync::Arc;

pub struct GrantExceptionRequest {
    pub rule_id: String,
    pub tenant_id: String,
    pub justification: String,
    pub duration_hours: i32,
    pub granted_by: String,
    pub authorization_signature: Vec<u8>,
    pub transaction_id: String,
    pub channel_id: String,
}

pub struct RevokeExceptionRequest {
    pub grant_id: String,
    pub reason: String,
}

pub struct ListExceptionsRequest {
    pub tenant_id: String,
    pub rule_id: Option<String>,
    pub active_only: bool,
    pub pagination: Pagination,
}

pub struct ListExceptionsResponse {
    pub grants: Vec<ExceptionGrant>,
    pub pagination: PaginationResponse,
}

#[derive(Clone)]
pub struct ExceptionsHandler {
    exception_repo: Arc<dyn ExceptionRepository>,
}

impl ExceptionsHandler {
    pub fn new(exception_repo: Arc<dyn ExceptionRepository>) -> Self {
        Self { exception_repo }
    }

    pub async fn grant(&self, req: GrantExceptionRequest) -> Result<ExceptionGrant, ApplicationError> {
        if req.justification.is_empty() {
            return Err(ApplicationError::Validation(
                "Justification is required".to_string(),
            ));
        }
        if req.duration_hours <= 0 {
            return Err(ApplicationError::Validation(
                "Duration must be positive".to_string(),
            ));
        }

        let now = Utc::now();
        let grant = ExceptionGrant {
            id: uuid::Uuid::new_v4().to_string(),
            rule_id: req.rule_id,
            tenant_id: req.tenant_id,
            justification: req.justification,
            valid_from: now,
            valid_until: now + chrono::Duration::hours(req.duration_hours as i64),
            granted_by: req.granted_by,
            authorization_signature: req.authorization_signature,
            active: true,
            transaction_id: req.transaction_id,
            channel_id: req.channel_id,
        };

        self.exception_repo.create(&grant).await.map_err(Into::into)
    }

    pub async fn revoke(&self, req: RevokeExceptionRequest) -> Result<(), ApplicationError> {
        self.exception_repo
            .revoke(&req.grant_id, &req.reason)
            .await
            .map_err(Into::into)
    }

    pub async fn list(&self, req: ListExceptionsRequest) -> Result<ListExceptionsResponse, ApplicationError> {
        let (grants, pagination) = self
            .exception_repo
            .list(
                &req.tenant_id,
                req.rule_id.as_deref(),
                req.active_only,
                req.pagination,
            )
            .await?;
        Ok(ListExceptionsResponse { grants, pagination })
    }
}
