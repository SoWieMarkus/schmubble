# syntax=docker/dockerfile:1@sha256:4edf897a3ffa55b89f906fc8cc78afdb3f1834cc9c7083565e611a8a7d5fe99e
#
# Build context is the repository root: the backend embeds the game engine
# (pkg/) and the assets (assets/).

FROM golang:1.27-alpine@sha256:eb61c3873c97416fff0116553fff65d67a3549f72e11d9758849a689cdd8b523 AS build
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

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/schmubble /schmubble
COPY --from=build --chown=65532:65532 /out/data /data
ENV DATA_DIR=/data
# Daily challenges are not part of the image: mount the directory written by
# tools/level_generator -daily here (read only is enough).
ENV DAILY_DIR=/daily
VOLUME /daily
VOLUME /data
EXPOSE 8080 9091
USER nonroot:nonroot
ENTRYPOINT ["/schmubble"]
