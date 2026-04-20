"""Async PostgreSQL connection pool management."""

from __future__ import annotations

import os
from collections.abc import AsyncGenerator
from contextlib import asynccontextmanager

import asyncpg
import structlog

logger = structlog.get_logger()


class PgPool:
    """Thin wrapper around asyncpg connection pool with structured logging."""

    def __init__(
        self,
        dsn: str | None = None,
        min_size: int = 2,
        max_size: int = 10,
    ) -> None:
        self._dsn = dsn or os.getenv("DATABASE_URL", "postgresql://localhost/compliance")
        self._min_size = min_size
        self._max_size = max_size
        self._pool: asyncpg.Pool | None = None

    async def connect(self) -> None:
        """Create the connection pool."""
        self._pool = await asyncpg.create_pool(
            self._dsn,
            min_size=self._min_size,
            max_size=self._max_size,
            command_timeout=60,
        )
        logger.info("postgresql_pool_connected", dsn=self._dsn)

    async def disconnect(self) -> None:
        """Gracefully close the pool."""
        if self._pool is not None:
            await self._pool.close()
            logger.info("postgresql_pool_disconnected")
            self._pool = None

    @asynccontextmanager
    async def acquire(self) -> AsyncGenerator[asyncpg.Connection, None]:
        """Acquire a connection from the pool."""
        if self._pool is None:
            raise RuntimeError("PostgreSQL pool is not connected")
        async with self._pool.acquire() as conn:
            yield conn

    async def execute(self, query: str, *args: object) -> str:
        """Execute a command and return the status."""
        if self._pool is None:
            raise RuntimeError("PostgreSQL pool is not connected")
        return await self._pool.execute(query, *args)

    async def fetchrow(self, query: str, *args: object) -> asyncpg.Record | None:
        """Fetch a single row or None."""
        if self._pool is None:
            raise RuntimeError("PostgreSQL pool is not connected")
        return await self._pool.fetchrow(query, *args)

    async def fetch(self, query: str, *args: object) -> list[asyncpg.Record]:
        """Fetch all matching rows."""
        if self._pool is None:
            raise RuntimeError("PostgreSQL pool is not connected")
        return await self._pool.fetch(query, *args)
