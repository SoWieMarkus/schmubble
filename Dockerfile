# syntax=docker/dockerfile:1

# ---- Build stage ----
FROM golang:1.27-alpine AS builder

WORKDIR /src

# Cache module downloads separately from the source for faster rebuilds.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# Copy only what the server binary needs. SQL migrations are embedded via
# //go:embed under internal/storage/migrate, so no runtime asset copy is
# required. The pkg/ game logic embeds language data from assets/.
COPY assets/ ./assets/
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/

# Build a fully static binary so it runs on a scratch image.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
    -o /out/server ./cmd/server

# ---- Runtime stage ----
FROM gcr.io/distroless/static-debian12:nonroot

# distroless "nonroot" already runs as an unprivileged user and ships CA
# certificates and tzdata; nothing else is needed for the static binary.
COPY --from=builder /out/server /server

EXPOSE 8080

ENTRYPOINT ["/server"]
