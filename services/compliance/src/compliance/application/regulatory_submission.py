"""Regulatory submission use cases."""

from __future__ import annotations

import uuid
from datetime import UTC, datetime

import structlog

from compliance.domain.ports import RegulatorySubmissionRepository
from compliance.domain.report import RegulatorySubmission, SubmissionStatus

logger = structlog.get_logger()


class RegulatorySubmissionUseCase:
    """Orchestrates the creation and retrieval of regulatory submissions."""

    def __init__(self, repository: RegulatorySubmissionRepository) -> None:
        self._repository = repository

    async def submit(
        self,
        report_id: str,
        regulator_code: str,
        submission_method: str,
    ) -> RegulatorySubmission:
        """Create and persist a new regulatory submission."""
        submission = RegulatorySubmission(
            id=str(uuid.uuid4()),
            report_id=report_id,
            regulator_code=regulator_code,
            submission_method=submission_method,
            submitted_at=datetime.now(UTC),
            status=SubmissionStatus.SUBMITTED,
        )
        await self._repository.save(submission)
        logger.info(
            "regulatory_submission_created",
            submission_id=submission.id,
            report_id=report_id,
            regulator_code=regulator_code,
        )
        return submission

    async def get_submission(self, submission_id: str) -> RegulatorySubmission | None:
        """Retrieve a submission by ID."""
        return await self._repository.get_by_id(submission_id)
