"""Anomaly detection domain model."""

from __future__ import annotations

from datetime import UTC, datetime
from enum import Enum

from pydantic import BaseModel, Field


class AnomalyType(str, Enum):
    """Classification of detected anomalies."""

    UNSPECIFIED = "ANOMALY_TYPE_UNSPECIFIED"
    STRUCTURING = "ANOMALY_TYPE_STRUCTURING"
    RAPID_MOVEMENT = "ANOMALY_TYPE_RAPID_MOVEMENT"
    SANCTIONS_MATCH = "ANOMALY_TYPE_SANCTIONS_MATCH"
    ROUND_TRIP = "ANOMALY_TYPE_ROUND_TRIP"
    UNUSUAL_HOURS = "ANOMALY_TYPE_UNUSUAL_HOURS"
    POLICY_VIOLATION_BURST = "ANOMALY_TYPE_POLICY_VIOLATION_BURST"
    ORACLE_SEQUENCE_GAP = "ANOMALY_TYPE_ORACLE_SEQUENCE_GAP"
    MIRROR_LAG = "ANOMALY_TYPE_MIRROR_LAG"
    RATE_LIMIT_BURST = "ANOMALY_TYPE_RATE_LIMIT_BURST"
    CERTIFICATE_EXPIRY_IMMINENT = "ANOMALY_TYPE_CERTIFICATE_EXPIRY_IMMINENT"


class AnomalyEvidence(BaseModel):
    """Supporting evidence for an anomaly detection event."""

    related_transaction_ids: list[str] = Field(default_factory=list)
    related_identity_ids: list[str] = Field(default_factory=list)
    pattern_snapshot: bytes = b""
    triggering_rule_id: str = ""
    raw_evidence_hash: bytes = b""


class Anomaly(BaseModel):
    """Anomaly aggregate representing a suspicious pattern or event."""

    id: str
    tenant_id: str
    anomaly_type: AnomalyType
    severity: str = "SEVERITY_LEVEL_UNSPECIFIED"
    description: str = ""
    evidence: AnomalyEvidence = Field(default_factory=AnomalyEvidence)
    resolved: bool = False
    resolved_by: str = ""
    resolved_at: datetime | None = None
    resolution_notes: str = ""
    detected_at: datetime = Field(default_factory=lambda: datetime.now(UTC))
    detected_by: str = ""
