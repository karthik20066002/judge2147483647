# Stage 1: Fetch Bootstrapper
FROM cee-base:latest AS bootstrapper_source

# Stage 2: Node.js runtime
FROM node:20-slim

# Create non-root user (UID 1001)
RUN groupadd -g 1001 codeuser && \
    useradd -m -u 1001 -g codeuser codeuser

# Copy bootstrapper binary from the base image stage
COPY --from=bootstrapper_source /bootstrapper /usr/local/bin/bootstrapper

# Permissions
RUN chmod 0755 /usr/local/bin/bootstrapper && \
    chown codeuser:codeuser /usr/local/bin/bootstrapper

# Workspace for user-submitted code
WORKDIR /home/codeuser/app
RUN chown -R codeuser:codeuser /home/codeuser

# Drop privileges
USER codeuser

# Entrypoint: Bootstrapper handles execution
ENTRYPOINT ["/usr/local/bin/bootstrapper"]