use crate::domain::decision::Decision;
use crate::domain::exception::ExceptionGrant;
use crate::domain::policy_set::PolicySet;
use crate::domain::rule::{Rule, RuleConfig, RuleType};
use crate::domain::DomainError;
use crate::ports::{
    DecisionFilter, DecisionRepository, EmergencyFreeze, ExceptionRepository, FreezeRepository,
    MetricsStore, Pagination, PaginationResponse, PolicySetRepository, RateLimitStore,
    RuleRepository, SanctionsEntry, SanctionsRepository, ValueThresholdStore,
};
use async_trait::async_trait;
use chrono::{DateTime, Utc};
use sqlx::{PgPool, Row};
use std::collections::HashMap;

// ---------------------------------------------------------------------------
// PostgreSQL Rule Repository
// ---------------------------------------------------------------------------
pub struct PgRuleRepository {
    pool: PgPool,
}

impl PgRuleRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[derive(sqlx::FromRow)]
struct DbRule {
    id: String,
    tenant_id: String,
    rule_type: String,
    name: String,
    description: Option<String>,
    priority: i32,
    active: bool,
    configuration: serde_json::Value,
    created_at: DateTime<Utc>,
    created_by: String,
    updated_at: Option<DateTime<Utc>>,
    updated_by: Option<String>,
}

impl TryFrom<DbRule> for Rule {
    type Error = DomainError;

    fn try_from(db: DbRule) -> Result<Self, Self::Error> {
        let rule_type = match db.rule_type.as_str() {
            "RATE_LIMIT" => RuleType::RateLimit,
            "VALUE_THRESHOLD" => RuleType::ValueThreshold,
            "GEOGRAPHIC" => RuleType::Geographic,
            "TEMPORAL" => RuleType::Temporal,
            "SANCTIONS" => RuleType::Sanctions,
            "PAYLOAD_SIZE" => RuleType::PayloadSize,
            "COUNTERPARTY" => RuleType::Counterparty,
            "FUNCTION" => RuleType::Function,
            "READ_SET_PATTERN" => RuleType::ReadSetPattern,
            "WRITE_SET_SIZE" => RuleType::WriteSetSize,
            "ENDORSEMENT_POLICY" => RuleType::EndorsementPolicy,
            "COLLECTION_ACCESS" => RuleType::CollectionAccess,
            "PRIVATE_DATA_CONTENT" => RuleType::PrivateDataContent,
            _ => RuleType::Unspecified,
        };

        let configuration: RuleConfig = serde_json::from_value(db.configuration)
            .map_err(|e| DomainError::InvalidConfiguration(e.to_string()))?;

        Ok(Rule {
            id: db.id,
            tenant_id: db.tenant_id,
            rule_type,
            name: db.name,
            description: db.description.unwrap_or_default(),
            priority: db.priority,
            active: db.active,
            configuration,
            created_at: db.created_at,
            updated_at: db.updated_at.unwrap_or(db.created_at),
            created_by: db.created_by,
            updated_by: db.updated_by.unwrap_or_default(),
            channel_id: String::new(),
            chaincode_id: String::new(),
        })
    }
}

#[async_trait]
impl RuleRepository for PgRuleRepository {
    async fn create(&self, rule: &Rule) -> Result<Rule, DomainError> {
        let config_json = serde_json::to_value(&rule.configuration)
            .map_err(|e| DomainError::InvalidConfiguration(e.to_string()))?;

        // NOTE: sqlx::query! macro usage example (requires compile-time DB connection):
        // let row = sqlx::query!(
        //     r#"
        //     INSERT INTO policy.rules (tenant_id, rule_type, name, description, priority, active, configuration, created_by)
        //     VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        //     RETURNING id, tenant_id, rule_type, name, description, priority, active, configuration, created_at, created_by, updated_at, updated_by
        //     "#,
        //     rule.tenant_id,
        //     format!("{:?}", rule.rule_type).to_uppercase(),
        //     rule.name,
        //     rule.description,
        //     rule.priority,
        //     rule.active,
        //     config_json,
        //     rule.created_by
        // )
        // .fetch_one(&self.pool)
        // .await
        // .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        let db_rule: DbRule = sqlx::query_as(
            r#"
            INSERT INTO policy.rules (tenant_id, rule_type, name, description, priority, active, configuration, created_by)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
            RETURNING id, tenant_id, rule_type, name, description, priority, active, configuration, created_at, created_by, updated_at, updated_by
            "#,
        )
        .bind(&rule.tenant_id)
        .bind(format!("{:?}", rule.rule_type).to_uppercase())
        .bind(&rule.name)
        .bind(&rule.description)
        .bind(rule.priority)
        .bind(rule.active)
        .bind(config_json)
        .bind(&rule.created_by)
        .fetch_one(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        db_rule.try_into()
    }

