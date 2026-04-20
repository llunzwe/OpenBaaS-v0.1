"""Mirror data querying use cases."""

from __future__ import annotations

from datetime import datetime

from compliance.domain.mirror import MirrorBlock, MirrorStateWrite, MirrorTransaction
from compliance.domain.ports import MirrorRepository


class MirrorQueriesUseCase:
    """Read-only use cases for off-chain mirrored ledger data."""

    def __init__(self, repository: MirrorRepository) -> None:
        self._repository = repository

    async def get_block(self, channel_id: str, block_number: int) -> MirrorBlock | None:
        return await self._repository.get_block(channel_id, block_number)

    async def list_blocks(
        self,
        channel_id: str,
        start_block: int,
        end_block: int,
        limit: int = 50,
        offset: int = 0,
    ) -> list[MirrorBlock]:
        return await self._repository.list_blocks(
            channel_id, start_block, end_block, limit, offset
        )

    async def get_transaction(self, transaction_id: str) -> MirrorTransaction | None:
        return await self._repository.get_transaction(transaction_id)

    async def list_transactions(
        self,
        channel_id: str,
        chaincode_id: str | None = None,
        start_time: datetime | None = None,
        end_time: datetime | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> list[MirrorTransaction]:
        return await self._repository.list_transactions(
            channel_id, chaincode_id, start_time, end_time, limit, offset
        )

    async def get_state_write(
        self, channel_id: str, chaincode_id: str, key: str
    ) -> MirrorStateWrite | None:
        return await self._repository.get_state_write(channel_id, chaincode_id, key)

    async def get_mirror_health(self, channel_id: str) -> dict:
        return await self._repository.get_mirror_health(channel_id)
