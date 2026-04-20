use crate::application::{
    decisions::{DecisionsHandler, GetDecisionRequest, ListDecisionsRequest},
    evaluate::{EvaluateBatchRequest, EvaluateTransactionHandler, EvaluateTransactionRequest},
    exceptions::{
        ExceptionsHandler, GrantExceptionRequest, ListExceptionsRequest, RevokeExceptionRequest,
    },
    freeze::{EmergencyFreezeRequest, FreezeHandler, LiftFreezeRequest},
    metrics::{GetMetricsRequest, MetricsHandler},
    policy_sets::{
        ActivatePolicySetRequest, GetPolicySetHistoryRequest, GetPolicySetRequest,
        PolicySetHandler,
    },
    rules::{
        CreateRuleRequest, DeleteRuleRequest, GetRuleRequest, ListRulesRequest, RulesHandler,
        UpdateRuleRequest,
    },
    sanctions::{ImportSanctionsListRequest, SanctionsHandler, SearchSanctionsListRequest},
    ApplicationError,
};
use crate::domain::decision::DecisionResult as DomainDecisionResult;
use crate::domain::rule::{
    CollectionAccessRule as DomainCollectionAccessRule, EndorsementDetail as DomainEndorsementDetail,
    RateLimitScope as DomainRateLimitScope, RuleConfig as DomainRuleConfig,
    RuleType as DomainRuleType,
};
use chrono::Utc;
use prost::bytes::Bytes;
use std::collections::HashMap;
use tonic::{Request, Response, Status};

pub struct PolicyEngineGrpcService {
    evaluate_handler: EvaluateTransactionHandler,
    rules_handler: RulesHandler,
    exceptions_handler: ExceptionsHandler,
    freeze_handler: FreezeHandler,
    policy_set_handler: PolicySetHandler,
    decisions_handler: DecisionsHandler,
    sanctions_handler: SanctionsHandler,
    metrics_handler: MetricsHandler,
}

impl PolicyEngineGrpcService {
    pub fn new(
        evaluate_handler: EvaluateTransactionHandler,
        rules_handler: RulesHandler,
        exceptions_handler: ExceptionsHandler,
        freeze_handler: FreezeHandler,
        policy_set_handler: PolicySetHandler,
        decisions_handler: DecisionsHandler,
        sanctions_handler: SanctionsHandler,
        metrics_handler: MetricsHandler,
    ) -> Self {
        Self {
            evaluate_handler,
            rules_handler,
            exceptions_handler,
            freeze_handler,
            policy_set_handler,
            decisions_handler,
            sanctions_handler,
            metrics_handler,
        }
    }
}

fn map_app_error(err: ApplicationError) -> Status {
    let (code, message) = match err {
        ApplicationError::NotFound(msg) => (tonic::Code::NotFound, msg),
        ApplicationError::Validation(msg) => (tonic::Code::InvalidArgument, msg),
        ApplicationError::Unauthorized(msg) => (tonic::Code::PermissionDenied, msg),
        ApplicationError::Domain(domain_err) => (tonic::Code::Internal, domain_err.to_string()),
        ApplicationError::Internal(msg) => (tonic::Code::Internal, msg),
    };
    Status::new(code, message)
}

fn datetime_to_proto(dt: chrono::DateTime<Utc>) -> ::prost_types::Timestamp {
    ::prost_types::Timestamp {
        seconds: dt.timestamp(),
        nanos: dt.timestamp_subsec_nanos() as i32,
    }
}

fn proto_to_datetime(ts: &::prost_types::Timestamp) -> chrono::DateTime<Utc> {
    chrono::DateTime::from_timestamp(ts.seconds, ts.nanos as u32).unwrap_or_else(Utc::now)
}

fn domain_rule_type_to_proto(rt: &DomainRuleType) -> i32 {
    rt.as_i32()
}

fn proto_rule_type_to_domain(rt: i32) -> Option<DomainRuleType> {
    DomainRuleType::from_i32(rt)
}

fn domain_decision_result_to_proto(dr: &DomainDecisionResult) -> i32 {
    match dr {
        DomainDecisionResult::Allow => 1,
        DomainDecisionResult::Deny => 2,
        DomainDecisionResult::Escalate => 3,
    }
}

