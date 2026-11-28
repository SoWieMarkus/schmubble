# Run `make help` for the list of targets.

# renovate: datasource=go depName=github.com/swaggo/swag
SWAG_VERSION := v1.16.6
# sqlc is a tool dependency in the root go.mod.
SQLC := go tool sqlc
SWAG := go run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)
# The stack lives in dev/. Pass .env explicitly (if present), compose would
# otherwise look for it next to the compose file.
COMPOSE := docker compose -f dev/docker-compose.yml $(if $(wildcard .env),--env-file .env)

.PHONY: help up down logs install generate fmt lint test cover tidy backend website build mobile-app mobile-test mobile-ios mobile-ios-test clean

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

## backend: run the API natively with data in ./.data and the daily challenges of DAILY_DIR
DAILY_DIR ?= dev/daily
backend:
	DATA_DIR=.data DAILY_DIR=$(DAILY_DIR) LOG_FORMAT=text LOG_LEVEL=debug \
		PUBLIC_URL=http://localhost:5173 go run ./cmd/schmubble

## website: vite dev server on :5173, proxies /api and the websocket to the backend (VITE_BACKEND_URL, default http://localhost:8080)
website:
	cd website && npm run dev

## build: build the backend binary and the website bundle
build:
	CGO_ENABLED=0 go build -trimpath -o bin/schmubble ./cmd/schmubble
	cd website && npm run build

## mobile-app: build the Android app (debug) with its Go core and content snapshot, needs Go, the Android SDK with NDK and a JDK 17+
mobile-app:
	cd mobile && ./gradlew :androidApp:assembleDebug

## mobile-test: run the tests of the shared Kotlin code
mobile-test:
	cd mobile && ./gradlew :shared:testAndroidHostTest

## mobile-ios: generate the Xcode project of the iOS app (mobile/iosApp), needs macOS with Xcode and XcodeGen; build and run it from Xcode
mobile-ios:
	cd mobile/iosApp && xcodegen

## mobile-ios-test: run the tests of the shared Kotlin code in the iOS simulator, binds the Go core for iOS on the way
mobile-ios-test:
	cd mobile && ./gradlew :shared:iosSimulatorArm64Test

## clean: remove build output and local data
clean:
	rm -rf bin .data website/dist coverage.out
