"""FastAPI application factory for health, readiness, and metrics."""

from __future__ import annotations

from collections.abc import AsyncGenerator
from contextlib import asynccontextmanager

import structlog
from fastapi import FastAPI
from pydantic import BaseModel

from compliance.adapters.grpc_server.server import GrpcServer

logger = structlog.get_logger()


class HealthResponse(BaseModel):
    """Health check response model."""

    status: str


class ReadyResponse(BaseModel):
    """Readiness probe response model."""

    ready: bool


def create_app(grpc_server: GrpcServer | None = None) -> FastAPI:
    """Create and configure the FastAPI application."""

    @asynccontextmanager
    async def lifespan(app: FastAPI) -> AsyncGenerator[None, None]:
        if grpc_server is not None:
            await grpc_server.start()
        logger.info("fastapi_lifespan_started")
        yield
        if grpc_server is not None:
            await grpc_server.stop()
        logger.info("fastapi_lifespan_stopped")

    app = FastAPI(title="Compliance Engine", version="0.1.0", lifespan=lifespan)

    @app.get("/health", response_model=HealthResponse)
    async def health() -> HealthResponse:
        return HealthResponse(status="healthy")

    @app.get("/ready", response_model=ReadyResponse)
    async def ready() -> ReadyResponse:
        return ReadyResponse(ready=True)

    @app.get("/metrics")
    async def metrics() -> dict[str, str]:
        # Placeholder for Prometheus-compatible metrics endpoint
        return {"status": "ok"}

    return app
