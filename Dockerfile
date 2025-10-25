FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o x-discord-bot ./cmd/bot

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests and tzdata for timezone support
RUN apk --no-cache add ca-certificates tzdata curl

# Create non-root user
RUN addgroup -g 1000 botuser && \
    adduser -D -u 1000 -G botuser botuser

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/x-discord-bot .

# Copy scripts
COPY --from=builder /app/debug.sh .
RUN chmod +x debug.sh

# Create directory for state file
RUN mkdir -p /app/data && chown -R botuser:botuser /app

# Switch to non-root user
USER botuser

# Health check
HEALTHCHECK --interval=5m --timeout=10s --start-period=10s --retries=3 \
  CMD pgrep -x x-discord-bot || exit 1

# Default command (will be overridden by docker-compose)
CMD ["./x-discord-bot"]
