use crate::application::ApplicationError;
use crate::ports::{EmergencyFreeze, FreezeRepository};
use chrono::Utc;
use std::sync::Arc;

pub struct EmergencyFreezeRequest {
    pub scope: String,
    pub scope_id: String,
    pub reason: String,
    pub authorized_by: String,
    pub expires_at: chrono::DateTime<Utc>,
    pub authorization_signature: Vec<u8>,
}

pub struct LiftFreezeRequest {
    pub freeze_id: String,
    pub reason: String,
    pub authorized_by: String,
}

#[derive(Clone)]
pub struct FreezeHandler {
    freeze_repo: Arc<dyn FreezeRepository>,
}

impl FreezeHandler {
    pub fn new(freeze_repo: Arc<dyn FreezeRepository>) -> Self {
        Self { freeze_repo }
    }

    pub async fn emergency_freeze(
        &self,
        req: EmergencyFreezeRequest,
    ) -> Result<EmergencyFreeze, ApplicationError> {
        if req.reason.is_empty() {
            return Err(ApplicationError::Validation("Reason is required".to_string()));
        }
        if req.expires_at <= Utc::now() {
            return Err(ApplicationError::Validation(
                "Expiration must be in the future".to_string(),
            ));
        }

        let existing = self
            .freeze_repo
            .is_frozen(&req.scope, &req.scope_id)
            .await?;
        if existing {
            return Err(ApplicationError::Validation(
                "A freeze is already active for this scope".to_string(),
            ));
        }

        let freeze = EmergencyFreeze {
            id: uuid::Uuid::new_v4().to_string(),
            freeze_id: uuid::Uuid::new_v4().to_string(),
            scope: req.scope,
            scope_id: req.scope_id,
            reason: req.reason,
            authorized_by: req.authorized_by,
            effective_at: Utc::now(),
            expires_at: req.expires_at,
            lifted_at: None,
            lifted_by: None,
            lift_reason: None,
        };

        self.freeze_repo.create_freeze(&freeze).await.map_err(Into::into)
    }

    pub async fn lift_freeze(&self, req: LiftFreezeRequest) -> Result<(), ApplicationError> {
        if req.reason.is_empty() {
            return Err(ApplicationError::Validation("Reason is required".to_string()));
        }

        self.freeze_repo
            .lift_freeze(&req.freeze_id, &req.reason)
            .await
            .map_err(Into::into)
    }
}
