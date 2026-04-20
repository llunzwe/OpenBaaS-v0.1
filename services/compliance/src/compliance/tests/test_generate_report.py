"""Unit tests for the GenerateReport use case."""

from __future__ import annotations

from datetime import datetime

import pytest

from compliance.application.generate_report import GenerateReportUseCase
from compliance.domain.attestation import Attestation
from compliance.domain.ports import ReportRepository
from compliance.domain.report import Report, ReportFormat, ReportType


class FakeReportRepository(ReportRepository):
    """In-memory stub for ReportRepository."""

    def __init__(self) -> None:
        self.reports: list[Report] = []
        self.attestations: list[Attestation] = []

    async def save(self, report: Report) -> None:
        self.reports.append(report)

    async def get_by_id(self, report_id: str) -> Report | None:
        for r in self.reports:
            if r.id == report_id:
                return r
        return None

    async def list_reports(
        self,
        tenant_id: str,
        report_type: ReportType | None = None,
        start_time: datetime | None = None,
        end_time: datetime | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> list[Report]:
        return [r for r in self.reports if r.tenant_id == tenant_id]

    async def save_attestation(self, attestation: Attestation) -> None:
        self.attestations.append(attestation)

    async def get_attestation_by_report_id(self, report_id: str) -> Attestation | None:
        for a in self.attestations:
            if a.report_id == report_id:
                return a
        return None


@pytest.mark.asyncio
async def test_generate_report_creates_hash() -> None:
    """A newly generated report must carry a cryptographic attestation hash."""
    repo = FakeReportRepository()
    uc = GenerateReportUseCase(repo)
    report = await uc.execute(
        tenant_id="tenant-1",
        report_type=ReportType.AUDIT_TRAIL,
        title="Q1 Audit",
        period_start=datetime(2024, 1, 1),
        period_end=datetime(2024, 3, 31),
        report_format=ReportFormat.PDF,
        content=b"pdf-bytes",
        generated_by="admin",
    )
    assert report.id
    assert report.attestation_hash != b""
    assert len(repo.reports) == 1
    persisted = repo.reports[0]
    assert persisted.attestation_hash == report.attestation_hash


@pytest.mark.asyncio
async def test_generate_report_sets_duration() -> None:
    """Generation duration must be a non-negative integer."""
    repo = FakeReportRepository()
    uc = GenerateReportUseCase(repo)
    report = await uc.execute(
        tenant_id="tenant-2",
        report_type=ReportType.CUSTOM,
        title="Custom Report",
        period_start=datetime(2024, 1, 1),
        period_end=datetime(2024, 1, 2),
        report_format=ReportFormat.JSON,
        content=b"{}",
        generated_by="bot",
    )
    assert report.generation_duration_ms >= 0


@pytest.mark.asyncio
async def test_generate_report_persists_multiple() -> None:
    """Multiple executions must append to the repository."""
    repo = FakeReportRepository()
    uc = GenerateReportUseCase(repo)
    for idx in range(3):
        await uc.execute(
            tenant_id="tenant-3",
            report_type=ReportType.DAILY_SUMMARY,
            title=f"Daily {idx}",
            period_start=datetime(2024, 1, 1),
            period_end=datetime(2024, 1, 2),
            report_format=ReportFormat.CSV,
            content=b"data",
            generated_by="scheduler",
        )
    assert len(repo.reports) == 3
    assert len({r.id for r in repo.reports}) == 3
