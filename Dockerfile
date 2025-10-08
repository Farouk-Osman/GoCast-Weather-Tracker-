# Use official Go runtime as base image
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gocast main.go

# Use lightweight alpine image for final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN addgroup -g 1001 -S gocast && \
    adduser -S gocast -u 1001

WORKDIR /home/gocast

# Copy the binary and frontend files
COPY --from=builder /app/gocast .
COPY --from=builder /app/frontend ./frontend

# Change ownership
RUN chown -R gocast:gocast /home/gocast

# Switch to non-root user
USER gocast

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/hello || exit 1

# Run the application
CMD ["./gocast"]