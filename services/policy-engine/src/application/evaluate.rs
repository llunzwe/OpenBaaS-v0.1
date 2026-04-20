use crate::application::ApplicationError;
use crate::domain::decision::{Decision, DecisionResult};
use crate::domain::policy_set::PolicySet;
use crate::domain::rule::{
    EndorsementDetail, EvaluationContext, Rule, RuleConfig, SanctionsMatch,
};
use crate::ports::{
    DecisionRepository, ExceptionRepository, FreezeRepository, MetricsStore, RateLimitStore,
    RuleRepository, SanctionsRepository, ValueThresholdStore,
};
use chrono::Utc;
use std::collections::HashMap;
use std::sync::Arc;

pub struct EvaluateTransactionRequest {
    pub tenant_id: String,
    pub transaction_id: String,
    pub channel_id: String,
    pub chaincode_id: String,
    pub function: String,
    pub creator_msp_id: String,
    pub creator_ou: String,
    pub creator_department: String,
    pub creator_country_code: Option<String>,
    pub creator_attributes: HashMap<String, String>,
    pub args: Vec<Vec<u8>>,
    pub transient_map: HashMap<String, Vec<u8>>,
    pub endorsements: Vec<EndorsementDetail>,
    pub payload_size: usize,
}

pub struct EvaluateBatchRequest {
    pub tenant_id: String,
    pub transactions: Vec<EvaluateTransactionRequest>,
}

#[derive(Clone)]
pub struct EvaluateTransactionHandler {
    rule_repo: Arc<dyn RuleRepository>,
    decision_repo: Arc<dyn DecisionRepository>,
    exception_repo: Arc<dyn ExceptionRepository>,
    sanctions_repo: Arc<dyn SanctionsRepository>,
    freeze_repo: Arc<dyn FreezeRepository>,
    rate_limit_store: Arc<dyn RateLimitStore>,
    value_threshold_store: Arc<dyn ValueThresholdStore>,
    metrics_store: Option<Arc<dyn MetricsStore>>,
}

impl EvaluateTransactionHandler {
    pub fn new(
        rule_repo: Arc<dyn RuleRepository>,
        decision_repo: Arc<dyn DecisionRepository>,
        exception_repo: Arc<dyn ExceptionRepository>,
        sanctions_repo: Arc<dyn SanctionsRepository>,
        freeze_repo: Arc<dyn FreezeRepository>,
        rate_limit_store: Arc<dyn RateLimitStore>,
        value_threshold_store: Arc<dyn ValueThresholdStore>,
    ) -> Self {
        Self {
            rule_repo,
            decision_repo,
            exception_repo,
            sanctions_repo,
            freeze_repo,
            rate_limit_store,
            value_threshold_store,
            metrics_store: None,
        }
    }

    pub fn with_metrics_store(mut self, metrics_store: Arc<dyn MetricsStore>) -> Self {
        self.metrics_store = Some(metrics_store);
        self
    }

