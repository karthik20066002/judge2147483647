# Stage 1: Build the bootstrapper
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY pkg/ pkg/
COPY internal/ internal/
COPY cmd/ cmd/

RUN CGO_ENABLED=0 go build -o /bootstrapper cmd/bootstrapper/main.go

# Stage 2: Runtime (C++)
FROM gcc:12

RUN groupadd -g 1001 codeuser && \
    useradd -m -u 1001 -g 1001 codeuser

COPY --from=builder /bootstrapper /usr/local/bin/bootstrapper
RUN chmod 0755 /usr/local/bin/bootstrapper && \
    chown codeuser:codeuser /usr/local/bin/bootstrapper

WORKDIR /home/codeuser/app
RUN chown codeuser:codeuser /home/codeuser/app

USER codeuser

ENTRYPOINT ["/usr/local/bin/bootstrapper"]
