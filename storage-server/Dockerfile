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

# Install standard utilities and timezone database
RUN apk --no-cache add ca-certificates tzdata

# Create physical directory path for storing files and videos
RUN mkdir -p /var/lib/sttar/storage && chmod 777 /var/lib/sttar/storage

# Copy binary from builder
COPY --from=builder /app/server .

# Expose Custom Storage API port
EXPOSE 8081

# Run Storage Server
CMD ["./server"]
