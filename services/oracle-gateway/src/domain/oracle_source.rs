use chrono::{DateTime, Utc};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct OracleSource {
    pub id: String,
    pub name: String,
    pub endpoint: String,
    pub source_type: OracleSourceType,
    pub public_key: Vec<u8>,
    pub status: OracleSourceStatus,
    pub signature_scheme: SignatureScheme,
    pub rate_limit_per_second: u64,
    pub registered_at: DateTime<Utc>,
    pub last_heartbeat: Option<DateTime<Utc>>,
    pub registered_by: String,
    pub description: String,
    pub authorized_channels: Vec<String>,
    pub authorized_chaincodes: Vec<String>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum OracleSourceType {
    Unspecified = 0,
    Payment = 1,
    MarketData = 2,
    Iot = 3,
    Kyc = 4,
    Weather = 5,
    Legal = 6,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum OracleSourceStatus {
    Unspecified = 0,
    Active = 1,
    Suspended = 2,
    Revoked = 3,
    PendingVerification = 4,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SignatureScheme {
    Unspecified = 0,
    HmacSha256 = 1,
    EcdsaP256 = 2,
    EcdsaP384 = 3,
    Ed25519 = 4,
}

impl OracleSourceType {
    pub fn from_i32(value: i32) -> Option<Self> {
        match value {
            0 => Some(Self::Unspecified),
            1 => Some(Self::Payment),
            2 => Some(Self::MarketData),
            3 => Some(Self::Iot),
            4 => Some(Self::Kyc),
            5 => Some(Self::Weather),
            6 => Some(Self::Legal),
            _ => None,
        }
    }

    pub fn as_i32(&self) -> i32 {
        *self as i32
    }
}

impl OracleSourceStatus {
    pub fn from_i32(value: i32) -> Option<Self> {
        match value {
            0 => Some(Self::Unspecified),
            1 => Some(Self::Active),
            2 => Some(Self::Suspended),
            3 => Some(Self::Revoked),
            4 => Some(Self::PendingVerification),
            _ => None,
        }
    }

    pub fn as_i32(&self) -> i32 {
        *self as i32
    }
}

impl SignatureScheme {
    pub fn from_i32(value: i32) -> Option<Self> {
        match value {
            0 => Some(Self::Unspecified),
            1 => Some(Self::HmacSha256),
            2 => Some(Self::EcdsaP256),
            3 => Some(Self::EcdsaP384),
            4 => Some(Self::Ed25519),
            _ => None,
        }
    }

    pub fn as_i32(&self) -> i32 {
        *self as i32
    }
}
