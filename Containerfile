# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod tidy && go mod vendor
RUN go mod download


# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/slops ./cmd/slops

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Create non-root user
RUN addgroup -g 1001 -S slops && \
    adduser -u 1001 -S slops -G slops

# Copy binary from builder stage
COPY --from=builder /app/bin/slops /app/slops

# Copy config directory
COPY --from=builder /app/config /app/config

# Change ownership
RUN chown -R slops:slops /app

# Switch to non-root user
USER slops

# Expose port (adjust if different)
EXPOSE 8080

# Command to run the application
CMD ["./slops"]