fn domain_rule_config_to_proto(config: &DomainRuleConfig) -> sovereign_gen::control::policy::v1::RuleConfiguration {
    use sovereign_gen::control::policy::v1::rule_configuration::Config;
    use sovereign_gen::control::policy::v1::*;

    let config = match config {
        DomainRuleConfig::RateLimit {
            max_requests,
            window_seconds,
            scope,
            burst_size,
            limit_scope,
        } => Config::RateLimit(RateLimitConfig {
            max_requests: *max_requests,
            window_seconds: *window_seconds,
            scope: scope.clone(),
            burst_size: *burst_size,
            limit_scope: limit_scope.clone() as i32,
        }),
        DomainRuleConfig::ValueThreshold {
            currency_code,
            max_amount,
            daily_cumulative_limit,
            block_on_exceed,
            alert_on_exceed,
            amount_field_path,
        } => Config::ValueThreshold(ValueThresholdConfig {
            currency_code: currency_code.clone(),
            max_amount: *max_amount,
            daily_cumulative_limit: *daily_cumulative_limit,
            block_on_exceed: *block_on_exceed,
            alert_on_exceed: *alert_on_exceed,
            amount_field_path: amount_field_path.clone(),
        }),
        DomainRuleConfig::Geographic {
            allowed_country_codes,
            blocked_country_codes,
            default_deny,
            check_origin_ip,
            check_endorser_location,
            allowed_regions,
            max_radius_km,
        } => Config::Geographic(GeographicConfig {
            allowed_country_codes: allowed_country_codes.clone(),
            blocked_country_codes: blocked_country_codes.clone(),
            default_deny: *default_deny,
            check_origin_ip: *check_origin_ip,
            check_endorser_location: *check_endorser_location,
            allowed_regions: allowed_regions.clone(),
            max_radius_km: *max_radius_km,
        }),
        DomainRuleConfig::Temporal {
            allowed_days,
            start_time,
            end_time,
            timezone,
            allow_holidays,
            blocked_dates,
        } => Config::Temporal(TemporalConfig {
            allowed_days: allowed_days.clone(),
            start_time: start_time.clone(),
            end_time: end_time.clone(),
            timezone: timezone.clone(),
            allow_holidays: *allow_holidays,
            blocked_dates: blocked_dates.clone(),
        }),
        DomainRuleConfig::Sanctions {
            lists_to_check,
            block_on_match,
            alert_only,
            match_confidence_threshold,
            check_aliases,
            fuzzy_matching,
            identifier_fields,
        } => Config::Sanctions(SanctionsConfig {
            lists_to_check: lists_to_check.clone(),
            block_on_match: *block_on_match,
            alert_only: *alert_only,
            match_confidence_threshold: *match_confidence_threshold,
            check_aliases: *check_aliases,
            fuzzy_matching: *fuzzy_matching,
            identifier_fields: identifier_fields.clone(),
        }),
        DomainRuleConfig::PayloadSize {
            max_bytes,
            max_transient_bytes,
        } => Config::PayloadSize(PayloadSizeConfig {
            max_bytes: *max_bytes,
            max_transient_bytes: *max_transient_bytes,
        }),
        DomainRuleConfig::Counterparty {
            allowed_msp_ids,
            same_tenant_only,
            blocked_msp_ids,
            require_mutual_membership,
        } => Config::Counterparty(CounterpartyConfig {
            allowed_msp_ids: allowed_msp_ids.clone(),
            same_tenant_only: *same_tenant_only,
            blocked_msp_ids: blocked_msp_ids.clone(),
            require_mutual_membership: *require_mutual_membership,
        }),
        DomainRuleConfig::Function {
            allowed_functions,
            blocked_functions,
            default_deny,
            require_exact_match,
        } => Config::FunctionWhitelist(FunctionWhitelistConfig {
            allowed_functions: allowed_functions.clone(),
            blocked_functions: blocked_functions.clone(),
            default_deny: *default_deny,
            require_exact_match: *require_exact_match,
        }),
        DomainRuleConfig::ReadSetPattern {
            denied_key_patterns,
            allowed_key_patterns,
            default_deny,
            namespace_restrictions,
            check_private_data_reads,
        } => Config::ReadSetPattern(ReadSetPatternConfig {
            denied_key_patterns: denied_key_patterns.clone(),
            allowed_key_patterns: allowed_key_patterns.clone(),
            default_deny: *default_deny,
            namespace_restrictions: namespace_restrictions.clone(),
            check_private_data_reads: *check_private_data_reads,
        }),
        DomainRuleConfig::WriteSetSize {
            max_keys,
            max_total_value_bytes,
            max_delete_count,
            max_namespace_count,
        } => Config::WriteSetSize(WriteSetSizeConfig {
            max_keys: *max_keys,
            max_total_value_bytes: *max_total_value_bytes,
            max_delete_count: *max_delete_count,
            max_namespace_count: *max_namespace_count,
        }),
        DomainRuleConfig::EndorsementPolicy {
            min_endorser_count,
            required_msp_ids,
            forbidden_msp_ids,
            require_majority,
            require_diverse_organizations,
            min_unique_organizations,
        } => Config::EndorsementPolicy(EndorsementPolicyConfig {
            min_endorser_count: *min_endorser_count,
            required_msp_ids: required_msp_ids.clone(),
            forbidden_msp_ids: forbidden_msp_ids.clone(),
            require_majority: *require_majority,
            require_diverse_organizations: *require_diverse_organizations,
            min_unique_organizations: *min_unique_organizations,
        }),
        DomainRuleConfig::CollectionAccess {
            namespace_collections,
        } => {
            let cols = namespace_collections
                .iter()
                .map(|(k, v)| {
                    (
                        k.clone(),
                        CollectionAccessRule {
                            allowed_collections: v.allowed_collections.clone(),
                            denied_collections: v.denied_collections.clone(),
                            default_deny: v.default_deny,
                        },
                    )
                })
                .collect();
            Config::CollectionAccess(CollectionAccessConfig {
                namespace_collections: cols,
            })
        }
        DomainRuleConfig::PrivateDataContent {
            allowed_fields,
            denied_fields,
            require_field_encryption,
            max_field_size_bytes,
        } => Config::PrivateDataContent(PrivateDataContentConfig {
            allowed_fields: allowed_fields.clone(),
            denied_fields: denied_fields.clone(),
            require_field_encryption: *require_field_encryption,
            max_field_size_bytes: *max_field_size_bytes,
        }),
    };

    sovereign_gen::control::policy::v1::RuleConfiguration {
        config: Some(config),
    }
}

