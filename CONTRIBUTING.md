# Contributing to Sovereign BaaS Kernel

Thank you for your interest in contributing. This document outlines the process and standards expected for all contributions.

## Code of Conduct

All contributors are expected to adhere to our Code of Conduct. Be respectful, constructive, and inclusive in all interactions.

## Development Environment Setup

Follow the [LOCALDEV.md](LOCALDEV.md) guide to set up your local environment. In summary, you will need:

- Go 1.22+
- Rust 1.75+
- Python 3.12+
- Docker + Compose
- `buf`, `golang-migrate`, `protoc` plugins, and Poetry 2.3+

Run `make dev-up` to start local infrastructure, then `make proto-generate`, `make migrate-all-up`, and `make build-all` to verify your setup.

## Pull Request Process

### Branch Naming
- `feature/<short-description>` — new features
- `fix/<short-description>` — bug fixes
- `docs/<short-description>` — documentation changes
- `adr/<short-description>` — architectural decision records
- `security/<short-description>` — security patches

### Review Requirements
- All PRs must be opened against the `main` branch.
- At least **two** approvals are required before merging.
- Address all review comments and resolve conversations before requesting re-review.
- Squash commits into a clean, logical history if requested.

### CI Checks
The following checks must pass before merge:
- `make build-all` — all services compile without errors.
- `make test-all` — all unit and integration tests pass.
- `make lint-all` — all linters pass (no `|| true` masking).
- `make proto-lint` — protobuf definitions are valid and conform to style.
- `make migrate-verify` — all migrations are reversible and idempotent.

## Code Style

### Go
- Follow [Effective Go](https://go.dev/doc/effective_go) and the standard `gofmt` / `goimports` formatting.
- Prefer explicit error handling; do not swallow errors.
- Keep `internal/` packages strictly isolated — no cross-service imports.

### Rust
- Follow the [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/).
- Run `cargo fmt` and `cargo clippy -- -D warnings` before submitting.
- Use `?` for error propagation; avoid `unwrap()` in production paths.

### Python
- Follow [PEP 8](https://peps.python.org/pep-0008/) and use `black` + `ruff` for formatting and linting.
- Type hints are required for all public functions.

### SQL
- Migrations must be numbered sequentially and include `up` and `down` scripts.
- Use explicit column names in `INSERT` statements; avoid `SELECT *` in views.
- Enforce least-privilege grants per service schema.

### Protobuf
- Use `buf lint` to enforce naming and package conventions.
- Keep backward compatibility in mind; do not renumber or change types of existing fields.
- Document every message and RPC with clear comments.

## Testing Requirements
- All new code must include unit tests covering happy paths and error cases.
- Integration tests requiring infrastructure (PostgreSQL, NATS, etc.) should be gated behind `INTEGRATION=1`.
- Maintain or improve overall code coverage; do not introduce untested critical paths.
- Run the full test suite locally before opening a PR:
  ```bash
  make test-all
  ```

## ADR Process for Architectural Changes

Any change that affects system boundaries, data flow, security posture, or deployment topology requires an Architecture Decision Record (ADR).

1. Open a draft PR with a new ADR file in `docs/decisions/` following the existing naming convention (`ADR-NNN-short-title.md`).
2. Include context, decision, consequences, and references.
3. Schedule a review with at least two senior engineers and a security representative.
4. Once accepted, update the relevant architecture diagrams and service documentation.
5. Link the ADR number in the CHANGELOG under the appropriate version.

## Getting Help

If you have questions, open a discussion or reach out to the maintainers. For security issues, see the security notes in [README.md](README.md).
