use crate::application::ApplicationError;
use crate::domain::policy_set::PolicySet;
use crate::ports::{Pagination, PaginationResponse, PolicySetRepository};
use std::sync::Arc;

pub struct GetPolicySetRequest {
    pub tenant_id: String,
}

pub struct ActivatePolicySetRequest {
    pub tenant_id: String,
    pub version: i64,
    pub activated_by: String,
    pub activation_signature: Vec<u8>,
}

pub struct GetPolicySetHistoryRequest {
    pub tenant_id: String,
    pub pagination: Pagination,
}

pub struct GetPolicySetHistoryResponse {
    pub policy_sets: Vec<PolicySet>,
    pub pagination: PaginationResponse,
}

#[derive(Clone)]
pub struct PolicySetHandler {
    policy_set_repo: Arc<dyn PolicySetRepository>,
}

impl PolicySetHandler {
    pub fn new(policy_set_repo: Arc<dyn PolicySetRepository>) -> Self {
        Self { policy_set_repo }
    }

    pub async fn get(&self, req: GetPolicySetRequest) -> Result<PolicySet, ApplicationError> {
        self.policy_set_repo
            .get_active(&req.tenant_id)
            .await?
            .ok_or_else(|| ApplicationError::NotFound(format!("Policy set not found for tenant {}", req.tenant_id)))
    }

    pub async fn activate(
        &self,
        req: ActivatePolicySetRequest,
    ) -> Result<PolicySet, ApplicationError> {
        if req.activation_signature.is_empty() {
            return Err(ApplicationError::Validation(
                "Activation signature is required".to_string(),
            ));
        }
        self.policy_set_repo
            .activate(&req.tenant_id, req.version, &req.activated_by)
            .await
            .map_err(Into::into)
    }

    pub async fn list_history(
        &self,
        req: GetPolicySetHistoryRequest,
    ) -> Result<GetPolicySetHistoryResponse, ApplicationError> {
        let (policy_sets, pagination) = self
            .policy_set_repo
            .list_history(&req.tenant_id, req.pagination)
            .await?;
        Ok(GetPolicySetHistoryResponse {
            policy_sets,
            pagination,
        })
    }
}
