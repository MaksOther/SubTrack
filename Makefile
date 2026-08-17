.PHONY: run build test test-integration migrate-up migrate-down fmt tidy up down logs

run:
	go run ./cmd/server

build:
	go build -o bin/subtrack ./cmd/server

test:
	go test ./...

test-integration:
	go test ./internal/handler -run Test -v

migrate-up:
	psql "$(DATABASE_URL)" -f migrations/0001_init.up.sql

migrate-down:
	psql "$(DATABASE_URL)" -f migrations/0001_init.down.sql

fmt:
	gofmt -w .

tidy:
	go mod tidy

up:
	docker compose up --build

down:
	docker compose down -v

logs:
	docker compose logs -f api
