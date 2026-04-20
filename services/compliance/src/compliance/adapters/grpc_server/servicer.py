"""ComplianceEngineService gRPC servicer implementation."""

from __future__ import annotations

from collections.abc import AsyncIterator
from datetime import UTC, datetime

import common.v1.errors_pb2 as err_pb
import common.v1.types_pb2 as types_pb
import grpc.aio
from control.compliance.v1 import report_pb2 as rpt_pb
from control.compliance.v1 import service_pb2 as svc_pb
from control.compliance.v1 import service_pb2_grpc as grpc_pb
from google.protobuf.timestamp_pb2 import Timestamp

from compliance.application.anomaly_detection import AnomalyDetectionUseCase
from compliance.application.generate_report import GenerateReportUseCase
from compliance.application.mirror_queries import MirrorQueriesUseCase
from compliance.application.regulatory_submission import RegulatorySubmissionUseCase
from compliance.domain.anomaly import AnomalyType
from compliance.domain.attestation import Attestation
from compliance.domain.ports import (
    AnomalyRepository,
    MirrorRepository,
    RegulatorySubmissionRepository,
    ReportRepository,
)
from compliance.domain.report import Report, ReportFormat, ReportType

GrpcContext = grpc.aio.ServicerContext


_SEVERITY_MAP = {
    "SEVERITY_LEVEL_UNSPECIFIED": types_pb.SEVERITY_LEVEL_UNSPECIFIED,
    "SEVERITY_LEVEL_LOW": types_pb.SEVERITY_LEVEL_LOW,
    "SEVERITY_LEVEL_MEDIUM": types_pb.SEVERITY_LEVEL_MEDIUM,
    "SEVERITY_LEVEL_HIGH": types_pb.SEVERITY_LEVEL_HIGH,
    "SEVERITY_LEVEL_CRITICAL": types_pb.SEVERITY_LEVEL_CRITICAL,
}


def _ts(dt: datetime | None) -> Timestamp | None:
    if dt is None:
        return None
    ts = Timestamp()
    ts.FromDatetime(dt)
    return ts


def _report_to_proto(report: Report) -> rpt_pb.Report:
    pb = rpt_pb.Report(
        id=report.id,
        tenant_id=report.tenant_id,
        title=report.title,
        content=report.content,
        attestation_hash=report.attestation_hash,
        generated_by=report.generated_by,
        generation_duration_ms=report.generation_duration_ms,
        encryption_key_id=report.encryption_key_id,
    )
    pb.report_type = getattr(rpt_pb, report.report_type.value, 0)
    pb.format = getattr(rpt_pb, report.format.value, 0)
    if report.generated_at:
        pb.generated_at.CopyFrom(_ts(report.generated_at))
    if report.period_start:
        pb.period_start.CopyFrom(_ts(report.period_start))
    if report.period_end:
        pb.period_end.CopyFrom(_ts(report.period_end))
    return pb


def _anomaly_to_proto(anomaly: object) -> rpt_pb.Anomaly:
    from compliance.domain.anomaly import Anomaly

    assert isinstance(anomaly, Anomaly)
    pb = rpt_pb.Anomaly(
        id=anomaly.id,
        tenant_id=anomaly.tenant_id,
        description=anomaly.description,
        resolved=anomaly.resolved,
        resolved_by=anomaly.resolved_by,
        resolution_notes=anomaly.resolution_notes,
        detected_by=anomaly.detected_by,
    )
    pb.anomaly_type = getattr(rpt_pb, anomaly.anomaly_type.value, 0)
    pb.severity = _SEVERITY_MAP.get(anomaly.severity, types_pb.SEVERITY_LEVEL_UNSPECIFIED)
    if anomaly.detected_at:
        pb.detected_at.CopyFrom(_ts(anomaly.detected_at))
    if anomaly.resolved_at:
        pb.resolved_at.CopyFrom(_ts(anomaly.resolved_at))
    if anomaly.evidence:
        pb.evidence.pattern_snapshot = anomaly.evidence.pattern_snapshot
        pb.evidence.triggering_rule_id = anomaly.evidence.triggering_rule_id
        pb.evidence.raw_evidence_hash = anomaly.evidence.raw_evidence_hash
        pb.evidence.related_transaction_ids.extend(anomaly.evidence.related_transaction_ids)
        pb.evidence.related_identity_ids.extend(anomaly.evidence.related_identity_ids)
    return pb


