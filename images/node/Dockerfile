# Stage 1: Build the bootstrapper
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Cache Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY pkg/ pkg/
COPY internal/ internal/
COPY cmd/ cmd/

# Build bootstrapper binary
RUN CGO_ENABLED=0 go build -o /bootstrapper cmd/bootstrapper/main.go


# Stage 2: Node Runtime
FROM node:20-slim

# Create non-root user (UID 1001)
RUN groupadd -g 1001 codeuser && \
    useradd -m -u 1001 -g 1001 codeuser

# Copy bootstrapper
COPY --from=builder /bootstrapper /usr/local/bin/bootstrapper
RUN chmod 0755 /usr/local/bin/bootstrapper && \
    chown codeuser:codeuser /usr/local/bin/bootstrapper

# Working directory for user-submitted code
WORKDIR /home/codeuser/app
RUN chown codeuser:codeuser /home/codeuser/app

# Drop privileges
USER codeuser

ENTRYPOINT ["/usr/local/bin/bootstrapper"]