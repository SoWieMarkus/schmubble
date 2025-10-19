# Build stage
FROM golang:1.25-alpine AS builder

# Put server module in /app/server so that replace ../core points to /app/core
WORKDIR /app/server

# Copy server go mod files
COPY server/go.mod server/go.sum ./

# Copy the core module next to the server so "../core" resolves correctly
COPY core ../core

# Download module deps (will use replace ../core)
RUN go mod download

# Copy server source code
COPY server ./

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/migrations ./cmd/migrations
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/api ./cmd/api

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Copy all binaries from builder
COPY --from=builder /app/server/bin/migrations ./
COPY --from=builder /app/server/bin/api ./

RUN chmod +x ./migrations ./api

# Default to API
CMD ["./api"]