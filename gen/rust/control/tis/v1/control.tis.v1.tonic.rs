// @generated
/// Generated client implementations.
pub mod tenant_identity_service_client {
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
    pub struct TenantIdentityServiceClient<T> {
        inner: tonic::client::Grpc<T>,
    }
    impl TenantIdentityServiceClient<tonic::transport::Channel> {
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
    impl<T> TenantIdentityServiceClient<T>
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
        ) -> TenantIdentityServiceClient<InterceptedService<T, F>>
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
            TenantIdentityServiceClient::new(InterceptedService::new(inner, interceptor))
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
        pub async fn create_tenant(
            &mut self,
            request: impl tonic::IntoRequest<super::CreateTenantRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateTenantResponse>,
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
                "/control.tis.v1.TenantIdentityService/CreateTenant",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "CreateTenant",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_tenant(
            &mut self,
            request: impl tonic::IntoRequest<super::TisGetTenantRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TisGetTenantResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetTenant",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new("control.tis.v1.TenantIdentityService", "GetTenant"),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_tenants(
            &mut self,
            request: impl tonic::IntoRequest<super::ListTenantsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListTenantsResponse>,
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
                "/control.tis.v1.TenantIdentityService/ListTenants",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "ListTenants",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn update_tenant_status(
            &mut self,
            request: impl tonic::IntoRequest<super::UpdateTenantStatusRequest>,
        ) -> std::result::Result<
            tonic::Response<super::UpdateTenantStatusResponse>,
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
                "/control.tis.v1.TenantIdentityService/UpdateTenantStatus",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "UpdateTenantStatus",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn suspend_tenant(
            &mut self,
            request: impl tonic::IntoRequest<super::SuspendTenantRequest>,
        ) -> std::result::Result<
            tonic::Response<super::SuspendTenantResponse>,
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
                "/control.tis.v1.TenantIdentityService/SuspendTenant",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "SuspendTenant",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn terminate_tenant(
            &mut self,
            request: impl tonic::IntoRequest<super::TerminateTenantRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TerminateTenantResponse>,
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
                "/control.tis.v1.TenantIdentityService/TerminateTenant",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "TerminateTenant",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn enroll_identity(
            &mut self,
            request: impl tonic::IntoRequest<super::EnrollIdentityRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EnrollIdentityResponse>,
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
                "/control.tis.v1.TenantIdentityService/EnrollIdentity",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "EnrollIdentity",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn renew_identity(
            &mut self,
            request: impl tonic::IntoRequest<super::RenewIdentityRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RenewIdentityResponse>,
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
                "/control.tis.v1.TenantIdentityService/RenewIdentity",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "RenewIdentity",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_identity(
            &mut self,
            request: impl tonic::IntoRequest<super::GetIdentityRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetIdentityResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetIdentity",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetIdentity",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_identities(
            &mut self,
            request: impl tonic::IntoRequest<super::ListIdentitiesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListIdentitiesResponse>,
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
                "/control.tis.v1.TenantIdentityService/ListIdentities",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "ListIdentities",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn revoke_identity(
            &mut self,
            request: impl tonic::IntoRequest<super::RevokeIdentityRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RevokeIdentityResponse>,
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
                "/control.tis.v1.TenantIdentityService/RevokeIdentity",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "RevokeIdentity",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_msp_tarball(
            &mut self,
            request: impl tonic::IntoRequest<super::GetMspTarballRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMspTarballResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetMSPTarball",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetMSPTarball",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_crl(
            &mut self,
            request: impl tonic::IntoRequest<super::TisGetCrlRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TisGetCrlResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetCRL",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new("control.tis.v1.TenantIdentityService", "GetCRL"),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_latest_crl(
            &mut self,
            request: impl tonic::IntoRequest<super::TisGetLatestCrlRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TisGetLatestCrlResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetLatestCRL",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetLatestCRL",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_certificate_template(
            &mut self,
            request: impl tonic::IntoRequest<super::GetCertificateTemplateRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetCertificateTemplateResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetCertificateTemplate",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetCertificateTemplate",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_certificate_templates(
            &mut self,
            request: impl tonic::IntoRequest<super::ListCertificateTemplatesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListCertificateTemplatesResponse>,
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
                "/control.tis.v1.TenantIdentityService/ListCertificateTemplates",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "ListCertificateTemplates",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_hsm_key_metadata(
            &mut self,
            request: impl tonic::IntoRequest<super::GetHsmKeyMetadataRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetHsmKeyMetadataResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetHsmKeyMetadata",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetHsmKeyMetadata",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn create_intermediate_ca(
            &mut self,
            request: impl tonic::IntoRequest<super::CreateIntermediateCaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateIntermediateCaResponse>,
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
                "/control.tis.v1.TenantIdentityService/CreateIntermediateCA",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "CreateIntermediateCA",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_intermediate_ca(
            &mut self,
            request: impl tonic::IntoRequest<super::GetIntermediateCaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetIntermediateCaResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetIntermediateCA",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetIntermediateCA",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_intermediate_c_as(
            &mut self,
            request: impl tonic::IntoRequest<super::ListIntermediateCAsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListIntermediateCAsResponse>,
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
                "/control.tis.v1.TenantIdentityService/ListIntermediateCAs",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "ListIntermediateCAs",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn publish_crl(
            &mut self,
            request: impl tonic::IntoRequest<super::PublishCrlRequest>,
        ) -> std::result::Result<
            tonic::Response<super::PublishCrlResponse>,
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
                "/control.tis.v1.TenantIdentityService/PublishCRL",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new("control.tis.v1.TenantIdentityService", "PublishCRL"),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn create_api_key(
            &mut self,
            request: impl tonic::IntoRequest<super::CreateApiKeyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateApiKeyResponse>,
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
                "/control.tis.v1.TenantIdentityService/CreateApiKey",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "CreateApiKey",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_api_key(
            &mut self,
            request: impl tonic::IntoRequest<super::GetApiKeyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetApiKeyResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetApiKey",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new("control.tis.v1.TenantIdentityService", "GetApiKey"),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_api_keys(
            &mut self,
            request: impl tonic::IntoRequest<super::ListApiKeysRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListApiKeysResponse>,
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
                "/control.tis.v1.TenantIdentityService/ListApiKeys",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "ListApiKeys",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn revoke_api_key(
            &mut self,
            request: impl tonic::IntoRequest<super::RevokeApiKeyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RevokeApiKeyResponse>,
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
                "/control.tis.v1.TenantIdentityService/RevokeApiKey",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "RevokeApiKey",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn enroll_mfa(
            &mut self,
            request: impl tonic::IntoRequest<super::EnrollMfaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EnrollMfaResponse>,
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
                "/control.tis.v1.TenantIdentityService/EnrollMfa",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new("control.tis.v1.TenantIdentityService", "EnrollMfa"),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn verify_mfa(
            &mut self,
            request: impl tonic::IntoRequest<super::VerifyMfaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::VerifyMfaResponse>,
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
                "/control.tis.v1.TenantIdentityService/VerifyMfa",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new("control.tis.v1.TenantIdentityService", "VerifyMfa"),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_mfa_enrollments(
            &mut self,
            request: impl tonic::IntoRequest<super::ListMfaEnrollmentsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMfaEnrollmentsResponse>,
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
                "/control.tis.v1.TenantIdentityService/ListMfaEnrollments",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "ListMfaEnrollments",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn revoke_mfa_enrollment(
            &mut self,
            request: impl tonic::IntoRequest<super::RevokeMfaEnrollmentRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RevokeMfaEnrollmentResponse>,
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
                "/control.tis.v1.TenantIdentityService/RevokeMfaEnrollment",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "RevokeMfaEnrollment",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn create_service_principal(
            &mut self,
            request: impl tonic::IntoRequest<super::CreateServicePrincipalRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateServicePrincipalResponse>,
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
                "/control.tis.v1.TenantIdentityService/CreateServicePrincipal",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "CreateServicePrincipal",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_service_principal(
            &mut self,
            request: impl tonic::IntoRequest<super::GetServicePrincipalRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetServicePrincipalResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetServicePrincipal",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetServicePrincipal",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_service_principals(
            &mut self,
            request: impl tonic::IntoRequest<super::ListServicePrincipalsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListServicePrincipalsResponse>,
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
                "/control.tis.v1.TenantIdentityService/ListServicePrincipals",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "ListServicePrincipals",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn revoke_service_principal(
            &mut self,
            request: impl tonic::IntoRequest<super::RevokeServicePrincipalRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RevokeServicePrincipalResponse>,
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
                "/control.tis.v1.TenantIdentityService/RevokeServicePrincipal",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "RevokeServicePrincipal",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn add_identity_attribute(
            &mut self,
            request: impl tonic::IntoRequest<super::AddIdentityAttributeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::AddIdentityAttributeResponse>,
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
                "/control.tis.v1.TenantIdentityService/AddIdentityAttribute",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "AddIdentityAttribute",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn list_identity_attributes(
            &mut self,
            request: impl tonic::IntoRequest<super::ListIdentityAttributesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListIdentityAttributesResponse>,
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
                "/control.tis.v1.TenantIdentityService/ListIdentityAttributes",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "ListIdentityAttributes",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn remove_identity_attribute(
            &mut self,
            request: impl tonic::IntoRequest<super::RemoveIdentityAttributeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RemoveIdentityAttributeResponse>,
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
                "/control.tis.v1.TenantIdentityService/RemoveIdentityAttribute",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "RemoveIdentityAttribute",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_identity_login_history(
            &mut self,
            request: impl tonic::IntoRequest<super::GetIdentityLoginHistoryRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetIdentityLoginHistoryResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetIdentityLoginHistory",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetIdentityLoginHistory",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn get_tenant_history(
            &mut self,
            request: impl tonic::IntoRequest<super::GetTenantHistoryRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetTenantHistoryResponse>,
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
                "/control.tis.v1.TenantIdentityService/GetTenantHistory",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "GetTenantHistory",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
        pub async fn verify_hash_chain(
            &mut self,
            request: impl tonic::IntoRequest<super::VerifyHashChainRequest>,
        ) -> std::result::Result<
            tonic::Response<super::VerifyHashChainResponse>,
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
                "/control.tis.v1.TenantIdentityService/VerifyHashChain",
            );
            let mut req = request.into_request();
            req.extensions_mut()
                .insert(
                    GrpcMethod::new(
                        "control.tis.v1.TenantIdentityService",
                        "VerifyHashChain",
                    ),
                );
            self.inner.unary(req, path, codec).await
        }
    }
}
/// Generated server implementations.
pub mod tenant_identity_service_server {
    #![allow(
        unused_variables,
        dead_code,
        missing_docs,
        clippy::wildcard_imports,
        clippy::let_unit_value,
    )]
    use tonic::codegen::*;
    /// Generated trait containing gRPC methods that should be implemented for use with TenantIdentityServiceServer.
    #[async_trait]
    pub trait TenantIdentityService: std::marker::Send + std::marker::Sync + 'static {
        async fn create_tenant(
            &self,
            request: tonic::Request<super::CreateTenantRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateTenantResponse>,
            tonic::Status,
        >;
        async fn get_tenant(
            &self,
            request: tonic::Request<super::TisGetTenantRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TisGetTenantResponse>,
            tonic::Status,
        >;
        async fn list_tenants(
            &self,
            request: tonic::Request<super::ListTenantsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListTenantsResponse>,
            tonic::Status,
        >;
        async fn update_tenant_status(
            &self,
            request: tonic::Request<super::UpdateTenantStatusRequest>,
        ) -> std::result::Result<
            tonic::Response<super::UpdateTenantStatusResponse>,
            tonic::Status,
        >;
        async fn suspend_tenant(
            &self,
            request: tonic::Request<super::SuspendTenantRequest>,
        ) -> std::result::Result<
            tonic::Response<super::SuspendTenantResponse>,
            tonic::Status,
        >;
        async fn terminate_tenant(
            &self,
            request: tonic::Request<super::TerminateTenantRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TerminateTenantResponse>,
            tonic::Status,
        >;
        async fn enroll_identity(
            &self,
            request: tonic::Request<super::EnrollIdentityRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EnrollIdentityResponse>,
            tonic::Status,
        >;
        async fn renew_identity(
            &self,
            request: tonic::Request<super::RenewIdentityRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RenewIdentityResponse>,
            tonic::Status,
        >;
        async fn get_identity(
            &self,
            request: tonic::Request<super::GetIdentityRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetIdentityResponse>,
            tonic::Status,
        >;
        async fn list_identities(
            &self,
            request: tonic::Request<super::ListIdentitiesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListIdentitiesResponse>,
            tonic::Status,
        >;
        async fn revoke_identity(
            &self,
            request: tonic::Request<super::RevokeIdentityRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RevokeIdentityResponse>,
            tonic::Status,
        >;
        async fn get_msp_tarball(
            &self,
            request: tonic::Request<super::GetMspTarballRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetMspTarballResponse>,
            tonic::Status,
        >;
        async fn get_crl(
            &self,
            request: tonic::Request<super::TisGetCrlRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TisGetCrlResponse>,
            tonic::Status,
        >;
        async fn get_latest_crl(
            &self,
            request: tonic::Request<super::TisGetLatestCrlRequest>,
        ) -> std::result::Result<
            tonic::Response<super::TisGetLatestCrlResponse>,
            tonic::Status,
        >;
        async fn get_certificate_template(
            &self,
            request: tonic::Request<super::GetCertificateTemplateRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetCertificateTemplateResponse>,
            tonic::Status,
        >;
        async fn list_certificate_templates(
            &self,
            request: tonic::Request<super::ListCertificateTemplatesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListCertificateTemplatesResponse>,
            tonic::Status,
        >;
        async fn get_hsm_key_metadata(
            &self,
            request: tonic::Request<super::GetHsmKeyMetadataRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetHsmKeyMetadataResponse>,
            tonic::Status,
        >;
        async fn create_intermediate_ca(
            &self,
            request: tonic::Request<super::CreateIntermediateCaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateIntermediateCaResponse>,
            tonic::Status,
        >;
        async fn get_intermediate_ca(
            &self,
            request: tonic::Request<super::GetIntermediateCaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetIntermediateCaResponse>,
            tonic::Status,
        >;
        async fn list_intermediate_c_as(
            &self,
            request: tonic::Request<super::ListIntermediateCAsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListIntermediateCAsResponse>,
            tonic::Status,
        >;
        async fn publish_crl(
            &self,
            request: tonic::Request<super::PublishCrlRequest>,
        ) -> std::result::Result<
            tonic::Response<super::PublishCrlResponse>,
            tonic::Status,
        >;
        async fn create_api_key(
            &self,
            request: tonic::Request<super::CreateApiKeyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateApiKeyResponse>,
            tonic::Status,
        >;
        async fn get_api_key(
            &self,
            request: tonic::Request<super::GetApiKeyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetApiKeyResponse>,
            tonic::Status,
        >;
        async fn list_api_keys(
            &self,
            request: tonic::Request<super::ListApiKeysRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListApiKeysResponse>,
            tonic::Status,
        >;
        async fn revoke_api_key(
            &self,
            request: tonic::Request<super::RevokeApiKeyRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RevokeApiKeyResponse>,
            tonic::Status,
        >;
        async fn enroll_mfa(
            &self,
            request: tonic::Request<super::EnrollMfaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::EnrollMfaResponse>,
            tonic::Status,
        >;
        async fn verify_mfa(
            &self,
            request: tonic::Request<super::VerifyMfaRequest>,
        ) -> std::result::Result<
            tonic::Response<super::VerifyMfaResponse>,
            tonic::Status,
        >;
        async fn list_mfa_enrollments(
            &self,
            request: tonic::Request<super::ListMfaEnrollmentsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListMfaEnrollmentsResponse>,
            tonic::Status,
        >;
        async fn revoke_mfa_enrollment(
            &self,
            request: tonic::Request<super::RevokeMfaEnrollmentRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RevokeMfaEnrollmentResponse>,
            tonic::Status,
        >;
        async fn create_service_principal(
            &self,
            request: tonic::Request<super::CreateServicePrincipalRequest>,
        ) -> std::result::Result<
            tonic::Response<super::CreateServicePrincipalResponse>,
            tonic::Status,
        >;
        async fn get_service_principal(
            &self,
            request: tonic::Request<super::GetServicePrincipalRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetServicePrincipalResponse>,
            tonic::Status,
        >;
        async fn list_service_principals(
            &self,
            request: tonic::Request<super::ListServicePrincipalsRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListServicePrincipalsResponse>,
            tonic::Status,
        >;
        async fn revoke_service_principal(
            &self,
            request: tonic::Request<super::RevokeServicePrincipalRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RevokeServicePrincipalResponse>,
            tonic::Status,
        >;
        async fn add_identity_attribute(
            &self,
            request: tonic::Request<super::AddIdentityAttributeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::AddIdentityAttributeResponse>,
            tonic::Status,
        >;
        async fn list_identity_attributes(
            &self,
            request: tonic::Request<super::ListIdentityAttributesRequest>,
        ) -> std::result::Result<
            tonic::Response<super::ListIdentityAttributesResponse>,
            tonic::Status,
        >;
        async fn remove_identity_attribute(
            &self,
            request: tonic::Request<super::RemoveIdentityAttributeRequest>,
        ) -> std::result::Result<
            tonic::Response<super::RemoveIdentityAttributeResponse>,
            tonic::Status,
        >;
        async fn get_identity_login_history(
            &self,
            request: tonic::Request<super::GetIdentityLoginHistoryRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetIdentityLoginHistoryResponse>,
            tonic::Status,
        >;
        async fn get_tenant_history(
            &self,
            request: tonic::Request<super::GetTenantHistoryRequest>,
        ) -> std::result::Result<
            tonic::Response<super::GetTenantHistoryResponse>,
            tonic::Status,
        >;
        async fn verify_hash_chain(
            &self,
            request: tonic::Request<super::VerifyHashChainRequest>,
        ) -> std::result::Result<
            tonic::Response<super::VerifyHashChainResponse>,
            tonic::Status,
        >;
    }
    #[derive(Debug)]
    pub struct TenantIdentityServiceServer<T> {
        inner: Arc<T>,
        accept_compression_encodings: EnabledCompressionEncodings,
        send_compression_encodings: EnabledCompressionEncodings,
        max_decoding_message_size: Option<usize>,
        max_encoding_message_size: Option<usize>,
    }
    impl<T> TenantIdentityServiceServer<T> {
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
    for TenantIdentityServiceServer<T>
    where
        T: TenantIdentityService,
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
                "/control.tis.v1.TenantIdentityService/CreateTenant" => {
                    #[allow(non_camel_case_types)]
                    struct CreateTenantSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::CreateTenantRequest>
                    for CreateTenantSvc<T> {
                        type Response = super::CreateTenantResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CreateTenantRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::create_tenant(&inner, request)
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
                        let method = CreateTenantSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetTenant" => {
                    #[allow(non_camel_case_types)]
                    struct GetTenantSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::TisGetTenantRequest>
                    for GetTenantSvc<T> {
                        type Response = super::TisGetTenantResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::TisGetTenantRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_tenant(&inner, request)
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
                        let method = GetTenantSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/ListTenants" => {
                    #[allow(non_camel_case_types)]
                    struct ListTenantsSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::ListTenantsRequest>
                    for ListTenantsSvc<T> {
                        type Response = super::ListTenantsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListTenantsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::list_tenants(&inner, request)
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
                        let method = ListTenantsSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/UpdateTenantStatus" => {
                    #[allow(non_camel_case_types)]
                    struct UpdateTenantStatusSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::UpdateTenantStatusRequest>
                    for UpdateTenantStatusSvc<T> {
                        type Response = super::UpdateTenantStatusResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::UpdateTenantStatusRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::update_tenant_status(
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
                        let method = UpdateTenantStatusSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/SuspendTenant" => {
                    #[allow(non_camel_case_types)]
                    struct SuspendTenantSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::SuspendTenantRequest>
                    for SuspendTenantSvc<T> {
                        type Response = super::SuspendTenantResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::SuspendTenantRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::suspend_tenant(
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
                        let method = SuspendTenantSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/TerminateTenant" => {
                    #[allow(non_camel_case_types)]
                    struct TerminateTenantSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::TerminateTenantRequest>
                    for TerminateTenantSvc<T> {
                        type Response = super::TerminateTenantResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::TerminateTenantRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::terminate_tenant(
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
                        let method = TerminateTenantSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/EnrollIdentity" => {
                    #[allow(non_camel_case_types)]
                    struct EnrollIdentitySvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::EnrollIdentityRequest>
                    for EnrollIdentitySvc<T> {
                        type Response = super::EnrollIdentityResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::EnrollIdentityRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::enroll_identity(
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
                        let method = EnrollIdentitySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/RenewIdentity" => {
                    #[allow(non_camel_case_types)]
                    struct RenewIdentitySvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::RenewIdentityRequest>
                    for RenewIdentitySvc<T> {
                        type Response = super::RenewIdentityResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RenewIdentityRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::renew_identity(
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
                        let method = RenewIdentitySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetIdentity" => {
                    #[allow(non_camel_case_types)]
                    struct GetIdentitySvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetIdentityRequest>
                    for GetIdentitySvc<T> {
                        type Response = super::GetIdentityResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetIdentityRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_identity(&inner, request)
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
                        let method = GetIdentitySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/ListIdentities" => {
                    #[allow(non_camel_case_types)]
                    struct ListIdentitiesSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::ListIdentitiesRequest>
                    for ListIdentitiesSvc<T> {
                        type Response = super::ListIdentitiesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListIdentitiesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::list_identities(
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
                        let method = ListIdentitiesSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/RevokeIdentity" => {
                    #[allow(non_camel_case_types)]
                    struct RevokeIdentitySvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::RevokeIdentityRequest>
                    for RevokeIdentitySvc<T> {
                        type Response = super::RevokeIdentityResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RevokeIdentityRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::revoke_identity(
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
                        let method = RevokeIdentitySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetMSPTarball" => {
                    #[allow(non_camel_case_types)]
                    struct GetMSPTarballSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetMspTarballRequest>
                    for GetMSPTarballSvc<T> {
                        type Response = super::GetMspTarballResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetMspTarballRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_msp_tarball(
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
                        let method = GetMSPTarballSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetCRL" => {
                    #[allow(non_camel_case_types)]
                    struct GetCRLSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::TisGetCrlRequest>
                    for GetCRLSvc<T> {
                        type Response = super::TisGetCrlResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::TisGetCrlRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_crl(&inner, request).await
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
                        let method = GetCRLSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetLatestCRL" => {
                    #[allow(non_camel_case_types)]
                    struct GetLatestCRLSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::TisGetLatestCrlRequest>
                    for GetLatestCRLSvc<T> {
                        type Response = super::TisGetLatestCrlResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::TisGetLatestCrlRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_latest_crl(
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
                        let method = GetLatestCRLSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetCertificateTemplate" => {
                    #[allow(non_camel_case_types)]
                    struct GetCertificateTemplateSvc<T: TenantIdentityService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetCertificateTemplateRequest>
                    for GetCertificateTemplateSvc<T> {
                        type Response = super::GetCertificateTemplateResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetCertificateTemplateRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_certificate_template(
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
                        let method = GetCertificateTemplateSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/ListCertificateTemplates" => {
                    #[allow(non_camel_case_types)]
                    struct ListCertificateTemplatesSvc<T: TenantIdentityService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::ListCertificateTemplatesRequest>
                    for ListCertificateTemplatesSvc<T> {
                        type Response = super::ListCertificateTemplatesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::ListCertificateTemplatesRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::list_certificate_templates(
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
                        let method = ListCertificateTemplatesSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetHsmKeyMetadata" => {
                    #[allow(non_camel_case_types)]
                    struct GetHsmKeyMetadataSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetHsmKeyMetadataRequest>
                    for GetHsmKeyMetadataSvc<T> {
                        type Response = super::GetHsmKeyMetadataResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetHsmKeyMetadataRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_hsm_key_metadata(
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
                        let method = GetHsmKeyMetadataSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/CreateIntermediateCA" => {
                    #[allow(non_camel_case_types)]
                    struct CreateIntermediateCASvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::CreateIntermediateCaRequest>
                    for CreateIntermediateCASvc<T> {
                        type Response = super::CreateIntermediateCaResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CreateIntermediateCaRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::create_intermediate_ca(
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
                        let method = CreateIntermediateCASvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetIntermediateCA" => {
                    #[allow(non_camel_case_types)]
                    struct GetIntermediateCASvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetIntermediateCaRequest>
                    for GetIntermediateCASvc<T> {
                        type Response = super::GetIntermediateCaResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetIntermediateCaRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_intermediate_ca(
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
                        let method = GetIntermediateCASvc(inner);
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
                "/control.tis.v1.TenantIdentityService/ListIntermediateCAs" => {
                    #[allow(non_camel_case_types)]
                    struct ListIntermediateCAsSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::ListIntermediateCAsRequest>
                    for ListIntermediateCAsSvc<T> {
                        type Response = super::ListIntermediateCAsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListIntermediateCAsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::list_intermediate_c_as(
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
                        let method = ListIntermediateCAsSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/PublishCRL" => {
                    #[allow(non_camel_case_types)]
                    struct PublishCRLSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::PublishCrlRequest>
                    for PublishCRLSvc<T> {
                        type Response = super::PublishCrlResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::PublishCrlRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::publish_crl(&inner, request)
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
                        let method = PublishCRLSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/CreateApiKey" => {
                    #[allow(non_camel_case_types)]
                    struct CreateApiKeySvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::CreateApiKeyRequest>
                    for CreateApiKeySvc<T> {
                        type Response = super::CreateApiKeyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CreateApiKeyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::create_api_key(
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
                        let method = CreateApiKeySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetApiKey" => {
                    #[allow(non_camel_case_types)]
                    struct GetApiKeySvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetApiKeyRequest>
                    for GetApiKeySvc<T> {
                        type Response = super::GetApiKeyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetApiKeyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_api_key(&inner, request)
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
                        let method = GetApiKeySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/ListApiKeys" => {
                    #[allow(non_camel_case_types)]
                    struct ListApiKeysSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::ListApiKeysRequest>
                    for ListApiKeysSvc<T> {
                        type Response = super::ListApiKeysResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListApiKeysRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::list_api_keys(&inner, request)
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
                        let method = ListApiKeysSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/RevokeApiKey" => {
                    #[allow(non_camel_case_types)]
                    struct RevokeApiKeySvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::RevokeApiKeyRequest>
                    for RevokeApiKeySvc<T> {
                        type Response = super::RevokeApiKeyResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RevokeApiKeyRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::revoke_api_key(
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
                        let method = RevokeApiKeySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/EnrollMfa" => {
                    #[allow(non_camel_case_types)]
                    struct EnrollMfaSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::EnrollMfaRequest>
                    for EnrollMfaSvc<T> {
                        type Response = super::EnrollMfaResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::EnrollMfaRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::enroll_mfa(&inner, request)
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
                        let method = EnrollMfaSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/VerifyMfa" => {
                    #[allow(non_camel_case_types)]
                    struct VerifyMfaSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::VerifyMfaRequest>
                    for VerifyMfaSvc<T> {
                        type Response = super::VerifyMfaResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::VerifyMfaRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::verify_mfa(&inner, request)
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
                        let method = VerifyMfaSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/ListMfaEnrollments" => {
                    #[allow(non_camel_case_types)]
                    struct ListMfaEnrollmentsSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::ListMfaEnrollmentsRequest>
                    for ListMfaEnrollmentsSvc<T> {
                        type Response = super::ListMfaEnrollmentsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListMfaEnrollmentsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::list_mfa_enrollments(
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
                        let method = ListMfaEnrollmentsSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/RevokeMfaEnrollment" => {
                    #[allow(non_camel_case_types)]
                    struct RevokeMfaEnrollmentSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::RevokeMfaEnrollmentRequest>
                    for RevokeMfaEnrollmentSvc<T> {
                        type Response = super::RevokeMfaEnrollmentResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RevokeMfaEnrollmentRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::revoke_mfa_enrollment(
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
                        let method = RevokeMfaEnrollmentSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/CreateServicePrincipal" => {
                    #[allow(non_camel_case_types)]
                    struct CreateServicePrincipalSvc<T: TenantIdentityService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::CreateServicePrincipalRequest>
                    for CreateServicePrincipalSvc<T> {
                        type Response = super::CreateServicePrincipalResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::CreateServicePrincipalRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::create_service_principal(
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
                        let method = CreateServicePrincipalSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetServicePrincipal" => {
                    #[allow(non_camel_case_types)]
                    struct GetServicePrincipalSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetServicePrincipalRequest>
                    for GetServicePrincipalSvc<T> {
                        type Response = super::GetServicePrincipalResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetServicePrincipalRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_service_principal(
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
                        let method = GetServicePrincipalSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/ListServicePrincipals" => {
                    #[allow(non_camel_case_types)]
                    struct ListServicePrincipalsSvc<T: TenantIdentityService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::ListServicePrincipalsRequest>
                    for ListServicePrincipalsSvc<T> {
                        type Response = super::ListServicePrincipalsResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListServicePrincipalsRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::list_service_principals(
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
                        let method = ListServicePrincipalsSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/RevokeServicePrincipal" => {
                    #[allow(non_camel_case_types)]
                    struct RevokeServicePrincipalSvc<T: TenantIdentityService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::RevokeServicePrincipalRequest>
                    for RevokeServicePrincipalSvc<T> {
                        type Response = super::RevokeServicePrincipalResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::RevokeServicePrincipalRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::revoke_service_principal(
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
                        let method = RevokeServicePrincipalSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/AddIdentityAttribute" => {
                    #[allow(non_camel_case_types)]
                    struct AddIdentityAttributeSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::AddIdentityAttributeRequest>
                    for AddIdentityAttributeSvc<T> {
                        type Response = super::AddIdentityAttributeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::AddIdentityAttributeRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::add_identity_attribute(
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
                        let method = AddIdentityAttributeSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/ListIdentityAttributes" => {
                    #[allow(non_camel_case_types)]
                    struct ListIdentityAttributesSvc<T: TenantIdentityService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::ListIdentityAttributesRequest>
                    for ListIdentityAttributesSvc<T> {
                        type Response = super::ListIdentityAttributesResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::ListIdentityAttributesRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::list_identity_attributes(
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
                        let method = ListIdentityAttributesSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/RemoveIdentityAttribute" => {
                    #[allow(non_camel_case_types)]
                    struct RemoveIdentityAttributeSvc<T: TenantIdentityService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::RemoveIdentityAttributeRequest>
                    for RemoveIdentityAttributeSvc<T> {
                        type Response = super::RemoveIdentityAttributeResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::RemoveIdentityAttributeRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::remove_identity_attribute(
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
                        let method = RemoveIdentityAttributeSvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetIdentityLoginHistory" => {
                    #[allow(non_camel_case_types)]
                    struct GetIdentityLoginHistorySvc<T: TenantIdentityService>(
                        pub Arc<T>,
                    );
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetIdentityLoginHistoryRequest>
                    for GetIdentityLoginHistorySvc<T> {
                        type Response = super::GetIdentityLoginHistoryResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<
                                super::GetIdentityLoginHistoryRequest,
                            >,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_identity_login_history(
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
                        let method = GetIdentityLoginHistorySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/GetTenantHistory" => {
                    #[allow(non_camel_case_types)]
                    struct GetTenantHistorySvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::GetTenantHistoryRequest>
                    for GetTenantHistorySvc<T> {
                        type Response = super::GetTenantHistoryResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::GetTenantHistoryRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::get_tenant_history(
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
                        let method = GetTenantHistorySvc(inner);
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
                "/control.tis.v1.TenantIdentityService/VerifyHashChain" => {
                    #[allow(non_camel_case_types)]
                    struct VerifyHashChainSvc<T: TenantIdentityService>(pub Arc<T>);
                    impl<
                        T: TenantIdentityService,
                    > tonic::server::UnaryService<super::VerifyHashChainRequest>
                    for VerifyHashChainSvc<T> {
                        type Response = super::VerifyHashChainResponse;
                        type Future = BoxFuture<
                            tonic::Response<Self::Response>,
                            tonic::Status,
                        >;
                        fn call(
                            &mut self,
                            request: tonic::Request<super::VerifyHashChainRequest>,
                        ) -> Self::Future {
                            let inner = Arc::clone(&self.0);
                            let fut = async move {
                                <T as TenantIdentityService>::verify_hash_chain(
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
                        let method = VerifyHashChainSvc(inner);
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
    impl<T> Clone for TenantIdentityServiceServer<T> {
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
    pub const SERVICE_NAME: &str = "control.tis.v1.TenantIdentityService";
    impl<T> tonic::server::NamedService for TenantIdentityServiceServer<T> {
        const NAME: &'static str = SERVICE_NAME;
    }
}
