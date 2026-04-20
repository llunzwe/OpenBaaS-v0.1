"""PostgreSQL implementation of ReportRepository."""

from __future__ import annotations

from datetime import datetime

import asyncpg

from compliance.adapters.postgresql.connection import PgPool
from compliance.domain.attestation import Attestation
from compliance.domain.ports import ReportRepository
from compliance.domain.report import Report, ReportFormat, ReportType


class PostgresReportRepository(ReportRepository):
    """Report persistence using asyncpg."""

    def __init__(self, pool: PgPool) -> None:
        self._pool = pool

    async def save(self, report: Report) -> None:
        await self._pool.execute(
            """
            INSERT INTO reports (
                id, tenant_id, report_type, title, format, content, attestation_hash,
                generated_by, generated_at, period_start, period_end,
                generation_duration_ms, encryption_key_id
            ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
            ON CONFLICT (id) DO UPDATE SET
                title = EXCLUDED.title,
                content = EXCLUDED.content,
                attestation_hash = EXCLUDED.attestation_hash,
                generation_duration_ms = EXCLUDED.generation_duration_ms
            """,
            report.id,
            report.tenant_id,
            report.report_type.value,
            report.title,
            report.format.value,
            report.content,
            report.attestation_hash,
            report.generated_by,
            report.generated_at,
            report.period_start,
            report.period_end,
            report.generation_duration_ms,
            report.encryption_key_id,
        )

    async def get_by_id(self, report_id: str) -> Report | None:
        row = await self._pool.fetchrow("SELECT * FROM reports WHERE id = $1", report_id)
        if row is None:
            return None
        return self._row_to_report(row)

    async def list_reports(
        self,
        tenant_id: str,
        report_type: ReportType | None = None,
        start_time: datetime | None = None,
        end_time: datetime | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> list[Report]:
        query = "SELECT * FROM reports WHERE tenant_id = $1"
        params: list[object] = [tenant_id]
        if report_type is not None:
            query += f" AND report_type = ${len(params) + 1}"
            params.append(report_type.value)
        if start_time is not None:
            query += f" AND generated_at >= ${len(params) + 1}"
            params.append(start_time)
        if end_time is not None:
            query += f" AND generated_at <= ${len(params) + 1}"
            params.append(end_time)
        query += f" ORDER BY generated_at DESC LIMIT ${len(params) + 1} OFFSET ${len(params) + 2}"
        params.extend([limit, offset])
        rows = await self._pool.fetch(query, *params)
        return [self._row_to_report(row) for row in rows]

    async def save_attestation(self, attestation: Attestation) -> None:
        await self._pool.execute(
            """
            INSERT INTO attestations (
                id, report_id, report_hash, blockchain_tx_id, block_number,
                attested_at, attested_by
            ) VALUES ($1, $2, $3, $4, $5, $6, $7)
            ON CONFLICT (id) DO UPDATE SET
                blockchain_tx_id = EXCLUDED.blockchain_tx_id,
                block_number = EXCLUDED.block_number
            """,
            attestation.id,
            attestation.report_id,
            attestation.report_hash,
            attestation.blockchain_tx_id,
            attestation.block_number,
            attestation.attested_at,
            attestation.attested_by,
        )

    async def get_attestation_by_report_id(self, report_id: str) -> Attestation | None:
        row = await self._pool.fetchrow(
            "SELECT * FROM attestations WHERE report_id = $1", report_id
        )
        if row is None:
            return None
        return Attestation(
            id=row["id"],
            report_id=row["report_id"],
            report_hash=row["report_hash"],
            blockchain_tx_id=row["blockchain_tx_id"],
            block_number=row["block_number"],
            attested_at=row["attested_at"],
            attested_by=row["attested_by"],
        )

    def _row_to_report(self, row: asyncpg.Record) -> Report:
        return Report(
            id=row["id"],
            tenant_id=row["tenant_id"],
            report_type=ReportType(row["report_type"]),
            title=row["title"],
            format=ReportFormat(row["format"]),
            content=row["content"],
            attestation_hash=row["attestation_hash"],
            generated_by=row["generated_by"],
            generated_at=row["generated_at"],
            period_start=row["period_start"],
            period_end=row["period_end"],
            generation_duration_ms=row["generation_duration_ms"],
            encryption_key_id=row["encryption_key_id"],
        )
