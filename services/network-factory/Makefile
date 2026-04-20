.PHONY: build test test-unit test-integration lint fmt vet clean run migrate-up migrate-down migrate-create

SHELL := /bin/bash
export PATH := $(HOME)/go/bin:$(PATH)

SERVICE := network-factory
MIGRATE_DB_URL := postgres://dev:dev@localhost:5434/baas?sslmode=disable

build:
	CGO_ENABLED=0 go build -o bin/$(SERVICE) ./cmd/$(SERVICE)

test:
	go test -count=1 ./internal/...

test-unit:
	go test -short -count=1 ./internal/...

lint:
	golangci-lint run ./... || go vet ./...

fmt:
	go fmt ./...

vet:
	govulncheck ./... || true

clean:
	rm -rf bin/
	go clean -cache

run: build
	./bin/$(SERVICE)

migrate-up:
	migrate -path ../../migrations/combined -database "$(MIGRATE_DB_URL)" up

migrate-down:
	migrate -path ../../migrations/combined -database "$(MIGRATE_DB_URL)" down 1

migrate-create:
	migrate create -ext sql -dir ../../migrations/combined -seq $(NAME)
