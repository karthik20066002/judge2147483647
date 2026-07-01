# Stage 1: Build the bootstrapper binary (once for all runners)
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy full source code 
COPY pkg/ pkg/
COPY internal/ internal/
COPY cmd/ cmd/

# Build static bootstrapper
RUN CGO_ENABLED=0 go build -o /bootstrapper cmd/bootstrapper/main.go
RUN CGO_ENABLED=0 go build -o /stub cmd/stub/stub.go

# Final base image — contains only the bootstrapper
FROM alpine:latest

# Copy bootstrapper binary from builder stage
COPY --from=builder /bootstrapper /bootstrapper
COPY --from=builder /stub /stub

# Permissions
RUN chmod 0755 /bootstrapper /stub

