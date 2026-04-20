use chrono::{DateTime, Utc};

#[derive(Debug, Clone)]
pub struct OutboundRequest {
    pub id: String,
    pub channel_id: String,
    pub chaincode_id: String,
    pub transaction_id: String,
    pub callback_url: String,
    pub request_payload: Vec<u8>,
    pub request_signature: Vec<u8>,
    pub status: OutboundStatus,
    pub retry_count: i32,
    pub next_retry_at: Option<DateTime<Utc>>,
    pub delivered_at: Option<DateTime<Utc>>,
    pub delivery_confirmation: Vec<u8>,
    pub latency_ms: u64,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum OutboundStatus {
    Unspecified = 0,
    Pending = 1,
    Dispatched = 2,
    Delivered = 3,
    Failed = 4,
    Cancelled = 5,
}

impl OutboundStatus {
    pub fn from_i32(value: i32) -> Option<Self> {
        match value {
            0 => Some(Self::Unspecified),
            1 => Some(Self::Pending),
            2 => Some(Self::Dispatched),
            3 => Some(Self::Delivered),
            4 => Some(Self::Failed),
            5 => Some(Self::Cancelled),
            _ => None,
        }
    }

    pub fn as_i32(&self) -> i32 {
        *self as i32
    }
}
