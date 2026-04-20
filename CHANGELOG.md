# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-04-19

### Added
- Initial release of the Sovereign BaaS Kernel — a Zimbabwe-focused Hyperledger Fabric Blockchain-as-a-Service (BaaS) platform.
- Control Plane services: API Gateway, Tenant Identity Service (TIS), Network Factory, Chaincode Lifecycle Manager (CLM), Policy Engine, Oracle Gateway, Compliance Engine, Audit Portal, and Operations Dashboard.
- Data Plane support: Bridge proxy for Hyperledger Fabric orderer and peer clusters, off-chain state mirror, and certificate authority integration.
- gRPC and REST API contracts defined in `api/` with Buf-driven protobuf generation.
- Hexagonal architecture enforced per service with isolated `internal/domain`, `internal/application`, and `internal/adapters` layers.
- Local development stack via Docker Compose (PostgreSQL, NATS JetStream, Redis, Vault, MinIO). See `LOCALDEV.md`.
- Kubernetes manifests for Bridge, Control Plane, and PostgreSQL (Patroni) HA deployments.
- Comprehensive ADR catalog covering Raft consensus, Rust policy engine, PostgreSQL immutable design, and enterprise remediation planning.

### Changed
- Refactored monorepo structure to align with `docs/development/02-monorepo-structure.md` guidelines.
- Upgraded protobuf generation pipeline to use `buf` v1.32+ with strict linting rules.
- Consolidated SQL migrations under `migrations/` with per-service and combined migration paths.

### Fixed
- Makefile quality gates hardened; removed all `|| true` patterns that masked build and lint failures.
- API Gateway gRPC server wired to real transaction submission, query, and webhook persistence logic (ADR-010 Sprint 1).
- TIS `generateMSPID` collision bug resolved to prevent duplicate tenant identity mappings.
- Corrected nil `GatewayClient` fallback in API Gateway HTTP adapter initialization.

### Security
- Remediated critical and high-severity findings from ADR-010 (Enterprise Remediation Implementation Plan) and ADR-011 (Enterprise Code Quality Audit).
- Fixed tenant authorization bypass in API Gateway JWT validation (empty `TenantID` claim no longer bypasses scoping).
- Added SSRF protections for webhook URL registration (private IPs, localhost, and metadata endpoints denied).
- Hardened JWT secret initialization — fatal exit on empty `JWT_SECRET` in non-development environments.
- Introduced SPIFFE ID allowlist enforcement for workload identity verification in TIS.
- Webhook payload signing now requires `WEBHOOK_SALT` with no empty-key fallback.

[Unreleased]: https://github.com/sovereign-baas-kernel/sovereign-baas-kernel/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/sovereign-baas-kernel/sovereign-baas-kernel/releases/tag/v0.1.0
