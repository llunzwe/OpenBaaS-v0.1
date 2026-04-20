// @generated
/// Generated client implementations.
pub mod compliance_engine_service_client {
    #![allow(
        unused_variables,
        dead_code,
        missing_docs,
        clippy::wildcard_imports,
        clippy::let_unit_value,
    )]
    use tonic::codegen::*;
    use tonic::codegen::http::Uri;
    #[derive(Debug, Clone)]
    pub struct ComplianceEngineServiceClient<T> {
        inner: tonic::client::Grpc<T>,
    }
    impl ComplianceEngineServiceClient<tonic::transport::Channel> {
        /// Attempt to create a new client by connecting to a given endpoint.
        pub async fn connect<D>(dst: D) -> Result<Self, tonic::transport::Error>
        where
            D: TryInto<tonic::transport::Endpoint>,
            D::Error: Into<StdError>,
        {
            let conn = tonic::transport::Endpoint::new(dst)?.connect().await?;
            Ok(Self::new(conn))
        }
    }
    impl<T> ComplianceEngineServiceClient<T>
    where
        T: tonic::client::GrpcService<tonic::body::Body>,
        T::Error: Into<StdError>,
        T::ResponseBody: Body<Data = Bytes> + std::marker::Send + 'static,
        <T::ResponseBody as Body>::Error: Into<StdError> + std::marker::Send,
    {
        pub fn new(inner: T) -> Self {
            let inner = tonic::client::Grpc::new(inner);
            Self { inner }
        }
        pub fn with_origin(inner: T, origin: Uri) -> Self {
            let inner = tonic::client::Grpc::with_origin(inner, origin);
            Self { inner }
        }
        pub fn with_interceptor<F>(
            inner: T,
            interceptor: F,
        ) -> ComplianceEngineServiceClient<InterceptedService<T, F>>
        where
            F: tonic::service::Interceptor,
            T::ResponseBody: Default,
            T: tonic::codegen::Service<
                http::Request<tonic::body::Body>,
                Response = http::Response<
                    <T as tonic::client::GrpcService<tonic::body::Body>>::ResponseBody,
                >,
            >,
            <T as tonic::codegen::Service<
                http::Request<tonic::body::Body>,
            >>::Error: Into<StdError> + std::marker::Send + std::marker::Sync,
        {
            ComplianceEngineServiceClient::new(
                InterceptedService::new(inner, interceptor),
            )
        }
        /// Compress requests with the given encoding.
        ///
        /// This requires the server to support it otherwise it might respond with an
        /// error.
        #[must_use]
        pub fn send_compressed(mut self, encoding: CompressionEncoding) -> Self {
            self.inner = self.inner.send_compressed(encoding);
            self
        }
        /// Enable decompressing responses.
        #[must_use]
        pub fn accept_compressed(mut self, encoding: CompressionEncoding) -> Self {
            self.inner = self.inner.accept_compressed(encoding);
            self
        }
        /// Limits the maximum size of a decoded message.
        ///
        /// Default: `4MB`
        #[must_use]
        pub fn max_decoding_message_size(mut self, limit: usize) -> Self {
            self.inner = self.inner.max_decoding_message_size(limit);
            self
        }
        /// Limits the maximum size of an encoded message.
        ///
        /// Default: `usize::MAX`
        #[must_use]
        pub fn max_encoding_message_size(mut self, limit: usize) -> Self {
            self.inner = self.inner.max_encoding_message_size(limit);
            self
        }
        pub async fn generate_report(
            &mut self,
            request: impl tonic::IntoRequest<super::GenerateReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GenerateReportResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GenerateReport",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GenerateReport",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_report(
            &mut self,
            request: impl tonic::IntoRequest<super::GetReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetReportResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GetReport",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GetReport",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_reports(
            &mut self,
            request: impl tonic::IntoRequest<super::ListReportsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListReportsResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/ListReports",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "ListReports",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn download_report(
            &mut self,
            request: impl tonic::IntoRequest<super::DownloadReportRequest>,
        ) -> std::result::Result<
            tonic::Response<tonic::codec::Streaming<super::DownloadReportResponse>>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/DownloadReport",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "DownloadReport",
                    ),
                );
            self.inner.server_streaming(req, path, codec).await
        }
        pub async fn attest_report(
            &mut self,
            request: impl tonic::IntoRequest<super::AttestReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::AttestReportResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/AttestReport",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "AttestReport",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn verify_attestation(
            &mut self,
            request: impl tonic::IntoRequest<super::VerifyAttestationRequest>,
        ) -> std::result::Result<
            tonic::Response<super::VerifyAttestationResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/VerifyAttestation",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "VerifyAttestation",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_mirror_block(
            &mut self,
            request: impl tonic::IntoRequest<super::GetMirrorBlockRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMirrorBlockResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GetMirrorBlock",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GetMirrorBlock",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_mirror_blocks(
            &mut self,
            request: impl tonic::IntoRequest<super::ListMirrorBlocksRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMirrorBlocksResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/ListMirrorBlocks",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "ListMirrorBlocks",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_mirror_transaction(
            &mut self,
            request: impl tonic::IntoRequest<super::GetMirrorTransactionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMirrorTransactionResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GetMirrorTransaction",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GetMirrorTransaction",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_mirror_transactions(
            &mut self,
            request: impl tonic::IntoRequest<super::ListMirrorTransactionsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMirrorTransactionsResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/ListMirrorTransactions",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "ListMirrorTransactions",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_mirror_state(
            &mut self,
            request: impl tonic::IntoRequest<super::GetMirrorStateRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMirrorStateResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GetMirrorState",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GetMirrorState",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_mirror_state_writes(
            &mut self,
            request: impl tonic::IntoRequest<super::ListMirrorStateWritesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMirrorStateWritesResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/ListMirrorStateWrites",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "ListMirrorStateWrites",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_mirror_chaincode_events(
            &mut self,
            request: impl tonic::IntoRequest<super::ListMirrorChaincodeEventsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMirrorChaincodeEventsResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/ListMirrorChaincodeEvents",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "ListMirrorChaincodeEvents",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_anomalies(
            &mut self,
            request: impl tonic::IntoRequest<super::ListAnomaliesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListAnomaliesResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/ListAnomalies",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "ListAnomalies",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_anomaly(
            &mut self,
            request: impl tonic::IntoRequest<super::GetAnomalyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetAnomalyResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GetAnomaly",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GetAnomaly",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn acknowledge_anomaly(
            &mut self,
            request: impl tonic::IntoRequest<super::AcknowledgeAnomalyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::AcknowledgeAnomalyResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/AcknowledgeAnomaly",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "AcknowledgeAnomaly",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn submit_regulatory_submission(
            &mut self,
            request: impl tonic::IntoRequest<super::SubmitRegulatorySubmissionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::SubmitRegulatorySubmissionResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/SubmitRegulatorySubmission",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "SubmitRegulatorySubmission",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_regulatory_submission(
            &mut self,
            request: impl tonic::IntoRequest<super::GetRegulatorySubmissionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetRegulatorySubmissionResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GetRegulatorySubmission",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GetRegulatorySubmission",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_archive_status(
            &mut self,
            request: impl tonic::IntoRequest<super::GetArchiveStatusRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetArchiveStatusResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GetArchiveStatus",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GetArchiveStatus",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn request_archive(
            &mut self,
            request: impl tonic::IntoRequest<super::RequestArchiveRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RequestArchiveResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/RequestArchive",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "RequestArchive",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_mirror_health(
            &mut self,
            request: impl tonic::IntoRequest<super::GetMirrorHealthRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMirrorHealthResponse>,
            tonic::Status,
        > {
            self.inner
                .ready()
                .await
                .map_err(|e| {
                    tonic::Status::unknown(
                        format!("Service was not ready: {}", e.into()),
                    )
                })?;
            let codec = tonic_prost::ProstCodec::default();
            let path = http::uri::PathAndQuery::from_static(
                "/control.compliance.v1.ComplianceEngineService/GetMirrorHealth",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.compliance.v1.ComplianceEngineService",
                        "GetMirrorHealth",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
    }
}
/// Generated server implementations.
pub mod compliance_engine_service_server {
    #![allow(
        unused_variables,
        dead_code,
        missing_docs,
        clippy::wildcard_imports,
        clippy::let_unit_value,
    )]
    use tonic::codegen::*;
    /// Generated trait containing gRPC methods that should be implemented for use with ComplianceEngineServiceServer.
    #[async_trait]
    pub trait ComplianceEngineService: std::marker::Send + std::marker::Sync + 'static {
        async fn generate_report(
            &self,
            request: tonic::Request<super::GenerateReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GenerateReportResponse>,
            tonic::Status,
        >;
        async fn get_report(
            &self,
            request: tonic::Request<super::GetReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetReportResponse>,
            tonic::Status,
        >;
        async fn list_reports(
            &self,
            request: tonic::Request<super::ListReportsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListReportsResponse>,
            tonic::Status,
        >;
        /// Server streaming response type for the DownloadReport method.
        type DownloadReportStream: tonic::codegen::tokio_stream::Stream<
                Item = std::result::Result<super::DownloadReportResponse, tonic::Status>,
            >
            + std::marker::Send
            + 'static;
        async fn download_report(
            &self,
            request: tonic::Request<super::DownloadReportRequest>,
        ) -> std::result::Result<
            tonic::Response<Self::DownloadReportStream>,
            tonic::Status,
        >;
        async fn attest_report(
            &self,
            request: tonic::Request<super::AttestReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::AttestReportResponse>,
            tonic::Status,
        >;
        async fn verify_attestation(
            &self,
            request: tonic::Request<super::VerifyAttestationRequest>,
        ) -> std::result::Result<
            tonic::Response<super::VerifyAttestationResponse>,
            tonic::Status,
        >;
        async fn get_mirror_block(
            &self,
            request: tonic::Request<super::GetMirrorBlockRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMirrorBlockResponse>,
            tonic::Status,
        >;
        async fn list_mirror_blocks(
            &self,
            request: tonic::Request<super::ListMirrorBlocksRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMirrorBlocksResponse>,
            tonic::Status,
        >;
        async fn get_mirror_transaction(
            &self,
            request: tonic::Request<super::GetMirrorTransactionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMirrorTransactionResponse>,
            tonic::Status,
        >;
        async fn list_mirror_transactions(
            &self,
            request: tonic::Request<super::ListMirrorTransactionsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMirrorTransactionsResponse>,
            tonic::Status,
        >;
        async fn get_mirror_state(
            &self,
            request: tonic::Request<super::GetMirrorStateRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMirrorStateResponse>,
            tonic::Status,
        >;
        async fn list_mirror_state_writes(
            &self,
            request: tonic::Request<super::ListMirrorStateWritesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMirrorStateWritesResponse>,
            tonic::Status,
        >;
        async fn list_mirror_chaincode_events(
            &self,
            request: tonic::Request<super::ListMirrorChaincodeEventsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMirrorChaincodeEventsResponse>,
            tonic::Status,
        >;
        async fn list_anomalies(
            &self,
            request: tonic::Request<super::ListAnomaliesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListAnomaliesResponse>,
            tonic::Status,
        >;
        async fn get_anomaly(
            &self,
            request: tonic::Request<super::GetAnomalyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetAnomalyResponse>,
            tonic::Status,
        >;
        async fn acknowledge_anomaly(
            &self,
            request: tonic::Request<super::AcknowledgeAnomalyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::AcknowledgeAnomalyResponse>,
            tonic::Status,
        >;
        async fn submit_regulatory_submission(
            &self,
            request: tonic::Request<super::SubmitRegulatorySubmissionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::SubmitRegulatorySubmissionResponse>,
            tonic::Status,
        >;
        async fn get_regulatory_submission(
            &self,
            request: tonic::Request<super::GetRegulatorySubmissionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetRegulatorySubmissionResponse>,
            tonic::Status,
        >;
        async fn get_archive_status(
            &self,
            request: tonic::Request<super::GetArchiveStatusRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetArchiveStatusResponse>,
            tonic::Status,
        >;
        async fn request_archive(
            &self,
            request: tonic::Request<super::RequestArchiveRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RequestArchiveResponse>,
            tonic::Status,
        >;
        async fn get_mirror_health(
            &self,
            request: tonic::Request<super::GetMirrorHealthRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMirrorHealthResponse>,
            tonic::Status,
        >;
    }
    #[derive(Debug)]
    pub struct ComplianceEngineServiceServer<T> {
        inner: Arc<T>,
        accept_compression_encodings: EnabledCompressionEncodings,
        send_compression_encodings: EnabledCompressionEncodings,
        max_decoding_message_size: Option<usize>,
        max_encoding_message_size: Option<usize>,
    }
    impl<T> ComplianceEngineServiceServer<T> {
        pub fn new(inner: T) -> Self {
            Self::from_arc(Arc::new(inner))
        }
        pub fn from_arc(inner: Arc<T>) -> Self {
            Self {
                inner,
                accept_compression_encodings: Default::default(),
                send_compression_encodings: Default::default(),
                max_decoding_message_size: None,
                max_encoding_message_size: None,
            }
        }
        pub fn with_interceptor<F>(
            inner: T,
            interceptor: F,
        ) -> InterceptedService<Self, F>
        where
            F: tonic::service::Interceptor,
        {
            InterceptedService::new(Self::new(inner), interceptor)
        }
        /// Enable decompressing requests with the given encoding.
        #[must_use]
        pub fn accept_compressed(mut self, encoding: CompressionEncoding) -> Self {
            self.accept_compression_encodings.enable(encoding);
            self
        }
        /// Compress responses with the given encoding, if the client supports it.
        #[must_use]
        pub fn send_compressed(mut self, encoding: CompressionEncoding) -> Self {
            self.send_compression_encodings.enable(encoding);
            self
        }
        /// Limits the maximum size of a decoded message.
        ///
        /// Default: `4MB`
        #[must_use]
        pub fn max_decoding_message_size(mut self, limit: usize) -> Self {
            self.max_decoding_message_size = Some(limit);
            self
        }
        /// Limits the maximum size of an encoded message.
        ///
        /// Default: `usize::MAX`
        #[must_use]
        pub fn max_encoding_message_size(mut self, limit: usize) -> Self {
            self.max_encoding_message_size = Some(limit);
            self
        }
    }
    impl<T, B> tonic::codegen::Service<http::Request<B>>
    for ComplianceEngineServiceServer<T>
    where
        T: ComplianceEngineService,
        B: Body + std::marker::Send + 'static,
        B::Error: Into<StdError> + std::marker::Send + 'static,
    {
        type Response = http::Response<tonic::body::Body>;
        type Error = std::convert::Infallible;
        type Future = BoxFuture<Self::Response, Self::Error>;
        fn poll_ready(
            &mut self,
            _cx: &mut Context<'_>,
        ) -> Poll<std::result::Result<(), Self::Error>> {
            Poll::Ready(Ok(()))
        }
        fn call(&mut self, req: http::Request<B>) -> Self::Future {
            match req.uri().path() {
                "/control.compliance.v1.ComplianceEngineService/GenerateReport" => {
                    #[allow(non_camel_case_types)]
                    struct GenerateReportSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GenerateReportRequest>
                    for GenerateReportSvc<T> {
                        type Response = super::GenerateReportResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GenerateReportRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::generate_report(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GenerateReportSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/GetReport" => {
                    #[allow(non_camel_case_types)]
                    struct GetReportSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GetReportRequest>
                    for GetReportSvc<T> {
                        type Response = super::GetReportResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetReportRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::get_report(&inner, request)
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GetReportSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/ListReports" => {
                    #[allow(non_camel_case_types)]
                    struct ListReportsSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::ListReportsRequest>
                    for ListReportsSvc<T> {
                        type Response = super::ListReportsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListReportsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::list_reports(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = ListReportsSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/DownloadReport" => {
                    #[allow(non_camel_case_types)]
                    struct DownloadReportSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::ServerStreamingService<super::DownloadReportRequest>
                    for DownloadReportSvc<T> {
                        type Response = super::DownloadReportResponse;
                        type ResponseStream = T::DownloadReportStream;
                        type Future = BoxFuture<
                            tonic::Response<Self::ResponseStream>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::DownloadReportRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::download_report(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = DownloadReportSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.server_streaming(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/AttestReport" => {
                    #[allow(non_camel_case_types)]
                    struct AttestReportSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::AttestReportRequest>
                    for AttestReportSvc<T> {
                        type Response = super::AttestReportResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::AttestReportRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::attest_report(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = AttestReportSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/VerifyAttestation" => {
                    #[allow(non_camel_case_types)]
                    struct VerifyAttestationSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::VerifyAttestationRequest>
                    for VerifyAttestationSvc<T> {
                        type Response = super::VerifyAttestationResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::VerifyAttestationRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::verify_attestation(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = VerifyAttestationSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/GetMirrorBlock" => {
                    #[allow(non_camel_case_types)]
                    struct GetMirrorBlockSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GetMirrorBlockRequest>
                    for GetMirrorBlockSvc<T> {
                        type Response = super::GetMirrorBlockResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetMirrorBlockRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::get_mirror_block(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GetMirrorBlockSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/ListMirrorBlocks" => {
                    #[allow(non_camel_case_types)]
                    struct ListMirrorBlocksSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::ListMirrorBlocksRequest>
                    for ListMirrorBlocksSvc<T> {
                        type Response = super::ListMirrorBlocksResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListMirrorBlocksRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::list_mirror_blocks(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = ListMirrorBlocksSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/GetMirrorTransaction" => {
                    #[allow(non_camel_case_types)]
                    struct GetMirrorTransactionSvc<T: ComplianceEngineService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GetMirrorTransactionRequest>
                    for GetMirrorTransactionSvc<T> {
                        type Response = super::GetMirrorTransactionResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetMirrorTransactionRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::get_mirror_transaction(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GetMirrorTransactionSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/ListMirrorTransactions" => {
                    #[allow(non_camel_case_types)]
                    struct ListMirrorTransactionsSvc<T: ComplianceEngineService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::ListMirrorTransactionsRequest>
                    for ListMirrorTransactionsSvc<T> {
                        type Response = super::ListMirrorTransactionsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListMirrorTransactionsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::list_mirror_transactions(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = ListMirrorTransactionsSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/GetMirrorState" => {
                    #[allow(non_camel_case_types)]
                    struct GetMirrorStateSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GetMirrorStateRequest>
                    for GetMirrorStateSvc<T> {
                        type Response = super::GetMirrorStateResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetMirrorStateRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::get_mirror_state(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GetMirrorStateSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/ListMirrorStateWrites" => {
                    #[allow(non_camel_case_types)]
                    struct ListMirrorStateWritesSvc<T: ComplianceEngineService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::ListMirrorStateWritesRequest>
                    for ListMirrorStateWritesSvc<T> {
                        type Response = super::ListMirrorStateWritesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListMirrorStateWritesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::list_mirror_state_writes(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = ListMirrorStateWritesSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/ListMirrorChaincodeEvents" => {
                    #[allow(non_camel_case_types)]
                    struct ListMirrorChaincodeEventsSvc<T: ComplianceEngineService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<
                        super::ListMirrorChaincodeEventsRequest,
                    > for ListMirrorChaincodeEventsSvc<T> {
                        type Response = super::ListMirrorChaincodeEventsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::ListMirrorChaincodeEventsRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::list_mirror_chaincode_events(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = ListMirrorChaincodeEventsSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/ListAnomalies" => {
                    #[allow(non_camel_case_types)]
                    struct ListAnomaliesSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::ListAnomaliesRequest>
                    for ListAnomaliesSvc<T> {
                        type Response = super::ListAnomaliesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListAnomaliesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::list_anomalies(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = ListAnomaliesSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/GetAnomaly" => {
                    #[allow(non_camel_case_types)]
                    struct GetAnomalySvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GetAnomalyRequest>
                    for GetAnomalySvc<T> {
                        type Response = super::GetAnomalyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetAnomalyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::get_anomaly(&inner, request)
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GetAnomalySvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/AcknowledgeAnomaly" => {
                    #[allow(non_camel_case_types)]
                    struct AcknowledgeAnomalySvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::AcknowledgeAnomalyRequest>
                    for AcknowledgeAnomalySvc<T> {
                        type Response = super::AcknowledgeAnomalyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::AcknowledgeAnomalyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::acknowledge_anomaly(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = AcknowledgeAnomalySvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/SubmitRegulatorySubmission" => {
                    #[allow(non_camel_case_types)]
                    struct SubmitRegulatorySubmissionSvc<T: ComplianceEngineService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<
                        super::SubmitRegulatorySubmissionRequest,
                    > for SubmitRegulatorySubmissionSvc<T> {
                        type Response = super::SubmitRegulatorySubmissionResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::SubmitRegulatorySubmissionRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::submit_regulatory_submission(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = SubmitRegulatorySubmissionSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/GetRegulatorySubmission" => {
                    #[allow(non_camel_case_types)]
                    struct GetRegulatorySubmissionSvc<T: ComplianceEngineService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GetRegulatorySubmissionRequest>
                    for GetRegulatorySubmissionSvc<T> {
                        type Response = super::GetRegulatorySubmissionResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::GetRegulatorySubmissionRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::get_regulatory_submission(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GetRegulatorySubmissionSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/GetArchiveStatus" => {
                    #[allow(non_camel_case_types)]
                    struct GetArchiveStatusSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GetArchiveStatusRequest>
                    for GetArchiveStatusSvc<T> {
                        type Response = super::GetArchiveStatusResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetArchiveStatusRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::get_archive_status(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GetArchiveStatusSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/RequestArchive" => {
                    #[allow(non_camel_case_types)]
                    struct RequestArchiveSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::RequestArchiveRequest>
                    for RequestArchiveSvc<T> {
                        type Response = super::RequestArchiveResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RequestArchiveRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::request_archive(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = RequestArchiveSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.compliance.v1.ComplianceEngineService/GetMirrorHealth" => {
                    #[allow(non_camel_case_types)]
                    struct GetMirrorHealthSvc<T: ComplianceEngineService>(pub Arc<T>);
                    impl<
                        T: ComplianceEngineService,
                    > tonic::server::UnaryService<super::GetMirrorHealthRequest>
                    for GetMirrorHealthSvc<T> {
                        type Response = super::GetMirrorHealthResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetMirrorHealthRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ComplianceEngineService>::get_mirror_health(
                                        &inner,
                                        request,
                                    )
                                    .await
                            };
                            Box::pin(fut)
                        }
                    }
                    let accept_compression_encodings = self.accept_compression_encodings;
                    let send_compression_encodings = self.send_compression_encodings;
                    let max_decoding_message_size = self.max_decoding_message_size;
                    let max_encoding_message_size = self.max_encoding_message_size;
                    let inner = self.inner.clone();
                    let fut = async move {
                        let method = GetMirrorHealthSvc(inner);
                        let codec = tonic_prost::ProstCodec::default();
                        let mut grpc = tonic::server::Grpc::new(codec)
                            .apply_compression_config(
                                accept_compression_encodings,
                                send_compression_encodings,
                            )
                            .apply_max_message_size_config(
                                max_decoding_message_size,
                                max_encoding_message_size,
                            );
                        let res = grpc.unary(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                _ => {
                    Box::pin(async move {
                        let mut response = http::Response::new(
                            tonic::body::Body::default(),
                        );
                        let headers = response.headers_mut();
                        headers
                            .insert(
                                tonic::Status::GRPC_STATUS,
                                (tonic::Code::Unimplemented as i32).into(),
                            );
                        headers
                            .insert(
                                http::header::CONTENT_TYPE,
                                tonic::metadata::GRPC_CONTENT_TYPE,
                            );
                        Ok(response)
                    })
                }
            }
        }
    }
    impl<T> Clone for ComplianceEngineServiceServer<T> {
        fn clone(&self) -> Self {
            let inner = self.inner.clone();
            Self {
                inner,
                accept_compression_encodings: self.accept_compression_encodings,
                send_compression_encodings: self.send_compression_encodings,
                max_decoding_message_size: self.max_decoding_message_size,
                max_encoding_message_size: self.max_encoding_message_size,
            }
        }
    }
    /// Generated gRPC service name
    pub const SERVICE_NAME: &str = "control.compliance.v1.ComplianceEngineService";
    impl<T> tonic::server::NamedService for ComplianceEngineServiceServer<T> {
        const NAME: &'static str = SERVICE_NAME;
    }
}
