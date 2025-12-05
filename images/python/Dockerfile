# Language Image: Python 3.11 + Injected Bootstrapper 
FROM python:3.11-slim
COPY --from=base-builder /bootstrapper /usr/local/bin/bootstrapper
RUN useradd -m -u 1001 codeuser
ENTRYPOINT ["/usr/local/bin/bootstrapper"]