def _mirror_block_to_proto(block: object) -> rpt_pb.MirrorBlock:
    from compliance.domain.mirror import MirrorBlock

    assert isinstance(block, MirrorBlock)
    pb = rpt_pb.MirrorBlock(
        block_number=block.block_number,
        channel_id=block.channel_id,
        block_hash=block.block_hash,
        transaction_count=block.transaction_count,
        valid_count=block.valid_count,
        invalid_count=block.invalid_count,
        previous_block_hash=block.previous_block_hash,
        data_size_bytes=block.data_size_bytes,
    )
    if block.committed_at:
        pb.committed_at.CopyFrom(_ts(block.committed_at))
    return pb


def _mirror_tx_to_proto(tx: object) -> rpt_pb.MirrorTransaction:
    from compliance.domain.mirror import MirrorTransaction

    assert isinstance(tx, MirrorTransaction)
    pb = rpt_pb.MirrorTransaction(
        id=tx.id,
        block_number=tx.block_number,
        channel_id=tx.channel_id,
        chaincode_id=tx.chaincode_id,
        function=tx.function,
        validation_code=tx.validation_code,
        creator_msp_id=tx.creator_msp_id,
        tx_index=tx.tx_index,
    )
    pb.status = getattr(rpt_pb, tx.status.value, 0)
    if tx.committed_at:
        pb.committed_at.CopyFrom(_ts(tx.committed_at))
    return pb


def _mirror_state_to_proto(state: object) -> rpt_pb.MirrorStateWrite:
    from compliance.domain.mirror import MirrorStateWrite

    assert isinstance(state, MirrorStateWrite)
    pb = rpt_pb.MirrorStateWrite(
        id=state.id,
        transaction_id=state.transaction_id,
        block_number=state.block_number,
        channel_id=state.channel_id,
        chaincode_id=state.chaincode_id,
        key=state.key,
        value=state.value,
        is_delete=state.is_delete,
        previous_value=state.previous_value,
    )
    if state.committed_at:
        pb.committed_at.CopyFrom(_ts(state.committed_at))
    return pb


def _err_response(code: int, message: str, request_id: str = "") -> svc_pb.ErrorResponse:
    detail = err_pb.ErrorDetail(
        code=code,
        message=message,
        target="",
        retryable=False,
    )
    return svc_pb.ErrorResponse(errors=[detail], request_id=request_id)


