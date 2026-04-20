use chrono::{DateTime, Utc};

#[derive(Debug, Clone)]
pub struct ExceptionGrant {
    pub id: String,
    pub rule_id: String,
    pub tenant_id: String,
    pub justification: String,
    pub valid_from: DateTime<Utc>,
    pub valid_until: DateTime<Utc>,
    pub granted_by: String,
    pub authorization_signature: Vec<u8>,
    pub active: bool,
    pub transaction_id: String,
    pub channel_id: String,
}

impl ExceptionGrant {
    pub fn is_active(&self) -> bool {
        let now = Utc::now();
        self.active && self.valid_from <= now && self.valid_until >= now
    }
}
