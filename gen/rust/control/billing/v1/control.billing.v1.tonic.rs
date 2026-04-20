// @generated
/// Generated client implementations.
pub mod billing_engine_service_client {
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
    pub struct BillingEngineServiceClient<T> {
        inner: tonic::client::Grpc<T>,
    }
    impl BillingEngineServiceClient<tonic::transport::Channel> {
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
    impl<T> BillingEngineServiceClient<T>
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
        ) -> BillingEngineServiceClient<InterceptedService<T, F>>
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
            BillingEngineServiceClient::new(InterceptedService::new(inner, interceptor))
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
        pub async fn ingest_billing_event(
            &mut self,
            request: impl tonic::IntoRequest<super::IngestBillingEventRequest>,
        ) -> std::result::Result<
            tonic::Response<super::IngestBillingEventResponse>,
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
                "/control.billing.v1.BillingEngineService/IngestBillingEvent",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "IngestBillingEvent",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn batch_ingest_billing_event(
            &mut self,
            request: impl tonic::IntoRequest<super::BatchIngestBillingEventRequest>,
        ) -> std::result::Result<
            tonic::Response<super::BatchIngestBillingEventResponse>,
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
                "/control.billing.v1.BillingEngineService/BatchIngestBillingEvent",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "BatchIngestBillingEvent",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_usage_report(
            &mut self,
            request: impl tonic::IntoRequest<super::GetUsageReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetUsageReportResponse>,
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
                "/control.billing.v1.BillingEngineService/GetUsageReport",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "GetUsageReport",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn generate_invoice(
            &mut self,
            request: impl tonic::IntoRequest<super::GenerateInvoiceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GenerateInvoiceResponse>,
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
                "/control.billing.v1.BillingEngineService/GenerateInvoice",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "GenerateInvoice",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_invoice(
            &mut self,
            request: impl tonic::IntoRequest<super::GetInvoiceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetInvoiceResponse>,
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
                "/control.billing.v1.BillingEngineService/GetInvoice",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "GetInvoice",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_invoices(
            &mut self,
            request: impl tonic::IntoRequest<super::ListInvoicesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListInvoicesResponse>,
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
                "/control.billing.v1.BillingEngineService/ListInvoices",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "ListInvoices",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_pricing_tier(
            &mut self,
            request: impl tonic::IntoRequest<super::GetPricingTierRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetPricingTierResponse>,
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
                "/control.billing.v1.BillingEngineService/GetPricingTier",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "GetPricingTier",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_pricing_tiers(
            &mut self,
            request: impl tonic::IntoRequest<super::ListPricingTiersRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListPricingTiersResponse>,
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
                "/control.billing.v1.BillingEngineService/ListPricingTiers",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "ListPricingTiers",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn update_pricing_tier(
            &mut self,
            request: impl tonic::IntoRequest<super::UpdatePricingTierRequest>,
        ) -> std::result::Result<
            tonic::Response<super::UpdatePricingTierResponse>,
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
                "/control.billing.v1.BillingEngineService/UpdatePricingTier",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "UpdatePricingTier",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_metered_resource(
            &mut self,
            request: impl tonic::IntoRequest<super::GetMeteredResourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMeteredResourceResponse>,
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
                "/control.billing.v1.BillingEngineService/GetMeteredResource",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "GetMeteredResource",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_metered_resources(
            &mut self,
            request: impl tonic::IntoRequest<super::ListMeteredResourcesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMeteredResourcesResponse>,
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
                "/control.billing.v1.BillingEngineService/ListMeteredResources",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.billing.v1.BillingEngineService",
                        "ListMeteredResources",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
    }
}
/// Generated server implementations.
pub mod billing_engine_service_server {
    #![allow(
        unused_variables,
        dead_code,
        missing_docs,
        clippy::wildcard_imports,
        clippy::let_unit_value,
    )]
    use tonic::codegen::*;
    /// Generated trait containing gRPC methods that should be implemented for use with BillingEngineServiceServer.
    #[async_trait]
    pub trait BillingEngineService: std::marker::Send + std::marker::Sync + 'static {
        async fn ingest_billing_event(
            &self,
            request: tonic::Request<super::IngestBillingEventRequest>,
        ) -> std::result::Result<
            tonic::Response<super::IngestBillingEventResponse>,
            tonic::Status,
        >;
        async fn batch_ingest_billing_event(
            &self,
            request: tonic::Request<super::BatchIngestBillingEventRequest>,
        ) -> std::result::Result<
            tonic::Response<super::BatchIngestBillingEventResponse>,
            tonic::Status,
        >;
        async fn get_usage_report(
            &self,
            request: tonic::Request<super::GetUsageReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetUsageReportResponse>,
            tonic::Status,
        >;
        async fn generate_invoice(
            &self,
            request: tonic::Request<super::GenerateInvoiceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GenerateInvoiceResponse>,
            tonic::Status,
        >;
        async fn get_invoice(
            &self,
            request: tonic::Request<super::GetInvoiceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetInvoiceResponse>,
            tonic::Status,
        >;
        async fn list_invoices(
            &self,
            request: tonic::Request<super::ListInvoicesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListInvoicesResponse>,
            tonic::Status,
        >;
        async fn get_pricing_tier(
            &self,
            request: tonic::Request<super::GetPricingTierRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetPricingTierResponse>,
            tonic::Status,
        >;
        async fn list_pricing_tiers(
            &self,
            request: tonic::Request<super::ListPricingTiersRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListPricingTiersResponse>,
            tonic::Status,
        >;
        async fn update_pricing_tier(
            &self,
            request: tonic::Request<super::UpdatePricingTierRequest>,
        ) -> std::result::Result<
            tonic::Response<super::UpdatePricingTierResponse>,
            tonic::Status,
        >;
        async fn get_metered_resource(
            &self,
            request: tonic::Request<super::GetMeteredResourceRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMeteredResourceResponse>,
            tonic::Status,
        >;
        async fn list_metered_resources(
            &self,
            request: tonic::Request<super::ListMeteredResourcesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMeteredResourcesResponse>,
            tonic::Status,
        >;
    }
    #[derive(Debug)]
    pub struct BillingEngineServiceServer<T> {
        inner: Arc<T>,
        accept_compression_encodings: EnabledCompressionEncodings,
        send_compression_encodings: EnabledCompressionEncodings,
        max_decoding_message_size: Option<usize>,
        max_encoding_message_size: Option<usize>,
    }
    impl<T> BillingEngineServiceServer<T> {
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
    for BillingEngineServiceServer<T>
    where
        T: BillingEngineService,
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
                "/control.billing.v1.BillingEngineService/IngestBillingEvent" => {
                    #[allow(non_camel_case_types)]
                    struct IngestBillingEventSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::IngestBillingEventRequest>
                    for IngestBillingEventSvc<T> {
                        type Response = super::IngestBillingEventResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::IngestBillingEventRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::ingest_billing_event(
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
                        let method = IngestBillingEventSvc(inner);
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
                "/control.billing.v1.BillingEngineService/BatchIngestBillingEvent" => {
                    #[allow(non_camel_case_types)]
                    struct BatchIngestBillingEventSvc<T: BillingEngineService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::BatchIngestBillingEventRequest>
                    for BatchIngestBillingEventSvc<T> {
                        type Response = super::BatchIngestBillingEventResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::BatchIngestBillingEventRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::batch_ingest_billing_event(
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
                        let method = BatchIngestBillingEventSvc(inner);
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
                "/control.billing.v1.BillingEngineService/GetUsageReport" => {
                    #[allow(non_camel_case_types)]
                    struct GetUsageReportSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::GetUsageReportRequest>
                    for GetUsageReportSvc<T> {
                        type Response = super::GetUsageReportResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetUsageReportRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::get_usage_report(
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
                        let method = GetUsageReportSvc(inner);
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
                "/control.billing.v1.BillingEngineService/GenerateInvoice" => {
                    #[allow(non_camel_case_types)]
                    struct GenerateInvoiceSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::GenerateInvoiceRequest>
                    for GenerateInvoiceSvc<T> {
                        type Response = super::GenerateInvoiceResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GenerateInvoiceRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::generate_invoice(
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
                        let method = GenerateInvoiceSvc(inner);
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
                "/control.billing.v1.BillingEngineService/GetInvoice" => {
                    #[allow(non_camel_case_types)]
                    struct GetInvoiceSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::GetInvoiceRequest>
                    for GetInvoiceSvc<T> {
                        type Response = super::GetInvoiceResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetInvoiceRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::get_invoice(&inner, request)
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
                        let method = GetInvoiceSvc(inner);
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
                "/control.billing.v1.BillingEngineService/ListInvoices" => {
                    #[allow(non_camel_case_types)]
                    struct ListInvoicesSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::ListInvoicesRequest>
                    for ListInvoicesSvc<T> {
                        type Response = super::ListInvoicesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListInvoicesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::list_invoices(&inner, request)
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
                        let method = ListInvoicesSvc(inner);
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
                "/control.billing.v1.BillingEngineService/GetPricingTier" => {
                    #[allow(non_camel_case_types)]
                    struct GetPricingTierSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::GetPricingTierRequest>
                    for GetPricingTierSvc<T> {
                        type Response = super::GetPricingTierResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetPricingTierRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::get_pricing_tier(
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
                        let method = GetPricingTierSvc(inner);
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
                "/control.billing.v1.BillingEngineService/ListPricingTiers" => {
                    #[allow(non_camel_case_types)]
                    struct ListPricingTiersSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::ListPricingTiersRequest>
                    for ListPricingTiersSvc<T> {
                        type Response = super::ListPricingTiersResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListPricingTiersRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::list_pricing_tiers(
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
                        let method = ListPricingTiersSvc(inner);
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
                "/control.billing.v1.BillingEngineService/UpdatePricingTier" => {
                    #[allow(non_camel_case_types)]
                    struct UpdatePricingTierSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::UpdatePricingTierRequest>
                    for UpdatePricingTierSvc<T> {
                        type Response = super::UpdatePricingTierResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::UpdatePricingTierRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::update_pricing_tier(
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
                        let method = UpdatePricingTierSvc(inner);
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
                "/control.billing.v1.BillingEngineService/GetMeteredResource" => {
                    #[allow(non_camel_case_types)]
                    struct GetMeteredResourceSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::GetMeteredResourceRequest>
                    for GetMeteredResourceSvc<T> {
                        type Response = super::GetMeteredResourceResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetMeteredResourceRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::get_metered_resource(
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
                        let method = GetMeteredResourceSvc(inner);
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
                "/control.billing.v1.BillingEngineService/ListMeteredResources" => {
                    #[allow(non_camel_case_types)]
                    struct ListMeteredResourcesSvc<T: BillingEngineService>(pub Arc<T>);
                    impl<
                        T: BillingEngineService,
                    > tonic::server::UnaryService<super::ListMeteredResourcesRequest>
                    for ListMeteredResourcesSvc<T> {
                        type Response = super::ListMeteredResourcesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListMeteredResourcesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as BillingEngineService>::list_metered_resources(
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
                        let method = ListMeteredResourcesSvc(inner);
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
    impl<T> Clone for BillingEngineServiceServer<T> {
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
    pub const SERVICE_NAME: &str = "control.billing.v1.BillingEngineService";
    impl<T> tonic::server::NamedService for BillingEngineServiceServer<T> {
        const NAME: &'static str = SERVICE_NAME;
    }
}
