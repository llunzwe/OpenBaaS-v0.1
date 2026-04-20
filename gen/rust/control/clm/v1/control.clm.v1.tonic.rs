// @generated
/// Generated client implementations.
pub mod chaincode_lifecycle_manager_service_client {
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
    pub struct ChaincodeLifecycleManagerServiceClient<T> {
        inner: tonic::client::Grpc<T>,
    }
    impl ChaincodeLifecycleManagerServiceClient<tonic::transport::Channel> {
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
    impl<T> ChaincodeLifecycleManagerServiceClient<T>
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
        ) -> ChaincodeLifecycleManagerServiceClient<InterceptedService<T, F>>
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
            ChaincodeLifecycleManagerServiceClient::new(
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
        pub async fn submit_package(
            &mut self,
            request: impl tonic::IntoRequest<super::SubmitPackageRequest>,
        ) -> std::result::Result<
            tonic::Response<super::SubmitPackageResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/SubmitPackage",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "SubmitPackage",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_package(
            &mut self,
            request: impl tonic::IntoRequest<super::GetPackageRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetPackageResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetPackage",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "GetPackage",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_package_sbom(
            &mut self,
            request: impl tonic::IntoRequest<super::GetPackageSbomRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetPackageSbomResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetPackageSBOM",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "GetPackageSBOM",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn install_chaincode(
            &mut self,
            request: impl tonic::IntoRequest<super::ClmInstallChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmInstallChaincodeResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/InstallChaincode",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "InstallChaincode",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn approve_chaincode(
            &mut self,
            request: impl tonic::IntoRequest<super::ClmApproveChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmApproveChaincodeResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/ApproveChaincode",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "ApproveChaincode",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn commit_chaincode(
            &mut self,
            request: impl tonic::IntoRequest<super::ClmCommitChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmCommitChaincodeResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/CommitChaincode",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "CommitChaincode",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_deployment(
            &mut self,
            request: impl tonic::IntoRequest<super::GetDeploymentRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetDeploymentResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetDeployment",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "GetDeployment",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_deployments(
            &mut self,
            request: impl tonic::IntoRequest<super::ListDeploymentsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListDeploymentsResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/ListDeployments",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "ListDeployments",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn define_chaincode(
            &mut self,
            request: impl tonic::IntoRequest<super::DefineChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::DefineChaincodeResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/DefineChaincode",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "DefineChaincode",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_chaincode_definition(
            &mut self,
            request: impl tonic::IntoRequest<super::GetChaincodeDefinitionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetChaincodeDefinitionResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetChaincodeDefinition",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "GetChaincodeDefinition",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn check_commit_readiness(
            &mut self,
            request: impl tonic::IntoRequest<super::ClmCheckCommitReadinessRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmCheckCommitReadinessResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/CheckCommitReadiness",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "CheckCommitReadiness",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn query_committed_chaincode(
            &mut self,
            request: impl tonic::IntoRequest<super::ClmQueryCommittedChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmQueryCommittedChaincodeResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/QueryCommittedChaincode",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "QueryCommittedChaincode",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn query_installed_chaincodes(
            &mut self,
            request: impl tonic::IntoRequest<super::ClmQueryInstalledChaincodesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmQueryInstalledChaincodesResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/QueryInstalledChaincodes",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "QueryInstalledChaincodes",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn define_collection(
            &mut self,
            request: impl tonic::IntoRequest<super::DefineCollectionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::DefineCollectionResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/DefineCollection",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "DefineCollection",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_collection(
            &mut self,
            request: impl tonic::IntoRequest<super::GetCollectionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetCollectionResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetCollection",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "GetCollection",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_collections(
            &mut self,
            request: impl tonic::IntoRequest<super::ListCollectionsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListCollectionsResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/ListCollections",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "ListCollections",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn build_chaincode(
            &mut self,
            request: impl tonic::IntoRequest<super::ClmBuildChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmBuildChaincodeResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/BuildChaincode",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "BuildChaincode",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_build_status(
            &mut self,
            request: impl tonic::IntoRequest<super::GetBuildStatusRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetBuildStatusResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetBuildStatus",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "GetBuildStatus",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn emergency_halt(
            &mut self,
            request: impl tonic::IntoRequest<super::EmergencyHaltRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EmergencyHaltResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/EmergencyHalt",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "EmergencyHalt",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn emergency_resume(
            &mut self,
            request: impl tonic::IntoRequest<super::EmergencyResumeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EmergencyResumeResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/EmergencyResume",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "EmergencyResume",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn rollback_chaincode(
            &mut self,
            request: impl tonic::IntoRequest<super::RollbackChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RollbackChaincodeResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/RollbackChaincode",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "RollbackChaincode",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_scan_report(
            &mut self,
            request: impl tonic::IntoRequest<super::GetScanReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetScanReportResponse>,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetScanReport",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.clm.v1.ChaincodeLifecycleManagerService",
                        "GetScanReport",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
    }
}
/// Generated server implementations.
pub mod chaincode_lifecycle_manager_service_server {
    #![allow(
        unused_variables,
        dead_code,
        missing_docs,
        clippy::wildcard_imports,
        clippy::let_unit_value,
    )]
    use tonic::codegen::*;
    /// Generated trait containing gRPC methods that should be implemented for use with ChaincodeLifecycleManagerServiceServer.
    #[async_trait]
    pub trait ChaincodeLifecycleManagerService: std::marker::Send + std::marker::Sync + 'static {
        async fn submit_package(
            &self,
            request: tonic::Request<super::SubmitPackageRequest>,
        ) -> std::result::Result<
            tonic::Response<super::SubmitPackageResponse>,
            tonic::Status,
        >;
        async fn get_package(
            &self,
            request: tonic::Request<super::GetPackageRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetPackageResponse>,
            tonic::Status,
        >;
        async fn get_package_sbom(
            &self,
            request: tonic::Request<super::GetPackageSbomRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetPackageSbomResponse>,
            tonic::Status,
        >;
        async fn install_chaincode(
            &self,
            request: tonic::Request<super::ClmInstallChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmInstallChaincodeResponse>,
            tonic::Status,
        >;
        async fn approve_chaincode(
            &self,
            request: tonic::Request<super::ClmApproveChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmApproveChaincodeResponse>,
            tonic::Status,
        >;
        async fn commit_chaincode(
            &self,
            request: tonic::Request<super::ClmCommitChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmCommitChaincodeResponse>,
            tonic::Status,
        >;
        async fn get_deployment(
            &self,
            request: tonic::Request<super::GetDeploymentRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetDeploymentResponse>,
            tonic::Status,
        >;
        async fn list_deployments(
            &self,
            request: tonic::Request<super::ListDeploymentsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListDeploymentsResponse>,
            tonic::Status,
        >;
        async fn define_chaincode(
            &self,
            request: tonic::Request<super::DefineChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::DefineChaincodeResponse>,
            tonic::Status,
        >;
        async fn get_chaincode_definition(
            &self,
            request: tonic::Request<super::GetChaincodeDefinitionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetChaincodeDefinitionResponse>,
            tonic::Status,
        >;
        async fn check_commit_readiness(
            &self,
            request: tonic::Request<super::ClmCheckCommitReadinessRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmCheckCommitReadinessResponse>,
            tonic::Status,
        >;
        async fn query_committed_chaincode(
            &self,
            request: tonic::Request<super::ClmQueryCommittedChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmQueryCommittedChaincodeResponse>,
            tonic::Status,
        >;
        async fn query_installed_chaincodes(
            &self,
            request: tonic::Request<super::ClmQueryInstalledChaincodesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmQueryInstalledChaincodesResponse>,
            tonic::Status,
        >;
        async fn define_collection(
            &self,
            request: tonic::Request<super::DefineCollectionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::DefineCollectionResponse>,
            tonic::Status,
        >;
        async fn get_collection(
            &self,
            request: tonic::Request<super::GetCollectionRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetCollectionResponse>,
            tonic::Status,
        >;
        async fn list_collections(
            &self,
            request: tonic::Request<super::ListCollectionsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListCollectionsResponse>,
            tonic::Status,
        >;
        async fn build_chaincode(
            &self,
            request: tonic::Request<super::ClmBuildChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ClmBuildChaincodeResponse>,
            tonic::Status,
        >;
        async fn get_build_status(
            &self,
            request: tonic::Request<super::GetBuildStatusRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetBuildStatusResponse>,
            tonic::Status,
        >;
        async fn emergency_halt(
            &self,
            request: tonic::Request<super::EmergencyHaltRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EmergencyHaltResponse>,
            tonic::Status,
        >;
        async fn emergency_resume(
            &self,
            request: tonic::Request<super::EmergencyResumeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EmergencyResumeResponse>,
            tonic::Status,
        >;
        async fn rollback_chaincode(
            &self,
            request: tonic::Request<super::RollbackChaincodeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RollbackChaincodeResponse>,
            tonic::Status,
        >;
        async fn get_scan_report(
            &self,
            request: tonic::Request<super::GetScanReportRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetScanReportResponse>,
            tonic::Status,
        >;
    }
    #[derive(Debug)]
    pub struct ChaincodeLifecycleManagerServiceServer<T> {
        inner: Arc<T>,
        accept_compression_encodings: EnabledCompressionEncodings,
        send_compression_encodings: EnabledCompressionEncodings,
        max_decoding_message_size: Option<usize>,
        max_encoding_message_size: Option<usize>,
    }
    impl<T> ChaincodeLifecycleManagerServiceServer<T> {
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
    for ChaincodeLifecycleManagerServiceServer<T>
    where
        T: ChaincodeLifecycleManagerService,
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/SubmitPackage" => {
                    #[allow(non_camel_case_types)]
                    struct SubmitPackageSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::SubmitPackageRequest>
                    for SubmitPackageSvc<T> {
                        type Response = super::SubmitPackageResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::SubmitPackageRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::submit_package(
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
                        let method = SubmitPackageSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetPackage" => {
                    #[allow(non_camel_case_types)]
                    struct GetPackageSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::GetPackageRequest>
                    for GetPackageSvc<T> {
                        type Response = super::GetPackageResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetPackageRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::get_package(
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
                        let method = GetPackageSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetPackageSBOM" => {
                    #[allow(non_camel_case_types)]
                    struct GetPackageSBOMSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::GetPackageSbomRequest>
                    for GetPackageSBOMSvc<T> {
                        type Response = super::GetPackageSbomResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetPackageSbomRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::get_package_sbom(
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
                        let method = GetPackageSBOMSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/InstallChaincode" => {
                    #[allow(non_camel_case_types)]
                    struct InstallChaincodeSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::ClmInstallChaincodeRequest>
                    for InstallChaincodeSvc<T> {
                        type Response = super::ClmInstallChaincodeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ClmInstallChaincodeRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::install_chaincode(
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
                        let method = InstallChaincodeSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/ApproveChaincode" => {
                    #[allow(non_camel_case_types)]
                    struct ApproveChaincodeSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::ClmApproveChaincodeRequest>
                    for ApproveChaincodeSvc<T> {
                        type Response = super::ClmApproveChaincodeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ClmApproveChaincodeRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::approve_chaincode(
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
                        let method = ApproveChaincodeSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/CommitChaincode" => {
                    #[allow(non_camel_case_types)]
                    struct CommitChaincodeSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::ClmCommitChaincodeRequest>
                    for CommitChaincodeSvc<T> {
                        type Response = super::ClmCommitChaincodeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ClmCommitChaincodeRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::commit_chaincode(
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
                        let method = CommitChaincodeSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetDeployment" => {
                    #[allow(non_camel_case_types)]
                    struct GetDeploymentSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::GetDeploymentRequest>
                    for GetDeploymentSvc<T> {
                        type Response = super::GetDeploymentResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetDeploymentRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::get_deployment(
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
                        let method = GetDeploymentSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/ListDeployments" => {
                    #[allow(non_camel_case_types)]
                    struct ListDeploymentsSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::ListDeploymentsRequest>
                    for ListDeploymentsSvc<T> {
                        type Response = super::ListDeploymentsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListDeploymentsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::list_deployments(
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
                        let method = ListDeploymentsSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/DefineChaincode" => {
                    #[allow(non_camel_case_types)]
                    struct DefineChaincodeSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::DefineChaincodeRequest>
                    for DefineChaincodeSvc<T> {
                        type Response = super::DefineChaincodeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::DefineChaincodeRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::define_chaincode(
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
                        let method = DefineChaincodeSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetChaincodeDefinition" => {
                    #[allow(non_camel_case_types)]
                    struct GetChaincodeDefinitionSvc<
                        T: ChaincodeLifecycleManagerService,
                    >(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::GetChaincodeDefinitionRequest>
                    for GetChaincodeDefinitionSvc<T> {
                        type Response = super::GetChaincodeDefinitionResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetChaincodeDefinitionRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::get_chaincode_definition(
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
                        let method = GetChaincodeDefinitionSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/CheckCommitReadiness" => {
                    #[allow(non_camel_case_types)]
                    struct CheckCommitReadinessSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::ClmCheckCommitReadinessRequest>
                    for CheckCommitReadinessSvc<T> {
                        type Response = super::ClmCheckCommitReadinessResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::ClmCheckCommitReadinessRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::check_commit_readiness(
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
                        let method = CheckCommitReadinessSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/QueryCommittedChaincode" => {
                    #[allow(non_camel_case_types)]
                    struct QueryCommittedChaincodeSvc<
                        T: ChaincodeLifecycleManagerService,
                    >(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<
                        super::ClmQueryCommittedChaincodeRequest,
                    > for QueryCommittedChaincodeSvc<T> {
                        type Response = super::ClmQueryCommittedChaincodeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::ClmQueryCommittedChaincodeRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::query_committed_chaincode(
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
                        let method = QueryCommittedChaincodeSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/QueryInstalledChaincodes" => {
                    #[allow(non_camel_case_types)]
                    struct QueryInstalledChaincodesSvc<
                        T: ChaincodeLifecycleManagerService,
                    >(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<
                        super::ClmQueryInstalledChaincodesRequest,
                    > for QueryInstalledChaincodesSvc<T> {
                        type Response = super::ClmQueryInstalledChaincodesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::ClmQueryInstalledChaincodesRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::query_installed_chaincodes(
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
                        let method = QueryInstalledChaincodesSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/DefineCollection" => {
                    #[allow(non_camel_case_types)]
                    struct DefineCollectionSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::DefineCollectionRequest>
                    for DefineCollectionSvc<T> {
                        type Response = super::DefineCollectionResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::DefineCollectionRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::define_collection(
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
                        let method = DefineCollectionSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetCollection" => {
                    #[allow(non_camel_case_types)]
                    struct GetCollectionSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::GetCollectionRequest>
                    for GetCollectionSvc<T> {
                        type Response = super::GetCollectionResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetCollectionRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::get_collection(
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
                        let method = GetCollectionSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/ListCollections" => {
                    #[allow(non_camel_case_types)]
                    struct ListCollectionsSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::ListCollectionsRequest>
                    for ListCollectionsSvc<T> {
                        type Response = super::ListCollectionsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListCollectionsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::list_collections(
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
                        let method = ListCollectionsSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/BuildChaincode" => {
                    #[allow(non_camel_case_types)]
                    struct BuildChaincodeSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::ClmBuildChaincodeRequest>
                    for BuildChaincodeSvc<T> {
                        type Response = super::ClmBuildChaincodeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ClmBuildChaincodeRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::build_chaincode(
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
                        let method = BuildChaincodeSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetBuildStatus" => {
                    #[allow(non_camel_case_types)]
                    struct GetBuildStatusSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::GetBuildStatusRequest>
                    for GetBuildStatusSvc<T> {
                        type Response = super::GetBuildStatusResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetBuildStatusRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::get_build_status(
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
                        let method = GetBuildStatusSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/EmergencyHalt" => {
                    #[allow(non_camel_case_types)]
                    struct EmergencyHaltSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::EmergencyHaltRequest>
                    for EmergencyHaltSvc<T> {
                        type Response = super::EmergencyHaltResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::EmergencyHaltRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::emergency_halt(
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
                        let method = EmergencyHaltSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/EmergencyResume" => {
                    #[allow(non_camel_case_types)]
                    struct EmergencyResumeSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::EmergencyResumeRequest>
                    for EmergencyResumeSvc<T> {
                        type Response = super::EmergencyResumeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::EmergencyResumeRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::emergency_resume(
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
                        let method = EmergencyResumeSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/RollbackChaincode" => {
                    #[allow(non_camel_case_types)]
                    struct RollbackChaincodeSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::RollbackChaincodeRequest>
                    for RollbackChaincodeSvc<T> {
                        type Response = super::RollbackChaincodeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RollbackChaincodeRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::rollback_chaincode(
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
                        let method = RollbackChaincodeSvc(inner);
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
                "/control.clm.v1.ChaincodeLifecycleManagerService/GetScanReport" => {
                    #[allow(non_camel_case_types)]
                    struct GetScanReportSvc<T: ChaincodeLifecycleManagerService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: ChaincodeLifecycleManagerService,
                    > tonic::server::UnaryService<super::GetScanReportRequest>
                    for GetScanReportSvc<T> {
                        type Response = super::GetScanReportResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetScanReportRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as ChaincodeLifecycleManagerService>::get_scan_report(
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
                        let method = GetScanReportSvc(inner);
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
    impl<T> Clone for ChaincodeLifecycleManagerServiceServer<T> {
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
    pub const SERVICE_NAME: &str = "control.clm.v1.ChaincodeLifecycleManagerService";
    impl<T> tonic::server::NamedService for ChaincodeLifecycleManagerServiceServer<T> {
        const NAME: &'static str = SERVICE_NAME;
    }
}
