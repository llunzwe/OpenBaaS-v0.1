use crate::application::ApplicationError;
use crate::domain::decision::Decision;
use crate::ports::{DecisionFilter, DecisionRepository, Pagination, PaginationResponse};
use std::sync::Arc;

pub struct GetDecisionRequest {
    pub decision_id: String,
}

pub struct ListDecisionsRequest {
    pub tenant_id: String,
    pub filter: DecisionFilter,
    pub pagination: Pagination,
}

pub struct ListDecisionsResponse {
    pub decisions: Vec<Decision>,
    pub pagination: PaginationResponse,
}

#[derive(Clone)]
pub struct DecisionsHandler {
    decision_repo: Arc<dyn DecisionRepository>,
}

impl DecisionsHandler {
    pub fn new(decision_repo: Arc<dyn DecisionRepository>) -> Self {
        Self { decision_repo }
    }

    pub async fn get(&self, req: GetDecisionRequest) -> Result<Decision, ApplicationError> {
        self.decision_repo
            .get_by_id(&req.decision_id)
            .await?
            .ok_or_else(|| ApplicationError::NotFound(format!("Decision {} not found", req.decision_id)))
    }

    pub async fn list(&self, req: ListDecisionsRequest) -> Result<ListDecisionsResponse, ApplicationError> {
        let (decisions, pagination) = self
            .decision_repo
            .list(&req.tenant_id, req.filter, req.pagination)
            .await?;
        Ok(ListDecisionsResponse {
            decisions,
            pagination,
        })
    }
}