fn proto_rule_config_to_domain(
    config: &sovereign_gen::control::policy::v1::RuleConfiguration,
) -> Option<DomainRuleConfig> {
    use sovereign_gen::control::policy::v1::rule_configuration::Config;

    let config = config.config.as_ref()?;
    Some(match config {
        Config::RateLimit(c) => DomainRuleConfig::RateLimit {
            max_requests: c.max_requests,
            window_seconds: c.window_seconds,
            scope: c.scope.clone(),
            burst_size: c.burst_size,
            limit_scope: DomainRateLimitScope::from_i32(c.limit_scope).unwrap_or(DomainRateLimitScope::Unspecified),
        },
        Config::ValueThreshold(c) => DomainRuleConfig::ValueThreshold {
            currency_code: c.currency_code.clone(),
            max_amount: c.max_amount,
            daily_cumulative_limit: c.daily_cumulative_limit,
            block_on_exceed: c.block_on_exceed,
            alert_on_exceed: c.alert_on_exceed,
            amount_field_path: c.amount_field_path.clone(),
        },
        Config::Geographic(c) => DomainRuleConfig::Geographic {
            allowed_country_codes: c.allowed_country_codes.clone(),
            blocked_country_codes: c.blocked_country_codes.clone(),
            default_deny: c.default_deny,
            check_origin_ip: c.check_origin_ip,
            check_endorser_location: c.check_endorser_location,
            allowed_regions: c.allowed_regions.clone(),
            max_radius_km: c.max_radius_km,
        },
        Config::Temporal(c) => DomainRuleConfig::Temporal {
            allowed_days: c.allowed_days.clone(),
            start_time: c.start_time.clone(),
            end_time: c.end_time.clone(),
            timezone: c.timezone.clone(),
            allow_holidays: c.allow_holidays,
            blocked_dates: c.blocked_dates.clone(),
        },
        Config::Sanctions(c) => DomainRuleConfig::Sanctions {
            lists_to_check: c.lists_to_check.clone(),
            block_on_match: c.block_on_match,
            alert_only: c.alert_only,
            match_confidence_threshold: c.match_confidence_threshold,
            check_aliases: c.check_aliases,
            fuzzy_matching: c.fuzzy_matching,
            identifier_fields: c.identifier_fields.clone(),
        },
        Config::PayloadSize(c) => DomainRuleConfig::PayloadSize {
            max_bytes: c.max_bytes,
            max_transient_bytes: c.max_transient_bytes,
        },
        Config::Counterparty(c) => DomainRuleConfig::Counterparty {
            allowed_msp_ids: c.allowed_msp_ids.clone(),
            same_tenant_only: c.same_tenant_only,
            blocked_msp_ids: c.blocked_msp_ids.clone(),
            require_mutual_membership: c.require_mutual_membership,
        },
        Config::FunctionWhitelist(c) => DomainRuleConfig::Function {
            allowed_functions: c.allowed_functions.clone(),
            blocked_functions: c.blocked_functions.clone(),
            default_deny: c.default_deny,
            require_exact_match: c.require_exact_match,
        },
        Config::ReadSetPattern(c) => DomainRuleConfig::ReadSetPattern {
            denied_key_patterns: c.denied_key_patterns.clone(),
            allowed_key_patterns: c.allowed_key_patterns.clone(),
            default_deny: c.default_deny,
            namespace_restrictions: c.namespace_restrictions.clone(),
            check_private_data_reads: c.check_private_data_reads,
        },
        Config::WriteSetSize(c) => DomainRuleConfig::WriteSetSize {
            max_keys: c.max_keys,
            max_total_value_bytes: c.max_total_value_bytes,
            max_delete_count: c.max_delete_count,
            max_namespace_count: c.max_namespace_count,
        },
        Config::EndorsementPolicy(c) => DomainRuleConfig::EndorsementPolicy {
            min_endorser_count: c.min_endorser_count,
            required_msp_ids: c.required_msp_ids.clone(),
            forbidden_msp_ids: c.forbidden_msp_ids.clone(),
            require_majority: c.require_majority,
            require_diverse_organizations: c.require_diverse_organizations,
            min_unique_organizations: c.min_unique_organizations,
        },
        Config::CollectionAccess(c) => {
            let cols = c
                .namespace_collections
                .iter()
                .map(|(k, v)| {
                    (
                        k.clone(),
                        DomainCollectionAccessRule {
                            allowed_collections: v.allowed_collections.clone(),
                            denied_collections: v.denied_collections.clone(),
                            default_deny: v.default_deny,
                        },
                    )
                })
                .collect();
            DomainRuleConfig::CollectionAccess {
                namespace_collections: cols,
            }
        }
        Config::PrivateDataContent(c) => DomainRuleConfig::PrivateDataContent {
            allowed_fields: c.allowed_fields.clone(),
            denied_fields: c.denied_fields.clone(),
            require_field_encryption: c.require_field_encryption,
            max_field_size_bytes: c.max_field_size_bytes,
        },
    })
}

fn domain_rule_to_proto(rule: &crate::domain::rule::Rule) -> sovereign_gen::control::policy::v1::PolicyRule {
    sovereign_gen::control::policy::v1::PolicyRule {
        id: rule.id.clone(),
        tenant_id: rule.tenant_id.clone(),
        rule_type: domain_rule_type_to_proto(&rule.rule_type),
        name: rule.name.clone(),
        description: rule.description.clone(),
        priority: rule.priority,
        active: rule.active,
        configuration: Some(domain_rule_config_to_proto(&rule.configuration)),
        created_at: Some(datetime_to_proto(rule.created_at)),
        updated_at: Some(datetime_to_proto(rule.updated_at)),
        created_by: rule.created_by.clone(),
        updated_by: rule.updated_by.clone(),
        channel_id: rule.channel_id.clone(),
        chaincode_id: rule.chaincode_id.clone(),
    }
}

fn domain_policy_set_to_proto(ps: &crate::domain::policy_set::PolicySet) -> sovereign_gen::control::policy::v1::PolicySet {
    sovereign_gen::control::policy::v1::PolicySet {
        tenant_id: ps.tenant_id.clone(),
        version: ps.version,
        rule_ids: ps.rule_ids.clone(),
        activated_at: Some(datetime_to_proto(ps.activated_at)),
        activated_by: ps.activated_by.clone(),
        policy_set_hash: hex::decode(&ps.policy_set_hash).unwrap_or_default().into(),
        channel_id: ps.channel_id.clone(),
        chaincode_id: ps.chaincode_id.clone(),
    }
}

