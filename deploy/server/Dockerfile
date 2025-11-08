# Build stage
FROM golang:1.25-alpine AS builder

# Put server module in /app/server so that replace ../core points to /app/core
WORKDIR /app/server

# Copy server go mod files
COPY go.mod go.sum ./

# Download module deps (will use replace ../core)
RUN go mod download

# Copy the source code
COPY assets/ ./assets/
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/migrations ./cmd/migrations
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/seeding ./cmd/seeding

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Copy all binaries from builder
COPY --from=builder /app/server/bin/migrations ./
COPY --from=builder /app/server/bin/api ./
COPY --from=builder /app/server/bin/seeding ./


RUN chmod +x ./migrations ./api ./seeding

# Default to API
CMD ["./api"]