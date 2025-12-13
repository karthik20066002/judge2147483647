# Stage 1: Fetch Bootstrapper
FROM cee-base:latest AS bootstrapper_source

# Stage 2: C++ Runtime
FROM gcc:12

# Security: Create non-root user (Debian syntax)
RUN groupadd -g 1001 codeuser && \
    useradd -m -u 1001 -g codeuser codeuser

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
ENV EXEC_CMD="/home/codeuser/a.out"
ENV COMPILER_CMD="/usr/bin/g++ /home/codeuser/main.cpp -o /home/codeuser/a.out -Wall -Wextra -lm"
ENV CODE_PATH=/home/codeuser/main.cpp
# Drop privileges
USER codeuser


# Entrypoint: Bootstrapper handles execution
ENTRYPOINT ["/usr/local/bin/bootstrapper"]