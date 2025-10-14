# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build all three binaries
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/solver ./cmd/solver


# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Copy all binaries
COPY --from=builder /app/bin/migrations ./
COPY --from=builder /app/bin/api ./
COPY --from=builder /app/bin/solver ./


RUN chmod +x ./solver

CMD ["./solver"]