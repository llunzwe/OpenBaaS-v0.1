# Sovereign BaaS Kernel — Root Build Orchestration
# Each service is a STANDALONE module. This Makefile delegates to service-level Makefiles.

.PHONY: all dev-up dev-down dev-logs dev-clean proto-generate proto-breaking \
        migrate-all migrate-all-up migrate-all-down migrate-all-status \
        build-all test-all test-integration lint-all fmt-all vet-all vet clean help

SHELL := /bin/bash
export PATH := $(HOME)/go/bin:$(HOME)/.cargo/bin:$(HOME)/.local/bin:$(PATH)

GO_SERVICES := tis network-factory clm bridge api-gateway
RUST_SERVICES := policy-engine oracle-gateway
PYTHON_SERVICES := compliance

# ---------------------------------------------------------------------------
# Local Infrastructure
# ---------------------------------------------------------------------------
dev-up: ## Start PostgreSQL, NATS, Redis, Vault, MinIO
	docker compose -f deployments/docker-compose/dev-infra.yaml up -d
	@echo "Waiting for services to be healthy..."
	@sleep 5
	@docker compose -f deployments/docker-compose/dev-infra.yaml ps

dev-down: ## Stop local dev infrastructure
	docker compose -f deployments/docker-compose/dev-infra.yaml down

dev-logs: ## Tail infrastructure logs
	docker compose -f deployments/docker-compose/dev-infra.yaml logs -f

dev-clean: ## Destroy infrastructure and volumes
	docker compose -f deployments/docker-compose/dev-infra.yaml down -v

# ---------------------------------------------------------------------------
# Protocol Buffers (Root-level only)
# ---------------------------------------------------------------------------
proto-generate: ## Generate Go, Rust, Python from api/*.proto
	cd api && buf lint
	cd api && buf generate

proto-breaking: ## Detect breaking protobuf changes
	cd api && buf breaking --against '../.git#branch=main'

# ---------------------------------------------------------------------------
# Database Migrations (run across all services)
# ---------------------------------------------------------------------------
MIGRATE_DB_URL ?= $(shell echo $$DATABASE_URL)

migrate-all-up: ## Apply all migrations
	@if [ -z "$(MIGRATE_DB_URL)" ]; then echo "DATABASE_URL not set"; exit 1; fi
	migrate -path migrations/combined -database "$(MIGRATE_DB_URL)" up

migrate-all-down: ## Rollback last migration
	@if [ -z "$(MIGRATE_DB_URL)" ]; then echo "DATABASE_URL not set"; exit 1; fi
	migrate -path migrations/combined -database "$(MIGRATE_DB_URL)" down 1

migrate-all-status: ## Show migration status
	@if [ -z "$(MIGRATE_DB_URL)" ]; then echo "DATABASE_URL not set"; exit 1; fi
	migrate -path migrations/combined -database "$(MIGRATE_DB_URL)" version

# ---------------------------------------------------------------------------
# Build All Services
# ---------------------------------------------------------------------------
build-all: ## Build every service
	@echo "=== Building Go services ==="
	@for svc in $(GO_SERVICES); do \
		echo "--> Building $$svc"; \
		$(MAKE) -C services/$$svc build || exit 1; \
	done
	@echo "=== Building Rust services ==="
	@for svc in $(RUST_SERVICES); do \
		echo "--> Building $$svc"; \
		$(MAKE) -C services/$$svc build || exit 1; \
	done
	@echo "=== Building Python services ==="
	@for svc in $(PYTHON_SERVICES); do \
		echo "--> Building $$svc"; \
		$(MAKE) -C services/$$svc build || exit 1; \
	done

# ---------------------------------------------------------------------------
# Test All Services
# ---------------------------------------------------------------------------
test-all: ## Run unit tests for every service
	@echo "=== Testing Go services ==="
	@for svc in $(GO_SERVICES); do \
		echo "--> Testing $$svc"; \
		$(MAKE) -C services/$$svc test || exit 1; \
	done
	@echo "=== Testing Rust services ==="
	@for svc in $(RUST_SERVICES); do \
		echo "--> Testing $$svc"; \
		$(MAKE) -C services/$$svc test || exit 1; \
	done
	@echo "=== Testing Python services ==="
	@for svc in $(PYTHON_SERVICES); do \
		echo "--> Testing $$svc"; \
		$(MAKE) -C services/$$svc test || exit 1; \
	done

test-integration: ## Run integration tests (requires dev-up)
	@echo "=== Integration tests ==="
	$(MAKE) -C services/tis test-integration

# ---------------------------------------------------------------------------
# Lint / Format / Security
# ---------------------------------------------------------------------------
lint-all: ## Lint every service
	@for svc in $(GO_SERVICES); do $(MAKE) -C services/$$svc lint || exit 1; done
	@for svc in $(RUST_SERVICES); do $(MAKE) -C services/$$svc lint || exit 1; done
	@for svc in $(PYTHON_SERVICES); do $(MAKE) -C services/$$svc lint || exit 1; done
	buf lint

fmt-all: ## Format every service
	@for svc in $(GO_SERVICES); do $(MAKE) -C services/$$svc fmt || exit 1; done
	@for svc in $(RUST_SERVICES); do $(MAKE) -C services/$$svc fmt || exit 1; done
	@for svc in $(PYTHON_SERVICES); do $(MAKE) -C services/$$svc fmt || exit 1; done

vet-all: ## Security scan every service
	@for svc in $(GO_SERVICES); do $(MAKE) -C services/$$svc vet || exit 1; done
	@for svc in $(RUST_SERVICES); do $(MAKE) -C services/$$svc vet || exit 1; done
	@for svc in $(PYTHON_SERVICES); do $(MAKE) -C services/$$svc vet || exit 1; done

# ---------------------------------------------------------------------------
# Clean
# ---------------------------------------------------------------------------
clean: ## Remove all build artifacts
	@for svc in $(GO_SERVICES); do $(MAKE) -C services/$$svc clean || exit 1; done
	@for svc in $(RUST_SERVICES); do $(MAKE) -C services/$$svc clean || exit 1; done
	@for svc in $(PYTHON_SERVICES); do $(MAKE) -C services/$$svc clean || exit 1; done
	rm -rf gen/

# ---------------------------------------------------------------------------
# Help
# ---------------------------------------------------------------------------
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-25s\033[0m %s\n", $$1, $$2}'
