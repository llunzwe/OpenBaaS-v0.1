.PHONY: build test test-unit test-integration lint fmt vet clean run migrate-up migrate-down migrate-create

SHELL := /bin/bash
export PATH := $(HOME)/.cargo/bin:$(PATH)

SERVICE := oracle-gateway
MIGRATE_DB_URL := postgres://dev:dev@localhost:5434/baas?sslmode=disable

build:
	cargo build --release

test:
	cargo test

test-unit:
	cargo test --lib

lint:
	cargo clippy --all-targets --all-features -- -D warnings

fmt:
	cargo fmt --all

vet:
	cargo audit || true

clean:
	cargo clean

run: build
	cargo run --release

migrate-up:
	migrate -path ../../migrations/combined -database "$(MIGRATE_DB_URL)" up

migrate-down:
	migrate -path ../../migrations/combined -database "$(MIGRATE_DB_URL)" down 1

migrate-create:
	migrate create -ext sql -dir ../../migrations/combined -seq $(NAME)