fn domain_decision_to_proto(decision: &crate::domain::decision::Decision) -> sovereign_gen::control::policy::v1::Decision {
    sovereign_gen::control::policy::v1::Decision {
        id: decision.id.clone(),
        tenant_id: decision.tenant_id.clone(),
        transaction_id: decision.transaction_id.clone(),
        result: domain_decision_result_to_proto(&decision.result),
        violated_rule_id: decision.violated_rule_id.clone().unwrap_or_default(),
        violation_code: decision.violation_code.clone().unwrap_or_default(),
        justification: decision.justification.clone().unwrap_or_default(),
        evaluated_at: Some(datetime_to_proto(decision.evaluated_at)),
        latency_micros: decision.latency_micros,
        cache_hit: decision.cache_hit,
        policy_set_version: decision.policy_set_version.clone(),
        decision_hash: hex::decode(&decision.decision_hash).unwrap_or_default().into(),
        channel_id: decision.channel_id.clone(),
        chaincode_id: decision.chaincode_id.clone(),
        function: decision.function.clone(),
        evaluated_by: decision.evaluated_by.clone(),
        evaluation_context_hash: hex::decode(&decision.evaluation_context_hash)
            .unwrap_or_default()
            .into(),
    }
}

fn make_error_response(message: &str) -> sovereign_gen::common::v1::ErrorResponse {
    let mut errors = Vec::new();
    errors.push(sovereign_gen::common::v1::ErrorDetail {
        code: sovereign_gen::common::v1::PlatformErrorCode::InternalError as i32,
        message: message.to_string(),
        target: String::new(),
        metadata: HashMap::new(),
        retryable: false,
        help_link: String::new(),
        retry_after_ms: 0,
    });
    sovereign_gen::common::v1::ErrorResponse {
        errors,
        request_id: String::new(),
        correlation_id: String::new(),
    }
}

