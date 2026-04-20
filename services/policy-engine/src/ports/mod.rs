use crate::domain::decision::Decision;
use crate::domain::exception::ExceptionGrant;
use crate::domain::policy_set::PolicySet;
use crate::domain::rule::{Rule, RuleType};
use crate::domain::DomainError;
use async_trait::async_trait;
use std::collections::HashMap;

#[derive(Debug, Clone, Default)]
pub struct Pagination {
    pub page_size: i32,
    pub page_token: String,
}

#[derive(Debug, Clone, Default)]
pub struct PaginationResponse {
    pub next_page_token: String,
    pub prev_page_token: String,
    pub total_count: i32,
    pub has_more: bool,
}

#[derive(Debug, Clone, Default)]
pub struct DecisionFilter {
    pub decision: Option<String>,
    pub start_time: Option<chrono::DateTime<chrono::Utc>>,
    pub end_time: Option<chrono::DateTime<chrono::Utc>>,
}

#[derive(Debug, Clone)]
pub struct SanctionsEntry {
    pub id: String,
    pub identifier: String,
    pub identifier_type: String,
    pub list_source: String,
    pub list_category: String,
    pub active: bool,
    pub metadata: HashMap<String, String>,
}

#[derive(Debug, Clone)]
pub struct EmergencyFreeze {
    pub id: String,
    pub freeze_id: String,
    pub scope: String,
    pub scope_id: String,
    pub reason: String,
    pub authorized_by: String,
    pub effective_at: chrono::DateTime<chrono::Utc>,
    pub expires_at: chrono::DateTime<chrono::Utc>,
    pub lifted_at: Option<chrono::DateTime<chrono::Utc>>,
    pub lifted_by: Option<String>,
    pub lift_reason: Option<String>,
}

#[async_trait]
pub trait RuleRepository: Send + Sync {
    async fn create(&self, rule: &Rule) -> Result<Rule, DomainError>;
    async fn update(&self, rule: &Rule) -> Result<Rule, DomainError>;
    async fn delete(&self, id: &str) -> Result<(), DomainError>;
    async fn get_by_id(&self, id: &str) -> Result<Option<Rule>, DomainError>;
    async fn list(
        &self,
        tenant_id: &str,
        filter_type: Option<RuleType>,
        active_only: bool,
        pagination: Pagination,
    ) -> Result<(Vec<Rule>, PaginationResponse), DomainError>;
}

#[async_trait]
pub trait DecisionRepository: Send + Sync {
    async fn save(&self, decision: &Decision) -> Result<(), DomainError>;
    async fn get_by_id(&self, id: &str) -> Result<Option<Decision>, DomainError>;
    async fn list(
        &self,
        tenant_id: &str,
        filter: DecisionFilter,
        pagination: Pagination,
    ) -> Result<(Vec<Decision>, PaginationResponse), DomainError>;
}

#[async_trait]
pub trait ExceptionRepository: Send + Sync {
    async fn create(&self, grant: &ExceptionGrant) -> Result<ExceptionGrant, DomainError>;
    async fn revoke(&self, id: &str, reason: &str) -> Result<(), DomainError>;
    async fn list(
        &self,
        tenant_id: &str,
        rule_id: Option<&str>,
        active_only: bool,
        pagination: Pagination,
    ) -> Result<(Vec<ExceptionGrant>, PaginationResponse), DomainError>;
}

#[async_trait]
pub trait SanctionsRepository: Send + Sync {
    async fn import(
        &self,
        list_source: &str,
        list_version: &str,
        entries: Vec<SanctionsEntry>,
    ) -> Result<(u64, u64, u64), DomainError>;
    async fn search(
        &self,
        identifier: &str,
        list_source: Option<&str>,
        min_confidence: u32,
    ) -> Result<Vec<SanctionsEntry>, DomainError>;
}

#[async_trait]
pub trait FreezeRepository: Send + Sync {
    async fn create_freeze(&self, freeze: &EmergencyFreeze) -> Result<EmergencyFreeze, DomainError>;
    async fn lift_freeze(&self, freeze_id: &str, reason: &str) -> Result<(), DomainError>;
    async fn is_frozen(&self, scope: &str, scope_id: &str) -> Result<bool, DomainError>;
    async fn get_by_freeze_id(&self, freeze_id: &str) -> Result<Option<EmergencyFreeze>, DomainError>;
}

#[async_trait]
pub trait RateLimitStore: Send + Sync {
    async fn increment_and_check(
        &self,
        scope_key: &str,
        rule_id: &str,
        window_seconds: u64,
        max_requests: u64,
    ) -> Result<bool, DomainError>;
}

#[async_trait]
pub trait PolicySetRepository: Send + Sync {
    async fn get_active(&self, tenant_id: &str) -> Result<Option<PolicySet>, DomainError>;
    async fn activate(
        &self,
        tenant_id: &str,
        version: i64,
        activated_by: &str,
    ) -> Result<PolicySet, DomainError>;
    async fn list_history(
        &self,
        tenant_id: &str,
        pagination: Pagination,
    ) -> Result<(Vec<PolicySet>, PaginationResponse), DomainError>;
}

#[derive(Debug, Clone, Default)]
pub struct MetricsSnapshot {
    pub total_evaluations: u64,
    pub allow_count: u64,
    pub deny_count: u64,
    pub avg_latency_micros: f64,
    pub p99_latency_micros: f64,
    pub cache_hit_rate: f64,
    pub top_rules: Vec<RuleMetric>,
}

#[derive(Debug, Clone, Default)]
pub struct RuleMetric {
    pub rule_id: String,
    pub rule_name: String,
    pub evaluation_count: u64,
    pub deny_count: u64,
    pub avg_latency_micros: f64,
}

#[async_trait]
pub trait MetricsStore: Send + Sync {
    async fn record_evaluation(
        &self,
        tenant_id: &str,
        rule_id: &str,
        rule_name: &str,
        decision: &str,
        latency_micros: i64,
        cache_hit: bool,
    ) -> Result<(), DomainError>;
    async fn get_metrics(
        &self,
        tenant_id: &str,
        start_time: Option<chrono::DateTime<chrono::Utc>>,
        end_time: Option<chrono::DateTime<chrono::Utc>>,
    ) -> Result<MetricsSnapshot, DomainError>;
}

#[async_trait]
pub trait ValueThresholdStore: Send + Sync {
    async fn get_daily_total(
        &self,
        identity_id: &str,
        rule_id: &str,
        currency_code: &str,
        date: &str,
    ) -> Result<u64, DomainError>;
    async fn add_to_daily_total(
        &self,
        identity_id: &str,
        rule_id: &str,
        currency_code: &str,
        date: &str,
        amount: u64,
    ) -> Result<(), DomainError>;
}
