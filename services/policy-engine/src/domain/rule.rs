use crate::domain::decision::DecisionResult;
use crate::domain::DomainError;
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Rule {
    pub id: String,
    pub tenant_id: String,
    pub rule_type: RuleType,
    pub name: String,
    pub description: String,
    pub priority: i32,
    pub active: bool,
    pub configuration: RuleConfig,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
    pub created_by: String,
    pub updated_by: String,
    pub channel_id: String,
    pub chaincode_id: String,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "SCREAMING_SNAKE_CASE")]
pub enum RuleType {
    Unspecified = 0,
    RateLimit = 1,
    ValueThreshold = 2,
    Geographic = 3,
    Temporal = 4,
    Sanctions = 5,
    PayloadSize = 6,
    Counterparty = 7,
    Function = 8,
    ReadSetPattern = 9,
    WriteSetSize = 10,
    EndorsementPolicy = 11,
    CollectionAccess = 12,
    PrivateDataContent = 13,
}

impl RuleType {
    pub fn from_i32(value: i32) -> Option<Self> {
        match value {
            0 => Some(Self::Unspecified),
            1 => Some(Self::RateLimit),
            2 => Some(Self::ValueThreshold),
            3 => Some(Self::Geographic),
            4 => Some(Self::Temporal),
            5 => Some(Self::Sanctions),
            6 => Some(Self::PayloadSize),
            7 => Some(Self::Counterparty),
            8 => Some(Self::Function),
            9 => Some(Self::ReadSetPattern),
            10 => Some(Self::WriteSetSize),
            11 => Some(Self::EndorsementPolicy),
            12 => Some(Self::CollectionAccess),
            13 => Some(Self::PrivateDataContent),
            _ => None,
        }
    }

    pub fn as_i32(&self) -> i32 {
        match self {
            Self::Unspecified => 0,
            Self::RateLimit => 1,
            Self::ValueThreshold => 2,
            Self::Geographic => 3,
            Self::Temporal => 4,
            Self::Sanctions => 5,
            Self::PayloadSize => 6,
            Self::Counterparty => 7,
            Self::Function => 8,
            Self::ReadSetPattern => 9,
            Self::WriteSetSize => 10,
            Self::EndorsementPolicy => 11,
            Self::CollectionAccess => 12,
            Self::PrivateDataContent => 13,
        }
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(tag = "type", content = "config", rename_all = "snake_case")]
pub enum RuleConfig {
    RateLimit {
        max_requests: u64,
        window_seconds: u64,
        scope: String,
        burst_size: u64,
        limit_scope: RateLimitScope,
    },
    ValueThreshold {
        currency_code: String,
        max_amount: u64,
        daily_cumulative_limit: u64,
        block_on_exceed: bool,
        alert_on_exceed: bool,
        amount_field_path: String,
    },
    Geographic {
        allowed_country_codes: Vec<String>,
        blocked_country_codes: Vec<String>,
        default_deny: bool,
        check_origin_ip: bool,
        check_endorser_location: bool,
        allowed_regions: Vec<String>,
        max_radius_km: f64,
    },
    Temporal {
        allowed_days: Vec<String>,
        start_time: String,
        end_time: String,
        timezone: String,
        allow_holidays: bool,
        blocked_dates: Vec<String>,
    },
    Sanctions {
        lists_to_check: Vec<String>,
        block_on_match: bool,
        alert_only: bool,
        match_confidence_threshold: u32,
        check_aliases: bool,
        fuzzy_matching: bool,
        identifier_fields: Vec<String>,
    },
    PayloadSize {
        max_bytes: u64,
        max_transient_bytes: u64,
    },
    Counterparty {
        allowed_msp_ids: Vec<String>,
        same_tenant_only: bool,
        blocked_msp_ids: Vec<String>,
        require_mutual_membership: bool,
    },
    Function {
        allowed_functions: Vec<String>,
        blocked_functions: Vec<String>,
        default_deny: bool,
        require_exact_match: bool,
    },
    ReadSetPattern {
        denied_key_patterns: Vec<String>,
        allowed_key_patterns: Vec<String>,
        default_deny: bool,
        namespace_restrictions: HashMap<String, String>,
        check_private_data_reads: bool,
    },
    WriteSetSize {
        max_keys: u64,
        max_total_value_bytes: u64,
        max_delete_count: u64,
        max_namespace_count: u64,
    },
    EndorsementPolicy {
        min_endorser_count: u32,
        required_msp_ids: Vec<String>,
        forbidden_msp_ids: Vec<String>,
        require_majority: bool,
        require_diverse_organizations: bool,
        min_unique_organizations: u32,
    },
    CollectionAccess {
        namespace_collections: HashMap<String, CollectionAccessRule>,
    },
    PrivateDataContent {
        allowed_fields: Vec<String>,
        denied_fields: Vec<String>,
        require_field_encryption: bool,
        max_field_size_bytes: u64,
    },
}

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
pub enum RateLimitScope {
    Unspecified = 0,
    Global = 1,
    Tenant = 2,
    Identity = 3,
    Channel = 4,
    Chaincode = 5,
    Function = 6,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct CollectionAccessRule {
    pub allowed_collections: Vec<String>,
    pub denied_collections: Vec<String>,
    pub default_deny: bool,
}

#[derive(Debug, Clone)]
pub struct EvaluationContext {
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
    pub rate_limit_window_count: Option<u64>,
    pub daily_cumulative_total: Option<u64>,
    pub sanctions_matches: Vec<SanctionsMatch>,
    pub current_date: String,
    pub current_time: String,
    pub current_day: String,
}

#[derive(Debug, Clone)]
pub struct EndorsementDetail {
    pub msp_id: String,
    pub valid: bool,
}

#[derive(Debug, Clone)]
pub struct SanctionsMatch {
    pub identifier: String,
    pub confidence: u32,
    pub list_source: String,
}

#[derive(Debug, Clone)]
pub struct EvaluationOutcome {
    pub result: DecisionResult,
    pub violated_rule_id: Option<String>,
    pub violation_code: Option<String>,
    pub justification: Option<String>,
}

impl EvaluationOutcome {
    pub fn allow() -> Self {
        Self {
            result: DecisionResult::Allow,
            violated_rule_id: None,
            violation_code: None,
            justification: None,
        }
    }