class ComplianceServicer(grpc_pb.ComplianceEngineServiceServicer):
    """ComplianceEngineService implementation backed by domain use cases."""

    def __init__(
        self,
        report_repo: ReportRepository,
        mirror_repo: MirrorRepository,
        anomaly_repo: AnomalyRepository,
        regulatory_repo: RegulatorySubmissionRepository,
    ) -> None:
        self._report_repo = report_repo
        self._mirror_repo = mirror_repo
        self._anomaly_repo = anomaly_repo
        self._regulatory_repo = regulatory_repo
        self._generate_uc = GenerateReportUseCase(report_repo)
        self._mirror_uc = MirrorQueriesUseCase(mirror_repo)
        self._anomaly_uc = AnomalyDetectionUseCase(anomaly_repo)
        self._regulatory_uc = RegulatorySubmissionUseCase(regulatory_repo)

    # ------------------------------------------------------------------
    # Report generation
    # ------------------------------------------------------------------

    async def GenerateReport(
        self, request: svc_pb.GenerateReportRequest, context: GrpcContext
    ) -> svc_pb.GenerateReportResponse:
        try:
            report_type = ReportType(rpt_pb.ReportType.Name(request.report_type))
            report_format = ReportFormat(rpt_pb.ReportFormat.Name(request.format))
        except ValueError:
            context.set_code(grpc.StatusCode.INVALID_ARGUMENT)
            context.set_details("Invalid report type or format")
            return svc_pb.GenerateReportResponse()

        period_start = (
            request.period_start.ToDatetime().replace(tzinfo=UTC)
            if request.HasField("period_start")
            else datetime.now(UTC)
        )
        period_end = (
            request.period_end.ToDatetime().replace(tzinfo=UTC)
            if request.HasField("period_end")
            else datetime.now(UTC)
        )

        report = await self._generate_uc.execute(
            tenant_id=request.tenant_id,
            report_type=report_type,
            title=request.title,
            period_start=period_start,
            period_end=period_end,
            report_format=report_format,
            content=b"",  # Placeholder: real content would be generated asynchronously
            generated_by=request.context.spiffe_id or "system",
        )
        return svc_pb.GenerateReportResponse(
            success=svc_pb.GenerateReportSuccess(
                report=_report_to_proto(report),
                generation_task_id=report.id,
            )
        )

    async def GetReport(
        self, request: svc_pb.GetReportRequest, context: GrpcContext
    ) -> svc_pb.GetReportResponse:
        report = await self._report_repo.get_by_id(request.report_id)
        if report is None:
            return svc_pb.GetReportResponse(
                error=_err_response(err_pb.REPORT_NOT_FOUND, "Report not found")
            )
        attestation = await self._report_repo.get_attestation_by_report_id(report.id)
        pb_attestation: rpt_pb.Attestation | None = None
        if attestation is not None:
            pb_attestation = rpt_pb.Attestation(
                id=attestation.id,
                report_id=attestation.report_id,
                report_hash=attestation.report_hash,
                blockchain_tx_id=attestation.blockchain_tx_id,
                block_number=attestation.block_number,
                attested_by=attestation.attested_by,
            )
            if attestation.attested_at:
                pb_attestation.attested_at.CopyFrom(_ts(attestation.attested_at))
        return svc_pb.GetReportResponse(
            success=svc_pb.GetReportSuccess(
                report=_report_to_proto(report),
                attestation=pb_attestation,
            )
        )

    async def ListReports(
        self, request: svc_pb.ListReportsRequest, context: GrpcContext
    ) -> svc_pb.ListReportsResponse:
        rt = None
        if request.report_type:
            rt = ReportType(rpt_pb.ReportType.Name(request.report_type))
        start_time = (
            request.start_time.ToDatetime().replace(tzinfo=UTC)
            if request.HasField("start_time")
            else None
        )
        end_time = (
            request.end_time.ToDatetime().replace(tzinfo=UTC)
            if request.HasField("end_time")
            else None
        )
        page_size = request.pagination.page_size or 50
        offset = int(request.pagination.page_token) if request.pagination.page_token else 0
        reports = await self._report_repo.list_reports(
            tenant_id=request.tenant_id,
            report_type=rt,
            start_time=start_time,
            end_time=end_time,
            limit=page_size,
            offset=offset,
        )
        return svc_pb.ListReportsResponse(
            reports=[_report_to_proto(r) for r in reports],
        )

    async def DownloadReport(
        self, request: svc_pb.DownloadReportRequest, context: GrpcContext
    ) -> AsyncIterator[svc_pb.DownloadReportResponse]:
        report = await self._report_repo.get_by_id(request.report_id)
        if report is None:
            context.set_code(grpc.StatusCode.NOT_FOUND)
            context.set_details("Report not found")
            return
        chunk_size = 64 * 1024
        for i in range(0, len(report.content), chunk_size):
            yield svc_pb.DownloadReportResponse(chunk=report.content[i : i + chunk_size])

    # ------------------------------------------------------------------
    # Attestation
    # ------------------------------------------------------------------

    async def AttestReport(
        self, request: svc_pb.AttestReportRequest, context: GrpcContext
    ) -> svc_pb.AttestReportResponse:
        report = await self._report_repo.get_by_id(request.report_id)
        if report is None:
            return svc_pb.AttestReportResponse(
                error=_err_response(err_pb.REPORT_NOT_FOUND, "Report not found")
            )
        if not report.attestation_hash:
            report = report.attest()
            await self._report_repo.save(report)
        attestation = Attestation.from_report(
            report=report,
            attestation_id=f"att-{report.id}",
            attested_by=request.context.spiffe_id or "system",
        )
        await self._report_repo.save_attestation(attestation)
        pb_att = rpt_pb.Attestation(
            id=attestation.id,
            report_id=attestation.report_id,
            report_hash=attestation.report_hash,
            blockchain_tx_id=attestation.blockchain_tx_id,
            block_number=attestation.block_number,
            attested_by=attestation.attested_by,
        )
        if attestation.attested_at:
            pb_att.attested_at.CopyFrom(_ts(attestation.attested_at))
        return svc_pb.AttestReportResponse(attestation=pb_att)

    async def VerifyAttestation(
        self, request: svc_pb.VerifyAttestationRequest, context: GrpcContext
    ) -> svc_pb.VerifyAttestationResponse:
        # Placeholder: full implementation requires attestation_id lookup.
        return svc_pb.VerifyAttestationResponse(
            error=_err_response(err_pb.NOT_IMPLEMENTED, "VerifyAttestation not fully implemented")
        )

    # ------------------------------------------------------------------
    # Mirror queries
    # ------------------------------------------------------------------

    async def GetMirrorBlock(
        self, request: svc_pb.GetMirrorBlockRequest, context: GrpcContext
    ) -> svc_pb.GetMirrorBlockResponse:
        block = await self._mirror_uc.get_block(request.channel_id, request.block_number)
        if block is None:
            return svc_pb.GetMirrorBlockResponse(
                error=_err_response(err_pb.REPORT_NOT_FOUND, "Block not found")
            )
        return svc_pb.GetMirrorBlockResponse(block=_mirror_block_to_proto(block))

    async def ListMirrorBlocks(
        self, request: svc_pb.ListMirrorBlocksRequest, context: GrpcContext
    ) -> svc_pb.ListMirrorBlocksResponse:
        blocks = await self._mirror_uc.list_blocks(
            channel_id=request.channel_id,
            start_block=request.start_block,
            end_block=request.end_block,
            limit=request.pagination.page_size or 50,
            offset=int(request.pagination.page_token) if request.pagination.page_token else 0,
        )
        return svc_pb.ListMirrorBlocksResponse(
            blocks=[_mirror_block_to_proto(b) for b in blocks],
        )

    async def GetMirrorTransaction(
        self, request: svc_pb.GetMirrorTransactionRequest, context: GrpcContext
    ) -> svc_pb.GetMirrorTransactionResponse:
        tx = await self._mirror_uc.get_transaction(request.transaction_id)
        if tx is None:
            return svc_pb.GetMirrorTransactionResponse(
                error=_err_response(err_pb.REPORT_NOT_FOUND, "Transaction not found")
            )
        return svc_pb.GetMirrorTransactionResponse(transaction=_mirror_tx_to_proto(tx))

    async def ListMirrorTransactions(
        self, request: svc_pb.ListMirrorTransactionsRequest, context: GrpcContext
    ) -> svc_pb.ListMirrorTransactionsResponse:
        start_time = (
            request.start_time.ToDatetime().replace(tzinfo=UTC)
            if request.HasField("start_time")
            else None
        )
        end_time = (
            request.end_time.ToDatetime().replace(tzinfo=UTC)
            if request.HasField("end_time")
            else None
        )
        txs = await self._mirror_uc.list_transactions(
            channel_id=request.channel_id,
            chaincode_id=request.chaincode_id or None,
            start_time=start_time,
            end_time=end_time,
            limit=request.pagination.page_size or 50,
            offset=int(request.pagination.page_token) if request.pagination.page_token else 0,
        )
        return svc_pb.ListMirrorTransactionsResponse(
            transactions=[_mirror_tx_to_proto(t) for t in txs],
        )

    async def GetMirrorState(
        self, request: svc_pb.GetMirrorStateRequest, context: GrpcContext
    ) -> svc_pb.GetMirrorStateResponse:
        state = await self._mirror_uc.get_state_write(
            request.channel_id, request.chaincode_id, request.key
        )
        if state is None:
            return svc_pb.GetMirrorStateResponse(
                error=_err_response(err_pb.REPORT_NOT_FOUND, "State not found")
            )
        return svc_pb.GetMirrorStateResponse(state=_mirror_state_to_proto(state))

    # ------------------------------------------------------------------
    # Anomalies
    # ------------------------------------------------------------------

    async def ListAnomalies(
        self, request: svc_pb.ListAnomaliesRequest, context: GrpcContext
    ) -> svc_pb.ListAnomaliesResponse:
        at = None
        if request.filter_type:
            at = AnomalyType(rpt_pb.AnomalyType.Name(request.filter_type))
        min_severity = (
            types_pb.SeverityLevel.Name(request.min_severity)
            if request.min_severity
            else None
        )
        since = (
            request.since.ToDatetime().replace(tzinfo=UTC)
            if request.HasField("since")
            else None
        )
        anomalies = await self._anomaly_uc.list_anomalies(
            tenant_id=request.tenant_id,
            filter_type=at,
            min_severity=min_severity,
            unresolved_only=request.unresolved_only,
            since=since,
            limit=request.pagination.page_size or 50,
            offset=int(request.pagination.page_token) if request.pagination.page_token else 0,
        )
        return svc_pb.ListAnomaliesResponse(
            anomalies=[_anomaly_to_proto(a) for a in anomalies],
        )

    async def AcknowledgeAnomaly(
        self, request: svc_pb.AcknowledgeAnomalyRequest, context: GrpcContext
    ) -> svc_pb.AcknowledgeAnomalyResponse:
        try:
            anomaly = await self._anomaly_uc.acknowledge(
                anomaly_id=request.anomaly_id,
                resolved_by=request.context.spiffe_id or "system",
                resolution_notes=request.resolution_notes,
                false_positive=request.false_positive,
            )
            return svc_pb.AcknowledgeAnomalyResponse(anomaly=_anomaly_to_proto(anomaly))
        except ValueError as exc:
            return svc_pb.AcknowledgeAnomalyResponse(
                error=_err_response(err_pb.ANOMALY_NOT_FOUND, str(exc))
            )

    # ------------------------------------------------------------------
    # Regulatory submissions
    # ------------------------------------------------------------------

    async def SubmitRegulatorySubmission(
        self, request: svc_pb.SubmitRegulatorySubmissionRequest, context: GrpcContext
    ) -> svc_pb.SubmitRegulatorySubmissionResponse:
        submission = await self._regulatory_uc.submit(
            report_id=request.report_id,
            regulator_code=request.regulator_code,
            submission_method=request.submission_method,
        )
        pb_sub = rpt_pb.RegulatorySubmission(
            id=submission.id,
            report_id=submission.report_id,
            regulator_code=submission.regulator_code,
            submission_method=submission.submission_method,
            acknowledgement_id=submission.acknowledgement_id,
            rejection_reason=submission.rejection_reason,
        )
        pb_sub.status = getattr(rpt_pb, submission.status.value, 0)
        if submission.submitted_at:
            pb_sub.submitted_at.CopyFrom(_ts(submission.submitted_at))
        if submission.acknowledged_at:
            pb_sub.acknowledged_at.CopyFrom(_ts(submission.acknowledged_at))
        return svc_pb.SubmitRegulatorySubmissionResponse(submission=pb_sub)

    # ------------------------------------------------------------------
    # Mirror health
    # ------------------------------------------------------------------

    async def GetMirrorHealth(
        self, request: svc_pb.GetMirrorHealthRequest, context: GrpcContext
    ) -> svc_pb.GetMirrorHealthResponse:
        health = await self._mirror_uc.get_mirror_health(request.channel_id)
        last_synced = health.get("last_synced_at")
        pb = svc_pb.GetMirrorHealthResponse(
            channel_id=health["channel_id"],
            last_mirrored_block=health["last_mirrored_block"],
            current_ledger_block=health["current_ledger_block"],
            lag_blocks=health["lag_blocks"],
            healthy=health["healthy"],
        )
        if isinstance(last_synced, datetime):
            pb.last_synced_at.CopyFrom(_ts(last_synced))
        return pb

    # ------------------------------------------------------------------
    # Unimplemented / pass-through stubs
    # ------------------------------------------------------------------

    async def GetAnomaly(
        self, request: svc_pb.GetAnomalyRequest, context: GrpcContext
    ) -> svc_pb.GetAnomalyResponse:
        return svc_pb.GetAnomalyResponse(
            error=_err_response(err_pb.NOT_IMPLEMENTED, "GetAnomaly not implemented")
        )

    async def GetRegulatorySubmission(
        self, request: svc_pb.GetRegulatorySubmissionRequest, context: GrpcContext
    ) -> svc_pb.GetRegulatorySubmissionResponse:
        return svc_pb.GetRegulatorySubmissionResponse(
            error=_err_response(err_pb.NOT_IMPLEMENTED, "GetRegulatorySubmission not implemented")
        )

    async def GetArchiveStatus(
        self, request: svc_pb.GetArchiveStatusRequest, context: GrpcContext
    ) -> svc_pb.GetArchiveStatusResponse:
        return svc_pb.GetArchiveStatusResponse()

    async def RequestArchive(
        self, request: svc_pb.RequestArchiveRequest, context: GrpcContext
    ) -> svc_pb.RequestArchiveResponse:
        return svc_pb.RequestArchiveResponse(
            error=_err_response(err_pb.NOT_IMPLEMENTED, "RequestArchive not implemented")
        )

    async def ListMirrorStateWrites(
        self, request: svc_pb.ListMirrorStateWritesRequest, context: GrpcContext
    ) -> svc_pb.ListMirrorStateWritesResponse:
        return svc_pb.ListMirrorStateWritesResponse()

    async def ListMirrorChaincodeEvents(
        self, request: svc_pb.ListMirrorChaincodeEventsRequest, context: GrpcContext
    ) -> svc_pb.ListMirrorChaincodeEventsResponse:
        return svc_pb.ListMirrorChaincodeEventsResponse()
