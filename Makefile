.PHONY: test test-race build run-api tidy docker-up docker-down migrate-up migrate-down verify-sql

DB_URL ?= postgres://buildcost:buildcost@localhost:5432/buildcost?sslmode=disable

test:
	cd services/api && go test -v ./...

test-race:
	cd services/api && go vet ./... && go test -v -race ./...

build:
	cd services/api && go build -o bin/api ./cmd/api

run-api:
	cd services/api && go run ./cmd/api

tidy:
	cd services/api && go mod tidy

docker-up:
	docker compose -f infra/docker-compose.yml up -d --build

docker-down:
	docker compose -f infra/docker-compose.yml down

migrate-up:
	psql "$(DB_URL)" -v ON_ERROR_STOP=1 -f infra/migrations/0001_initial_schema.up.sql
	psql "$(DB_URL)" -v ON_ERROR_STOP=1 -f infra/migrations/0002_seed_v1.up.sql

migrate-down:
	psql "$(DB_URL)" -v ON_ERROR_STOP=1 -f infra/migrations/0002_seed_v1.down.sql
	psql "$(DB_URL)" -v ON_ERROR_STOP=1 -f infra/migrations/0001_initial_schema.down.sql

verify-sql:
	python3 -c 'import re; [open(p).read() for p in ("infra/migrations/0001_initial_schema.up.sql","infra/migrations/0002_seed_v1.up.sql")]; print("SQL files readable")'
