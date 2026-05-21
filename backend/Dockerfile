# Stage 1: Build binary
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy dependency configs
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build statically linked Go binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server ./cmd/server

# Stage 2: Final lightweight image
FROM alpine:3.19

WORKDIR /app

# Install root CA certificates for Twilio, Razorpay, and SendGrid outbound TLS connections
RUN apk --no-cache add ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/server .

# Copy database migrations for programmatic startup execution
COPY --from=builder /app/db/migrations ./db/migrations

# Expose API port
EXPOSE 8080

# Run API Server
CMD ["./server"]
