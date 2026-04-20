"""Unit tests for the Report domain aggregate."""

from __future__ import annotations

from datetime import datetime

from compliance.domain.report import Report, ReportFormat, ReportType


def test_report_compute_hash_is_deterministic() -> None:
    """SHA-256 hashing must be deterministic for identical data."""
    report = Report(
        id="r1",
        tenant_id="t1",
        report_type=ReportType.DAILY_SUMMARY,
        title="Daily Summary",
        format=ReportFormat.JSON,
        content=b"report-content",
        generated_by="user@example.com",
        generated_at=datetime(2024, 1, 1, 12, 0, 0),
        period_start=datetime(2024, 1, 1, 0, 0, 0),
        period_end=datetime(2024, 1, 1, 23, 59, 59),
    )
    h1 = report.compute_hash()
    h2 = report.compute_hash()
    assert h1 == h2
    assert len(h1) == 32


def test_report_attest_sets_hash() -> None:
    """Attestation must populate the attestation_hash field immutably."""
    report = Report(
        id="r2",
        tenant_id="t1",
        report_type=ReportType.SANCTIONS_LOG,
        title="Sanctions Log",
        format=ReportFormat.CSV,
        content=b"csv-data",
        generated_by="system",
        generated_at=datetime(2024, 6, 1, 10, 0, 0),
        period_start=datetime(2024, 6, 1, 0, 0, 0),
        period_end=datetime(2024, 6, 1, 23, 59, 59),
    )
    assert report.attestation_hash == b""
    attested = report.attest()
    assert attested.attestation_hash != b""
    assert attested.attestation_hash == report.compute_hash()
    # Original report remains unchanged (immutability semantics)
    assert report.attestation_hash == b""


def test_different_reports_yield_different_hashes() -> None:
    """Distinct reports must produce distinct attestation hashes."""
    r1 = Report(
        id="r1",
        tenant_id="t1",
        report_type=ReportType.AUDIT_TRAIL,
        title="Audit",
        format=ReportFormat.PDF,
        content=b"a",
        generated_by="u1",
        generated_at=datetime(2024, 1, 1),
        period_start=datetime(2024, 1, 1),
        period_end=datetime(2024, 1, 2),
    )
    r2 = Report(
        id="r2",
        tenant_id="t1",
        report_type=ReportType.AUDIT_TRAIL,
        title="Audit",
        format=ReportFormat.PDF,
        content=b"b",
        generated_by="u1",
        generated_at=datetime(2024, 1, 1),
        period_start=datetime(2024, 1, 1),
        period_end=datetime(2024, 1, 2),
    )
    assert r1.compute_hash() != r2.compute_hash()
