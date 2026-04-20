// @generated
/// Generated client implementations.
pub mod oracle_gateway_service_client {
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
    pub struct OracleGatewayServiceClient<T> {
        inner: tonic::client::Grpc<T>,
    }
    impl OracleGatewayServiceClient<tonic::transport::Channel> {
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
    impl<T> OracleGatewayServiceClient<T>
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
        ) -> OracleGatewayServiceClient<InterceptedService<T, F>>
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
            OracleGatewayServiceClient::new(InterceptedService::new(inner, interceptor))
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
        pub async fn register_source(
            &mut self,
            request: impl tonic::IntoRequest<super::RegisterSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RegisterSourceResponse>,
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
                "/control.oracle.v1.OracleGatewayService/RegisterSource",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "RegisterSource",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_source(
            &mut self,
            request: impl tonic::IntoRequest<super::GetSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetSourceResponse>,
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
                "/control.oracle.v1.OracleGatewayService/GetSource",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "GetSource",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_sources(
            &mut self,
            request: impl tonic::IntoRequest<super::ListSourcesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListSourcesResponse>,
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
                "/control.oracle.v1.OracleGatewayService/ListSources",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "ListSources",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn update_source(
            &mut self,
            request: impl tonic::IntoRequest<super::UpdateSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::UpdateSourceResponse>,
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
                "/control.oracle.v1.OracleGatewayService/UpdateSource",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "UpdateSource",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn suspend_source(
            &mut self,
            request: impl tonic::IntoRequest<super::SuspendSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::SuspendSourceResponse>,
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
                "/control.oracle.v1.OracleGatewayService/SuspendSource",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "SuspendSource",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn resume_source(
            &mut self,
            request: impl tonic::IntoRequest<super::ResumeSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ResumeSourceResponse>,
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
                "/control.oracle.v1.OracleGatewayService/ResumeSource",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "ResumeSource",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn inject_data(
            &mut self,
            request: impl tonic::IntoRequest<super::InjectDataRequest>,
        ) -> std::result::Result<
            tonic::Response<super::InjectDataResponse>,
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
                "/control.oracle.v1.OracleGatewayService/InjectData",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "InjectData",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn inject_data_stream(
            &mut self,
            request: impl tonic::IntoStreamingRequest<
                Message = super::InjectDataStreamRequest,
            >,
        ) -> std::result::Result<
            tonic::Response<tonic::codec::Streaming<super::InjectDataStreamResponse>>,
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
                "/control.oracle.v1.OracleGatewayService/InjectDataStream",
            );
            let mut req = request.into_streaming_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "InjectDataStream",
                    ),
                );
            self.inner.streaming(req, path, codec).await
        }
        pub async fn get_sequence_ledger(
            &mut self,
            request: impl tonic::IntoRequest<super::GetSequenceLedgerRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetSequenceLedgerResponse>,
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
                "/control.oracle.v1.OracleGatewayService/GetSequenceLedger",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "GetSequenceLedger",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_sequence_gaps(
            &mut self,
            request: impl tonic::IntoRequest<super::GetSequenceGapsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetSequenceGapsResponse>,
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
                "/control.oracle.v1.OracleGatewayService/GetSequenceGaps",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "GetSequenceGaps",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn resolve_gap(
            &mut self,
            request: impl tonic::IntoRequest<super::ResolveGapRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ResolveGapResponse>,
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
                "/control.oracle.v1.OracleGatewayService/ResolveGap",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "ResolveGap",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_outbound_queue(
            &mut self,
            request: impl tonic::IntoRequest<super::GetOutboundQueueRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetOutboundQueueResponse>,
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
                "/control.oracle.v1.OracleGatewayService/GetOutboundQueue",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "GetOutboundQueue",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn retry_outbound(
            &mut self,
            request: impl tonic::IntoRequest<super::RetryOutboundRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RetryOutboundResponse>,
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
                "/control.oracle.v1.OracleGatewayService/RetryOutbound",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "RetryOutbound",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_ingestion_logs(
            &mut self,
            request: impl tonic::IntoRequest<super::ListIngestionLogsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListIngestionLogsResponse>,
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
                "/control.oracle.v1.OracleGatewayService/ListIngestionLogs",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "ListIngestionLogs",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_verification_failures(
            &mut self,
            request: impl tonic::IntoRequest<super::GetVerificationFailuresRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetVerificationFailuresResponse>,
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
                "/control.oracle.v1.OracleGatewayService/GetVerificationFailures",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.oracle.v1.OracleGatewayService",
                        "GetVerificationFailures",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
    }
}
/// Generated server implementations.
pub mod oracle_gateway_service_server {
    #![allow(
        unused_variables,
        dead_code,
        missing_docs,
        clippy::wildcard_imports,
        clippy::let_unit_value,
    )]
    use tonic::codegen::*;
    /// Generated trait containing gRPC methods that should be implemented for use with OracleGatewayServiceServer.
    #[async_trait]
    pub trait OracleGatewayService: std::marker::Send + std::marker::Sync + 'static {
        async fn register_source(
            &self,
            request: tonic::Request<super::RegisterSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RegisterSourceResponse>,
            tonic::Status,
        >;
        async fn get_source(
            &self,
            request: tonic::Request<super::GetSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetSourceResponse>,
            tonic::Status,
        >;
        async fn list_sources(
            &self,
            request: tonic::Request<super::ListSourcesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListSourcesResponse>,
            tonic::Status,
        >;
        async fn update_source(
            &self,
            request: tonic::Request<super::UpdateSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::UpdateSourceResponse>,
            tonic::Status,
        >;
        async fn suspend_source(
            &self,
            request: tonic::Request<super::SuspendSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::SuspendSourceResponse>,
            tonic::Status,
        >;
        async fn resume_source(
            &self,
            request: tonic::Request<super::ResumeSourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ResumeSourceResponse>,
            tonic::Status,
        >;
        async fn inject_data(
            &self,
            request: tonic::Request<super::InjectDataRequest>,
        ) -> std::result::Result<
            tonic::Response<super::InjectDataResponse>,
            tonic::Status,
        >;
        /// Server streaming response type for the InjectDataStream method.
        type InjectDataStreamStream: tonic::codegen::tokio_stream::Stream<
                Item = std::result::Result<
                    super::InjectDataStreamResponse,
                    tonic::Status,
                >,
            >
            + std::marker::Send
            + 'static;
        async fn inject_data_stream(
            &self,
            request: tonic::Request<tonic::Streaming<super::InjectDataStreamRequest>>,
        ) -> std::result::Result<
            tonic::Response<Self::InjectDataStreamStream>,
            tonic::Status,
        >;
        async fn get_sequence_ledger(
            &self,
            request: tonic::Request<super::GetSequenceLedgerRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetSequenceLedgerResponse>,
            tonic::Status,
        >;
        async fn get_sequence_gaps(
            &self,
            request: tonic::Request<super::GetSequenceGapsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetSequenceGapsResponse>,
            tonic::Status,
        >;
        async fn resolve_gap(
            &self,
            request: tonic::Request<super::ResolveGapRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ResolveGapResponse>,
            tonic::Status,
        >;
        async fn get_outbound_queue(
            &self,
            request: tonic::Request<super::GetOutboundQueueRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetOutboundQueueResponse>,
            tonic::Status,
        >;
        async fn retry_outbound(
            &self,
            request: tonic::Request<super::RetryOutboundRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RetryOutboundResponse>,
            tonic::Status,
        >;
        async fn list_ingestion_logs(
            &self,
            request: tonic::Request<super::ListIngestionLogsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListIngestionLogsResponse>,
            tonic::Status,
        >;
        async fn get_verification_failures(
            &self,
            request: tonic::Request<super::GetVerificationFailuresRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetVerificationFailuresResponse>,
            tonic::Status,
        >;
    }
    #[derive(Debug)]
    pub struct OracleGatewayServiceServer<T> {
        inner: Arc<T>,
        accept_compression_encodings: EnabledCompressionEncodings,
        send_compression_encodings: EnabledCompressionEncodings,
        max_decoding_message_size: Option<usize>,
        max_encoding_message_size: Option<usize>,
    }
    impl<T> OracleGatewayServiceServer<T> {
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
    for OracleGatewayServiceServer<T>
    where
        T: OracleGatewayService,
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
                "/control.oracle.v1.OracleGatewayService/RegisterSource" => {
                    #[allow(non_camel_case_types)]
                    struct RegisterSourceSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::RegisterSourceRequest>
                    for RegisterSourceSvc<T> {
                        type Response = super::RegisterSourceResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RegisterSourceRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::register_source(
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
                        let method = RegisterSourceSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/GetSource" => {
                    #[allow(non_camel_case_types)]
                    struct GetSourceSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::GetSourceRequest>
                    for GetSourceSvc<T> {
                        type Response = super::GetSourceResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetSourceRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::get_source(&inner, request)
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
                        let method = GetSourceSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/ListSources" => {
                    #[allow(non_camel_case_types)]
                    struct ListSourcesSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::ListSourcesRequest>
                    for ListSourcesSvc<T> {
                        type Response = super::ListSourcesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListSourcesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::list_sources(&inner, request)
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
                        let method = ListSourcesSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/UpdateSource" => {
                    #[allow(non_camel_case_types)]
                    struct UpdateSourceSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::UpdateSourceRequest>
                    for UpdateSourceSvc<T> {
                        type Response = super::UpdateSourceResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::UpdateSourceRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::update_source(&inner, request)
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
                        let method = UpdateSourceSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/SuspendSource" => {
                    #[allow(non_camel_case_types)]
                    struct SuspendSourceSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::SuspendSourceRequest>
                    for SuspendSourceSvc<T> {
                        type Response = super::SuspendSourceResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::SuspendSourceRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::suspend_source(&inner, request)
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
                        let method = SuspendSourceSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/ResumeSource" => {
                    #[allow(non_camel_case_types)]
                    struct ResumeSourceSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::ResumeSourceRequest>
                    for ResumeSourceSvc<T> {
                        type Response = super::ResumeSourceResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ResumeSourceRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::resume_source(&inner, request)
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
                        let method = ResumeSourceSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/InjectData" => {
                    #[allow(non_camel_case_types)]
                    struct InjectDataSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::InjectDataRequest>
                    for InjectDataSvc<T> {
                        type Response = super::InjectDataResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::InjectDataRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::inject_data(&inner, request)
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
                        let method = InjectDataSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/InjectDataStream" => {
                    #[allow(non_camel_case_types)]
                    struct InjectDataStreamSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::StreamingService<super::InjectDataStreamRequest>
                    for InjectDataStreamSvc<T> {
                        type Response = super::InjectDataStreamResponse;
                        type ResponseStream = T::InjectDataStreamStream;
                        type Future = BoxFuture<
                            tonic::Response<Self::ResponseStream>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                tonic::Streaming<super::InjectDataStreamRequest>,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::inject_data_stream(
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
                        let method = InjectDataStreamSvc(inner);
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
                        let res = grpc.streaming(method, req).await;
                        Ok(res)
                    };
                    Box::pin(fut)
                }
                "/control.oracle.v1.OracleGatewayService/GetSequenceLedger" => {
                    #[allow(non_camel_case_types)]
                    struct GetSequenceLedgerSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::GetSequenceLedgerRequest>
                    for GetSequenceLedgerSvc<T> {
                        type Response = super::GetSequenceLedgerResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetSequenceLedgerRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::get_sequence_ledger(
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
                        let method = GetSequenceLedgerSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/GetSequenceGaps" => {
                    #[allow(non_camel_case_types)]
                    struct GetSequenceGapsSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::GetSequenceGapsRequest>
                    for GetSequenceGapsSvc<T> {
                        type Response = super::GetSequenceGapsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetSequenceGapsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::get_sequence_gaps(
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
                        let method = GetSequenceGapsSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/ResolveGap" => {
                    #[allow(non_camel_case_types)]
                    struct ResolveGapSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::ResolveGapRequest>
                    for ResolveGapSvc<T> {
                        type Response = super::ResolveGapResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ResolveGapRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::resolve_gap(&inner, request)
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
                        let method = ResolveGapSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/GetOutboundQueue" => {
                    #[allow(non_camel_case_types)]
                    struct GetOutboundQueueSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::GetOutboundQueueRequest>
                    for GetOutboundQueueSvc<T> {
                        type Response = super::GetOutboundQueueResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetOutboundQueueRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::get_outbound_queue(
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
                        let method = GetOutboundQueueSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/RetryOutbound" => {
                    #[allow(non_camel_case_types)]
                    struct RetryOutboundSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::RetryOutboundRequest>
                    for RetryOutboundSvc<T> {
                        type Response = super::RetryOutboundResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RetryOutboundRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::retry_outbound(&inner, request)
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
                        let method = RetryOutboundSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/ListIngestionLogs" => {
                    #[allow(non_camel_case_types)]
                    struct ListIngestionLogsSvc<T: OracleGatewayService>(pub Arc<T>);
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::ListIngestionLogsRequest>
                    for ListIngestionLogsSvc<T> {
                        type Response = super::ListIngestionLogsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListIngestionLogsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::list_ingestion_logs(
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
                        let method = ListIngestionLogsSvc(inner);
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
                "/control.oracle.v1.OracleGatewayService/GetVerificationFailures" => {
                    #[allow(non_camel_case_types)]
                    struct GetVerificationFailuresSvc<T: OracleGatewayService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: OracleGatewayService,
                    > tonic::server::UnaryService<super::GetVerificationFailuresRequest>
                    for GetVerificationFailuresSvc<T> {
                        type Response = super::GetVerificationFailuresResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::GetVerificationFailuresRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OracleGatewayService>::get_verification_failures(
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
                        let method = GetVerificationFailuresSvc(inner);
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
    impl<T> Clone for OracleGatewayServiceServer<T> {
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
    pub const SERVICE_NAME: &str = "control.oracle.v1.OracleGatewayService";
    impl<T> tonic::server::NamedService for OracleGatewayServiceServer<T> {
        const NAME: &'static str = SERVICE_NAME;
    }
}