    pub fn deny(rule_id: &str, code: &str, reason: &str) -> Self {
        Self {
            result: DecisionResult::Deny,
            violated_rule_id: Some(rule_id.to_string()),
            violation_code: Some(code.to_string()),
            justification: Some(reason.to_string()),
        }
    }
}

impl Rule {
    pub fn evaluate(&self, ctx: &EvaluationContext) -> Result<EvaluationOutcome, DomainError> {
        if !self.active {
            return Ok(EvaluationOutcome::allow());
        }

        match &self.configuration {
            RuleConfig::RateLimit {
                max_requests,
                burst_size,
                ..
            } => {
                let count = ctx.rate_limit_window_count.unwrap_or(0);
                let limit = max_requests + burst_size;
                if count >= limit {
                    Ok(EvaluationOutcome::deny(
                        &self.id,
                        "RATE_LIMIT_EXCEEDED",
                        &format!("Request count {} exceeds limit {}", count, limit),
                    ))
                } else {
                    Ok(EvaluationOutcome::allow())
                }
            }
            RuleConfig::ValueThreshold {
                max_amount,
                daily_cumulative_limit,
                block_on_exceed,
                amount_field_path,
                ..
            } => {
                let amount = extract_amount(ctx, amount_field_path)?;
                if amount > *max_amount {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "VALUE_THRESHOLD_EXCEEDED",
                        &format!("Amount {} exceeds maximum {}", amount, max_amount),
                    ));
                }
                let daily = ctx.daily_cumulative_total.unwrap_or(0);
                if daily + amount > *daily_cumulative_limit && *block_on_exceed {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "DAILY_CUMULATIVE_EXCEEDED",
                        &format!(
                            "Daily cumulative {} + {} exceeds limit {}",
                            daily, amount, daily_cumulative_limit
                        ),
                    ));
                }
                Ok(EvaluationOutcome::allow())
            }
            RuleConfig::Geographic {
                allowed_country_codes,
                blocked_country_codes,
                default_deny,
                ..
            } => {
                let country = ctx
                    .creator_country_code
                    .as_deref()
                    .unwrap_or("")
                    .to_uppercase();
                if blocked_country_codes
                    .iter()
                    .any(|c| c.to_uppercase() == country)
                {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "GEO_BLOCKED",
                        &format!("Country {} is blocked", country),
                    ));
                }
                if !allowed_country_codes.is_empty()
                    && !allowed_country_codes
                        .iter()
                        .any(|c| c.to_uppercase() == country)
                {
                    if *default_deny {
                        return Ok(EvaluationOutcome::deny(
                            &self.id,
                            "GEO_NOT_ALLOWED",
                            &format!("Country {} is not in allowed list", country),
                        ));
                    }
                }
                Ok(EvaluationOutcome::allow())
            }
            RuleConfig::Function {
                allowed_functions,
                blocked_functions,
                default_deny,
                require_exact_match,
            } => {
                let func = &ctx.function;
                let is_blocked = if *require_exact_match {
                    blocked_functions.iter().any(|f| f == func)
                } else {
                    blocked_functions.iter().any(|f| func.contains(f))
                };
                if is_blocked {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "FUNC_BLOCKED",
                        &format!("Function {} is blocked", func),
                    ));
                }
                if !allowed_functions.is_empty() {
                    let is_allowed = if *require_exact_match {
                        allowed_functions.iter().any(|f| f == func)
                    } else {
                        allowed_functions.iter().any(|f| func.contains(f))
                    };
                    if !is_allowed && *default_deny {
                        return Ok(EvaluationOutcome::deny(
                            &self.id,
                            "FUNC_NOT_ALLOWED",
                            &format!("Function {} is not in allowed list", func),
                        ));
                    }
                }
                Ok(EvaluationOutcome::allow())
            }
            RuleConfig::Sanctions {
                lists_to_check,
                block_on_match,
                match_confidence_threshold,
                ..
            } => {
                let matched: Vec<_> = ctx
                    .sanctions_matches
                    .iter()
                    .filter(|m| {
                        lists_to_check.contains(&m.list_source)
                            && m.confidence >= *match_confidence_threshold
                    })
                    .collect();
                if !matched.is_empty() && *block_on_match {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "SANCTIONS_MATCH",
                        &format!(
                            "Identifier matched sanctions list: {}",
                            matched.iter().map(|m| m.identifier.clone()).collect::<Vec<_>>().join(", ")
                        ),
                    ));
                }
                Ok(EvaluationOutcome::allow())
            }
            RuleConfig::PayloadSize {
                max_bytes,
                max_transient_bytes,
            } => {
                if ctx.payload_size as u64 > *max_bytes {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "PAYLOAD_TOO_LARGE",
                        &format!("Payload size {} exceeds {}", ctx.payload_size, max_bytes),
                    ));
                }
                let transient_size: usize = ctx.transient_map.values().map(|v| v.len()).sum();
                if transient_size as u64 > *max_transient_bytes {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "TRANSIENT_TOO_LARGE",
                        &format!(
                            "Transient data size {} exceeds {}",
                            transient_size, max_transient_bytes
                        ),
                    ));
                }
                Ok(EvaluationOutcome::allow())
            }
            RuleConfig::Counterparty {
                allowed_msp_ids,
                blocked_msp_ids,
                same_tenant_only,
                ..
            } => {
                if blocked_msp_ids.contains(&ctx.creator_msp_id) {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "COUNTERPARTY_BLOCKED",
                        &format!("MSP {} is blocked", ctx.creator_msp_id),
                    ));
                }
                if !allowed_msp_ids.is_empty() && !allowed_msp_ids.contains(&ctx.creator_msp_id) {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "COUNTERPARTY_NOT_ALLOWED",
                        &format!("MSP {} is not in allowed list", ctx.creator_msp_id),
                    ));
                }
                if *same_tenant_only && ctx.tenant_id != ctx.creator_msp_id {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "COUNTERPARTY_TENANT_MISMATCH",
                        "Creator MSP does not match tenant",
                    ));
                }
                Ok(EvaluationOutcome::allow())
            }
            RuleConfig::Temporal {
                allowed_days,
                start_time,
                end_time,
                blocked_dates,
                ..
            } => {
                if !allowed_days.is_empty() && !allowed_days.contains(&ctx.current_day) {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "TEMPORAL_DAY_DENIED",
                        &format!("Day {} is not allowed", ctx.current_day),
                    ));
                }
                if blocked_dates.contains(&ctx.current_date) {
                    return Ok(EvaluationOutcome::deny(
                        &self.id,
                        "TEMPORAL_DATE_BLOCKED",
                        &format!("Date {} is blocked", ctx.current_date),
                    ));
                }
                if !start_time.is_empty() && !end_time.is_empty() {
                    if ctx.current_time < *start_time || ctx.current_time > *end_time {
                        return Ok(EvaluationOutcome::deny(
                            &self.id,
                            "TEMPORAL_TIME_DENIED",
                            &format!(
                                "Time {} is outside allowed window {}-{}",
                                ctx.current_time, start_time, end_time
                            ),
                        ));
                    }
                }
                Ok(EvaluationOutcome::allow())
            }
            _ => Ok(EvaluationOutcome::allow()),
        }
    }
}

