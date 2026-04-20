"""PostgreSQL implementation of AnomalyRepository."""

from __future__ import annotations

from datetime import datetime

import asyncpg

from compliance.adapters.postgresql.connection import PgPool
from compliance.domain.anomaly import Anomaly, AnomalyEvidence, AnomalyType
from compliance.domain.ports import AnomalyRepository


class PostgresAnomalyRepository(AnomalyRepository):
    """Anomaly persistence using asyncpg."""

    def __init__(self, pool: PgPool) -> None:
        self._pool = pool

    async def save(self, anomaly: Anomaly) -> None:
        await self._pool.execute(
            """
            INSERT INTO anomalies (
                id, tenant_id, anomaly_type, severity, description, evidence,
                resolved, resolved_by, resolved_at, resolution_notes,
                detected_at, detected_by
            ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
            ON CONFLICT (id) DO UPDATE SET
                severity = EXCLUDED.severity,
                description = EXCLUDED.description,
                evidence = EXCLUDED.evidence,
                resolved = EXCLUDED.resolved,
                resolved_by = EXCLUDED.resolved_by,
                resolved_at = EXCLUDED.resolved_at,
                resolution_notes = EXCLUDED.resolution_notes
            """,
            anomaly.id,
            anomaly.tenant_id,
            anomaly.anomaly_type.value,
            anomaly.severity,
            anomaly.description,
            anomaly.evidence.model_dump_json().encode("utf-8"),
            anomaly.resolved,
            anomaly.resolved_by,
            anomaly.resolved_at,
            anomaly.resolution_notes,
            anomaly.detected_at,
            anomaly.detected_by,
        )

    async def get_by_id(self, anomaly_id: str) -> Anomaly | None:
        row = await self._pool.fetchrow("SELECT * FROM anomalies WHERE id = $1", anomaly_id)
        if row is None:
            return None
        return self._row_to_anomaly(row)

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
        query = "SELECT * FROM anomalies WHERE tenant_id = $1"
        params: list[object] = [tenant_id]
        if filter_type is not None:
            query += f" AND anomaly_type = ${len(params) + 1}"
            params.append(filter_type.value)
        if min_severity is not None:
            query += f" AND severity = ${len(params) + 1}"
            params.append(min_severity)
        if unresolved_only:
            query += " AND resolved = FALSE"
        if since is not None:
            query += f" AND detected_at >= ${len(params) + 1}"
            params.append(since)
        query += f" ORDER BY detected_at DESC LIMIT ${len(params) + 1} OFFSET ${len(params) + 2}"
        params.extend([limit, offset])
        rows = await self._pool.fetch(query, *params)
        return [self._row_to_anomaly(row) for row in rows]

    async def acknowledge(
        self,
        anomaly_id: str,
        resolved_by: str,
        resolution_notes: str,
        false_positive: bool,
    ) -> Anomaly:
        row = await self._pool.fetchrow(
            """
            UPDATE anomalies
            SET resolved = TRUE,
                resolved_by = $2,
                resolved_at = NOW(),
                resolution_notes = $3
            WHERE id = $1
            RETURNING *
            """,
            anomaly_id,
            resolved_by,
            resolution_notes,
        )
        if row is None:
            raise ValueError(f"Anomaly {anomaly_id} not found")
        return self._row_to_anomaly(row)

    def _row_to_anomaly(self, row: asyncpg.Record) -> Anomaly:
        evidence_raw = row["evidence"]
        evidence = (
            AnomalyEvidence.model_validate_json(evidence_raw)
            if isinstance(evidence_raw, str | bytes)
            else AnomalyEvidence()
        )
        return Anomaly(
            id=row["id"],
            tenant_id=row["tenant_id"],
            anomaly_type=AnomalyType(row["anomaly_type"]),
            severity=row["severity"],
            description=row["description"],
            evidence=evidence,
            resolved=row["resolved"],
            resolved_by=row["resolved_by"],
            resolved_at=row["resolved_at"],
            resolution_notes=row["resolution_notes"],
            detected_at=row["detected_at"],
            detected_by=row["detected_by"],
        )
