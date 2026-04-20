"""Entry point for the Compliance Engine service.

Starts the gRPC server and the FastAPI HTTP server concurrently within the
same asyncio event loop.
"""

from __future__ import annotations

import asyncio
import os

import structlog
import uvicorn

from compliance.adapters.fastapi_app.app import create_app
from compliance.adapters.grpc_server.server import GrpcServer
from compliance.adapters.postgresql.anomaly_repository import PostgresAnomalyRepository
from compliance.adapters.postgresql.connection import PgPool
from compliance.adapters.postgresql.mirror_repository import PostgresMirrorRepository
from compliance.adapters.postgresql.report_repository import PostgresReportRepository
from compliance.domain.ports import RegulatorySubmissionRepository
from compliance.domain.report import RegulatorySubmission

logger = structlog.get_logger()


class InMemoryRegulatorySubmissionRepository(RegulatorySubmissionRepository):
    """Temporary in-memory stub until the PostgreSQL schema is provisioned."""

    def __init__(self) -> None:
        self._store: dict[str, RegulatorySubmission] = {}

    async def save(self, submission: RegulatorySubmission) -> None:
        self._store[submission.id] = submission

    async def get_by_id(self, submission_id: str) -> RegulatorySubmission | None:
        return self._store.get(submission_id)


async def main() -> None:
    """Bootstrap and run both gRPC and HTTP servers."""
    structlog.configure(
        processors=[
            structlog.stdlib.filter_by_level,
            structlog.stdlib.add_logger_name,
            structlog.stdlib.add_log_level,
            structlog.processors.TimeStamper(fmt="iso"),
            structlog.processors.StackInfoRenderer(),
            structlog.processors.format_exc_info,
            structlog.processors.JSONRenderer(),
        ],
        context_class=dict,
        logger_factory=structlog.stdlib.LoggerFactory(),
        wrapper_class=structlog.stdlib.BoundLogger,
        cache_logger_on_first_use=True,
    )

    pool = PgPool()
    await pool.connect()

    report_repo = PostgresReportRepository(pool)
    mirror_repo = PostgresMirrorRepository(pool)
    anomaly_repo = PostgresAnomalyRepository(pool)
    regulatory_repo = InMemoryRegulatorySubmissionRepository()

    grpc_server = GrpcServer(
        report_repo=report_repo,
        mirror_repo=mirror_repo,
        anomaly_repo=anomaly_repo,
        regulatory_repo=regulatory_repo,
        port=int(os.getenv("GRPC_PORT", "50051")),
    )

    app = create_app(grpc_server=grpc_server)
    config = uvicorn.Config(
        app,
        host="0.0.0.0",
        port=int(os.getenv("HTTP_PORT", "8000")),
        log_level="info",
    )
    server = uvicorn.Server(config)

    try:
        await server.serve()
    finally:
        await pool.disconnect()


if __name__ == "__main__":
    asyncio.run(main())