    pub async fn evaluate(&self, req: EvaluateTransactionRequest) -> Result<Decision, ApplicationError> {
        let start = std::time::Instant::now();

        // Check emergency freeze
        if self
            .freeze_repo
            .is_frozen("channel", &req.channel_id)
            .await?
            || self
                .freeze_repo
                .is_frozen("chaincode", &req.chaincode_id)
                .await?
            || self
                .freeze_repo
                .is_frozen("collection", &req.channel_id)
                .await?
        {
            let mut decision = Decision {
                id: uuid::Uuid::new_v4().to_string(),
                tenant_id: req.tenant_id.clone(),
                transaction_id: req.transaction_id.clone(),
                result: DecisionResult::Deny,
                violated_rule_id: None,
                violation_code: Some("EMERGENCY_FREEZE".to_string()),
                justification: Some("Operation blocked by emergency freeze".to_string()),
                evaluated_at: Utc::now(),
                latency_micros: start.elapsed().as_micros() as i64,
                cache_hit: false,
                policy_set_version: "0".to_string(),
                decision_hash: String::new(),
                channel_id: req.channel_id.clone(),
                chaincode_id: req.chaincode_id.clone(),
                function: req.function.clone(),
                evaluated_by: "policy-engine".to_string(),
                evaluation_context_hash: String::new(),
            };
            decision.finalize_hash();
            self.decision_repo.save(&decision).await?;
            return Ok(decision);
        }

        let rules = self
            .rule_repo
            .list(&req.tenant_id, None, true, crate::ports::Pagination::default())
            .await?
            .0;

        let exceptions = self
            .exception_repo
            .list(&req.tenant_id, None, true, crate::ports::Pagination::default())
            .await?
            .0;

        let ctx = self.build_context(&req, &rules).await?;

        let policy_set = PolicySet {
            id: uuid::Uuid::new_v4().to_string(),
            tenant_id: req.tenant_id.clone(),
            version: 1,
            rule_ids: rules.iter().map(|r| r.id.clone()).collect(),
            activated_at: Utc::now(),
            activated_by: "system".to_string(),
            policy_set_hash: String::new(),
            channel_id: req.channel_id.clone(),
            chaincode_id: req.chaincode_id.clone(),
        };

        let mut decision = policy_set.evaluate(&rules, &ctx, &exceptions);
        decision.latency_micros = start.elapsed().as_micros() as i64;
        decision.finalize_hash();

        self.decision_repo.save(&decision).await?;

        if let Some(ref metrics) = self.metrics_store {
            let _ = metrics
                .record_evaluation(
                    &decision.tenant_id,
                    decision.violated_rule_id.as_deref().unwrap_or(""),
                    "",
                    &format!("{:?}", decision.result).to_uppercase(),
                    decision.latency_micros,
                    decision.cache_hit,
                )
                .await;
        }

        Ok(decision)
    }

    pub async fn evaluate_batch(
        &self,
        req: EvaluateBatchRequest,
    ) -> Result<Vec<Decision>, ApplicationError> {
        let mut results = Vec::with_capacity(req.transactions.len());
        for tx in req.transactions {
            match self.evaluate(tx).await {
                Ok(decision) => results.push(decision),
                Err(e) => {
                    tracing::error!(error = %e, "Batch evaluation failed for transaction");
                    results.push(Decision {
                        id: uuid::Uuid::new_v4().to_string(),
                        tenant_id: req.tenant_id.clone(),
                        transaction_id: "unknown".to_string(),
                        result: DecisionResult::Escalate,
                        violated_rule_id: None,
                        violation_code: Some("BATCH_EVAL_ERROR".to_string()),
                        justification: Some(e.to_string()),
                        evaluated_at: Utc::now(),
                        latency_micros: 0,
                        cache_hit: false,
                        policy_set_version: "0".to_string(),
                        decision_hash: String::new(),
                        channel_id: String::new(),
                        chaincode_id: String::new(),
                        function: String::new(),
                        evaluated_by: "policy-engine".to_string(),
                        evaluation_context_hash: String::new(),
                    });
                }
            }
        }
        Ok(results)
    }