#[tonic::async_trait]
impl sovereign_gen::control::policy::v1::policy_engine_service_server::PolicyEngineService
    for PolicyEngineGrpcService
{
    async fn evaluate_transaction(
        &self,
        request: Request<sovereign_gen::control::policy::v1::PolicyEvaluateTransactionRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::PolicyEvaluateTransactionResponse>, Status> {
        let req = request.into_inner();
        let app_req = EvaluateTransactionRequest {
            tenant_id: req.context.as_ref().map(|c| c.correlation_id.clone()).unwrap_or_default(),
            transaction_id: req.tx_id.clone(),
            channel_id: req.channel_id.clone(),
            chaincode_id: req.chaincode_id.clone(),
            function: req.function.clone(),
            creator_msp_id: req.creator_msp_id.clone(),
            creator_ou: req.creator_ou.clone(),
            creator_department: req.creator_department.clone(),
            creator_country_code: None,
            creator_attributes: req.creator_attributes.clone(),
            args: req.args.iter().map(|b| b.to_vec()).collect(),
            transient_map: req
                .transient_map
                .iter()
                .map(|(k, v)| (k.clone(), v.to_vec()))
                .collect(),
            endorsements: req
                .endorsements
                .iter()
                .map(|e| DomainEndorsementDetail {
                    msp_id: e.msp_id.clone(),
                    valid: e.valid,
                })
                .collect(),
            payload_size: req.transaction_envelope.len(),
        };

        match self.evaluate_handler.evaluate(app_req).await {
            Ok(decision) => {
                let success = sovereign_gen::control::policy::v1::PolicyEvaluateSuccess {
                    decision: domain_decision_result_to_proto(&decision.result),
                    violated_rule_id: decision.violated_rule_id.clone().unwrap_or_default(),
                    violation_code: decision.violation_code.clone().unwrap_or_default(),
                    justification: decision.justification.clone().unwrap_or_default(),
                    latency_micros: decision.latency_micros,
                    cache_hit: decision.cache_hit,
                };
                Ok(Response::new(
                    sovereign_gen::control::policy::v1::PolicyEvaluateTransactionResponse {
                        result: Some(
                            sovereign_gen::control::policy::v1::policy_evaluate_transaction_response::Result::Success(
                                success,
                            ),
                        ),
                    },
                ))
            }
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::PolicyEvaluateTransactionResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::policy_evaluate_transaction_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn evaluate_batch(
        &self,
        request: Request<sovereign_gen::control::policy::v1::BatchEvaluateRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::BatchEvaluateResponse>, Status> {
        let req = request.into_inner();
        let tenant_id = req
            .context
            .as_ref()
            .map(|c| c.correlation_id.clone())
            .unwrap_or_default();
        let transactions: Vec<EvaluateTransactionRequest> = req
            .transactions
            .into_iter()
            .map(|tx| EvaluateTransactionRequest {
                tenant_id: tenant_id.clone(),
                transaction_id: tx.tx_id.clone(),
                channel_id: tx.channel_id.clone(),
                chaincode_id: tx.chaincode_id.clone(),
                function: tx.function.clone(),
                creator_msp_id: tx.creator_msp_id.clone(),
                creator_ou: tx.creator_ou.clone(),
                creator_department: tx.creator_department.clone(),
                creator_country_code: None,
                creator_attributes: tx.creator_attributes.clone(),
                args: tx.args.iter().map(|b| b.to_vec()).collect(),
                transient_map: tx
                    .transient_map
                    .iter()
                    .map(|(k, v)| (k.clone(), v.to_vec()))
                    .collect(),
                endorsements: tx
                    .endorsements
                    .iter()
                    .map(|e| DomainEndorsementDetail {
                        msp_id: e.msp_id.clone(),
                        valid: e.valid,
                    })
                    .collect(),
                payload_size: tx.transaction_envelope.len(),
            })
            .collect();

        let batch_req = EvaluateBatchRequest {
            tenant_id,
            transactions,
        };

        match self.evaluate_handler.evaluate_batch(batch_req).await {
            Ok(decisions) => {
                let total_latency: i64 = decisions.iter().map(|d| d.latency_micros).sum();
                let results: Vec<sovereign_gen::control::policy::v1::PolicyEvaluateSuccess> = decisions
                    .iter()
                    .map(|d| sovereign_gen::control::policy::v1::PolicyEvaluateSuccess {
                        decision: domain_decision_result_to_proto(&d.result),
                        violated_rule_id: d.violated_rule_id.clone().unwrap_or_default(),
                        violation_code: d.violation_code.clone().unwrap_or_default(),
                        justification: d.justification.clone().unwrap_or_default(),
                        latency_micros: d.latency_micros,
                        cache_hit: d.cache_hit,
                    })
                    .collect();

                Ok(Response::new(
                    sovereign_gen::control::policy::v1::BatchEvaluateResponse {
                        result: Some(
                            sovereign_gen::control::policy::v1::batch_evaluate_response::Result::Success(
                                sovereign_gen::control::policy::v1::BatchEvaluateSuccess {
                                    results,
                                    total_latency_micros: total_latency,
                                },
                            ),
                        ),
                    },
                ))
            }
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::BatchEvaluateResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::batch_evaluate_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn create_rule(
        &self,
        request: Request<sovereign_gen::control::policy::v1::CreateRuleRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::CreateRuleResponse>, Status> {
        let req = request.into_inner();
        let rule_type = proto_rule_type_to_domain(req.rule_type)
            .ok_or_else(|| Status::invalid_argument("Invalid rule type"))?;
        let config = proto_rule_config_to_domain(
            req.configuration
                .as_ref()
                .ok_or_else(|| Status::invalid_argument("Configuration is required"))?,
        )
        .ok_or_else(|| Status::invalid_argument("Invalid configuration"))?;

        let app_req = CreateRuleRequest {
            tenant_id: req.tenant_id,
            rule_type,
            name: req.name,
            description: req.description,
            priority: req.priority,
            configuration: config,
            created_by: req.context.map(|c| c.spiffe_id).unwrap_or_default(),
            channel_id: String::new(),
            chaincode_id: String::new(),
        };

        match self.rules_handler.create(app_req).await {
            Ok(rule) => Ok(Response::new(
                sovereign_gen::control::policy::v1::CreateRuleResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::create_rule_response::Result::Rule(
                            domain_rule_to_proto(&rule),
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::CreateRuleResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::create_rule_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn update_rule(
        &self,
        request: Request<sovereign_gen::control::policy::v1::UpdateRuleRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::UpdateRuleResponse>, Status> {
        let req = request.into_inner();
        let config = req.configuration.as_ref().and_then(proto_rule_config_to_domain);

        let app_req = UpdateRuleRequest {
            rule_id: req.rule_id,
            name: Some(req.name).filter(|s| !s.is_empty()),
            description: Some(req.description).filter(|s| !s.is_empty()),
            priority: Some(req.priority).filter(|&p| p > 0),
            configuration: config,
            active: Some(req.active),
            updated_by: req.context.map(|c| c.spiffe_id).unwrap_or_default(),
        };

        match self.rules_handler.update(app_req).await {
            Ok(rule) => Ok(Response::new(
                sovereign_gen::control::policy::v1::UpdateRuleResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::update_rule_response::Result::Rule(
                            domain_rule_to_proto(&rule),
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::UpdateRuleResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::update_rule_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn delete_rule(
        &self,
        request: Request<sovereign_gen::control::policy::v1::DeleteRuleRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::DeleteRuleResponse>, Status> {
        let req = request.into_inner();
        let rule_id = req.rule_id.clone();
        let app_req = DeleteRuleRequest { rule_id: req.rule_id };

        match self.rules_handler.delete(app_req).await {
            Ok(()) => Ok(Response::new(
                sovereign_gen::control::policy::v1::DeleteRuleResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::delete_rule_response::Result::Success(
                            sovereign_gen::control::policy::v1::DeleteRuleSuccess {
                                rule_id,
                                deleted_at: Some(datetime_to_proto(Utc::now())),
                            },
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::DeleteRuleResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::delete_rule_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn get_rule(
        &self,
        request: Request<sovereign_gen::control::policy::v1::GetRuleRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::GetRuleResponse>, Status> {
        let req = request.into_inner();
        let app_req = GetRuleRequest { rule_id: req.rule_id };

        match self.rules_handler.get(app_req).await {
            Ok(rule) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GetRuleResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::get_rule_response::Result::Rule(
                            domain_rule_to_proto(&rule),
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GetRuleResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::get_rule_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn list_rules(
        &self,
        request: Request<sovereign_gen::control::policy::v1::ListRulesRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::ListRulesResponse>, Status> {
        let req = request.into_inner();
        let filter_type = if req.filter_type != 0 {
            proto_rule_type_to_domain(req.filter_type)
        } else {
            None
        };

        let app_req = ListRulesRequest {
            tenant_id: req.tenant_id,
            filter_type,
            filter_active_only: req.filter_active_only,
            pagination: crate::ports::Pagination {
                page_size: req.pagination.as_ref().map(|p| p.page_size).unwrap_or(100),
                page_token: req.pagination.map(|p| p.page_token).unwrap_or_default(),
            },
        };

        match self.rules_handler.list(app_req).await {
            Ok(resp) => {
                let rules: Vec<sovereign_gen::control::policy::v1::PolicyRule> =
                    resp.rules.iter().map(domain_rule_to_proto).collect();
                let pagination = resp.pagination;
                Ok(Response::new(
                    sovereign_gen::control::policy::v1::ListRulesResponse {
                        rules,
                        pagination: Some(sovereign_gen::common::v1::PaginationResponse {
                            next_page_token: pagination.next_page_token,
                            prev_page_token: pagination.prev_page_token,
                            total_count: pagination.total_count,
                            has_more: pagination.has_more,
                        }),
                    },
                ))
            }
            Err(_e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::ListRulesResponse {
                    rules: Vec::new(),
                    pagination: Some(sovereign_gen::common::v1::PaginationResponse {
                        next_page_token: String::new(),
                        prev_page_token: String::new(),
                        total_count: 0,
                        has_more: false,
                    }),
                },
            )),
        }
    }

    async fn get_policy_set(
        &self,
        request: Request<sovereign_gen::control::policy::v1::GetPolicySetRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::GetPolicySetResponse>, Status> {
        let req = request.into_inner();
        let app_req = GetPolicySetRequest {
            tenant_id: req.tenant_id,
        };

        match self.policy_set_handler.get(app_req).await {
            Ok(ps) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GetPolicySetResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::get_policy_set_response::Result::PolicySet(
                            domain_policy_set_to_proto(&ps),
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GetPolicySetResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::get_policy_set_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn activate_policy_set(
        &self,
        request: Request<sovereign_gen::control::policy::v1::ActivatePolicySetRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::ActivatePolicySetResponse>, Status>
    {
        let req = request.into_inner();
        let app_req = ActivatePolicySetRequest {
            tenant_id: req.tenant_id,
            version: req.version,
            activated_by: req.context.map(|c| c.spiffe_id).unwrap_or_default(),
            activation_signature: req.activation_signature.to_vec(),
        };

        match self.policy_set_handler.activate(app_req).await {
            Ok(ps) => Ok(Response::new(
                sovereign_gen::control::policy::v1::ActivatePolicySetResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::activate_policy_set_response::Result::PolicySet(
                            domain_policy_set_to_proto(&ps),
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::ActivatePolicySetResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::activate_policy_set_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn get_policy_set_history(
        &self,
        request: Request<sovereign_gen::control::policy::v1::GetPolicySetHistoryRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::GetPolicySetHistoryResponse>, Status>
    {
        let req = request.into_inner();
        let app_req = GetPolicySetHistoryRequest {
            tenant_id: req.tenant_id,
            pagination: crate::ports::Pagination {
                page_size: req.pagination.as_ref().map(|p| p.page_size).unwrap_or(100),
                page_token: req.pagination.map(|p| p.page_token).unwrap_or_default(),
            },
        };

        match self.policy_set_handler.list_history(app_req).await {
            Ok(resp) => {
                let policy_sets: Vec<sovereign_gen::control::policy::v1::PolicySet> = resp
                    .policy_sets
                    .iter()
                    .map(domain_policy_set_to_proto)
                    .collect();
                Ok(Response::new(
                    sovereign_gen::control::policy::v1::GetPolicySetHistoryResponse {
                        policy_sets,
                        pagination: Some(sovereign_gen::common::v1::PaginationResponse {
                            next_page_token: resp.pagination.next_page_token,
                            prev_page_token: resp.pagination.prev_page_token,
                            total_count: resp.pagination.total_count,
                            has_more: resp.pagination.has_more,
                        }),
                    },
                ))
            }
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GetPolicySetHistoryResponse {
                    policy_sets: Vec::new(),
                    pagination: Some(sovereign_gen::common::v1::PaginationResponse {
                        next_page_token: String::new(),
                        prev_page_token: String::new(),
                        total_count: 0,
                        has_more: false,
                    }),
                },
            )),
        }
    }

    async fn grant_exception(
        &self,
        request: Request<sovereign_gen::control::policy::v1::GrantExceptionRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::GrantExceptionResponse>, Status> {
        let req = request.into_inner();
        let app_req = GrantExceptionRequest {
            rule_id: req.rule_id,
            tenant_id: req.tenant_id,
            justification: req.justification,
            duration_hours: req.duration_hours,
            granted_by: req.context.map(|c| c.spiffe_id).unwrap_or_default(),
            authorization_signature: req.authorization_signature.to_vec(),
            transaction_id: String::new(),
            channel_id: String::new(),
        };

        match self.exceptions_handler.grant(app_req).await {
            Ok(grant) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GrantExceptionResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::grant_exception_response::Result::Grant(
                            sovereign_gen::control::policy::v1::ExceptionGrant {
                                id: grant.id,
                                rule_id: grant.rule_id,
                                tenant_id: grant.tenant_id,
                                justification: grant.justification,
                                valid_from: Some(datetime_to_proto(grant.valid_from)),
                                valid_until: Some(datetime_to_proto(grant.valid_until)),
                                granted_by: grant.granted_by,
                                authorization_signature: grant.authorization_signature.into(),
                                active: grant.active,
                                transaction_id: grant.transaction_id,
                                channel_id: grant.channel_id,
                            },
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GrantExceptionResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::grant_exception_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn revoke_exception(
        &self,
        request: Request<sovereign_gen::control::policy::v1::RevokeExceptionRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::RevokeExceptionResponse>, Status> {
        let req = request.into_inner();
        let grant_id = req.grant_id.clone();
        let app_req = RevokeExceptionRequest {
            grant_id: req.grant_id,
            reason: req.reason,
        };

        match self.exceptions_handler.revoke(app_req).await {
            Ok(()) => Ok(Response::new(
                sovereign_gen::control::policy::v1::RevokeExceptionResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::revoke_exception_response::Result::Success(
                            sovereign_gen::control::policy::v1::RevokeExceptionSuccess {
                                grant_id,
                                revoked_at: Some(datetime_to_proto(Utc::now())),
                            },
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::RevokeExceptionResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::revoke_exception_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn list_exceptions(
        &self,
        request: Request<sovereign_gen::control::policy::v1::ListExceptionsRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::ListExceptionsResponse>, Status> {
        let req = request.into_inner();
        let app_req = ListExceptionsRequest {
            tenant_id: req.tenant_id,
            rule_id: Some(req.rule_id).filter(|s| !s.is_empty()),
            active_only: req.active_only,
            pagination: crate::ports::Pagination {
                page_size: req.pagination.as_ref().map(|p| p.page_size).unwrap_or(100),
                page_token: req.pagination.map(|p| p.page_token).unwrap_or_default(),
            },
        };

        match self.exceptions_handler.list(app_req).await {
            Ok(resp) => {
                let grants: Vec<sovereign_gen::control::policy::v1::ExceptionGrant> = resp
                    .grants
                    .iter()
                    .map(|g| sovereign_gen::control::policy::v1::ExceptionGrant {
                        id: g.id.clone(),
                        rule_id: g.rule_id.clone(),
                        tenant_id: g.tenant_id.clone(),
                        justification: g.justification.clone(),
                        valid_from: Some(datetime_to_proto(g.valid_from)),
                        valid_until: Some(datetime_to_proto(g.valid_until)),
                        granted_by: g.granted_by.clone(),
                        authorization_signature: g.authorization_signature.clone().into(),
                        active: g.active,
                        transaction_id: g.transaction_id.clone(),
                        channel_id: g.channel_id.clone(),
                    })
                    .collect();
                Ok(Response::new(
                    sovereign_gen::control::policy::v1::ListExceptionsResponse {
                        grants,
                        pagination: Some(sovereign_gen::common::v1::PaginationResponse {
                            next_page_token: resp.pagination.next_page_token,
                            prev_page_token: resp.pagination.prev_page_token,
                            total_count: resp.pagination.total_count,
                            has_more: resp.pagination.has_more,
                        }),
                    },
                ))
            }
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::ListExceptionsResponse {
                    grants: Vec::new(),
                    pagination: Some(sovereign_gen::common::v1::PaginationResponse {
                        next_page_token: String::new(),
                        prev_page_token: String::new(),
                        total_count: 0,
                        has_more: false,
                    }),
                },
            )),
        }
    }

    async fn list_decisions(
        &self,
        request: Request<sovereign_gen::control::policy::v1::ListDecisionsRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::ListDecisionsResponse>, Status> {
        let req = request.into_inner();
        let filter = crate::ports::DecisionFilter {
            decision: if req.filter_decision != 0 {
                Some(match req.filter_decision {
                    1 => "ALLOW".to_string(),
                    2 => "DENY".to_string(),
                    3 => "ESCALATE".to_string(),
                    _ => String::new(),
                })
            } else {
                None
            },
            start_time: req.start_time.map(|t| proto_to_datetime(&t)),
            end_time: req.end_time.map(|t| proto_to_datetime(&t)),
        };

        let app_req = ListDecisionsRequest {
            tenant_id: req.tenant_id,
            filter,
            pagination: crate::ports::Pagination {
                page_size: req.pagination.as_ref().map(|p| p.page_size).unwrap_or(100),
                page_token: req.pagination.map(|p| p.page_token).unwrap_or_default(),
            },
        };

        match self.decisions_handler.list(app_req).await {
            Ok(resp) => {
                let decisions: Vec<sovereign_gen::control::policy::v1::Decision> = resp
                    .decisions
                    .iter()
                    .map(domain_decision_to_proto)
                    .collect();
                Ok(Response::new(
                    sovereign_gen::control::policy::v1::ListDecisionsResponse {
                        decisions,
                        pagination: Some(sovereign_gen::common::v1::PaginationResponse {
                            next_page_token: resp.pagination.next_page_token,
                            prev_page_token: resp.pagination.prev_page_token,
                            total_count: resp.pagination.total_count,
                            has_more: resp.pagination.has_more,
                        }),
                    },
                ))
            }
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::ListDecisionsResponse {
                    decisions: Vec::new(),
                    pagination: Some(sovereign_gen::common::v1::PaginationResponse {
                        next_page_token: String::new(),
                        prev_page_token: String::new(),
                        total_count: 0,
                        has_more: false,
                    }),
                },
            )),
        }
    }

    async fn get_decision(
        &self,
        request: Request<sovereign_gen::control::policy::v1::GetDecisionRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::GetDecisionResponse>, Status> {
        let req = request.into_inner();
        let app_req = GetDecisionRequest {
            decision_id: req.decision_id,
        };

        match self.decisions_handler.get(app_req).await {
            Ok(decision) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GetDecisionResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::get_decision_response::Result::Decision(
                            domain_decision_to_proto(&decision),
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GetDecisionResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::get_decision_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn import_sanctions_list(
        &self,
        request: Request<sovereign_gen::control::policy::v1::ImportSanctionsListRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::ImportSanctionsListResponse>, Status>
    {
        let req = request.into_inner();
        let app_req = ImportSanctionsListRequest {
            list_source: req.list_source,
            list_version: req.list_version,
            list_data: req.list_data.to_vec(),
            format: req.format,
        };

        match self.sanctions_handler.import(app_req).await {
            Ok(resp) => Ok(Response::new(
                sovereign_gen::control::policy::v1::ImportSanctionsListResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::import_sanctions_list_response::Result::Success(
                            sovereign_gen::control::policy::v1::ImportSanctionsListSuccess {
                                import_id: resp.import_id,
                                entries_imported: resp.entries_imported,
                                entries_updated: resp.entries_updated,
                                entries_deactivated: resp.entries_deactivated,
                            },
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::ImportSanctionsListResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::import_sanctions_list_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn search_sanctions_list(
        &self,
        request: Request<sovereign_gen::control::policy::v1::SearchSanctionsListRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::SearchSanctionsListResponse>, Status>
    {
        let req = request.into_inner();
        let app_req = SearchSanctionsListRequest {
            identifier: req.identifier,
            list_source: Some(req.list_source).filter(|s| !s.is_empty()),
            min_confidence: req.min_confidence,
        };

        match self.sanctions_handler.search(app_req).await {
            Ok(matches) => {
                let proto_matches: Vec<sovereign_gen::control::policy::v1::SanctionsListEntry> = matches
                    .iter()
                    .map(|m| sovereign_gen::control::policy::v1::SanctionsListEntry {
                        id: m.id.clone(),
                        identifier: m.identifier.clone(),
                        identifier_type: m.identifier_type.clone(),
                        list_source: m.list_source.clone(),
                        list_category: m.list_category.clone(),
                        list_version: String::new(),
                        active: m.active,
                        identifier_hash: Bytes::new(),
                        listed_at: None,
                        delisted_at: None,
                        metadata: m.metadata.clone(),
                    })
                    .collect();
                Ok(Response::new(
                    sovereign_gen::control::policy::v1::SearchSanctionsListResponse {
                        matches: proto_matches,
                    },
                ))
            }
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::SearchSanctionsListResponse {
                    matches: Vec::new(),
                },
            )),
        }
    }

    async fn emergency_freeze(
        &self,
        request: Request<sovereign_gen::control::policy::v1::EmergencyFreezeRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::EmergencyFreezeResponse>, Status> {
        let req = request.into_inner();
        let expires_at = req
            .expires_at
            .map(|t| proto_to_datetime(&t))
            .unwrap_or_else(|| Utc::now() + chrono::Duration::hours(24));

        let app_req = EmergencyFreezeRequest {
            scope: req.scope,
            scope_id: req.scope_id,
            reason: req.reason,
            authorized_by: req.context.map(|c| c.spiffe_id).unwrap_or_default(),
            expires_at,
            authorization_signature: req.authorization_signature.to_vec(),
        };

        match self.freeze_handler.emergency_freeze(app_req).await {
            Ok(freeze) => Ok(Response::new(
                sovereign_gen::control::policy::v1::EmergencyFreezeResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::emergency_freeze_response::Result::Success(
                            sovereign_gen::control::policy::v1::EmergencyFreezeSuccess {
                                freeze_id: freeze.freeze_id,
                                effective_at: Some(datetime_to_proto(freeze.effective_at)),
                                expires_at: Some(datetime_to_proto(freeze.expires_at)),
                            },
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::EmergencyFreezeResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::emergency_freeze_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn lift_freeze(
        &self,
        request: Request<sovereign_gen::control::policy::v1::LiftFreezeRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::LiftFreezeResponse>, Status> {
        let req = request.into_inner();
        let freeze_id = req.freeze_id.clone();
        let app_req = LiftFreezeRequest {
            freeze_id: req.freeze_id,
            reason: req.reason,
            authorized_by: req.context.map(|c| c.spiffe_id).unwrap_or_default(),
        };

        match self.freeze_handler.lift_freeze(app_req).await {
            Ok(()) => Ok(Response::new(
                sovereign_gen::control::policy::v1::LiftFreezeResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::lift_freeze_response::Result::Success(
                            sovereign_gen::control::policy::v1::LiftFreezeSuccess {
                                freeze_id,
                                lifted_at: Some(datetime_to_proto(Utc::now())),
                            },
                        ),
                    ),
                },
            )),
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::LiftFreezeResponse {
                    result: Some(
                        sovereign_gen::control::policy::v1::lift_freeze_response::Result::Error(
                            make_error_response(&e.to_string()),
                        ),
                    ),
                },
            )),
        }
    }

    async fn get_metrics(
        &self,
        request: Request<sovereign_gen::control::policy::v1::GetMetricsRequest>,
    ) -> Result<Response<sovereign_gen::control::policy::v1::GetMetricsResponse>, Status> {
        let req = request.into_inner();
        let app_req = GetMetricsRequest {
            tenant_id: req.tenant_id,
            start_time: req.start_time.map(|t| proto_to_datetime(&t)),
            end_time: req.end_time.map(|t| proto_to_datetime(&t)),
        };

        match self.metrics_handler.get(app_req).await {
            Ok(metrics) => {
                let top_rules: Vec<sovereign_gen::control::policy::v1::RuleMetric> = metrics
                    .top_rules
                    .iter()
                    .map(|r| sovereign_gen::control::policy::v1::RuleMetric {
                        rule_id: r.rule_id.clone(),
                        rule_name: r.rule_name.clone(),
                        evaluation_count: r.evaluation_count,
                        deny_count: r.deny_count,
                        avg_latency_micros: r.avg_latency_micros,
                    })
                    .collect();
                Ok(Response::new(
                    sovereign_gen::control::policy::v1::GetMetricsResponse {
                        total_evaluations: metrics.total_evaluations,
                        allow_count: metrics.allow_count,
                        deny_count: metrics.deny_count,
                        avg_latency_micros: metrics.avg_latency_micros,
                        p99_latency_micros: metrics.p99_latency_micros,
                        cache_hit_rate: metrics.cache_hit_rate,
                        top_rules,
                    },
                ))
            }
            Err(e) => Ok(Response::new(
                sovereign_gen::control::policy::v1::GetMetricsResponse {
                    total_evaluations: 0,
                    allow_count: 0,
                    deny_count: 0,
                    avg_latency_micros: 0.0,
                    p99_latency_micros: 0.0,
                    cache_hit_rate: 0.0,
                    top_rules: Vec::new(),
                },
            )),
        }
    }
}

impl DomainRateLimitScope {
    fn from_i32(value: i32) -> Option<Self> {
        match value {
            0 => Some(Self::Unspecified),
            1 => Some(Self::Global),
            2 => Some(Self::Tenant),
            3 => Some(Self::Identity),
            4 => Some(Self::Channel),
            5 => Some(Self::Chaincode),
            6 => Some(Self::Function),
            _ => None,
        }
    }
}
