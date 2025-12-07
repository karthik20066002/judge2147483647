#Stage 1: Build the bootstrapper
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy all source code 
COPY pkg/ pkg/
COPY internal/ internal/
COPY cmd/ cmd/

# Build static bootstrapper binary
# Static binary for max compatibility
RUN CGO_ENABLED=0 go build -o /bootstrapper cmd/bootstrapper/main.go


#Stage 2: Go Runtime
FROM golang:1.22-alpine

# Create non-root user (UID 1001)
RUN addgroup -g 1001 codeuser && \
    adduser -u 1001 -G codeuser -D -h /home/codeuser codeuser

# Inject bootstrapper
COPY --from=builder /bootstrapper /usr/local/bin/bootstrapper
RUN chmod 0755 /usr/local/bin/bootstrapper && \
    chown codeuser:codeuser /usr/local/bin/bootstrapper

# Working directory for user code
WORKDIR /home/codeuser/app
RUN chown codeuser:codeuser /home/codeuser/app

USER codeuser

ENTRYPOINT ["/usr/local/bin/bootstrapper"]