    async fn build_context(
        &self,
        req: &EvaluateTransactionRequest,
        rules: &[Rule],
    ) -> Result<EvaluationContext, ApplicationError> {
        let now = Utc::now();
        let date = now.format("%Y-%m-%d").to_string();
        let time = now.format("%H:%M:%S").to_string();
        let day = now.format("%A").to_string();

        let mut rate_limit_count = None;
        let mut daily_total = None;
        let mut sanctions_matches = Vec::new();

        for rule in rules {
            match &rule.configuration {
                RuleConfig::RateLimit {
                    window_seconds,
                    max_requests,
                    limit_scope,
                    ..
                } => {
                    let scope_key = build_scope_key(req, limit_scope);
                    let allowed = self
                        .rate_limit_store
                        .increment_and_check(&scope_key, &rule.id, *window_seconds, *max_requests)
                        .await?;
                    rate_limit_count = Some(if allowed { 0 } else { u64::MAX });
                }
                RuleConfig::ValueThreshold {
                    currency_code,
                    amount_field_path,
                    ..
                } => {
                    let amount = crate::domain::rule::extract_amount_from_args(&req.args, amount_field_path)?;
                    let total = self
                        .value_threshold_store
                        .get_daily_total(
                            &req.creator_msp_id,
                            &rule.id,
                            currency_code,
                            &date,
                        )
                        .await?;
                    daily_total = Some(total + amount);
                    self.value_threshold_store
                        .add_to_daily_total(
                            &req.creator_msp_id,
                            &rule.id,
                            currency_code,
                            &date,
                            amount,
                        )
                        .await?;
                }
                RuleConfig::Sanctions {
                    lists_to_check,
                    match_confidence_threshold,
                    identifier_fields,
                    ..
                } => {
                    for field in identifier_fields {
                        let identifier = req.creator_attributes.get(field).cloned().unwrap_or_default();
                        if identifier.is_empty() {
                            continue;
                        }
                        let matches = self
                            .sanctions_repo
                            .search(&identifier, None, *match_confidence_threshold)
                            .await?;
                        for m in matches {
                            if lists_to_check.contains(&m.list_source) {
                                sanctions_matches.push(SanctionsMatch {
                                    identifier: m.identifier,
                                    confidence: *match_confidence_threshold,
                                    list_source: m.list_source,
                                });
                            }
                        }
                    }
                }
                _ => {}
            }
        }

        Ok(EvaluationContext {
            tenant_id: req.tenant_id.clone(),
            transaction_id: req.transaction_id.clone(),
            channel_id: req.channel_id.clone(),
            chaincode_id: req.chaincode_id.clone(),
            function: req.function.clone(),
            creator_msp_id: req.creator_msp_id.clone(),
            creator_ou: req.creator_ou.clone(),
            creator_department: req.creator_department.clone(),
            creator_country_code: req.creator_country_code.clone(),
            creator_attributes: req.creator_attributes.clone(),
            args: req.args.clone(),
            transient_map: req.transient_map.clone(),
            endorsements: req.endorsements.clone(),
            payload_size: req.payload_size,
            rate_limit_window_count: rate_limit_count,
            daily_cumulative_total: daily_total,
            sanctions_matches,
            current_date: date,
            current_time: time,
            current_day: day,
        })
    }
}

