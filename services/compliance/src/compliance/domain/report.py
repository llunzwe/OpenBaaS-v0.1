"""Report aggregate and related value objects."""

from __future__ import annotations

import hashlib
from datetime import UTC, datetime
from enum import Enum
from typing import Self

from pydantic import BaseModel, Field


class ReportType(str, Enum):
    """Classification of compliance reports."""

    UNSPECIFIED = "REPORT_TYPE_UNSPECIFIED"
    DAILY_SUMMARY = "REPORT_TYPE_DAILY_SUMMARY"
    SANCTIONS_LOG = "REPORT_TYPE_SANCTIONS_LOG"
    BALANCE_ATTESTATION = "REPORT_TYPE_BALANCE_ATTESTATION"
    AUDIT_TRAIL = "REPORT_TYPE_AUDIT_TRAIL"
    CUSTOM = "REPORT_TYPE_CUSTOM"
    IDENTITY_LIFECYCLE = "REPORT_TYPE_IDENTITY_LIFECYCLE"
    CHAINCODE_DEPLOYMENT_AUDIT = "REPORT_TYPE_CHAINCODE_DEPLOYMENT_AUDIT"
    SYSTEM_CHANNEL_GOVERNANCE = "REPORT_TYPE_SYSTEM_CHANNEL_GOVERNANCE"
    SUSPICIOUS_ACTIVITY = "REPORT_TYPE_SUSPICIOUS_ACTIVITY"


class ReportFormat(str, Enum):
    """Output format for a generated report."""

    UNSPECIFIED = "REPORT_FORMAT_UNSPECIFIED"
    PDF = "REPORT_FORMAT_PDF"
    CSV = "REPORT_FORMAT_CSV"
    JSON = "REPORT_FORMAT_JSON"
    XLSX = "REPORT_FORMAT_XLSX"
    PARQUET = "REPORT_FORMAT_PARQUET"


class SubmissionStatus(str, Enum):
    """Lifecycle status of a regulatory submission."""

    UNSPECIFIED = "SUBMISSION_STATUS_UNSPECIFIED"
    PENDING = "SUBMISSION_STATUS_PENDING"
    SUBMITTED = "SUBMISSION_STATUS_SUBMITTED"
    ACKNOWLEDGED = "SUBMISSION_STATUS_ACKNOWLEDGED"
    REJECTED = "SUBMISSION_STATUS_REJECTED"


class Report(BaseModel):
    """Immutable compliance report aggregate."""

    id: str = Field(..., description="Unique report identifier")
    tenant_id: str = Field(..., description="Tenant identifier")
    report_type: ReportType
    title: str
    format: ReportFormat
    content: bytes
    attestation_hash: bytes = b""
    generated_by: str
    generated_at: datetime = Field(default_factory=lambda: datetime.now(UTC))
    period_start: datetime
    period_end: datetime
    generation_duration_ms: int = 0
    encryption_key_id: str = ""

    def compute_hash(self) -> bytes:
        """Compute a SHA-256 digest over canonical report metadata and content."""
        hasher = hashlib.sha256()
        hasher.update(self.tenant_id.encode("utf-8"))
        hasher.update(self.report_type.value.encode("utf-8"))
        hasher.update(self.title.encode("utf-8"))
        hasher.update(self.format.value.encode("utf-8"))
        hasher.update(self.content)
        hasher.update(self.generated_by.encode("utf-8"))
        hasher.update(self.generated_at.isoformat().encode("utf-8"))
        hasher.update(self.period_start.isoformat().encode("utf-8"))
        hasher.update(self.period_end.isoformat().encode("utf-8"))
        return hasher.digest()

    def attest(self) -> Self:
        """Return a new Report with the cryptographic attestation hash set."""
        hash_bytes = self.compute_hash()
        return self.model_copy(update={"attestation_hash": hash_bytes}, deep=True)


class RegulatorySubmission(BaseModel):
    """Record of a report submitted to a regulatory authority."""

    id: str
    report_id: str
    regulator_code: str
    submission_method: str
    submitted_at: datetime = Field(default_factory=lambda: datetime.now(UTC))
    acknowledgement_id: str = ""
    status: SubmissionStatus = SubmissionStatus.PENDING
    rejection_reason: str = ""
    acknowledged_at: datetime | None = None
