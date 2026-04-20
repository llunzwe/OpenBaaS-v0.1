use chrono::{DateTime, Utc};

#[derive(Debug, Clone)]
pub struct IngestionLog {
    pub id: String,
    pub source_id: String,
    pub sequence: i64,
    pub status: IngestionStatus,
    pub failure_reason: String,
    pub transaction_id: String,
    pub payload_hash: Vec<u8>,
    pub target_channel: String,
    pub target_chaincode: String,
    pub latency_ms: u64,
    pub ingested_at: DateTime<Utc>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum IngestionStatus {
    Unspecified = 0,
    Success = 1,
    Failed = 2,
    Rejected = 3,
    Duplicate = 4,
    OutOfOrder = 5,
}

impl IngestionStatus {
    pub fn from_i32(value: i32) -> Option<Self> {
        match value {
            0 => Some(Self::Unspecified),
            1 => Some(Self::Success),
            2 => Some(Self::Failed),
            3 => Some(Self::Rejected),
            4 => Some(Self::Duplicate),
            5 => Some(Self::OutOfOrder),
            _ => None,
        }
    }

    pub fn as_i32(&self) -> i32 {
        *self as i32
    }
}
