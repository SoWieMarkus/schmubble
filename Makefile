# Run `make help` for the list of targets.

# renovate: datasource=go depName=github.com/swaggo/swag
SWAG_VERSION := v1.16.6
# sqlc is a tool dependency in the root go.mod.
SQLC := go tool sqlc
SWAG := go run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)
# The stack lives in dev/. Pass .env explicitly (if present), compose would
# otherwise look for it next to the compose file.
COMPOSE := docker compose -f dev/docker-compose.yml $(if $(wildcard .env),--env-file .env)

.PHONY: help up down logs install generate fmt lint test cover tidy backend website build mobile-core mobile-core-android mobile-core-ios clean

## up: build and start the stack (app on :3000, grafana on :3001, prometheus on :9090)
up:
	$(COMPOSE) up --build -d

## down: stop the stack (data volumes are kept)
down:
	$(COMPOSE) down

## logs: follow the backend logs of the stack
logs:
	$(COMPOSE) logs -f backend

## help: list the targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'

## install: install the website dependencies
install:
	cd website && npm ci

## generate: regenerate sqlc queries, the OpenAPI spec and the website API types
generate:
	$(SQLC) generate
	$(SWAG) fmt -d ./cmd,./internal
	$(SWAG) init -d cmd/schmubble,internal -g main.go -o api/openapi --parseInternal --parseDependencyLevel 1 --requiredByDefault --outputTypes go,json,yaml
	cd website && npm run generate:api

## fmt: format Go and website code
fmt:
	gofmt -w ./cmd ./internal
	cd website && npm run format

## lint: vet, lint and type check everything
lint:
	go vet ./...
	@test -z "$$(gofmt -l ./cmd ./internal)" || (gofmt -l ./cmd ./internal; exit 1)
	cd website && npm run lint && npm run format:check && npm run typecheck

## test: run the Go tests and the website tests
test:
	go test ./...
	cd website && npm test

## cover: run the Go tests with coverage and open the report
cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

## tidy: tidy the Go modules
tidy:
	go mod tidy

## backend: run the API natively with data in ./.data
backend:
	DATA_DIR=.data LOG_FORMAT=text LOG_LEVEL=debug \
		PUBLIC_URL=http://localhost:5173 go run ./cmd/schmubble

## website: vite dev server on :5173, proxies /api and the websocket to the backend (VITE_BACKEND_URL, default http://localhost:8080)
website:
	cd website && npm run dev

## build: build the backend binary and the website bundle
build:
	CGO_ENABLED=0 go build -trimpath -o bin/schmubble ./cmd/schmubble
	cd website && npm run build

## mobile-core: build the Go core of the apps for Android and iOS into mobile/build
mobile-core: mobile-core-android mobile-core-ios

## mobile-core-android: build mobile/build/schmubble-core.aar (needs the Android SDK with NDK, ANDROID_HOME set)
mobile-core-android:
	mkdir -p mobile/build
	go tool gomobile bind -target=android -androidapi 24 -javapkg dev.schmubble -trimpath -o mobile/build/schmubble-core.aar ./mobile/core

## mobile-core-ios: build mobile/build/SchmubbleCore.xcframework (needs macOS with Xcode)
mobile-core-ios:
	mkdir -p mobile/build
	go tool gomobile bind -target=ios,iossimulator -prefix Schmubble -trimpath -o mobile/build/SchmubbleCore.xcframework ./mobile/core

## clean: remove build output and local data
clean:
	rm -rf bin .data website/dist coverage.out mobile/build
