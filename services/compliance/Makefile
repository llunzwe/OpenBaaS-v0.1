.PHONY: build test test-unit test-integration lint fmt vet clean run migrate-up migrate-down migrate-create

SHELL := /bin/bash

SERVICE := compliance
MIGRATE_DB_URL := postgres://dev:dev@localhost:5434/baas?sslmode=disable

build:
	poetry build

test:
	poetry run pytest

test-unit:
	poetry run pytest -m unit

test-integration:
	poetry run pytest -m integration

lint:
	poetry run ruff check .
	poetry run mypy src/

fmt:
	poetry run ruff format .

vet:
	poetry run bandit -r src/ || true

clean:
	rm -rf dist/ .pytest_cache/ .mypy_cache/

run:
	poetry run uvicorn compliance.main:app --reload --host 0.0.0.0 --port 8080

migrate-up:
	migrate -path ../../migrations/combined -database "$(MIGRATE_DB_URL)" up

migrate-down:
	migrate -path ../../migrations/combined -database "$(MIGRATE_DB_URL)" down 1

migrate-create:
	migrate create -ext sql -dir ../../migrations/combined -seq $(NAME)
