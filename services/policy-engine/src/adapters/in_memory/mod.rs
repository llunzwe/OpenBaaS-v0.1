use crate::domain::decision::Decision;
use crate::domain::exception::ExceptionGrant;
use crate::domain::policy_set::PolicySet;
use crate::domain::rule::{Rule, RuleType};
use crate::domain::DomainError;
use crate::ports::{
    DecisionFilter, DecisionRepository, EmergencyFreeze, ExceptionRepository, FreezeRepository,
    MetricsSnapshot, MetricsStore, Pagination, PaginationResponse, PolicySetRepository,
    RateLimitStore, RuleMetric, RuleRepository, SanctionsEntry, SanctionsRepository,
    ValueThresholdStore,
};
use async_trait::async_trait;
use chrono::Utc;
use std::collections::HashMap;
use std::sync::{Arc, Mutex};

#[derive(Default, Clone)]
pub struct InMemoryRuleRepository {
    store: Arc<Mutex<HashMap<String, Rule>>>,
}

#[async_trait]
impl RuleRepository for InMemoryRuleRepository {
    async fn create(&self, rule: &Rule) -> Result<Rule, DomainError> {
        let mut store = self.store.lock().unwrap();
        store.insert(rule.id.clone(), rule.clone());
        Ok(rule.clone())
    }

    async fn update(&self, rule: &Rule) -> Result<Rule, DomainError> {
        let mut store = self.store.lock().unwrap();
        if !store.contains_key(&rule.id) {
            return Err(DomainError::RuleNotFound(rule.id.clone()));
        }
        store.insert(rule.id.clone(), rule.clone());
        Ok(rule.clone())
    }

    async fn delete(&self, id: &str) -> Result<(), DomainError> {
        let mut store = self.store.lock().unwrap();
        store.remove(id);
        Ok(())
    }

    async fn get_by_id(&self, id: &str) -> Result<Option<Rule>, DomainError> {
        let store = self.store.lock().unwrap();
        Ok(store.get(id).cloned())
    }

    async fn list(
        &self,
        tenant_id: &str,
        filter_type: Option<RuleType>,
        active_only: bool,
        _pagination: Pagination,
    ) -> Result<(Vec<Rule>, PaginationResponse), DomainError> {
        let store = self.store.lock().unwrap();
        let mut rules: Vec<Rule> = store
            .values()
            .filter(|r| r.tenant_id == tenant_id)
            .filter(|r| !active_only || r.active)
            .filter(|r| {
                if let Some(ref ft) = filter_type {
                    r.rule_type == *ft
                } else {
                    true
                }
            })
            .cloned()
            .collect();
        rules.sort_by_key(|r| -r.priority);
        let total = rules.len() as i32;
        Ok((
            rules,
            PaginationResponse {
                total_count: total,
                has_more: false,
                ..Default::default()
            },
        ))
    }
}

#[derive(Default, Clone)]
pub struct InMemoryDecisionRepository {
    store: Arc<Mutex<Vec<Decision>>>,
}

#[async_trait]
impl DecisionRepository for InMemoryDecisionRepository {
    async fn save(&self, decision: &Decision) -> Result<(), DomainError> {
        let mut store = self.store.lock().unwrap();
        store.push(decision.clone());
        Ok(())
    }

    async fn get_by_id(&self, id: &str) -> Result<Option<Decision>, DomainError> {
        let store = self.store.lock().unwrap();
        Ok(store.iter().find(|d| d.id == id).cloned())
    }

    async fn list(
        &self,
        tenant_id: &str,
        filter: DecisionFilter,
        _pagination: Pagination,
    ) -> Result<(Vec<Decision>, PaginationResponse), DomainError> {
        let store = self.store.lock().unwrap();
        let decisions: Vec<Decision> = store
            .iter()
            .filter(|d| d.tenant_id == tenant_id)
            .filter(|d| {
                filter.decision.as_ref().map_or(true, |dec| {
                    format!("{:?}", d.result).to_uppercase() == dec.to_uppercase()
                })
            })
            .filter(|d| filter.start_time.map_or(true, |st| d.evaluated_at >= st))
            .filter(|d| filter.end_time.map_or(true, |et| d.evaluated_at <= et))
            .cloned()
            .collect();
        let total = decisions.len() as i32;
        Ok((
            decisions,
            PaginationResponse {
                total_count: total,
                has_more: false,
                ..Default::default()
            },
        ))
    }
}

