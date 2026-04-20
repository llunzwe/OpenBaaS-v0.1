"""Report generation use case."""

from __future__ import annotations

import uuid
from datetime import UTC, datetime

import structlog

from compliance.domain.ports import ReportRepository
from compliance.domain.report import Report, ReportFormat, ReportType

logger = structlog.get_logger()


class GenerateReportUseCase:
    """Orchestrates the creation, attestation, and persistence of a compliance report."""

    def __init__(self, repository: ReportRepository) -> None:
        self._repository = repository

    async def execute(
        self,
        tenant_id: str,
        report_type: ReportType,
        title: str,
        period_start: datetime,
        period_end: datetime,
        report_format: ReportFormat,
        content: bytes,
        generated_by: str,
    ) -> Report:
        """Generate an immutable, attested report and persist it."""
        report_id = str(uuid.uuid4())
        start_time = datetime.now(UTC)
        report = Report(
            id=report_id,
            tenant_id=tenant_id,
            report_type=report_type,
            title=title,
            format=report_format,
            content=content,
            generated_by=generated_by,
            generated_at=start_time,
            period_start=period_start,
            period_end=period_end,
        )
        # Immutable attestation
        report = report.attest()
        duration_ms = int((datetime.now(UTC) - start_time).total_seconds() * 1000)
        report = report.model_copy(update={"generation_duration_ms": duration_ms}, deep=True)
        await self._repository.save(report)
        logger.info(
            "report_generated",
            report_id=report.id,
            tenant_id=tenant_id,
            report_type=report_type.value,
            duration_ms=duration_ms,
        )
        return report
