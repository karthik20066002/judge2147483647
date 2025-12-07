# Base Builder: Compiles the Go Bootstrapper 
FROM golang:1.21-alpine as builder
WORKDIR /app
COPY go.mod go.sum ./
COPY pkg/ pkg/
COPY internal/bootstrapper/ internal/bootstrapper/
COPY cmd/bootstrapper/ cmd/bootstrapper/
RUN go build -o /bootstrapper cmd/bootstrapper/main.go