#[derive(Default, Clone)]
pub struct InMemoryExceptionRepository {
    store: Arc<Mutex<HashMap<String, ExceptionGrant>>>,
}

#[async_trait]
impl ExceptionRepository for InMemoryExceptionRepository {
    async fn create(&self, grant: &ExceptionGrant) -> Result<ExceptionGrant, DomainError> {
        let mut store = self.store.lock().unwrap();
        store.insert(grant.id.clone(), grant.clone());
        Ok(grant.clone())
    }

    async fn revoke(&self, id: &str, _reason: &str) -> Result<(), DomainError> {
        let mut store = self.store.lock().unwrap();
        if let Some(grant) = store.get_mut(id) {
            grant.active = false;
            Ok(())
        } else {
            Err(DomainError::ExceptionNotFound(id.to_string()))
        }
    }

    async fn list(
        &self,
        tenant_id: &str,
        rule_id: Option<&str>,
        active_only: bool,
        _pagination: Pagination,
    ) -> Result<(Vec<ExceptionGrant>, PaginationResponse), DomainError> {
        let store = self.store.lock().unwrap();
        let grants: Vec<ExceptionGrant> = store
            .values()
            .filter(|g| g.tenant_id == tenant_id)
            .filter(|g| rule_id.map_or(true, |rid| g.rule_id == rid))
            .filter(|g| !active_only || g.is_active())
            .cloned()
            .collect();
        let total = grants.len() as i32;
        Ok((
            grants,
            PaginationResponse {
                total_count: total,
                has_more: false,
                ..Default::default()
            },
        ))
    }
}

#[derive(Default, Clone)]
pub struct InMemorySanctionsRepository {
    store: Arc<Mutex<Vec<SanctionsEntry>>>,
}

impl InMemorySanctionsRepository {
    pub fn with_entries(entries: Vec<SanctionsEntry>) -> Self {
        Self {
            store: Arc::new(Mutex::new(entries)),
        }
    }
}

#[async_trait]
impl SanctionsRepository for InMemorySanctionsRepository {
    async fn import(
        &self,
        list_source: &str,
        _list_version: &str,
        entries: Vec<SanctionsEntry>,
    ) -> Result<(u64, u64, u64), DomainError> {
        let mut store = self.store.lock().unwrap();
        let mut imported = 0u64;
        let mut updated = 0u64;
        let mut deactivated = 0u64;

        // Mark existing entries for this source as inactive
        for e in store.iter_mut() {
            if e.list_source == list_source && e.active {
                e.active = false;
                deactivated += 1;
            }
        }

        for entry in entries {
            if let Some(existing) = store.iter_mut().find(|e| e.id == entry.id) {
                *existing = entry;
                updated += 1;
            } else {
                store.push(entry);
                imported += 1;
            }
        }

        Ok((imported, updated, deactivated))
    }

    async fn search(
        &self,
        identifier: &str,
        list_source: Option<&str>,
        _min_confidence: u32,
    ) -> Result<Vec<SanctionsEntry>, DomainError> {
        let store = self.store.lock().unwrap();
        let matches: Vec<SanctionsEntry> = store
            .iter()
            .filter(|e| {
                e.identifier.to_lowercase() == identifier.to_lowercase()
                    || e.identifier.contains(identifier)
            })
            .filter(|e| list_source.map_or(true, |ls| e.list_source == ls))
            .filter(|e| e.active)
            .cloned()
            .collect();
        Ok(matches)
    }
}

#[derive(Default, Clone)]
pub struct InMemoryPolicySetRepository {
    store: Arc<Mutex<Vec<PolicySet>>>,
}

#[async_trait]
impl PolicySetRepository for InMemoryPolicySetRepository {
    async fn get_active(&self, tenant_id: &str) -> Result<Option<PolicySet>, DomainError> {
        let store = self.store.lock().unwrap();
        Ok(store
            .iter()
            .filter(|p| p.tenant_id == tenant_id)
            .max_by_key(|p| p.version)
            .cloned())
    }

