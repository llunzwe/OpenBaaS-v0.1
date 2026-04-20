use chrono::{DateTime, Utc};

#[derive(Debug, Clone)]
pub struct SequenceLedger {
    pub source_id: String,
    pub channel_id: String,
    pub last_sequence: i64,
    pub last_payload_hash: Vec<u8>,
    pub last_injected_at: Option<DateTime<Utc>>,
    pub gap_count: i64,
}

#[derive(Debug, Clone)]
pub struct SequenceGap {
    pub id: String,
    pub source_id: String,
    pub channel_id: String,
    pub expected_sequence: i64,
    pub actual_sequence: i64,
    pub gap_size: i64,
    pub status: GapStatus,
    pub detected_at: DateTime<Utc>,
    pub resolved_at: Option<DateTime<Utc>>,
    pub resolution_type: String,
    pub resolution_tx_id: String,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum GapStatus {
    Unspecified = 0,
    Open = 1,
    Resolved = 2,
    SourceSuspended = 3,
}

impl GapStatus {
    pub fn from_i32(value: i32) -> Option<Self> {
        match value {
            0 => Some(Self::Unspecified),
            1 => Some(Self::Open),
            2 => Some(Self::Resolved),
            3 => Some(Self::SourceSuspended),
            _ => None,
        }
    }

    pub fn as_i32(&self) -> i32 {
        *self as i32
    }
}
