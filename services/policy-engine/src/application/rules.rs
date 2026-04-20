use crate::application::ApplicationError;
use crate::domain::rule::{Rule, RuleConfig, RuleType};
use crate::ports::{Pagination, PaginationResponse, RuleRepository};
use chrono::Utc;
use std::sync::Arc;

pub struct CreateRuleRequest {
    pub tenant_id: String,
    pub rule_type: RuleType,
    pub name: String,
    pub description: String,
    pub priority: i32,
    pub configuration: RuleConfig,
    pub created_by: String,
    pub channel_id: String,
    pub chaincode_id: String,
}

pub struct UpdateRuleRequest {
    pub rule_id: String,
    pub name: Option<String>,
    pub description: Option<String>,
    pub priority: Option<i32>,
    pub configuration: Option<RuleConfig>,
    pub active: Option<bool>,
    pub updated_by: String,
}

pub struct DeleteRuleRequest {
    pub rule_id: String,
}

pub struct GetRuleRequest {
    pub rule_id: String,
}

pub struct ListRulesRequest {
    pub tenant_id: String,
    pub filter_type: Option<RuleType>,
    pub filter_active_only: bool,
    pub pagination: Pagination,
}

pub struct ListRulesResponse {
    pub rules: Vec<Rule>,
    pub pagination: PaginationResponse,
}

#[derive(Clone)]
pub struct RulesHandler {
    rule_repo: Arc<dyn RuleRepository>,
}

impl RulesHandler {
    pub fn new(rule_repo: Arc<dyn RuleRepository>) -> Self {
        Self { rule_repo }
    }

    pub async fn create(&self, req: CreateRuleRequest) -> Result<Rule, ApplicationError> {
        if req.name.is_empty() {
            return Err(ApplicationError::Validation("Rule name is required".to_string()));
        }
        let rule = Rule {
            id: uuid::Uuid::new_v4().to_string(),
            tenant_id: req.tenant_id,
            rule_type: req.rule_type,
            name: req.name,
            description: req.description,
            priority: req.priority,
            active: true,
            configuration: req.configuration,
            created_at: Utc::now(),
            updated_at: Utc::now(),
            created_by: req.created_by.clone(),
            updated_by: req.created_by,
            channel_id: req.channel_id,
            chaincode_id: req.chaincode_id,
        };
        self.rule_repo.create(&rule).await.map_err(Into::into)
    }

    pub async fn update(&self, req: UpdateRuleRequest) -> Result<Rule, ApplicationError> {
        let mut rule = self
            .rule_repo
            .get_by_id(&req.rule_id)
            .await?
            .ok_or_else(|| ApplicationError::NotFound(format!("Rule {} not found", req.rule_id)))?;

        if let Some(name) = req.name {
            rule.name = name;
        }
        if let Some(description) = req.description {
            rule.description = description;
        }
        if let Some(priority) = req.priority {
            rule.priority = priority;
        }
        if let Some(configuration) = req.configuration {
            rule.configuration = configuration;
        }
        if let Some(active) = req.active {
            rule.active = active;
        }
        rule.updated_at = Utc::now();
        rule.updated_by = req.updated_by;

        self.rule_repo.update(&rule).await.map_err(Into::into)
    }

    pub async fn delete(&self, req: DeleteRuleRequest) -> Result<(), ApplicationError> {
        self.rule_repo.delete(&req.rule_id).await.map_err(Into::into)
    }

    pub async fn get(&self, req: GetRuleRequest) -> Result<Rule, ApplicationError> {
        self.rule_repo
            .get_by_id(&req.rule_id)
            .await?
            .ok_or_else(|| ApplicationError::NotFound(format!("Rule {} not found", req.rule_id)))
    }

    pub async fn list(&self, req: ListRulesRequest) -> Result<ListRulesResponse, ApplicationError> {
        let (rules, pagination) = self
            .rule_repo
            .list(
                &req.tenant_id,
                req.filter_type,
                req.filter_active_only,
                req.pagination,
            )
            .await?;
        Ok(ListRulesResponse { rules, pagination })
    }
}