    async fn activate(
        &self,
        tenant_id: &str,
        version: i64,
        activated_by: &str,
    ) -> Result<PolicySet, DomainError> {
        let mut store = self.store.lock().unwrap();
        let policy_set = PolicySet {
            id: uuid::Uuid::new_v4().to_string(),
            tenant_id: tenant_id.to_string(),
            version,
            rule_ids: vec![],
            activated_at: Utc::now(),
            activated_by: activated_by.to_string(),
            policy_set_hash: String::new(),
            channel_id: String::new(),
            chaincode_id: String::new(),
        };
        store.push(policy_set.clone());
        Ok(policy_set)
    }

    async fn list_history(
        &self,
        tenant_id: &str,
        _pagination: Pagination,
    ) -> Result<(Vec<PolicySet>, PaginationResponse), DomainError> {
        let store = self.store.lock().unwrap();
        let mut sets: Vec<PolicySet> = store
            .iter()
            .filter(|p| p.tenant_id == tenant_id)
            .cloned()
            .collect();
        sets.sort_by_key(|p| -p.version);
        let total = sets.len() as i32;
        Ok((
            sets,
            PaginationResponse {
                total_count: total,
                has_more: false,
                ..Default::default()
            },
        ))
    }
}

#[derive(Default, Clone)]
pub struct InMemoryMetricsStore {
    evaluations: Arc<Mutex<Vec<EvaluationRecord>>>,
}

#[derive(Clone)]
struct EvaluationRecord {
    tenant_id: String,
    rule_id: String,
    rule_name: String,
    decision: String,
    latency_micros: i64,
    cache_hit: bool,
    timestamp: chrono::DateTime<chrono::Utc>,
}

#[async_trait]
impl MetricsStore for InMemoryMetricsStore {
    async fn record_evaluation(
        &self,
        tenant_id: &str,
        rule_id: &str,
        rule_name: &str,
        decision: &str,
        latency_micros: i64,
        cache_hit: bool,
    ) -> Result<(), DomainError> {
        let mut store = self.evaluations.lock().unwrap();
        store.push(EvaluationRecord {
            tenant_id: tenant_id.to_string(),
            rule_id: rule_id.to_string(),
            rule_name: rule_name.to_string(),
            decision: decision.to_string(),
            latency_micros,
            cache_hit,
            timestamp: Utc::now(),
        });
        Ok(())
    }

    async fn get_metrics(
        &self,
        tenant_id: &str,
        start_time: Option<chrono::DateTime<chrono::Utc>>,
        end_time: Option<chrono::DateTime<chrono::Utc>>,
    ) -> Result<MetricsSnapshot, DomainError> {
        let store = self.evaluations.lock().unwrap();
        let filtered: Vec<_> = store
            .iter()
            .filter(|e| e.tenant_id == tenant_id)
            .filter(|e| start_time.map_or(true, |st| e.timestamp >= st))
            .filter(|e| end_time.map_or(true, |et| e.timestamp <= et))
            .cloned()
            .collect();

        let total = filtered.len() as u64;
        let allow_count = filtered.iter().filter(|e| e.decision == "ALLOW").count() as u64;
        let deny_count = filtered.iter().filter(|e| e.decision == "DENY").count() as u64;

        let latencies: Vec<f64> = filtered.iter().map(|e| e.latency_micros as f64).collect();
        let avg_latency = if !latencies.is_empty() {
            latencies.iter().sum::<f64>() / latencies.len() as f64
        } else {
            0.0
        };

        let mut sorted_latencies = latencies.clone();
        sorted_latencies.sort_by(|a, b| a.partial_cmp(b).unwrap());
        let p99 = if !sorted_latencies.is_empty() {
            let idx = ((sorted_latencies.len() as f64) * 0.99).ceil() as usize - 1;
            sorted_latencies[idx.max(0)]
        } else {
            0.0
        };

        let cache_hits = filtered.iter().filter(|e| e.cache_hit).count() as u64;
        let cache_hit_rate = if total > 0 {
            cache_hits as f64 / total as f64
        } else {
            0.0
        };

        let mut rule_stats: HashMap<String, (String, Vec<f64>, u64)> = HashMap::new();
        for e in &filtered {
            let entry = rule_stats
                .entry(e.rule_id.clone())
                .or_insert_with(|| (e.rule_name.clone(), vec![], 0));
            entry.1.push(e.latency_micros as f64);
            if e.decision == "DENY" {
                entry.2 += 1;
            }
        }

        let mut top_rules: Vec<RuleMetric> = rule_stats
            .into_iter()
            .map(|(rule_id, (rule_name, lats, deny_count))| RuleMetric {
                rule_id,
                rule_name,
                evaluation_count: lats.len() as u64,
                deny_count,
                avg_latency_micros: if !lats.is_empty() {
                    lats.iter().sum::<f64>() / lats.len() as f64
                } else {
                    0.0
                },
            })
            .collect();
        top_rules.sort_by(|a, b| b.evaluation_count.cmp(&a.evaluation_count));
        top_rules.truncate(10);

        Ok(MetricsSnapshot {
            total_evaluations: total,
            allow_count,
            deny_count,
            avg_latency_micros: avg_latency,
            p99_latency_micros: p99,
            cache_hit_rate,
            top_rules,
        })
    }
}

