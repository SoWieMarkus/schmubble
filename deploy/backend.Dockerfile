# syntax=docker/dockerfile:1
#
# Build context is the repository root: the backend embeds the game engine
# (pkg/) and the assets (assets/).

FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/schmubble ./cmd/schmubble
# Empty data directory for the database, owned by the distroless nonroot
# user. Named volumes mounted here inherit this ownership.
RUN mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.source="https://github.com/SoWieMarkus/schmubble" \n      org.opencontainers.image.description="schmubble API server"
COPY --from=build /out/schmubble /schmubble
COPY --from=build --chown=65532:65532 /out/data /data
ENV DATA_DIR=/data
VOLUME /data
EXPOSE 8080 9091
USER nonroot:nonroot
ENTRYPOINT ["/schmubble"]
