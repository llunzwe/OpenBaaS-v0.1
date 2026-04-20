"""Async gRPC server bootstrap for the ComplianceEngineService."""

from __future__ import annotations

import structlog
from control.compliance.v1 import service_pb2_grpc as grpc_pb
from grpc import aio as grpc_aio

from compliance.adapters.grpc_server.servicer import ComplianceServicer
from compliance.domain.ports import (
    AnomalyRepository,
    MirrorRepository,
    RegulatorySubmissionRepository,
    ReportRepository,
)

logger = structlog.get_logger()


class GrpcServer:
    """Manages the lifecycle of the async gRPC server."""

    def __init__(
        self,
        report_repo: ReportRepository,
        mirror_repo: MirrorRepository,
        anomaly_repo: AnomalyRepository,
        regulatory_repo: RegulatorySubmissionRepository,
        port: int = 50051,
    ) -> None:
        self._port = port
        self._server = grpc_aio.server()
        self._servicer = ComplianceServicer(
            report_repo=report_repo,
            mirror_repo=mirror_repo,
            anomaly_repo=anomaly_repo,
            regulatory_repo=regulatory_repo,
        )
        grpc_pb.add_ComplianceEngineServiceServicer_to_server(self._servicer, self._server)
        self._server.add_insecure_port(f"[::]:{port}")

    async def start(self) -> None:
        """Start accepting RPCs."""
        await self._server.start()
        logger.info("grpc_server_started", port=self._port)

    async def stop(self, grace_period: float | None = 5.0) -> None:
        """Gracefully stop the server."""
        await self._server.stop(grace_period)
        logger.info("grpc_server_stopped")
