"""Anomaly detection and management use cases."""

from __future__ import annotations

import uuid
from datetime import UTC, datetime

import structlog

from compliance.domain.anomaly import Anomaly, AnomalyEvidence, AnomalyType
from compliance.domain.ports import AnomalyRepository

logger = structlog.get_logger()


class AnomalyDetectionUseCase:
    """Orchestrates anomaly detection, listing, and acknowledgement."""

    def __init__(self, repository: AnomalyRepository) -> None:
        self._repository = repository

    async def detect_anomaly(
        self,
        tenant_id: str,
        anomaly_type: AnomalyType,
        severity: str,
        description: str,
        evidence: AnomalyEvidence,
        detected_by: str,
    ) -> Anomaly:
        """Persist a newly detected anomaly."""
        anomaly = Anomaly(
            id=str(uuid.uuid4()),
            tenant_id=tenant_id,
            anomaly_type=anomaly_type,
            severity=severity,
            description=description,
            evidence=evidence,
            detected_at=datetime.now(UTC),
            detected_by=detected_by,
        )
        await self._repository.save(anomaly)
        logger.info(
            "anomaly_detected",
            anomaly_id=anomaly.id,
            tenant_id=tenant_id,
            anomaly_type=anomaly_type.value,
            severity=severity,
        )
        return anomaly

    async def list_anomalies(
        self,
        tenant_id: str,
        filter_type: AnomalyType | None = None,
        min_severity: str | None = None,
        unresolved_only: bool = False,
        since: datetime | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> list[Anomaly]:
        """List anomalies with optional filtering."""
        return await self._repository.list_anomalies(
            tenant_id, filter_type, min_severity, unresolved_only, since, limit, offset
        )

    async def acknowledge(
        self,
        anomaly_id: str,
        resolved_by: str,
        resolution_notes: str,
        false_positive: bool,
    ) -> Anomaly:
        """Acknowledge an anomaly and mark it resolved."""
        anomaly = await self._repository.acknowledge(
            anomaly_id, resolved_by, resolution_notes, false_positive
        )
        logger.info(
            "anomaly_acknowledged",
            anomaly_id=anomaly_id,
            resolved_by=resolved_by,
            false_positive=false_positive,
        )
        return anomaly