fn build_scope_key(req: &EvaluateTransactionRequest, scope: &crate::domain::rule::RateLimitScope) -> String {
    match scope {
        crate::domain::rule::RateLimitScope::Global => "global".to_string(),
        crate::domain::rule::RateLimitScope::Tenant => req.tenant_id.clone(),
        crate::domain::rule::RateLimitScope::Identity => req.creator_msp_id.clone(),
        crate::domain::rule::RateLimitScope::Channel => req.channel_id.clone(),
        crate::domain::rule::RateLimitScope::Chaincode => req.chaincode_id.clone(),
        crate::domain::rule::RateLimitScope::Function => format!("{}:{}", req.chaincode_id, req.function),
        crate::domain::rule::RateLimitScope::Unspecified => req.tenant_id.clone(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::adapters::in_memory::{
        InMemoryDecisionRepository, InMemoryExceptionRepository, InMemoryFreezeRepository,
        InMemoryRateLimitStore, InMemoryRuleRepository, InMemorySanctionsRepository,
        InMemoryValueThresholdStore,
    };
    use crate::application::freeze::FreezeHandler;
    use crate::application::rules::{CreateRuleRequest, RulesHandler};
    use crate::domain::rule::{RuleConfig, RuleType};

    fn eval_req() -> EvaluateTransactionRequest {
        EvaluateTransactionRequest {
            tenant_id: "tenant-1".to_string(),
            transaction_id: "tx-1".to_string(),
            channel_id: "ch-1".to_string(),
            chaincode_id: "cc-1".to_string(),
            function: "transfer".to_string(),
            creator_msp_id: "msp-1".to_string(),
            creator_ou: "ou-1".to_string(),
            creator_department: "dept-1".to_string(),
            creator_country_code: Some("US".to_string()),
            creator_attributes: HashMap::new(),
            args: vec![b"500".to_vec()],
            transient_map: HashMap::new(),
            endorsements: vec![],
            payload_size: 100,
        }
    }

    async fn setup_handler() -> EvaluateTransactionHandler {
        let rule_repo = Arc::new(InMemoryRuleRepository::default());
        let decision_repo = Arc::new(InMemoryDecisionRepository::default());
        let exception_repo = Arc::new(InMemoryExceptionRepository::default());
        let sanctions_repo = Arc::new(InMemorySanctionsRepository::default());
        let freeze_repo = Arc::new(InMemoryFreezeRepository::default());
        let rate_limit_store = Arc::new(InMemoryRateLimitStore::default());
        let value_threshold_store = Arc::new(InMemoryValueThresholdStore::default());

        // Seed a rule
        let rules_handler = RulesHandler::new(rule_repo.clone());
        rules_handler
            .create(CreateRuleRequest {
                tenant_id: "tenant-1".to_string(),
                rule_type: RuleType::ValueThreshold,
                name: "MaxTransfer".to_string(),
                description: String::new(),
                priority: 100,
                configuration: RuleConfig::ValueThreshold {
                    currency_code: "USD".to_string(),
                    max_amount: 1000,
                    daily_cumulative_limit: 5000,
                    block_on_exceed: true,
                    alert_on_exceed: false,
                    amount_field_path: ".".to_string(),
                },
                created_by: "test".to_string(),
                channel_id: String::new(),
                chaincode_id: String::new(),
            })
            .await
            .unwrap();

        EvaluateTransactionHandler::new(
            rule_repo,
            decision_repo,
            exception_repo,
            sanctions_repo,
            freeze_repo,
            rate_limit_store,
            value_threshold_store,
        )
    }

    #[tokio::test]
    async fn test_evaluate_allow() {
        let handler = setup_handler().await;
        let mut req = eval_req();
        req.args = vec![b"500".to_vec()];
        let decision = handler.evaluate(req).await.unwrap();
        assert_eq!(decision.result, DecisionResult::Allow);
    }

    #[tokio::test]
    async fn test_evaluate_deny() {
        let handler = setup_handler().await;
        let mut req = eval_req();
        req.args = vec![b"5000".to_vec()];
        let decision = handler.evaluate(req).await.unwrap();
        assert_eq!(decision.result, DecisionResult::Deny);
        assert_eq!(decision.violation_code, Some("VALUE_THRESHOLD_EXCEEDED".to_string()));
    }

    #[tokio::test]
    async fn test_emergency_freeze_blocks() {
        let handler = setup_handler().await;
        let req = eval_req();

        // Create a freeze
        let freeze_handler = FreezeHandler::new(handler.freeze_repo.clone());
        freeze_handler
            .emergency_freeze(crate::application::freeze::EmergencyFreezeRequest {
                scope: "channel".to_string(),
                scope_id: req.channel_id.clone(),
                reason: "Incident".to_string(),
                authorized_by: "admin".to_string(),
                expires_at: Utc::now() + chrono::Duration::hours(1),
                authorization_signature: vec![],
            })
            .await
            .unwrap();

        let decision = handler.evaluate(req).await.unwrap();
        assert_eq!(decision.result, DecisionResult::Deny);
        assert_eq!(decision.violation_code, Some("EMERGENCY_FREEZE".to_string()));
    }

    #[tokio::test]
    async fn test_batch_evaluation() {
        let handler = setup_handler().await;
        let req = EvaluateBatchRequest {
            tenant_id: "tenant-1".to_string(),
            transactions: vec![
                {
                    let mut r = eval_req();
                    r.args = vec![b"100".to_vec()];
                    r
                },
                {
                    let mut r = eval_req();
                    r.args = vec![b"2000".to_vec()];
                    r
                },
            ],
        };

        let decisions = handler.evaluate_batch(req).await.unwrap();
        assert_eq!(decisions.len(), 2);
        assert_eq!(decisions[0].result, DecisionResult::Allow);
        assert_eq!(decisions[1].result, DecisionResult::Deny);
    }
}
