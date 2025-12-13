# Stage 1: Fetch Bootstrapper
FROM cee-base:latest AS bootstrapper_source

# Stage 2: Node.js runtime
FROM node:20-slim

# Create non-root user (UID 1001)
RUN groupadd -g 1001 codeuser && \
    useradd -m -u 1001 -g codeuser codeuser

# Copy bootstrapper binary from the base image stage
COPY --from=bootstrapper_source /bootstrapper /usr/local/bin/bootstrapper
COPY --from=bootstrapper_source /stub /usr/local/bin/stub

# Permissions
RUN chmod 0755 /usr/local/bin/bootstrapper /usr/local/bin/stub && \
    chown codeuser:codeuser /usr/local/bin/bootstrapper /usr/local/bin/stub

# Workspace for user-submitted code
WORKDIR /home/codeuser/app
RUN chown -R codeuser:codeuser /home/codeuser

# Set environment variables
ENV EXEC_CMD="/usr/local/bin/node /home/codeuser/main.js"
ENV CODE_PATH=/home/codeuser/main.js

# Drop privileges
USER codeuser

# Entrypoint: Bootstrapper handles execution
ENTRYPOINT ["/usr/local/bin/bootstrapper"]