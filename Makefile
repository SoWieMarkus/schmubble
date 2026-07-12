# Load .env if present so DB_* / JWT_* are available to run targets.
ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: help dev run build test lint sqlc docker-up docker-down tidy

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

dev: ## Run the server with hot reload (requires air)
	air -c .air.toml

run: ## Run the server
	go run ./cmd/server

build: ## Build the server binary
	CGO_ENABLED=0 go build -o bin/server ./cmd/server

test: ## Run all tests
	go test ./...

lint: ## Run golangci-lint
	golangci-lint run

sqlc: ## Generate type-safe DB code from SQL
	go tool sqlc generate

docker-up: ## Start local Postgres
	docker compose -f deploy/docker-compose.yml up -d

docker-down: ## Stop local Postgres
	docker compose -f deploy/docker-compose.yml down

tidy: ## Tidy go modules
	go mod tidy
