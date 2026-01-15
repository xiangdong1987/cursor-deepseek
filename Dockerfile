# Build stage
FROM golang:1.21-alpine AS builder

# Add build argument to specify which proxy to build
ARG PROXY_VARIANT=deepseek

# Install necessary build tools
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy proxy module files first for better caching
COPY proxy/go.mod proxy/go.sum ./proxy/

# Download dependencies
WORKDIR /app/proxy
RUN go mod download

# Copy source files
WORKDIR /app
COPY proxy/ ./proxy/

# Build the application based on the selected variant using build tags
WORKDIR /app/proxy
RUN CGO_ENABLED=0 GOOS=linux go build -tags ${PROXY_VARIANT} -o /app/proxy-server .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Set working directory
WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/proxy-server .

# Expose port 9000
EXPOSE 9000

# Run the application
CMD ["./proxy-server"]
