# Stage 1: Build the bootstrapper
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Copy dependency files and download modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source code because stage 2 does NOT contain these files
# Future proof: Supports imports from pkg/, internal/, cmd/
COPY pkg/ pkg/
COPY internal/ internal/
COPY cmd/ cmd/

# Build bootstrapper binary
RUN go build -o /bootstrapper cmd/bootstrapper/main.go


# Stage 2: Final runtime image
FROM python:3.11-slim

# Create non-root user (UID 1001)
RUN groupadd -g 1001 codeuser && \
    useradd -m -u 1001 -g 1001 codeuser

# Install bootstrapper
COPY --from=builder /bootstrapper /usr/local/bin/bootstrapper
RUN chmod 0755 /usr/local/bin/bootstrapper && \
    chown codeuser:codeuser /usr/local/bin/bootstrapper

# Working directory for executed code
WORKDIR /home/codeuser/app
RUN chown codeuser:codeuser /home/codeuser/app

# Drop to least privilege user
USER codeuser

# Bootstrapper is PID 1
ENTRYPOINT ["/usr/local/bin/bootstrapper"]
