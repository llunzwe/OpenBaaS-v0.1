"""Unit tests for the AnomalyDetection use case."""

from __future__ import annotations

from datetime import UTC, datetime

import pytest

from compliance.application.anomaly_detection import AnomalyDetectionUseCase
from compliance.domain.anomaly import Anomaly, AnomalyEvidence, AnomalyType
from compliance.domain.ports import AnomalyRepository


class FakeAnomalyRepository(AnomalyRepository):
    """In-memory stub for AnomalyRepository."""

    def __init__(self) -> None:
        self.anomalies: list[Anomaly] = []

    async def save(self, anomaly: Anomaly) -> None:
        self.anomalies.append(anomaly)

    async def get_by_id(self, anomaly_id: str) -> Anomaly | None:
        for a in self.anomalies:
            if a.id == anomaly_id:
                return a
        return None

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
        results = [a for a in self.anomalies if a.tenant_id == tenant_id]
        if filter_type is not None:
            results = [a for a in results if a.anomaly_type == filter_type]
        if unresolved_only:
            results = [a for a in results if not a.resolved]
        return results

    async def acknowledge(
        self,
        anomaly_id: str,
        resolved_by: str,
        resolution_notes: str,
        false_positive: bool,
    ) -> Anomaly:
        for a in self.anomalies:
            if a.id == anomaly_id:
                a.resolved = True
                a.resolved_by = resolved_by
                a.resolution_notes = resolution_notes
                a.resolved_at = datetime.now(UTC)
                return a
        raise ValueError("Anomaly not found")


@pytest.mark.asyncio
async def test_detect_anomaly_creates_record() -> None:
    """Detecting an anomaly must persist it to the repository."""
    repo = FakeAnomalyRepository()
    uc = AnomalyDetectionUseCase(repo)
    evidence = AnomalyEvidence(related_transaction_ids=["tx-1", "tx-2"])
    anomaly = await uc.detect_anomaly(
        tenant_id="tenant-a",
        anomaly_type=AnomalyType.STRUCTURING,
        severity="SEVERITY_LEVEL_HIGH",
        description="Structuring pattern detected",
        evidence=evidence,
        detected_by="rule-engine",
    )
    assert anomaly.id
    assert anomaly.tenant_id == "tenant-a"
    assert anomaly.anomaly_type == AnomalyType.STRUCTURING
    assert not anomaly.resolved
    assert len(repo.anomalies) == 1


@pytest.mark.asyncio
async def test_acknowledge_anomaly() -> None:
    """Acknowledgement must mark the anomaly as resolved."""
    repo = FakeAnomalyRepository()
    uc = AnomalyDetectionUseCase(repo)
    anomaly = await uc.detect_anomaly(
        tenant_id="tenant-b",
        anomaly_type=AnomalyType.RAPID_MOVEMENT,
        severity="SEVERITY_LEVEL_MEDIUM",
        description="Rapid movement",
        evidence=AnomalyEvidence(),
        detected_by="system",
    )
    updated = await uc.acknowledge(
        anomaly_id=anomaly.id,
        resolved_by="analyst-1",
        resolution_notes="Confirmed false positive",
        false_positive=True,
    )
    assert updated.resolved is True
    assert updated.resolved_by == "analyst-1"
    assert updated.resolution_notes == "Confirmed false positive"


@pytest.mark.asyncio
async def test_list_anomalies_filtering() -> None:
    """Listing must respect tenant and type filters."""
    repo = FakeAnomalyRepository()
    uc = AnomalyDetectionUseCase(repo)
    await uc.detect_anomaly(
        tenant_id="tenant-c",
        anomaly_type=AnomalyType.SANCTIONS_MATCH,
        severity="SEVERITY_LEVEL_CRITICAL",
        description="Sanctions match",
        evidence=AnomalyEvidence(),
        detected_by="system",
    )
    await uc.detect_anomaly(
        tenant_id="tenant-c",
        anomaly_type=AnomalyType.MIRROR_LAG,
        severity="SEVERITY_LEVEL_LOW",
        description="Mirror lag",
        evidence=AnomalyEvidence(),
        detected_by="system",
    )
    all_anomalies = await uc.list_anomalies(tenant_id="tenant-c")
    assert len(all_anomalies) == 2

    filtered = await uc.list_anomalies(
        tenant_id="tenant-c", filter_type=AnomalyType.SANCTIONS_MATCH
    )
    assert len(filtered) == 1
    assert filtered[0].anomaly_type == AnomalyType.SANCTIONS_MATCH
