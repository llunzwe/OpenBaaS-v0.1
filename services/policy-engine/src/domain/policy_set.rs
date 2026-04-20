use crate::domain::decision::{Decision, DecisionResult};
use crate::domain::exception::ExceptionGrant;
use crate::domain::rule::{EvaluationContext, Rule};
use chrono::Utc;

#[derive(Debug, Clone)]
pub struct PolicySet {
    pub id: String,
    pub tenant_id: String,
    pub version: i64,
    pub rule_ids: Vec<String>,
    pub activated_at: chrono::DateTime<Utc>,
    pub activated_by: String,
    pub policy_set_hash: String,
    pub channel_id: String,
    pub chaincode_id: String,
}

impl PolicySet {
    pub fn evaluate(
        &self,
        rules: &[Rule],
        ctx: &EvaluationContext,
        exceptions: &[ExceptionGrant],
    ) -> Decision {
        let start = std::time::Instant::now();

        let mut sorted_rules = rules.to_vec();
        sorted_rules.sort_by_key(|r| -r.priority);

        let mut final_result = DecisionResult::Allow;
        let mut violated_rule_id = None;
        let mut violation_code = None;
        let mut justification = None;

        for rule in &sorted_rules {
            if !rule.active {
                continue;
            }

            let has_exception = exceptions.iter().any(|ex| {
                ex.rule_id == rule.id && ex.is_active() && ex.tenant_id == ctx.tenant_id
            });

            match rule.evaluate(ctx) {
                Ok(outcome) => {
                    if outcome.result == DecisionResult::Deny && !has_exception {
                        final_result = DecisionResult::Deny;
                        violated_rule_id = outcome.violated_rule_id;
                        violation_code = outcome.violation_code;
                        justification = outcome.justification;
                        break;
                    }
                }
                Err(e) => {
                    tracing::warn!(error = %e, rule_id = %rule.id, "Rule evaluation failed");
                }
            }
        }

        let latency = start.elapsed().as_micros() as i64;
        let mut decision = Decision {
            id: uuid::Uuid::new_v4().to_string(),
            tenant_id: ctx.tenant_id.clone(),
            transaction_id: ctx.transaction_id.clone(),
            result: final_result,
            violated_rule_id,
            violation_code,
            justification,
            evaluated_at: Utc::now(),
            latency_micros: latency,
            cache_hit: false,
            policy_set_version: self.version.to_string(),
            decision_hash: String::new(),
            channel_id: ctx.channel_id.clone(),
            chaincode_id: ctx.chaincode_id.clone(),
            function: ctx.function.clone(),
            evaluated_by: "policy-engine".to_string(),
            evaluation_context_hash: String::new(),
        };
        decision.finalize_hash();
        decision
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::domain::rule::{
        Rule, RuleConfig, RuleType, EvaluationContext, EndorsementDetail,
    };
    use std::collections::HashMap;

    fn test_ctx() -> EvaluationContext {
        EvaluationContext {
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
            args: vec![],
            transient_map: HashMap::new(),
            endorsements: vec![],
            payload_size: 100,
            rate_limit_window_count: None,
            daily_cumulative_total: None,
            sanctions_matches: vec![],
            current_date: "2024-01-15".to_string(),
            current_time: "12:00:00".to_string(),
            current_day: "Monday".to_string(),
        }
    }

    fn make_rule(id: &str, config: RuleConfig, priority: i32) -> Rule {
        Rule {
            id: id.to_string(),
            tenant_id: "tenant-1".to_string(),
            rule_type: RuleType::Unspecified,
            name: "test-rule".to_string(),
            description: String::new(),
            priority,
            active: true,
            configuration: config,
            created_at: Utc::now(),
            updated_at: Utc::now(),
            created_by: "test".to_string(),
            updated_by: "test".to_string(),
            channel_id: String::new(),
            chaincode_id: String::new(),
        }
    }

    #[test]
    fn test_policy_set_allow_when_no_rules() {
        let policy_set = PolicySet {
            id: "ps-1".to_string(),
            tenant_id: "tenant-1".to_string(),
            version: 1,
            rule_ids: vec![],
            activated_at: Utc::now(),
            activated_by: "test".to_string(),
            policy_set_hash: String::new(),
            channel_id: "ch-1".to_string(),
            chaincode_id: "cc-1".to_string(),
        };
        let ctx = test_ctx();
        let decision = policy_set.evaluate(&[], &ctx, &[]);
        assert_eq!(decision.result, DecisionResult::Allow);
        assert!(!decision.decision_hash.is_empty());
    }

    #[test]
    fn test_first_deny_wins() {
        let policy_set = PolicySet {
            id: "ps-1".to_string(),
            tenant_id: "tenant-1".to_string(),
            version: 1,
            rule_ids: vec!["r1".to_string(), "r2".to_string()],
            activated_at: Utc::now(),
            activated_by: "test".to_string(),
            policy_set_hash: String::new(),
            channel_id: "ch-1".to_string(),
            chaincode_id: "cc-1".to_string(),
        };

        let rules = vec![
            make_rule(
                "r1",
                RuleConfig::Function {
                    allowed_functions: vec!["query".to_string()],
                    blocked_functions: vec![],
                    default_deny: true,
                    require_exact_match: true,
                },
                200,
            ),
            make_rule(
                "r2",
                RuleConfig::Geographic {
                    allowed_country_codes: vec![],
                    blocked_country_codes: vec!["US".to_string()],
                    default_deny: false,
                    check_origin_ip: false,
                    check_endorser_location: false,
                    allowed_regions: vec![],
                    max_radius_km: 0.0,
                },
                100,
            ),
        ];

        let ctx = test_ctx();
        let decision = policy_set.evaluate(&rules, &ctx, &[]);
        assert_eq!(decision.result, DecisionResult::Deny);
        assert_eq!(decision.violated_rule_id, Some("r1".to_string()));
    }

    #[test]
    fn test_exception_overrides_deny() {
        let policy_set = PolicySet {
            id: "ps-1".to_string(),
            tenant_id: "tenant-1".to_string(),
            version: 1,
            rule_ids: vec!["r1".to_string()],
            activated_at: Utc::now(),
            activated_by: "test".to_string(),
            policy_set_hash: String::new(),
            channel_id: "ch-1".to_string(),
            chaincode_id: "cc-1".to_string(),
        };

        let rules = vec![make_rule(
            "r1",
            RuleConfig::Function {
                allowed_functions: vec!["query".to_string()],
                blocked_functions: vec![],
                default_deny: true,
                require_exact_match: true,
            },
            100,
        )];

        let exceptions = vec![ExceptionGrant {
            id: "ex-1".to_string(),
            rule_id: "r1".to_string(),
            tenant_id: "tenant-1".to_string(),
            justification: "Emergency".to_string(),
            valid_from: Utc::now() - chrono::Duration::hours(1),
            valid_until: Utc::now() + chrono::Duration::hours(1),
            granted_by: "admin".to_string(),
            authorization_signature: vec![],
            active: true,
            transaction_id: String::new(),
            channel_id: String::new(),
        }];

        let ctx = test_ctx();
        let decision = policy_set.evaluate(&rules, &ctx, &exceptions);
        assert_eq!(decision.result, DecisionResult::Allow);
    }

    #[test]
    fn test_priority_ordering() {
        let policy_set = PolicySet {
            id: "ps-1".to_string(),
            tenant_id: "tenant-1".to_string(),
            version: 1,
            rule_ids: vec!["low".to_string(), "high".to_string()],
            activated_at: Utc::now(),
            activated_by: "test".to_string(),
            policy_set_hash: String::new(),
            channel_id: "ch-1".to_string(),
            chaincode_id: "cc-1".to_string(),
        };

        let rules = vec![
            make_rule(
                "low",
                RuleConfig::Geographic {
                    allowed_country_codes: vec![],
                    blocked_country_codes: vec!["US".to_string()],
                    default_deny: false,
                    check_origin_ip: false,
                    check_endorser_location: false,
                    allowed_regions: vec![],
                    max_radius_km: 0.0,
                },
                10,
            ),
            make_rule(
                "high",
                RuleConfig::Function {
                    allowed_functions: vec!["transfer".to_string()],
                    blocked_functions: vec![],
                    default_deny: true,
                    require_exact_match: true,
                },
                100,
            ),
        ];

        let ctx = test_ctx();
        let decision = policy_set.evaluate(&rules, &ctx, &[]);
        // Low priority rule deny still applies because high priority allow does not stop evaluation
        assert_eq!(decision.result, DecisionResult::Deny);
        assert_eq!(decision.violated_rule_id, Some("low".to_string()));
    }

    #[test]
    fn test_inactive_rules_skipped() {
        let policy_set = PolicySet {
            id: "ps-1".to_string(),
            tenant_id: "tenant-1".to_string(),
            version: 1,
            rule_ids: vec!["r1".to_string()],
            activated_at: Utc::now(),
            activated_by: "test".to_string(),
            policy_set_hash: String::new(),
            channel_id: "ch-1".to_string(),
            chaincode_id: "cc-1".to_string(),
        };

        let mut rule = make_rule(
            "r1",
            RuleConfig::Geographic {
                allowed_country_codes: vec![],
                blocked_country_codes: vec!["US".to_string()],
                default_deny: false,
                check_origin_ip: false,
                check_endorser_location: false,
                allowed_regions: vec![],
                max_radius_km: 0.0,
            },
            100,
        );
        rule.active = false;

        let ctx = test_ctx();
        let decision = policy_set.evaluate(&[rule], &ctx, &[]);
        assert_eq!(decision.result, DecisionResult::Allow);
    }
}
