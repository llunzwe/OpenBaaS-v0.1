use chrono::{DateTime, Utc};
use sha2::{Digest, Sha256};

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DecisionResult {
    Allow,
    Deny,
    Escalate,
}

#[derive(Debug, Clone)]
pub struct Decision {
    pub id: String,
    pub tenant_id: String,
    pub transaction_id: String,
    pub result: DecisionResult,
    pub violated_rule_id: Option<String>,
    pub violation_code: Option<String>,
    pub justification: Option<String>,
    pub evaluated_at: DateTime<Utc>,
    pub latency_micros: i64,
    pub cache_hit: bool,
    pub policy_set_version: String,
    pub decision_hash: String,
    pub channel_id: String,
    pub chaincode_id: String,
    pub function: String,
    pub evaluated_by: String,
    pub evaluation_context_hash: String,
}

impl Decision {
    pub fn compute_hash(&self) -> String {
        let mut hasher = Sha256::new();
        hasher.update(self.tenant_id.as_bytes());
        hasher.update(self.transaction_id.as_bytes());
        hasher.update(format!("{:?}", self.result).as_bytes());
        hasher.update(self.violated_rule_id.as_deref().unwrap_or("").as_bytes());
        hasher.update(self.violation_code.as_deref().unwrap_or("").as_bytes());
        hasher.update(self.justification.as_deref().unwrap_or("").as_bytes());
        hasher.update(self.evaluated_at.to_rfc3339().as_bytes());
        hasher.update(self.policy_set_version.as_bytes());
        hasher.update(self.channel_id.as_bytes());
        hasher.update(self.chaincode_id.as_bytes());
        hasher.update(self.function.as_bytes());
        hasher.update(self.evaluated_by.as_bytes());
        hex::encode(hasher.finalize())
    }

    pub fn finalize_hash(&mut self) {
        self.decision_hash = self.compute_hash();
    }
}

impl Default for DecisionResult {
    fn default() -> Self {
        Self::Allow
    }
}
