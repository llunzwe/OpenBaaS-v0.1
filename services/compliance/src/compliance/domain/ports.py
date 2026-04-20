"""Abstract repository interfaces (secondary ports) for the Compliance domain."""

from __future__ import annotations

from abc import ABC, abstractmethod
from datetime import datetime

from compliance.domain.anomaly import Anomaly, AnomalyType
from compliance.domain.attestation import Attestation
from compliance.domain.mirror import MirrorBlock, MirrorStateWrite, MirrorTransaction
from compliance.domain.report import RegulatorySubmission, Report, ReportType


class ReportRepository(ABC):
    """Persistence contract for Report and Attestation aggregates."""

    @abstractmethod
    async def save(self, report: Report) -> None:
        """Persist a report."""
        ...

    @abstractmethod
    async def get_by_id(self, report_id: str) -> Report | None:
        """Retrieve a report by its unique identifier."""
        ...

    @abstractmethod
    async def list_reports(
        self,
        tenant_id: str,
        report_type: ReportType | None = None,
        start_time: datetime | None = None,
        end_time: datetime | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> list[Report]:
        """List reports for a tenant with optional filtering."""
        ...

    @abstractmethod
    async def save_attestation(self, attestation: Attestation) -> None:
        """Persist an attestation record."""
        ...

    @abstractmethod
    async def get_attestation_by_report_id(self, report_id: str) -> Attestation | None:
        """Retrieve the attestation associated with a report."""
        ...


class MirrorRepository(ABC):
    """Persistence contract for mirrored Fabric ledger data."""

    @abstractmethod
    async def get_block(self, channel_id: str, block_number: int) -> MirrorBlock | None:
        """Fetch a single mirrored block."""
        ...

    @abstractmethod
    async def list_blocks(
        self,
        channel_id: str,
        start_block: int,
        end_block: int,
        limit: int = 50,
        offset: int = 0,
    ) -> list[MirrorBlock]:
        """List blocks within a range."""
        ...

    @abstractmethod
    async def get_transaction(self, transaction_id: str) -> MirrorTransaction | None:
        """Fetch a single mirrored transaction."""
        ...

    @abstractmethod
    async def list_transactions(
        self,
        channel_id: str,
        chaincode_id: str | None = None,
        start_time: datetime | None = None,
        end_time: datetime | None = None,
        limit: int = 50,
        offset: int = 0,
    ) -> list[MirrorTransaction]:
        """List transactions with optional filters."""
        ...

    @abstractmethod
    async def get_state_write(
        self, channel_id: str, chaincode_id: str, key: str
    ) -> MirrorStateWrite | None:
        """Fetch the latest state write for a given key."""
        ...

    @abstractmethod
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
        """List state writes with optional filters."""
        ...

    @abstractmethod
    async def get_mirror_health(self, channel_id: str) -> dict:
        """Return health metadata for the mirror of a channel."""
        ...


class AnomalyRepository(ABC):
    """Persistence contract for Anomaly aggregates."""

    @abstractmethod
    async def save(self, anomaly: Anomaly) -> None:
        """Persist an anomaly."""
        ...

    @abstractmethod
    async def get_by_id(self, anomaly_id: str) -> Anomaly | None:
        """Retrieve an anomaly by ID."""
        ...

    @abstractmethod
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
        """List anomalies with optional filters."""
        ...

    @abstractmethod
    async def acknowledge(
        self,
        anomaly_id: str,
        resolved_by: str,
        resolution_notes: str,
        false_positive: bool,
    ) -> Anomaly:
        """Mark an anomaly as resolved."""
        ...


class RegulatorySubmissionRepository(ABC):
    """Persistence contract for RegulatorySubmission aggregates."""

    @abstractmethod
    async def save(self, submission: RegulatorySubmission) -> None:
        """Persist a regulatory submission."""
        ...

    @abstractmethod
    async def get_by_id(self, submission_id: str) -> RegulatorySubmission | None:
        """Retrieve a submission by ID."""
        ...
