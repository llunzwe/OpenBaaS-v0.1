.PHONY: build test test-unit test-integration lint fmt vet clean run migrate-create

SHELL := /bin/bash
export PATH := $(HOME)/go/bin:$(PATH)

SERVICE := api-gateway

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