#[derive(Default, Clone)]
pub struct InMemoryFreezeRepository {
    store: Arc<Mutex<HashMap<String, EmergencyFreeze>>>,
}

#[async_trait]
impl FreezeRepository for InMemoryFreezeRepository {
    async fn create_freeze(&self, freeze: &EmergencyFreeze) -> Result<EmergencyFreeze, DomainError> {
        let mut store = self.store.lock().unwrap();
        store.insert(freeze.freeze_id.clone(), freeze.clone());
        Ok(freeze.clone())
    }

    async fn lift_freeze(&self, freeze_id: &str, _reason: &str) -> Result<(), DomainError> {
        let mut store = self.store.lock().unwrap();
        if let Some(freeze) = store.get_mut(freeze_id) {
            freeze.lifted_at = Some(Utc::now());
            Ok(())
        } else {
            Err(DomainError::FreezeNotFound(freeze_id.to_string()))
        }
    }

    async fn is_frozen(&self, scope: &str, scope_id: &str) -> Result<bool, DomainError> {
        let store = self.store.lock().unwrap();
        let now = Utc::now();
        Ok(store.values().any(|f| {
            f.scope == scope
                && f.scope_id == scope_id
                && f.effective_at <= now
                && f.expires_at >= now
                && f.lifted_at.is_none()
        }))
    }

    async fn get_by_freeze_id(&self, freeze_id: &str) -> Result<Option<EmergencyFreeze>, DomainError> {
        let store = self.store.lock().unwrap();
        Ok(store.get(freeze_id).cloned())
    }
}

#[derive(Default, Clone)]
pub struct InMemoryRateLimitStore {
    store: Arc<Mutex<HashMap<String, u64>>>,
}

#[async_trait]
impl RateLimitStore for InMemoryRateLimitStore {
    async fn increment_and_check(
        &self,
        scope_key: &str,
        _rule_id: &str,
        _window_seconds: u64,
        max_requests: u64,
    ) -> Result<bool, DomainError> {
        let mut store = self.store.lock().unwrap();
        let count = store.entry(scope_key.to_string()).or_insert(0);
        *count += 1;
        Ok(*count <= max_requests)
    }
}

#[derive(Default, Clone)]
pub struct InMemoryValueThresholdStore {
    store: Arc<Mutex<HashMap<String, u64>>>,
}

#[async_trait]
impl ValueThresholdStore for InMemoryValueThresholdStore {
    async fn get_daily_total(
        &self,
        identity_id: &str,
        rule_id: &str,
        currency_code: &str,
        date: &str,
    ) -> Result<u64, DomainError> {
        let store = self.store.lock().unwrap();
        let key = format!("{}:{}:{}:{}", identity_id, rule_id, currency_code, date);
        Ok(*store.get(&key).unwrap_or(&0))
    }

    async fn add_to_daily_total(
        &self,
        identity_id: &str,
        rule_id: &str,
        currency_code: &str,
        date: &str,
        amount: u64,
    ) -> Result<(), DomainError> {
        let mut store = self.store.lock().unwrap();
        let key = format!("{}:{}:{}:{}", identity_id, rule_id, currency_code, date);
        let total = store.entry(key).or_insert(0);
        *total += amount;
        Ok(())
    }
}
