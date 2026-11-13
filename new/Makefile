# Run `make help` for the list of targets. Run all targets from new/.

# renovate: datasource=go depName=github.com/swaggo/swag
SWAG_VERSION := v1.16.6
# sqlc is a tool dependency in the root go.mod.
SQLC := go tool sqlc
SWAG := go run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION)

.PHONY: help generate fmt lint test backend build clean

## help: list the targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'

## generate: regenerate sqlc queries and the OpenAPI spec
generate:
	$(SQLC) generate
	$(SWAG) fmt -d ./cmd,./internal
	$(SWAG) init -g cmd/schmubble/main.go -o api/openapi --parseInternal --requiredByDefault --outputTypes go,json,yaml

## fmt: format the Go code
fmt:
	gofmt -w ./cmd ./internal

## lint: vet the Go code and check formatting
lint:
	go vet ./...
	@test -z "$$(gofmt -l ./cmd ./internal)" || (gofmt -l ./cmd ./internal; exit 1)

## test: run the Go tests of new/ and of the game engine in pkg/
test:
	go test ./... ../pkg/...

## backend: run the API natively with data in ./.data
backend:
	DATA_DIR=.data LOG_FORMAT=text LOG_LEVEL=debug \
		PUBLIC_URL=http://localhost:5173 go run ./cmd/schmubble

## build: build the backend binary
build:
	CGO_ENABLED=0 go build -trimpath -o bin/schmubble ./cmd/schmubble

## clean: remove build output and local data
clean:
	rm -rf bin .data
