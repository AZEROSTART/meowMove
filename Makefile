.PHONY: run build test migrate-up migrate-down migrate-create seed lint tidy

DB_DSN ?= "host=localhost port=5432 user=meowmove password=meowmove dbname=meowmove sslmode=disable"

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -v

tidy:
	go mod tidy

migrate-up:
	$(shell go env GOPATH)/bin/goose -dir migrations postgres $(DB_DSN) up

migrate-down:
	$(shell go env GOPATH)/bin/goose -dir migrations postgres $(DB_DSN) down

migrate-status:
	$(shell go env GOPATH)/bin/goose -dir migrations postgres $(DB_DSN) status

migrate-create:
	@read -p "Migration name: " name; \
	$(shell go env GOPATH)/bin/goose -dir migrations create $$name sql

seed:
	$(shell go env GOPATH)/bin/goose -dir migrations postgres $(DB_DSN) up

lint:
	golangci-lint run ./...