pub fn extract_amount(ctx: &EvaluationContext, path: &str) -> Result<u64, DomainError> {
    if path.is_empty() || path == "." {
        // Try first arg as UTF-8 number
        if let Some(first) = ctx.args.first() {
            if let Ok(s) = std::str::from_utf8(first) {
                if let Ok(n) = s.parse::<u64>() {
                    return Ok(n);
                }
            }
        }
        return Ok(0);
    }

    // Simple path extraction: look in transient_map for the path key
    if let Some(bytes) = ctx.transient_map.get(path) {
        if let Ok(s) = std::str::from_utf8(bytes) {
            if let Ok(n) = s.parse::<u64>() {
                return Ok(n);
            }
        }
    }

    extract_amount_from_args(&ctx.args, path)
}

pub fn extract_amount_from_args(args: &[Vec<u8>], path: &str) -> Result<u64, DomainError> {
    if path.is_empty() || path == "." {
        if let Some(first) = args.first() {
            if let Ok(s) = std::str::from_utf8(first) {
                if let Ok(n) = s.parse::<u64>() {
                    return Ok(n);
                }
            }
        }
        return Ok(0);
    }

    // Try JSON path extraction from first arg
    if let Some(first) = args.first() {
        if let Ok(json_str) = std::str::from_utf8(first) {
            if let Ok(val) = serde_json::from_str::<serde_json::Value>(json_str) {
                let parts: Vec<&str> = path.split('.').collect();
                let mut current: &serde_json::Value = &val;
                for part in &parts {
                    if let Some(next) = current.get(part) {
                        current = next;
                    } else {
                        return Ok(0);
                    }
                }
                if let Some(n) = current.as_u64() {
                    return Ok(n);
                }
                if let Some(f) = current.as_f64() {
                    return Ok(f as u64);
                }
                if let Some(s) = current.as_str() {
                    if let Ok(n) = s.parse::<u64>() {
                        return Ok(n);
                    }
                }
            }
        }
    }

    Ok(0)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn test_context() -> EvaluationContext {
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
    fn test_rate_limit_allow() {
        let rule = make_rule(
            "rl-1",
            RuleConfig::RateLimit {
                max_requests: 10,
                window_seconds: 60,
                scope: "global".to_string(),
                burst_size: 2,
                limit_scope: RateLimitScope::Global,
            },
            100,
        );
        let mut ctx = test_context();
        ctx.rate_limit_window_count = Some(5);
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Allow);
    }

    #[test]
    fn test_rate_limit_deny() {
        let rule = make_rule(
            "rl-1",
            RuleConfig::RateLimit {
                max_requests: 5,
                window_seconds: 60,
                scope: "global".to_string(),
                burst_size: 0,
                limit_scope: RateLimitScope::Global,
            },
            100,
        );
        let mut ctx = test_context();
        ctx.rate_limit_window_count = Some(5);
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Deny);
        assert_eq!(outcome.violation_code, Some("RATE_LIMIT_EXCEEDED".to_string()));
    }

    #[test]
    fn test_value_threshold_allow() {
        let rule = make_rule(
            "vt-1",
            RuleConfig::ValueThreshold {
                currency_code: "USD".to_string(),
                max_amount: 1000,
                daily_cumulative_limit: 5000,
                block_on_exceed: true,
                alert_on_exceed: false,
                amount_field_path: ".".to_string(),
            },
            100,
        );
        let mut ctx = test_context();
        ctx.args = vec![b"500".to_vec()];
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Allow);
    }

    #[test]
    fn test_value_threshold_deny() {
        let rule = make_rule(
            "vt-1",
            RuleConfig::ValueThreshold {
                currency_code: "USD".to_string(),
                max_amount: 100,
                daily_cumulative_limit: 1000,
                block_on_exceed: true,
                alert_on_exceed: false,
                amount_field_path: ".".to_string(),
            },
            100,
        );
        let mut ctx = test_context();
        ctx.args = vec![b"500".to_vec()];
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Deny);
        assert_eq!(outcome.violation_code, Some("VALUE_THRESHOLD_EXCEEDED".to_string()));
    }

    #[test]
    fn test_geographic_allow() {
        let rule = make_rule(
            "geo-1",
            RuleConfig::Geographic {
                allowed_country_codes: vec!["US".to_string(), "CA".to_string()],
                blocked_country_codes: vec![],
                default_deny: false,
                check_origin_ip: false,
                check_endorser_location: false,
                allowed_regions: vec![],
                max_radius_km: 0.0,
            },
            100,
        );
        let ctx = test_context();
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Allow);
    }

    #[test]
    fn test_geographic_blocked() {
        let rule = make_rule(
            "geo-1",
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
        let ctx = test_context();
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Deny);
        assert_eq!(outcome.violation_code, Some("GEO_BLOCKED".to_string()));
    }

    #[test]
    fn test_function_whitelist_allow() {
        let rule = make_rule(
            "func-1",
            RuleConfig::Function {
                allowed_functions: vec!["transfer".to_string(), "query".to_string()],
                blocked_functions: vec![],
                default_deny: true,
                require_exact_match: true,
            },
            100,
        );
        let ctx = test_context();
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Allow);
    }

    #[test]
    fn test_function_whitelist_deny() {
        let rule = make_rule(
            "func-1",
            RuleConfig::Function {
                allowed_functions: vec!["query".to_string()],
                blocked_functions: vec![],
                default_deny: true,
                require_exact_match: true,
            },
            100,
        );
        let ctx = test_context();
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Deny);
        assert_eq!(outcome.violation_code, Some("FUNC_NOT_ALLOWED".to_string()));
    }

    #[test]
    fn test_sanctions_match() {
        let rule = make_rule(
            "san-1",
            RuleConfig::Sanctions {
                lists_to_check: vec!["OFAC".to_string()],
                block_on_match: true,
                alert_only: false,
                match_confidence_threshold: 80,
                check_aliases: false,
                fuzzy_matching: false,
                identifier_fields: vec!["name".to_string()],
            },
            100,
        );
        let mut ctx = test_context();
        ctx.sanctions_matches = vec![SanctionsMatch {
            identifier: "BadActor".to_string(),
            confidence: 95,
            list_source: "OFAC".to_string(),
        }];
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Deny);
        assert_eq!(outcome.violation_code, Some("SANCTIONS_MATCH".to_string()));
    }

    #[test]
    fn test_extract_amount_json() {
        let args = vec![br#"{"amount": 12345}"#.to_vec()];
        let amount = extract_amount_from_args(&args, "amount").unwrap();
        assert_eq!(amount, 12345);
    }

    #[test]
    fn test_inactive_rule_allows() {
        let mut rule = make_rule(
            "inactive",
            RuleConfig::Function {
                allowed_functions: vec![],
                blocked_functions: vec!["transfer".to_string()],
                default_deny: false,
                require_exact_match: true,
            },
            100,
        );
        rule.active = false;
        let ctx = test_context();
        let outcome = rule.evaluate(&ctx).unwrap();
        assert_eq!(outcome.result, DecisionResult::Allow);
    }
}
