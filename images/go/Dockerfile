# Stage 1: Fetch Bootstrapper
FROM cee-base:latest AS bootstrapper_source

# Stage 2: Go Runtime
FROM golang:1.22-alpine

# Security: Create non-root user (Alpine syntax)
RUN addgroup -g 1001 codeuser && \
    adduser -u 1001 -G codeuser -D -h /home/codeuser codeuser

# Copy bootstrapper binary from the base image stage
COPY --from=bootstrapper_source /bootstrapper /usr/local/bin/bootstrapper
COPY --from=bootstrapper_source /stub /usr/local/bin/stub
# Set permissions
RUN chmod 0755 /usr/local/bin/bootstrapper /usr/local/bin/stub && \
    chown codeuser:codeuser /usr/local/bin/bootstrapper /usr/local/bin/stub

# Workspace for user-submitted code
WORKDIR /home/codeuser/app
RUN chown -R codeuser:codeuser /home/codeuser

# Set environment variables
ENV EXEC_CMD="/usr/local/go/bin/go run /home/codeuser/main.go"
ENV CODE_PATH=/home/codeuser/main.go

# Drop privileges
USER codeuser

# Entrypoint: Bootstrapper handles execution
ENTRYPOINT ["/usr/local/bin/bootstrapper"]