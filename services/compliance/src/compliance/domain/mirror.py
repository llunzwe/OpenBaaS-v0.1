"""Mirror data models for off-chain Fabric state."""

from __future__ import annotations

from datetime import datetime
from enum import Enum

from pydantic import BaseModel


class ComplianceTxValidationStatus(str, Enum):
    """Transaction validation outcome on the mirror."""

    UNSPECIFIED = "TX_VALIDATION_STATUS_UNSPECIFIED"
    VALID = "TX_VALIDATION_STATUS_VALID"
    INVALID = "TX_VALIDATION_STATUS_INVALID"


class MirrorBlock(BaseModel):
    """Off-chain representation of a Hyperledger Fabric block."""

    block_number: int
    channel_id: str
    block_hash: bytes
    transaction_count: int
    valid_count: int
    invalid_count: int
    committed_at: datetime
    previous_block_hash: bytes = b""
    data_size_bytes: int = 0


class MirrorTransaction(BaseModel):
    """Off-chain representation of a Fabric transaction."""

    id: str
    block_number: int
    channel_id: str
    chaincode_id: str
    function: str
    status: ComplianceTxValidationStatus
    validation_code: str = ""
    committed_at: datetime
    creator_msp_id: str = ""
    tx_index: int = 0


class MirrorStateWrite(BaseModel):
    """Off-chain representation of a state (KV) write set entry."""

    id: str
    transaction_id: str
    block_number: int
    channel_id: str
    chaincode_id: str
    key: str
    value: bytes = b""
    is_delete: bool = False
    previous_value: bytes = b""
    committed_at: datetime
