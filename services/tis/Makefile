.PHONY: build test test-unit test-integration lint fmt vet clean run migrate-up migrate-down migrate-create

SHELL := /bin/bash
export PATH := $(HOME)/go/bin:$(PATH)

SERVICE := tis
MIGRATE_DB_URL := postgres://dev:dev@localhost:5434/baas?sslmode=disable

build: ## Build the TIS binary
	CGO_ENABLED=0 go build -o bin/$(SERVICE) ./cmd/$(SERVICE)

test: ## Run all TIS tests
	go test -count=1 ./internal/...

test-unit: ## Run unit tests only (no external deps)
	go test -short -count=1 ./internal/...

test-integration: ## Run integration tests (requires dev infrastructure)
	INTEGRATION=1 go test -count=1 -v ./internal/adapters/postgresql/...

lint: ## Lint Go code
	golangci-lint run ./... || go vet ./...

fmt: ## Format Go code
	go fmt ./...

vet: ## Security scan
	govulncheck ./... || true

clean: ## Remove build artifacts
	rm -rf bin/
	go clean -cache

run: build ## Run TIS locally
	./bin/$(SERVICE)

migrate-up: ## Apply all migrations
	migrate -path ../../migrations/combined -database "$(MIGRATE_DB_URL)" up

migrate-down: ## Rollback last migration
	migrate -path ../../migrations/combined -database "$(MIGRATE_DB_URL)" down 1

migrate-create: ## Create new migration (usage: make migrate-create NAME=description)
	migrate create -ext sql -dir ../../migrations/combined -seq $(NAME)
