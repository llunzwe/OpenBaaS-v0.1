"""Cryptographic attestation for report immutability."""

from __future__ import annotations

from datetime import UTC, datetime

from pydantic import BaseModel, Field

from compliance.domain.report import Report


class Attestation(BaseModel):
    """Blockchain-backed attestation linking a report to an on-chain anchor."""

    id: str
    report_id: str
    report_hash: bytes
    blockchain_tx_id: str = ""
    block_number: int = 0
    attested_at: datetime = Field(default_factory=lambda: datetime.now(UTC))
    attested_by: str

    @classmethod
    def from_report(
        cls,
        report: Report,
        attestation_id: str,
        attested_by: str,
        blockchain_tx_id: str = "",
        block_number: int = 0,
    ) -> Attestation:
        """Factory method to create an Attestation from an attested Report."""
        return cls(
            id=attestation_id,
            report_id=report.id,
            report_hash=report.attestation_hash,
            blockchain_tx_id=blockchain_tx_id,
            block_number=block_number,
            attested_at=datetime.now(UTC),
            attested_by=attested_by,
        )


def verify_attestation(report: Report, attestation: Attestation) -> bool:
    """Verify that the attestation matches the report's canonical hash."""
    if not report.attestation_hash:
        return False
    if report.attestation_hash != attestation.report_hash:
        return False
    computed = report.compute_hash()
    return computed == report.attestation_hash