    async fn update(&self, rule: &Rule) -> Result<Rule, DomainError> {
        let config_json = serde_json::to_value(&rule.configuration)
            .map_err(|e| DomainError::InvalidConfiguration(e.to_string()))?;

        let db_rule: DbRule = sqlx::query_as(
            r#"
            INSERT INTO policy.rules (id, tenant_id, rule_type, name, description, priority, active, configuration, created_by, version)
            SELECT id, tenant_id, rule_type, name, description, priority, active, configuration, created_by, version + 1
            FROM policy.rules WHERE id = $1
            RETURNING id, tenant_id, rule_type, name, description, priority, active, configuration, created_at, created_by, updated_at, updated_by
            "#,
        )
        .bind(&rule.id)
        .fetch_one(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        db_rule.try_into()
    }

    async fn delete(&self, id: &str) -> Result<(), DomainError> {
        sqlx::query("DELETE FROM policy.rules WHERE id = $1")
            .bind(id)
            .execute(&self.pool)
            .await
            .map_err(|e| DomainError::RepositoryError(e.to_string()))?;
        Ok(())
    }

    async fn get_by_id(&self, id: &str) -> Result<Option<Rule>, DomainError> {
        let db_rule: Option<DbRule> = sqlx::query_as(
            r#"
            SELECT id, tenant_id, rule_type, name, description, priority, active, configuration, created_at, created_by, updated_at, updated_by
            FROM policy.rules WHERE id = $1
            "#,
        )
        .bind(id)
        .fetch_optional(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        db_rule.map(|r| r.try_into()).transpose()
    }

    async fn list(
        &self,
        tenant_id: &str,
        filter_type: Option<RuleType>,
        active_only: bool,
        _pagination: Pagination,
    ) -> Result<(Vec<Rule>, PaginationResponse), DomainError> {
        let type_filter = filter_type.map(|t| format!("{:?}", t).to_uppercase());

        let rows: Vec<DbRule> = sqlx::query_as(
            r#"
            SELECT id, tenant_id, rule_type, name, description, priority, active, configuration, created_at, created_by, updated_at, updated_by
            FROM policy.rules
            WHERE tenant_id = $1 AND ($2::text IS NULL OR rule_type = $2) AND (NOT $3 OR active = true)
            ORDER BY priority DESC
            "#,
        )
        .bind(tenant_id)
        .bind(type_filter.as_ref())
        .bind(active_only)
        .fetch_all(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        let rules: Result<Vec<Rule>, _> = rows.into_iter().map(|r| r.try_into()).collect();
        let rules = rules?;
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

// ---------------------------------------------------------------------------
// PostgreSQL Decision Repository
// ---------------------------------------------------------------------------
pub struct PgDecisionRepository {
    pool: PgPool,
}

impl PgDecisionRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl DecisionRepository for PgDecisionRepository {
    async fn save(&self, decision: &Decision) -> Result<(), DomainError> {
        let decision_str = match decision.result {
            crate::domain::decision::DecisionResult::Allow => "ALLOW",
            crate::domain::decision::DecisionResult::Deny => "DENY",
            crate::domain::decision::DecisionResult::Escalate => "ESCALATE",
        };

        sqlx::query(
            r#"
            INSERT INTO policy.decisions (tenant_id, transaction_id, decision, violated_rule_id, violation_code, justification, evaluated_at, latency_micros, policy_set_version, cache_hit, channel_id, chaincode_id, function, evaluated_by, decision_hash)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
            "#,
        )
        .bind(&decision.tenant_id)
        .bind(&decision.transaction_id)
        .bind(decision_str)
        .bind(decision.violated_rule_id.as_ref())
        .bind(decision.violation_code.as_ref())
        .bind(decision.justification.as_ref())
        .bind(decision.evaluated_at)
        .bind(decision.latency_micros)
        .bind(&decision.policy_set_version)
        .bind(decision.cache_hit)
        .bind(&decision.channel_id)
        .bind(&decision.chaincode_id)
        .bind(&decision.function)
        .bind(&decision.evaluated_by)
        .bind(hex::decode(&decision.decision_hash).unwrap_or_default())
        .execute(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        Ok(())
    }

    async fn get_by_id(&self, id: &str) -> Result<Option<Decision>, DomainError> {
        let row = sqlx::query(
            r#"
            SELECT id, tenant_id, transaction_id, decision, violated_rule_id, violation_code, justification, evaluated_at, latency_micros, policy_set_version, cache_hit, channel_id, chaincode_id, function, evaluated_by
            FROM policy.decisions
            WHERE id = $1
            "#,
        )
        .bind(id)
        .fetch_optional(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        if let Some(row) = row {
            let decision_str: String = row.try_get("decision").unwrap_or_default();
            let result = match decision_str.as_str() {
                "ALLOW" => crate::domain::decision::DecisionResult::Allow,
                "DENY" => crate::domain::decision::DecisionResult::Deny,
                _ => crate::domain::decision::DecisionResult::Escalate,
            };
            Ok(Some(Decision {
                id: row.try_get("id").unwrap_or_default(),
                tenant_id: row.try_get("tenant_id").unwrap_or_default(),
                transaction_id: row.try_get("transaction_id").unwrap_or_default(),
                result,
                violated_rule_id: row.try_get("violated_rule_id").ok(),
                violation_code: row.try_get("violation_code").ok(),
                justification: row.try_get("justification").ok(),
                evaluated_at: row.try_get("evaluated_at").unwrap_or_else(|_| chrono::Utc::now()),
                latency_micros: row.try_get("latency_micros").unwrap_or(0),
                cache_hit: row.try_get("cache_hit").unwrap_or(false),
                policy_set_version: row.try_get("policy_set_version").unwrap_or_default(),
                decision_hash: String::new(),
                channel_id: row.try_get("channel_id").unwrap_or_default(),
                chaincode_id: row.try_get("chaincode_id").unwrap_or_default(),
                function: row.try_get("function").unwrap_or_default(),
                evaluated_by: row.try_get("evaluated_by").unwrap_or_default(),
                evaluation_context_hash: String::new(),
            }))
        } else {
            Ok(None)
        }
    }

    async fn list(
        &self,
        tenant_id: &str,
        filter: DecisionFilter,
        _pagination: Pagination,
    ) -> Result<(Vec<Decision>, PaginationResponse), DomainError> {
        let rows = sqlx::query(
            r#"
            SELECT tenant_id, transaction_id, decision, violated_rule_id, violation_code, justification, evaluated_at, latency_micros, policy_set_version, cache_hit, channel_id, chaincode_id, function, evaluated_by
            FROM policy.decisions
            WHERE tenant_id = $1
              AND ($2::text IS NULL OR decision = $2)
              AND ($3::timestamptz IS NULL OR evaluated_at >= $3)
              AND ($4::timestamptz IS NULL OR evaluated_at <= $4)
            ORDER BY evaluated_at DESC
            "#,
        )
        .bind(tenant_id)
        .bind(filter.decision.as_ref())
        .bind(filter.start_time)
        .bind(filter.end_time)
        .fetch_all(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        let mut decisions = Vec::new();
        for row in rows {
            let decision_str: String = row.try_get("decision").unwrap_or_default();
            let result = match decision_str.as_str() {
                "ALLOW" => crate::domain::decision::DecisionResult::Allow,
                "DENY" => crate::domain::decision::DecisionResult::Deny,
                "ESCALATE" => crate::domain::decision::DecisionResult::Escalate,
                _ => crate::domain::decision::DecisionResult::Allow,
            };

            decisions.push(Decision {
                id: String::new(),
                tenant_id: row.try_get("tenant_id").unwrap_or_default(),
                transaction_id: row.try_get("transaction_id").unwrap_or_default(),
                result,
                violated_rule_id: row.try_get("violated_rule_id").ok(),
                violation_code: row.try_get("violation_code").ok(),
                justification: row.try_get("justification").ok(),
                evaluated_at: row.try_get("evaluated_at").unwrap_or_else(|_| Utc::now()),
                latency_micros: row.try_get("latency_micros").unwrap_or(0),
                cache_hit: row.try_get("cache_hit").unwrap_or(false),
                policy_set_version: row.try_get("policy_set_version").unwrap_or_default(),
                decision_hash: String::new(),
                channel_id: row.try_get("channel_id").unwrap_or_default(),
                chaincode_id: row.try_get("chaincode_id").unwrap_or_default(),
                function: row.try_get("function").unwrap_or_default(),
                evaluated_by: row.try_get("evaluated_by").unwrap_or_default(),
                evaluation_context_hash: String::new(),
            });
        }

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

// ---------------------------------------------------------------------------
// PostgreSQL Exception Repository
// ---------------------------------------------------------------------------
pub struct PgExceptionRepository {
    pool: PgPool,
}

impl PgExceptionRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[derive(sqlx::FromRow)]
struct DbException {
    id: String,
    rule_id: String,
    tenant_id: String,
    justification: String,
    valid_from: DateTime<Utc>,
    valid_until: DateTime<Utc>,
    granted_by: String,
    authorization_signature: Option<Vec<u8>>,
    active: bool,
    transaction_id: Option<String>,
    channel_id: Option<String>,
}

impl From<DbException> for ExceptionGrant {
    fn from(db: DbException) -> Self {
        Self {
            id: db.id,
            rule_id: db.rule_id,
            tenant_id: db.tenant_id,
            justification: db.justification,
            valid_from: db.valid_from,
            valid_until: db.valid_until,
            granted_by: db.granted_by,
            authorization_signature: db.authorization_signature.unwrap_or_default(),
            active: db.active,
            transaction_id: db.transaction_id.unwrap_or_default(),
            channel_id: db.channel_id.unwrap_or_default(),
        }
    }
}

#[async_trait]
impl ExceptionRepository for PgExceptionRepository {
    async fn create(&self, grant: &ExceptionGrant) -> Result<ExceptionGrant, DomainError> {
        let db: DbException = sqlx::query_as(
            r#"
            INSERT INTO policy.exceptions (rule_id, tenant_id, justification, valid_from, valid_until, granted_by, authorization_signature, active, transaction_id, channel_id)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
            RETURNING id, rule_id, tenant_id, justification, valid_from, valid_until, granted_by, authorization_signature, active, transaction_id, channel_id
            "#,
        )
        .bind(&grant.rule_id)
        .bind(&grant.tenant_id)
        .bind(&grant.justification)
        .bind(grant.valid_from)
        .bind(grant.valid_until)
        .bind(&grant.granted_by)
        .bind(&grant.authorization_signature)
        .bind(grant.active)
        .bind(&grant.transaction_id)
        .bind(&grant.channel_id)
        .fetch_one(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        Ok(db.into())
    }

    async fn revoke(&self, id: &str, _reason: &str) -> Result<(), DomainError> {
        sqlx::query("UPDATE policy.exceptions SET active = false WHERE id = $1")
            .bind(id)
            .execute(&self.pool)
            .await
            .map_err(|e| DomainError::RepositoryError(e.to_string()))?;
        Ok(())
    }

    async fn list(
        &self,
        tenant_id: &str,
        rule_id: Option<&str>,
        active_only: bool,
        _pagination: Pagination,
    ) -> Result<(Vec<ExceptionGrant>, PaginationResponse), DomainError> {
        let rows: Vec<DbException> = sqlx::query_as(
            r#"
            SELECT id, rule_id, tenant_id, justification, valid_from, valid_until, granted_by, authorization_signature, active, transaction_id, channel_id
            FROM policy.exceptions
            WHERE tenant_id = $1 AND ($2::text IS NULL OR rule_id = $2) AND (NOT $3 OR active = true)
            "#,
        )
        .bind(tenant_id)
        .bind(rule_id)
        .bind(active_only)
        .fetch_all(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        let grants: Vec<ExceptionGrant> = rows.into_iter().map(Into::into).collect();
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

// ---------------------------------------------------------------------------
// PostgreSQL Sanctions Repository
// ---------------------------------------------------------------------------
pub struct PgSanctionsRepository {
    pool: PgPool,
}

impl PgSanctionsRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl SanctionsRepository for PgSanctionsRepository {
    async fn import(
        &self,
        list_source: &str,
        list_version: &str,
        entries: Vec<SanctionsEntry>,
    ) -> Result<(u64, u64, u64), DomainError> {
        let mut tx = self.pool.begin().await.map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        // Deactivate existing entries for this source
        let deactivated = sqlx::query("UPDATE policy.sanctions SET active = false WHERE list_source = $1")
            .bind(list_source)
            .execute(&mut *tx)
            .await
            .map_err(|e| DomainError::RepositoryError(e.to_string()))?
            .rows_affected();

        let mut imported = 0u64;
        let mut updated = 0u64;

        for entry in entries {
            let existing: Option<(String,)> = sqlx::query_as("SELECT id FROM policy.sanctions WHERE id = $1")
                .bind(&entry.id)
                .fetch_optional(&mut *tx)
                .await
                .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

            let metadata_json = serde_json::to_value(&entry.metadata)
                .map_err(|e| DomainError::InvalidConfiguration(e.to_string()))?;

            if existing.is_some() {
                sqlx::query(
                    "UPDATE policy.sanctions SET identifier = $1, identifier_type = $2, list_source = $3, list_category = $4, active = $5, metadata = $6, list_version = $7 WHERE id = $8"
                )
                .bind(&entry.identifier)
                .bind(&entry.identifier_type)
                .bind(&entry.list_source)
                .bind(&entry.list_category)
                .bind(entry.active)
                .bind(metadata_json)
                .bind(list_version)
                .bind(&entry.id)
                .execute(&mut *tx)
                .await
                .map_err(|e| DomainError::RepositoryError(e.to_string()))?;
                updated += 1;
            } else {
                sqlx::query(
                    "INSERT INTO policy.sanctions (id, identifier, identifier_type, list_source, list_category, active, metadata, list_version) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)"
                )
                .bind(&entry.id)
                .bind(&entry.identifier)
                .bind(&entry.identifier_type)
                .bind(&entry.list_source)
                .bind(&entry.list_category)
                .bind(entry.active)
                .bind(metadata_json)
                .bind(list_version)
                .execute(&mut *tx)
                .await
                .map_err(|e| DomainError::RepositoryError(e.to_string()))?;
                imported += 1;
            }
        }

        tx.commit().await.map_err(|e| DomainError::RepositoryError(e.to_string()))?;
        Ok((imported, updated, deactivated))
    }

    async fn search(
        &self,
        identifier: &str,
        list_source: Option<&str>,
        _min_confidence: u32,
    ) -> Result<Vec<SanctionsEntry>, DomainError> {
        let rows = sqlx::query(
            r#"
            SELECT id, identifier, identifier_type, list_source, list_category, active, metadata
            FROM policy.sanctions
            WHERE identifier ILIKE $1 AND ($2::text IS NULL OR list_source = $2) AND active = true
            "#,
        )
        .bind(format!("%{}%", identifier))
        .bind(list_source)
        .fetch_all(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        let mut entries = Vec::new();
        for row in rows {
            let metadata_json: serde_json::Value = row.try_get("metadata").unwrap_or_default();
            let metadata: HashMap<String, String> =
                serde_json::from_value(metadata_json).unwrap_or_default();
            entries.push(SanctionsEntry {
                id: row.try_get("id").unwrap_or_default(),
                identifier: row.try_get("identifier").unwrap_or_default(),
                identifier_type: row.try_get("identifier_type").unwrap_or_default(),
                list_source: row.try_get("list_source").unwrap_or_default(),
                list_category: row.try_get("list_category").unwrap_or_default(),
                active: row.try_get("active").unwrap_or(true),
                metadata,
            });
        }
        Ok(entries)
    }
}

// ---------------------------------------------------------------------------
// PostgreSQL Freeze Repository
// ---------------------------------------------------------------------------
pub struct PgFreezeRepository {
    pool: PgPool,
}

impl PgFreezeRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[derive(sqlx::FromRow)]
struct DbFreeze {
    id: String,
    freeze_id: String,
    scope: String,
    scope_id: String,
    reason: String,
    authorized_by: String,
    effective_at: DateTime<Utc>,
    expires_at: Option<DateTime<Utc>>,
    lifted_at: Option<DateTime<Utc>>,
    lifted_by: Option<String>,
    lift_reason: Option<String>,
    active: bool,
}

impl From<DbFreeze> for EmergencyFreeze {
    fn from(db: DbFreeze) -> Self {
        Self {
            id: db.id,
            freeze_id: db.freeze_id,
            scope: db.scope,
            scope_id: db.scope_id,
            reason: db.reason,
            authorized_by: db.authorized_by,
            effective_at: db.effective_at,
            expires_at: db.expires_at.unwrap_or_else(|| db.effective_at + chrono::Duration::hours(24)),
            lifted_at: db.lifted_at,
            lifted_by: db.lifted_by,
            lift_reason: db.lift_reason,
        }
    }
}

#[async_trait]
impl FreezeRepository for PgFreezeRepository {
    async fn create_freeze(&self, freeze: &EmergencyFreeze) -> Result<EmergencyFreeze, DomainError> {
        let db: DbFreeze = sqlx::query_as(
            r#"
            INSERT INTO policy.emergency_freeze_log (freeze_id, scope, scope_id, reason, authorized_by, effective_at, expires_at, active)
            VALUES ($1, $2, $3, $4, $5, $6, $7, true)
            RETURNING id, freeze_id, scope, scope_id, reason, authorized_by, effective_at, expires_at, lifted_at, lifted_by, lift_reason, active
            "#,
        )
        .bind(&freeze.freeze_id)
        .bind(&freeze.scope)
        .bind(&freeze.scope_id)
        .bind(&freeze.reason)
        .bind(&freeze.authorized_by)
        .bind(freeze.effective_at)
        .bind(freeze.expires_at)
        .fetch_one(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        Ok(db.into())
    }

    async fn lift_freeze(&self, freeze_id: &str, reason: &str) -> Result<(), DomainError> {
        sqlx::query(
            r#"
            UPDATE policy.emergency_freeze_log
            SET lifted_at = now(), lifted_by = 'system', lift_reason = $1, active = false
            WHERE freeze_id = $2
            "#,
        )
        .bind(reason)
        .bind(freeze_id)
        .execute(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;
        Ok(())
    }

    async fn is_frozen(&self, scope: &str, scope_id: &str) -> Result<bool, DomainError> {
        let row = sqlx::query(
            r#"
            SELECT EXISTS(
                SELECT 1 FROM policy.emergency_freeze_log
                WHERE scope = $1 AND scope_id = $2 AND active = true
                AND effective_at <= now() AND (expires_at IS NULL OR expires_at >= now())
                AND lifted_at IS NULL
            ) as frozen
            "#,
        )
        .bind(scope)
        .bind(scope_id)
        .fetch_one(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        let frozen: bool = row.try_get("frozen").unwrap_or(false);
        Ok(frozen)
    }

    async fn get_by_freeze_id(&self, freeze_id: &str) -> Result<Option<EmergencyFreeze>, DomainError> {
        let db: Option<DbFreeze> = sqlx::query_as(
            r#"
            SELECT id, freeze_id, scope, scope_id, reason, authorized_by, effective_at, expires_at, lifted_at, lifted_by, lift_reason, active
            FROM policy.emergency_freeze_log
            WHERE freeze_id = $1
            "#,
        )
        .bind(freeze_id)
        .fetch_optional(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        Ok(db.map(Into::into))
    }
}

// ---------------------------------------------------------------------------
// PostgreSQL Rate Limit Store
// ---------------------------------------------------------------------------
pub struct PgRateLimitStore {
    pool: PgPool,
}

impl PgRateLimitStore {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl RateLimitStore for PgRateLimitStore {
    async fn increment_and_check(
        &self,
        scope_key: &str,
        rule_id: &str,
        window_seconds: u64,
        max_requests: u64,
    ) -> Result<bool, DomainError> {
        let now = Utc::now();
        let window_end = now + chrono::Duration::seconds(window_seconds as i64);

        let row = sqlx::query(
            r#"
            INSERT INTO policy.rate_limit_windows (tenant_id, rule_id, scope_key, window_start, window_end, request_count)
            VALUES ('', $1, $2, $3, $4, 1)
            ON CONFLICT (tenant_id, rule_id, scope_key, window_end) DO UPDATE
            SET request_count = policy.rate_limit_windows.request_count + 1
            RETURNING request_count
            "#,
        )
        .bind(rule_id)
        .bind(scope_key)
        .bind(now)
        .bind(window_end)
        .fetch_one(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        let count: i64 = row.try_get("request_count").unwrap_or(0);
        Ok(count as u64 <= max_requests)
    }
}

// ---------------------------------------------------------------------------
// PostgreSQL Value Threshold Store
// ---------------------------------------------------------------------------
pub struct PgValueThresholdStore {
    pool: PgPool,
}

impl PgValueThresholdStore {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl ValueThresholdStore for PgValueThresholdStore {
    async fn get_daily_total(
        &self,
        identity_id: &str,
        rule_id: &str,
        currency_code: &str,
        date: &str,
    ) -> Result<u64, DomainError> {
        let row = sqlx::query(
            r#"
            SELECT daily_total FROM policy.value_threshold_ledger
            WHERE identity_id = $1 AND rule_id = $2 AND currency_code = $3 AND date = $4
            "#,
        )
        .bind(identity_id)
        .bind(rule_id)
        .bind(currency_code)
        .bind(date)
        .fetch_optional(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        match row {
            Some(r) => {
                let total: i64 = r.try_get("daily_total").unwrap_or(0);
                Ok(total as u64)
            }
            None => Ok(0),
        }
    }

    async fn add_to_daily_total(
        &self,
        identity_id: &str,
        rule_id: &str,
        currency_code: &str,
        date: &str,
        amount: u64,
    ) -> Result<(), DomainError> {
        sqlx::query(
            r#"
            INSERT INTO policy.value_threshold_ledger (tenant_id, rule_id, identity_id, currency_code, date, daily_total)
            VALUES ('', $1, $2, $3, $4, $5)
            ON CONFLICT (tenant_id, rule_id, identity_id, currency_code, date) DO UPDATE
            SET daily_total = policy.value_threshold_ledger.daily_total + EXCLUDED.daily_total,
                last_updated = now()
            "#,
        )
        .bind(rule_id)
        .bind(identity_id)
        .bind(currency_code)
        .bind(date)
        .bind(amount as i64)
        .execute(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;
        Ok(())
    }
}

// ---------------------------------------------------------------------------
// PostgreSQL Policy Set Repository
// ---------------------------------------------------------------------------
pub struct PgPolicySetRepository {
    pool: PgPool,
}

impl PgPolicySetRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl PolicySetRepository for PgPolicySetRepository {
    async fn get_active(&self, tenant_id: &str) -> Result<Option<PolicySet>, DomainError> {
        let row = sqlx::query(
            r#"
            SELECT id, tenant_id, version, rule_ids, activated_at, activated_by, policy_set_hash, channel_id, chaincode_id
            FROM policy.policy_sets
            WHERE tenant_id = $1
            ORDER BY version DESC
            LIMIT 1
            "#,
        )
        .bind(tenant_id)
        .fetch_optional(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        Ok(row.map(|r| PolicySet {
            id: r.try_get("id").unwrap_or_default(),
            tenant_id: r.try_get("tenant_id").unwrap_or_default(),
            version: r.try_get::<i64, _>("version").unwrap_or(0),
            rule_ids: r.try_get::<Vec<String>, _>("rule_ids").unwrap_or_default(),
            activated_at: r.try_get("activated_at").unwrap_or_else(|_| chrono::Utc::now()),
            activated_by: r.try_get("activated_by").unwrap_or_default(),
            policy_set_hash: r.try_get("policy_set_hash").unwrap_or_default(),
            channel_id: r.try_get("channel_id").unwrap_or_default(),
            chaincode_id: r.try_get("chaincode_id").unwrap_or_default(),
        }))
    }

    async fn activate(
        &self,
        tenant_id: &str,
        version: i64,
        activated_by: &str,
    ) -> Result<PolicySet, DomainError> {
        let policy_set = PolicySet {
            id: uuid::Uuid::new_v4().to_string(),
            tenant_id: tenant_id.to_string(),
            version,
            rule_ids: vec![],
            activated_at: chrono::Utc::now(),
            activated_by: activated_by.to_string(),
            policy_set_hash: String::new(),
            channel_id: String::new(),
            chaincode_id: String::new(),
        };

        sqlx::query(
            r#"
            INSERT INTO policy.policy_sets (id, tenant_id, version, rule_ids, activated_at, activated_by, policy_set_hash, channel_id, chaincode_id)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
            "#,
        )
        .bind(&policy_set.id)
        .bind(&policy_set.tenant_id)
        .bind(policy_set.version)
        .bind(&policy_set.rule_ids)
        .bind(policy_set.activated_at)
        .bind(&policy_set.activated_by)
        .bind(&policy_set.policy_set_hash)
        .bind(&policy_set.channel_id)
        .bind(&policy_set.chaincode_id)
        .execute(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        Ok(policy_set)
    }

    async fn list_history(
        &self,
        tenant_id: &str,
        _pagination: Pagination,
    ) -> Result<(Vec<PolicySet>, PaginationResponse), DomainError> {
        let rows = sqlx::query(
            r#"
            SELECT id, tenant_id, version, rule_ids, activated_at, activated_by, policy_set_hash, channel_id, chaincode_id
            FROM policy.policy_sets
            WHERE tenant_id = $1
            ORDER BY version DESC
            "#,
        )
        .bind(tenant_id)
        .fetch_all(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;

        let sets: Vec<PolicySet> = rows
            .into_iter()
            .map(|r| PolicySet {
                id: r.try_get("id").unwrap_or_default(),
                tenant_id: r.try_get("tenant_id").unwrap_or_default(),
                version: r.try_get::<i64, _>("version").unwrap_or(0),
                rule_ids: r.try_get::<Vec<String>, _>("rule_ids").unwrap_or_default(),
                activated_at: r.try_get("activated_at").unwrap_or_else(|_| chrono::Utc::now()),
                activated_by: r.try_get("activated_by").unwrap_or_default(),
                policy_set_hash: r.try_get("policy_set_hash").unwrap_or_default(),
                channel_id: r.try_get("channel_id").unwrap_or_default(),
                chaincode_id: r.try_get("chaincode_id").unwrap_or_default(),
            })
            .collect();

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

// ---------------------------------------------------------------------------
// PostgreSQL Metrics Store
// ---------------------------------------------------------------------------
pub struct PgMetricsStore {
    pool: PgPool,
}

impl PgMetricsStore {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }
}

#[async_trait]
impl MetricsStore for PgMetricsStore {
    async fn record_evaluation(
        &self,
        tenant_id: &str,
        rule_id: &str,
        rule_name: &str,
        decision: &str,
        latency_micros: i64,
        cache_hit: bool,
    ) -> Result<(), DomainError> {
        sqlx::query(
            r#"
            INSERT INTO policy.evaluation_metrics (tenant_id, rule_id, rule_name, decision, latency_micros, cache_hit)
            VALUES ($1, $2, $3, $4, $5, $6)
            "#,
        )
        .bind(tenant_id)
        .bind(rule_id)
        .bind(rule_name)
        .bind(decision)
        .bind(latency_micros)
        .bind(cache_hit)
        .execute(&self.pool)
        .await
        .map_err(|e| DomainError::RepositoryError(e.to_string()))?;
        Ok(())
    }

    async fn get_metrics(
        &self,
        tenant_id: &str,
        start_time: Option<chrono::DateTime<chrono::Utc>>,
        end_time: Option<chrono::DateTime<chrono::Utc>>,
    ) -> Result<crate::ports::MetricsSnapshot, DomainError> {
        let total_evaluations: i64 = sqlx::query_scalar(
            r#"
            SELECT COUNT(*) FROM policy.evaluation_metrics
            WHERE tenant_id = $1 AND ($2::timestamptz IS NULL OR created_at >= $2) AND ($3::timestamptz IS NULL OR created_at <= $3)
            "#,
        )
        .bind(tenant_id)
        .bind(start_time)
        .bind(end_time)
        .fetch_one(&self.pool)
        .await
        .unwrap_or(0);

        let allow_count: i64 = sqlx::query_scalar(
            r#"
            SELECT COUNT(*) FROM policy.evaluation_metrics
            WHERE tenant_id = $1 AND decision = 'ALLOW' AND ($2::timestamptz IS NULL OR created_at >= $2) AND ($3::timestamptz IS NULL OR created_at <= $3)
            "#,
        )
        .bind(tenant_id)
        .bind(start_time)
        .bind(end_time)
        .fetch_one(&self.pool)
        .await
        .unwrap_or(0);

        let deny_count: i64 = sqlx::query_scalar(
            r#"
            SELECT COUNT(*) FROM policy.evaluation_metrics
            WHERE tenant_id = $1 AND decision = 'DENY' AND ($2::timestamptz IS NULL OR created_at >= $2) AND ($3::timestamptz IS NULL OR created_at <= $3)
            "#,
        )
        .bind(tenant_id)
        .bind(start_time)
        .bind(end_time)
        .fetch_one(&self.pool)
        .await
        .unwrap_or(0);

        let avg_latency: Option<f64> = sqlx::query_scalar(
            r#"
            SELECT AVG(latency_micros)::float8 FROM policy.evaluation_metrics
            WHERE tenant_id = $1 AND ($2::timestamptz IS NULL OR created_at >= $2) AND ($3::timestamptz IS NULL OR created_at <= $3)
            "#,
        )
        .bind(tenant_id)
        .bind(start_time)
        .bind(end_time)
        .fetch_one(&self.pool)
        .await
        .ok()
        .flatten();

        let cache_hits: i64 = sqlx::query_scalar(
            r#"
            SELECT COUNT(*) FROM policy.evaluation_metrics
            WHERE tenant_id = $1 AND cache_hit = true AND ($2::timestamptz IS NULL OR created_at >= $2) AND ($3::timestamptz IS NULL OR created_at <= $3)
            "#,
        )
        .bind(tenant_id)
        .bind(start_time)
        .bind(end_time)
        .fetch_one(&self.pool)
        .await
        .unwrap_or(0);

        let total = total_evaluations as u64;
        let cache_hit_rate = if total > 0 { cache_hits as f64 / total as f64 } else { 0.0 };

        // Top rules
        let rows = sqlx::query(
            r#"
            SELECT rule_id, rule_name, COUNT(*) as eval_count, COUNT(*) FILTER (WHERE decision = 'DENY') as deny_count, AVG(latency_micros)::float8 as avg_lat
            FROM policy.evaluation_metrics
            WHERE tenant_id = $1 AND ($2::timestamptz IS NULL OR created_at >= $2) AND ($3::timestamptz IS NULL OR created_at <= $3)
            GROUP BY rule_id, rule_name
            ORDER BY eval_count DESC
            LIMIT 10
            "#,
        )
        .bind(tenant_id)
        .bind(start_time)
        .bind(end_time)
        .fetch_all(&self.pool)
        .await
        .unwrap_or_default();

        let top_rules: Vec<crate::ports::RuleMetric> = rows
            .into_iter()
            .map(|r| crate::ports::RuleMetric {
                rule_id: r.try_get("rule_id").unwrap_or_default(),
                rule_name: r.try_get("rule_name").unwrap_or_default(),
                evaluation_count: r.try_get::<i64, _>("eval_count").unwrap_or(0) as u64,
                deny_count: r.try_get::<i64, _>("deny_count").unwrap_or(0) as u64,
                avg_latency_micros: r.try_get::<f64, _>("avg_lat").unwrap_or(0.0),
            })
            .collect();

        Ok(crate::ports::MetricsSnapshot {
            total_evaluations: total,
            allow_count: allow_count as u64,
            deny_count: deny_count as u64,
            avg_latency_micros: avg_latency.unwrap_or(0.0),
            p99_latency_micros: 0.0, // Would need percentile query
            cache_hit_rate,
            top_rules,
        })
    }
}
