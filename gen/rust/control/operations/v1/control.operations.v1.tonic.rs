// @generated
/// Generated client implementations.
pub mod operations_service_client {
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
    pub struct OperationsServiceClient<T> {
        inner: tonic::client::Grpc<T>,
    }
    impl OperationsServiceClient<tonic::transport::Channel> {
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
    impl<T> OperationsServiceClient<T>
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
        ) -> OperationsServiceClient<InterceptedService<T, F>>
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
            OperationsServiceClient::new(InterceptedService::new(inner, interceptor))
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
        pub async fn create_backup_policy(
            &mut self,
            request: impl tonic::IntoRequest<super::CreateBackupPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateBackupPolicyResponse>,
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
                "/control.operations.v1.OperationsService/CreateBackupPolicy",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "CreateBackupPolicy",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_backup_policy(
            &mut self,
            request: impl tonic::IntoRequest<super::GetBackupPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetBackupPolicyResponse>,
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
                "/control.operations.v1.OperationsService/GetBackupPolicy",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "GetBackupPolicy",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_backup_policies(
            &mut self,
            request: impl tonic::IntoRequest<super::ListBackupPoliciesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListBackupPoliciesResponse>,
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
                "/control.operations.v1.OperationsService/ListBackupPolicies",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ListBackupPolicies",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn execute_backup(
            &mut self,
            request: impl tonic::IntoRequest<super::ExecuteBackupRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ExecuteBackupResponse>,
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
                "/control.operations.v1.OperationsService/ExecuteBackup",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ExecuteBackup",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_restore_point(
            &mut self,
            request: impl tonic::IntoRequest<super::GetRestorePointRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetRestorePointResponse>,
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
                "/control.operations.v1.OperationsService/GetRestorePoint",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "GetRestorePoint",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_restore_points(
            &mut self,
            request: impl tonic::IntoRequest<super::ListRestorePointsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListRestorePointsResponse>,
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
                "/control.operations.v1.OperationsService/ListRestorePoints",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ListRestorePoints",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn execute_restore(
            &mut self,
            request: impl tonic::IntoRequest<super::ExecuteRestoreRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ExecuteRestoreResponse>,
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
                "/control.operations.v1.OperationsService/ExecuteRestore",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ExecuteRestore",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn create_scheduled_job(
            &mut self,
            request: impl tonic::IntoRequest<super::CreateScheduledJobRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateScheduledJobResponse>,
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
                "/control.operations.v1.OperationsService/CreateScheduledJob",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "CreateScheduledJob",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_scheduled_job(
            &mut self,
            request: impl tonic::IntoRequest<super::GetScheduledJobRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetScheduledJobResponse>,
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
                "/control.operations.v1.OperationsService/GetScheduledJob",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "GetScheduledJob",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_scheduled_jobs(
            &mut self,
            request: impl tonic::IntoRequest<super::ListScheduledJobsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListScheduledJobsResponse>,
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
                "/control.operations.v1.OperationsService/ListScheduledJobs",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ListScheduledJobs",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn execute_scheduled_job(
            &mut self,
            request: impl tonic::IntoRequest<super::ExecuteScheduledJobRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ExecuteScheduledJobResponse>,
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
                "/control.operations.v1.OperationsService/ExecuteScheduledJob",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ExecuteScheduledJob",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn cancel_scheduled_job(
            &mut self,
            request: impl tonic::IntoRequest<super::CancelScheduledJobRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CancelScheduledJobResponse>,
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
                "/control.operations.v1.OperationsService/CancelScheduledJob",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "CancelScheduledJob",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn start_saga(
            &mut self,
            request: impl tonic::IntoRequest<super::StartSagaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::StartSagaResponse>,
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
                "/control.operations.v1.OperationsService/StartSaga",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "StartSaga",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_saga(
            &mut self,
            request: impl tonic::IntoRequest<super::GetSagaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetSagaResponse>,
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
                "/control.operations.v1.OperationsService/GetSaga",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new("control.operations.v1.OperationsService", "GetSaga"),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_sagas(
            &mut self,
            request: impl tonic::IntoRequest<super::ListSagasRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListSagasResponse>,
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
                "/control.operations.v1.OperationsService/ListSagas",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ListSagas",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn compensate_saga(
            &mut self,
            request: impl tonic::IntoRequest<super::CompensateSagaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CompensateSagaResponse>,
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
                "/control.operations.v1.OperationsService/CompensateSaga",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "CompensateSaga",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn trigger_failover(
            &mut self,
            request: impl tonic::IntoRequest<super::TriggerFailoverRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TriggerFailoverResponse>,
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
                "/control.operations.v1.OperationsService/TriggerFailover",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "TriggerFailover",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_failover_decision(
            &mut self,
            request: impl tonic::IntoRequest<super::GetFailoverDecisionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetFailoverDecisionResponse>,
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
                "/control.operations.v1.OperationsService/GetFailoverDecision",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "GetFailoverDecision",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_failover_decisions(
            &mut self,
            request: impl tonic::IntoRequest<super::ListFailoverDecisionsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListFailoverDecisionsResponse>,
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
                "/control.operations.v1.OperationsService/ListFailoverDecisions",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ListFailoverDecisions",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn register_webhook(
            &mut self,
            request: impl tonic::IntoRequest<super::RegisterWebhookRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RegisterWebhookResponse>,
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
                "/control.operations.v1.OperationsService/RegisterWebhook",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "RegisterWebhook",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_webhooks(
            &mut self,
            request: impl tonic::IntoRequest<super::ListWebhooksRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListWebhooksResponse>,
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
                "/control.operations.v1.OperationsService/ListWebhooks",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ListWebhooks",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn deliver_webhook(
            &mut self,
            request: impl tonic::IntoRequest<super::DeliverWebhookRequest>,
        ) -> std::result::Result<
            tonic::Response<super::DeliverWebhookResponse>,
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
                "/control.operations.v1.OperationsService/DeliverWebhook",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "DeliverWebhook",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn create_retention_policy(
            &mut self,
            request: impl tonic::IntoRequest<super::CreateRetentionPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateRetentionPolicyResponse>,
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
                "/control.operations.v1.OperationsService/CreateRetentionPolicy",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "CreateRetentionPolicy",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_retention_policy(
            &mut self,
            request: impl tonic::IntoRequest<super::GetRetentionPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetRetentionPolicyResponse>,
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
                "/control.operations.v1.OperationsService/GetRetentionPolicy",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "GetRetentionPolicy",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_retention_policies(
            &mut self,
            request: impl tonic::IntoRequest<super::ListRetentionPoliciesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListRetentionPoliciesResponse>,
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
                "/control.operations.v1.OperationsService/ListRetentionPolicies",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ListRetentionPolicies",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn enforce_retention_policy(
            &mut self,
            request: impl tonic::IntoRequest<super::EnforceRetentionPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EnforceRetentionPolicyResponse>,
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
                "/control.operations.v1.OperationsService/EnforceRetentionPolicy",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "EnforceRetentionPolicy",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_api_request_log(
            &mut self,
            request: impl tonic::IntoRequest<super::GetApiRequestLogRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetApiRequestLogResponse>,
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
                "/control.operations.v1.OperationsService/GetApiRequestLog",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "GetApiRequestLog",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_api_request_logs(
            &mut self,
            request: impl tonic::IntoRequest<super::ListApiRequestLogsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListApiRequestLogsResponse>,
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
                "/control.operations.v1.OperationsService/ListApiRequestLogs",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.operations.v1.OperationsService",
                        "ListApiRequestLogs",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
    }
}
/// Generated server implementations.
pub mod operations_service_server {
    #![allow(
        unused_variables,
        dead_code,
        missing_docs,
        clippy::wildcard_imports,
        clippy::let_unit_value,
    )]
    use tonic::codegen::*;
    /// Generated trait containing gRPC methods that should be implemented for use with OperationsServiceServer.
    #[async_trait]
    pub trait OperationsService: std::marker::Send + std::marker::Sync + 'static {
        async fn create_backup_policy(
            &self,
            request: tonic::Request<super::CreateBackupPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateBackupPolicyResponse>,
            tonic::Status,
        >;
        async fn get_backup_policy(
            &self,
            request: tonic::Request<super::GetBackupPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetBackupPolicyResponse>,
            tonic::Status,
        >;
        async fn list_backup_policies(
            &self,
            request: tonic::Request<super::ListBackupPoliciesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListBackupPoliciesResponse>,
            tonic::Status,
        >;
        async fn execute_backup(
            &self,
            request: tonic::Request<super::ExecuteBackupRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ExecuteBackupResponse>,
            tonic::Status,
        >;
        async fn get_restore_point(
            &self,
            request: tonic::Request<super::GetRestorePointRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetRestorePointResponse>,
            tonic::Status,
        >;
        async fn list_restore_points(
            &self,
            request: tonic::Request<super::ListRestorePointsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListRestorePointsResponse>,
            tonic::Status,
        >;
        async fn execute_restore(
            &self,
            request: tonic::Request<super::ExecuteRestoreRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ExecuteRestoreResponse>,
            tonic::Status,
        >;
        async fn create_scheduled_job(
            &self,
            request: tonic::Request<super::CreateScheduledJobRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateScheduledJobResponse>,
            tonic::Status,
        >;
        async fn get_scheduled_job(
            &self,
            request: tonic::Request<super::GetScheduledJobRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetScheduledJobResponse>,
            tonic::Status,
        >;
        async fn list_scheduled_jobs(
            &self,
            request: tonic::Request<super::ListScheduledJobsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListScheduledJobsResponse>,
            tonic::Status,
        >;
        async fn execute_scheduled_job(
            &self,
            request: tonic::Request<super::ExecuteScheduledJobRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ExecuteScheduledJobResponse>,
            tonic::Status,
        >;
        async fn cancel_scheduled_job(
            &self,
            request: tonic::Request<super::CancelScheduledJobRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CancelScheduledJobResponse>,
            tonic::Status,
        >;
        async fn start_saga(
            &self,
            request: tonic::Request<super::StartSagaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::StartSagaResponse>,
            tonic::Status,
        >;
        async fn get_saga(
            &self,
            request: tonic::Request<super::GetSagaRequest>,
        ) -> std::result::Result<tonic::Response<super::GetSagaResponse>, tonic::Status>;
        async fn list_sagas(
            &self,
            request: tonic::Request<super::ListSagasRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListSagasResponse>,
            tonic::Status,
        >;
        async fn compensate_saga(
            &self,
            request: tonic::Request<super::CompensateSagaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CompensateSagaResponse>,
            tonic::Status,
        >;
        async fn trigger_failover(
            &self,
            request: tonic::Request<super::TriggerFailoverRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TriggerFailoverResponse>,
            tonic::Status,
        >;
        async fn get_failover_decision(
            &self,
            request: tonic::Request<super::GetFailoverDecisionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetFailoverDecisionResponse>,
            tonic::Status,
        >;
        async fn list_failover_decisions(
            &self,
            request: tonic::Request<super::ListFailoverDecisionsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListFailoverDecisionsResponse>,
            tonic::Status,
        >;
        async fn register_webhook(
            &self,
            request: tonic::Request<super::RegisterWebhookRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RegisterWebhookResponse>,
            tonic::Status,
        >;
        async fn list_webhooks(
            &self,
            request: tonic::Request<super::ListWebhooksRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListWebhooksResponse>,
            tonic::Status,
        >;
        async fn deliver_webhook(
            &self,
            request: tonic::Request<super::DeliverWebhookRequest>,
        ) -> std::result::Result<
            tonic::Response<super::DeliverWebhookResponse>,
            tonic::Status,
        >;
        async fn create_retention_policy(
            &self,
            request: tonic::Request<super::CreateRetentionPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateRetentionPolicyResponse>,
            tonic::Status,
        >;
        async fn get_retention_policy(
            &self,
            request: tonic::Request<super::GetRetentionPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetRetentionPolicyResponse>,
            tonic::Status,
        >;
        async fn list_retention_policies(
            &self,
            request: tonic::Request<super::ListRetentionPoliciesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListRetentionPoliciesResponse>,
            tonic::Status,
        >;
        async fn enforce_retention_policy(
            &self,
            request: tonic::Request<super::EnforceRetentionPolicyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EnforceRetentionPolicyResponse>,
            tonic::Status,
        >;
        async fn get_api_request_log(
            &self,
            request: tonic::Request<super::GetApiRequestLogRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetApiRequestLogResponse>,
            tonic::Status,
        >;
        async fn list_api_request_logs(
            &self,
            request: tonic::Request<super::ListApiRequestLogsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListApiRequestLogsResponse>,
            tonic::Status,
        >;
    }
    #[derive(Debug)]
    pub struct OperationsServiceServer<T> {
        inner: Arc<T>,
        accept_compression_encodings: EnabledCompressionEncodings,
        send_compression_encodings: EnabledCompressionEncodings,
        max_decoding_message_size: Option<usize>,
        max_encoding_message_size: Option<usize>,
    }
    impl<T> OperationsServiceServer<T> {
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
    impl<T, B> tonic::codegen::Service<http::Request<B>> for OperationsServiceServer<T>
    where
        T: OperationsService,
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
                "/control.operations.v1.OperationsService/CreateBackupPolicy" => {
                    #[allow(non_camel_case_types)]
                    struct CreateBackupPolicySvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::CreateBackupPolicyRequest>
                    for CreateBackupPolicySvc<T> {
                        type Response = super::CreateBackupPolicyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CreateBackupPolicyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::create_backup_policy(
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
                        let method = CreateBackupPolicySvc(inner);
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
                "/control.operations.v1.OperationsService/GetBackupPolicy" => {
                    #[allow(non_camel_case_types)]
                    struct GetBackupPolicySvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::GetBackupPolicyRequest>
                    for GetBackupPolicySvc<T> {
                        type Response = super::GetBackupPolicyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetBackupPolicyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::get_backup_policy(&inner, request)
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
                        let method = GetBackupPolicySvc(inner);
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
                "/control.operations.v1.OperationsService/ListBackupPolicies" => {
                    #[allow(non_camel_case_types)]
                    struct ListBackupPoliciesSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ListBackupPoliciesRequest>
                    for ListBackupPoliciesSvc<T> {
                        type Response = super::ListBackupPoliciesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListBackupPoliciesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::list_backup_policies(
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
                        let method = ListBackupPoliciesSvc(inner);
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
                "/control.operations.v1.OperationsService/ExecuteBackup" => {
                    #[allow(non_camel_case_types)]
                    struct ExecuteBackupSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ExecuteBackupRequest>
                    for ExecuteBackupSvc<T> {
                        type Response = super::ExecuteBackupResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ExecuteBackupRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::execute_backup(&inner, request)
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
                        let method = ExecuteBackupSvc(inner);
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
                "/control.operations.v1.OperationsService/GetRestorePoint" => {
                    #[allow(non_camel_case_types)]
                    struct GetRestorePointSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::GetRestorePointRequest>
                    for GetRestorePointSvc<T> {
                        type Response = super::GetRestorePointResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetRestorePointRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::get_restore_point(&inner, request)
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
                        let method = GetRestorePointSvc(inner);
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
                "/control.operations.v1.OperationsService/ListRestorePoints" => {
                    #[allow(non_camel_case_types)]
                    struct ListRestorePointsSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ListRestorePointsRequest>
                    for ListRestorePointsSvc<T> {
                        type Response = super::ListRestorePointsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListRestorePointsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::list_restore_points(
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
                        let method = ListRestorePointsSvc(inner);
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
                "/control.operations.v1.OperationsService/ExecuteRestore" => {
                    #[allow(non_camel_case_types)]
                    struct ExecuteRestoreSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ExecuteRestoreRequest>
                    for ExecuteRestoreSvc<T> {
                        type Response = super::ExecuteRestoreResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ExecuteRestoreRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::execute_restore(&inner, request)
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
                        let method = ExecuteRestoreSvc(inner);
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
                "/control.operations.v1.OperationsService/CreateScheduledJob" => {
                    #[allow(non_camel_case_types)]
                    struct CreateScheduledJobSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::CreateScheduledJobRequest>
                    for CreateScheduledJobSvc<T> {
                        type Response = super::CreateScheduledJobResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CreateScheduledJobRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::create_scheduled_job(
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
                        let method = CreateScheduledJobSvc(inner);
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
                "/control.operations.v1.OperationsService/GetScheduledJob" => {
                    #[allow(non_camel_case_types)]
                    struct GetScheduledJobSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::GetScheduledJobRequest>
                    for GetScheduledJobSvc<T> {
                        type Response = super::GetScheduledJobResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetScheduledJobRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::get_scheduled_job(&inner, request)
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
                        let method = GetScheduledJobSvc(inner);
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
                "/control.operations.v1.OperationsService/ListScheduledJobs" => {
                    #[allow(non_camel_case_types)]
                    struct ListScheduledJobsSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ListScheduledJobsRequest>
                    for ListScheduledJobsSvc<T> {
                        type Response = super::ListScheduledJobsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListScheduledJobsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::list_scheduled_jobs(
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
                        let method = ListScheduledJobsSvc(inner);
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
                "/control.operations.v1.OperationsService/ExecuteScheduledJob" => {
                    #[allow(non_camel_case_types)]
                    struct ExecuteScheduledJobSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ExecuteScheduledJobRequest>
                    for ExecuteScheduledJobSvc<T> {
                        type Response = super::ExecuteScheduledJobResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ExecuteScheduledJobRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::execute_scheduled_job(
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
                        let method = ExecuteScheduledJobSvc(inner);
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
                "/control.operations.v1.OperationsService/CancelScheduledJob" => {
                    #[allow(non_camel_case_types)]
                    struct CancelScheduledJobSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::CancelScheduledJobRequest>
                    for CancelScheduledJobSvc<T> {
                        type Response = super::CancelScheduledJobResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CancelScheduledJobRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::cancel_scheduled_job(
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
                        let method = CancelScheduledJobSvc(inner);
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
                "/control.operations.v1.OperationsService/StartSaga" => {
                    #[allow(non_camel_case_types)]
                    struct StartSagaSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::StartSagaRequest>
                    for StartSagaSvc<T> {
                        type Response = super::StartSagaResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::StartSagaRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::start_saga(&inner, request).await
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
                        let method = StartSagaSvc(inner);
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
                "/control.operations.v1.OperationsService/GetSaga" => {
                    #[allow(non_camel_case_types)]
                    struct GetSagaSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::GetSagaRequest>
                    for GetSagaSvc<T> {
                        type Response = super::GetSagaResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetSagaRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::get_saga(&inner, request).await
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
                        let method = GetSagaSvc(inner);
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
                "/control.operations.v1.OperationsService/ListSagas" => {
                    #[allow(non_camel_case_types)]
                    struct ListSagasSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ListSagasRequest>
                    for ListSagasSvc<T> {
                        type Response = super::ListSagasResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListSagasRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::list_sagas(&inner, request).await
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
                        let method = ListSagasSvc(inner);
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
                "/control.operations.v1.OperationsService/CompensateSaga" => {
                    #[allow(non_camel_case_types)]
                    struct CompensateSagaSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::CompensateSagaRequest>
                    for CompensateSagaSvc<T> {
                        type Response = super::CompensateSagaResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CompensateSagaRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::compensate_saga(&inner, request)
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
                        let method = CompensateSagaSvc(inner);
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
                "/control.operations.v1.OperationsService/TriggerFailover" => {
                    #[allow(non_camel_case_types)]
                    struct TriggerFailoverSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::TriggerFailoverRequest>
                    for TriggerFailoverSvc<T> {
                        type Response = super::TriggerFailoverResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::TriggerFailoverRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::trigger_failover(&inner, request)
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
                        let method = TriggerFailoverSvc(inner);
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
                "/control.operations.v1.OperationsService/GetFailoverDecision" => {
                    #[allow(non_camel_case_types)]
                    struct GetFailoverDecisionSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::GetFailoverDecisionRequest>
                    for GetFailoverDecisionSvc<T> {
                        type Response = super::GetFailoverDecisionResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetFailoverDecisionRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::get_failover_decision(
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
                        let method = GetFailoverDecisionSvc(inner);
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
                "/control.operations.v1.OperationsService/ListFailoverDecisions" => {
                    #[allow(non_camel_case_types)]
                    struct ListFailoverDecisionsSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ListFailoverDecisionsRequest>
                    for ListFailoverDecisionsSvc<T> {
                        type Response = super::ListFailoverDecisionsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListFailoverDecisionsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::list_failover_decisions(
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
                        let method = ListFailoverDecisionsSvc(inner);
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
                "/control.operations.v1.OperationsService/RegisterWebhook" => {
                    #[allow(non_camel_case_types)]
                    struct RegisterWebhookSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::RegisterWebhookRequest>
                    for RegisterWebhookSvc<T> {
                        type Response = super::RegisterWebhookResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RegisterWebhookRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::register_webhook(&inner, request)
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
                        let method = RegisterWebhookSvc(inner);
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
                "/control.operations.v1.OperationsService/ListWebhooks" => {
                    #[allow(non_camel_case_types)]
                    struct ListWebhooksSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ListWebhooksRequest>
                    for ListWebhooksSvc<T> {
                        type Response = super::ListWebhooksResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListWebhooksRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::list_webhooks(&inner, request)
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
                        let method = ListWebhooksSvc(inner);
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
                "/control.operations.v1.OperationsService/DeliverWebhook" => {
                    #[allow(non_camel_case_types)]
                    struct DeliverWebhookSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::DeliverWebhookRequest>
                    for DeliverWebhookSvc<T> {
                        type Response = super::DeliverWebhookResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::DeliverWebhookRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::deliver_webhook(&inner, request)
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
                        let method = DeliverWebhookSvc(inner);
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
                "/control.operations.v1.OperationsService/CreateRetentionPolicy" => {
                    #[allow(non_camel_case_types)]
                    struct CreateRetentionPolicySvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::CreateRetentionPolicyRequest>
                    for CreateRetentionPolicySvc<T> {
                        type Response = super::CreateRetentionPolicyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CreateRetentionPolicyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::create_retention_policy(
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
                        let method = CreateRetentionPolicySvc(inner);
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
                "/control.operations.v1.OperationsService/GetRetentionPolicy" => {
                    #[allow(non_camel_case_types)]
                    struct GetRetentionPolicySvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::GetRetentionPolicyRequest>
                    for GetRetentionPolicySvc<T> {
                        type Response = super::GetRetentionPolicyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetRetentionPolicyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::get_retention_policy(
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
                        let method = GetRetentionPolicySvc(inner);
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
                "/control.operations.v1.OperationsService/ListRetentionPolicies" => {
                    #[allow(non_camel_case_types)]
                    struct ListRetentionPoliciesSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ListRetentionPoliciesRequest>
                    for ListRetentionPoliciesSvc<T> {
                        type Response = super::ListRetentionPoliciesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListRetentionPoliciesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::list_retention_policies(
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
                        let method = ListRetentionPoliciesSvc(inner);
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
                "/control.operations.v1.OperationsService/EnforceRetentionPolicy" => {
                    #[allow(non_camel_case_types)]
                    struct EnforceRetentionPolicySvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::EnforceRetentionPolicyRequest>
                    for EnforceRetentionPolicySvc<T> {
                        type Response = super::EnforceRetentionPolicyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::EnforceRetentionPolicyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::enforce_retention_policy(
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
                        let method = EnforceRetentionPolicySvc(inner);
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
                "/control.operations.v1.OperationsService/GetApiRequestLog" => {
                    #[allow(non_camel_case_types)]
                    struct GetApiRequestLogSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::GetApiRequestLogRequest>
                    for GetApiRequestLogSvc<T> {
                        type Response = super::GetApiRequestLogResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetApiRequestLogRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::get_api_request_log(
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
                        let method = GetApiRequestLogSvc(inner);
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
                "/control.operations.v1.OperationsService/ListApiRequestLogs" => {
                    #[allow(non_camel_case_types)]
                    struct ListApiRequestLogsSvc<T: OperationsService>(pub Arc<T>);
                    impl<
                        T: OperationsService,
                    > tonic::server::UnaryService<super::ListApiRequestLogsRequest>
                    for ListApiRequestLogsSvc<T> {
                        type Response = super::ListApiRequestLogsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListApiRequestLogsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as OperationsService>::list_api_request_logs(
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
                        let method = ListApiRequestLogsSvc(inner);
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
    impl<T> Clone for OperationsServiceServer<T> {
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
    pub const SERVICE_NAME: &str = "control.operations.v1.OperationsService";
    impl<T> tonic::server::NamedService for OperationsServiceServer<T> {
        const NAME: &'static str = SERVICE_NAME;
    }
}
