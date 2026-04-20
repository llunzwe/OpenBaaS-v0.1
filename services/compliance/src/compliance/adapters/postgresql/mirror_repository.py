"""PostgreSQL implementation of MirrorRepository."""

from __future__ import annotations

from datetime import datetime

import asyncpg

from compliance.adapters.postgresql.connection import PgPool
from compliance.domain.mirror import (
    ComplianceTxValidationStatus,
    MirrorBlock,
    MirrorStateWrite,
    MirrorTransaction,
)
from compliance.domain.ports import MirrorRepository


class PostgresMirrorRepository(MirrorRepository):
    """Mirror data persistence using asyncpg."""

    def __init__(self, pool: PgPool) -> None:
        self._pool = pool

    async def get_block(self, channel_id: str, block_number: int) -> MirrorBlock | None:
        row = await self._pool.fetchrow(
            "SELECT * FROM mirror_blocks WHERE channel_id = $1 AND block_number = $2",
            channel_id,
            block_number,
        )
        return self._row_to_block(row) if row else None

    async def list_blocks(
        self,
        channel_id: str,
        start_block: int,
        end_block: int,
        limit: int = 50,
        offset: int = 0,
    ) -> list[MirrorBlock]:
        rows = await self._pool.fetch(
            """
            SELECT * FROM mirror_blocks
            WHERE channel_id = $1 AND block_number BETWEEN $2 AND $3
            ORDER BY block_number DESC
            LIMIT $4 OFFSET $5
            """,
            channel_id,
            start_block,
            end_block,
            limit,
            offset,
        )
        return [self._row_to_block(row) for row in rows]

    async def get_transaction(self, transaction_id: str) -> MirrorTransaction | None:
        row = await self._pool.fetchrow(
            "SELECT * FROM mirror_transactions WHERE id = $1", transaction_id
        )
        return self._row_to_transaction(row) if row else None

    async def list_transactions(
        self,
        channel_id: str,
        chaincode_id: str | None = None,
        start_time: datetime | None = None,
        end_time: datetime | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> list[MirrorTransaction]:
        query = "SELECT * FROM mirror_transactions WHERE channel_id = $1"
        params: list[object] = [channel_id]
        if chaincode_id is not None:
            query += f" AND chaincode_id = ${len(params) + 1}"
            params.append(chaincode_id)
        if start_time is not None:
            query += f" AND committed_at >= ${len(params) + 1}"
            params.append(start_time)
        if end_time is not None:
            query += f" AND committed_at <= ${len(params) + 1}"
            params.append(end_time)
        query += f" ORDER BY committed_at DESC LIMIT ${len(params) + 1} OFFSET ${len(params) + 2}"
        params.extend([limit, offset])
        rows = await self._pool.fetch(query, *params)
        return [self._row_to_transaction(row) for row in rows]

    async def get_state_write(
        self, channel_id: str, chaincode_id: str, key: str
    ) -> MirrorStateWrite | None:
        row = await self._pool.fetchrow(
            """
            SELECT * FROM mirror_state_writes
            WHERE channel_id = $1 AND chaincode_id = $2 AND key = $3
            ORDER BY committed_at DESC LIMIT 1
            """,
            channel_id,
            chaincode_id,
            key,
        )
        return self._row_to_state_write(row) if row else None

    async def list_state_writes(
        self,
        channel_id: str,
        chaincode_id: str | None = None,
        key_prefix: str | None = None,
        start_time: datetime | None = None,
        end_time: datetime | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> list[MirrorStateWrite]:
        query = "SELECT * FROM mirror_state_writes WHERE channel_id = $1"
        params: list[object] = [channel_id]
        if chaincode_id is not None:
            query += f" AND chaincode_id = ${len(params) + 1}"
            params.append(chaincode_id)
        if key_prefix is not None:
            query += f" AND key LIKE ${len(params) + 1}"
            params.append(f"{key_prefix}%")
        if start_time is not None:
            query += f" AND committed_at >= ${len(params) + 1}"
            params.append(start_time)
        if end_time is not None:
            query += f" AND committed_at <= ${len(params) + 1}"
            params.append(end_time)
        query += f" ORDER BY committed_at DESC LIMIT ${len(params) + 1} OFFSET ${len(params) + 2}"
        params.extend([limit, offset])
        rows = await self._pool.fetch(query, *params)
        return [self._row_to_state_write(row) for row in rows]

    async def get_mirror_health(self, channel_id: str) -> dict:
        row = await self._pool.fetchrow(
            "SELECT * FROM mirror_health WHERE channel_id = $1", channel_id
        )
        if row is None:
            return {
                "channel_id": channel_id,
                "last_mirrored_block": 0,
                "current_ledger_block": 0,
                "lag_blocks": 0,
                "last_synced_at": None,
                "healthy": False,
            }
        return {
            "channel_id": row["channel_id"],
            "last_mirrored_block": row["last_mirrored_block"],
            "current_ledger_block": row["current_ledger_block"],
            "lag_blocks": row["lag_blocks"],
            "last_synced_at": row["last_synced_at"],
            "healthy": row["healthy"],
        }

    def _row_to_block(self, row: asyncpg.Record) -> MirrorBlock:
        return MirrorBlock(
            block_number=row["block_number"],
            channel_id=row["channel_id"],
            block_hash=row["block_hash"],
            transaction_count=row["transaction_count"],
            valid_count=row["valid_count"],
            invalid_count=row["invalid_count"],
            committed_at=row["committed_at"],
            previous_block_hash=row["previous_block_hash"],
            data_size_bytes=row["data_size_bytes"],
        )

    def _row_to_transaction(self, row: asyncpg.Record) -> MirrorTransaction:
        return MirrorTransaction(
            id=row["id"],
            block_number=row["block_number"],
            channel_id=row["channel_id"],
            chaincode_id=row["chaincode_id"],
            function=row["function"],
            status=ComplianceTxValidationStatus(row["status"]),
            validation_code=row["validation_code"],
            committed_at=row["committed_at"],
            creator_msp_id=row["creator_msp_id"],
            tx_index=row["tx_index"],
        )

    def _row_to_state_write(self, row: asyncpg.Record) -> MirrorStateWrite:
        return MirrorStateWrite(
            id=row["id"],
            transaction_id=row["transaction_id"],
            block_number=row["block_number"],
            channel_id=row["channel_id"],
            chaincode_id=row["chaincode_id"],
            key=row["key"],
            value=row["value"],
            is_delete=row["is_delete"],
            previous_value=row["previous_value"],
            committed_at=row["committed_at"],
        )
