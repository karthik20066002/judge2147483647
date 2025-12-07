#!/bin/bash

# ==========================================
# CEE Project Initializer (Structure + Files)
# ==========================================

# 1. Configuration
# REPLACE THIS with your actual GitHub path if you plan to push it.
MODULE_PATH="github.com/ComputerSocietyVITC/judge2147483647.git" 
PROJECT_NAME="codeexec-engine"

echo "🚀 Initializing ${PROJECT_NAME}..."

# 2. Create Root & Init Module
if [ -d "$PROJECT_NAME" ]; then
    echo "⚠️  Directory $PROJECT_NAME already exists. Skipping creation."
else
    mkdir "$PROJECT_NAME"
fi

cd "$PROJECT_NAME" || exit

if [ ! -f "go.mod" ]; then
    echo "📦 Initializing Go module: ${MODULE_PATH}..."
    go mod init "${MODULE_PATH}"
else
    echo "ℹ️  go.mod already exists."
fi

# 3. Create Directories
echo "📂 Creating directory structure..."

# CMD
mkdir -p cmd/orchestrator
mkdir -p cmd/bootstrapper

# INTERNAL - Orchestrator
mkdir -p internal/orchestrator/api
mkdir -p internal/orchestrator/scheduler
mkdir -p internal/orchestrator/swarm
mkdir -p internal/orchestrator/reaper
mkdir -p internal/orchestrator/notifier

# INTERNAL - Bootstrapper
mkdir -p internal/bootstrapper/executor
mkdir -p internal/bootstrapper/streamer

# PKG
mkdir -p pkg/types
mkdir -p pkg/store

# DOCKER & SCRIPTS
mkdir -p images/base
mkdir -p images/python
mkdir -p scripts

# 4. Generate Code Files
echo "📝 Generating stub files with imports..."

# --- PKG (Shared Types & Constants) ---

cat <<EOF > pkg/types/job.go
package types

// Job represents the payload submitted by the client.
type Job struct {
	ID         string                 \`json:"id"\`
	Code       string                 \`json:"code"\`
	Language   string                 \`json:"language"\`
	Stdin      []string               \`json:"stdin"\`
	Limits     ResourceLimits         \`json:"limits"\`
	WebhookURL string                 \`json:"webhook_url"\`
}

type ResourceLimits struct {
	MemoryMB int     \`json:"memory"\`
	CPUCores float64 \`json:"cpu"\`
	Timeout  int     \`json:"timeout"\` // in ms
}

type ExecutionResult struct {
	JobID   string   \`json:"id"\`
	Status  string   \`json:"status"\`
	Stdout  []string \`json:"stdout"\`
	Stderr  string   \`json:"stderr"\`
	Metrics Metrics  \`json:"metrics"\`
}

type Metrics struct {
	ExecTimeMs int64 \`json:"exec_time_ms"\`
	MemPeakKB  int64 \`json:"mem_peak_kb"\`
}
EOF

cat <<EOF > pkg/store/keys.go
package store

import "fmt"

// Key generation helpers to ensure consistency between Orchestrator and Bootstrapper.

func GetJobKey(uuid string) string {
	return fmt.Sprintf("job:%s", uuid)
}

func GetPendingQueue() string {
	return "queue:pending"
}

func GetProcessingQueue() string {
	return "queue:processing" // Used for crash recovery 
}
EOF

cat <<EOF > pkg/store/redis.go
package store

import (
	"context"
	"${MODULE_PATH}/pkg/types"
)

// RedisStore defines the interface for state management.
type RedisStore interface {
	EnqueueJob(ctx context.Context, jobID string) error
	SaveJob(ctx context.Context, job *types.Job) error
	GetJob(ctx context.Context, jobID string) (*types.Job, error)
	MarkJobComplete(ctx context.Context, result *types.ExecutionResult) error
}

type Client struct {
	// TODO: Add redis.Client
}

func NewClient(addr string) *Client {
	return &Client{}
}
EOF

# --- INTERNAL: ORCHESTRATOR ---

cat <<EOF > internal/orchestrator/api/server.go
package api

import (
	"net/http"
	"${MODULE_PATH}/pkg/store"
)

type Server struct {
	store store.RedisStore
}

func NewServer(s store.RedisStore) *Server {
	return &Server{store: s}
}

func (s *Server) Start(port string) error {
	http.HandleFunc("/exec", s.handleExec)   // 
	http.HandleFunc("/check", s.handleCheck) // 
	return http.ListenAndServe(":"+port, nil)
}
EOF

cat <<EOF > internal/orchestrator/api/handlers.go
package api

import "net/http"

func (s *Server) handleExec(w http.ResponseWriter, r *http.Request) {
	// TODO: Parse body, Validate, store.SaveJob, store.EnqueueJob
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	// TODO: store.GetJob, return JSON
}
EOF

cat <<EOF > internal/orchestrator/scheduler/dispatcher.go
package scheduler

import (
	"context"
	"${MODULE_PATH}/pkg/store"
	"${MODULE_PATH}/internal/orchestrator/swarm"
)

type Dispatcher struct {
	store       store.RedisStore
	swarmClient *swarm.Client
}

// Start runs the polling loop.
func (d *Dispatcher) Start(ctx context.Context) {
	// TODO: Loop: BRPOP queue:pending -> swarmClient.CreateTask
}
EOF

cat <<EOF > internal/orchestrator/swarm/client.go
package swarm

import "context"

type Client struct {
	// TODO: Add docker client
}

// CreateTask spawns a service with runsc runtime.
func (c *Client) CreateTask(ctx context.Context, jobID string, image string) error {
	// TODO: Docker Service Create with Env: JOB_ID
	return nil
}
EOF

cat <<EOF > internal/orchestrator/reaper/reaper.go
package reaper

import (
	"context"
	"${MODULE_PATH}/pkg/store"
)

// Reaper mitigates 'Zombie Jobs' by checking queue:processing.
type Reaper struct {
	store store.RedisStore
}

func (r *Reaper) Run(ctx context.Context) {
	// TODO: Scan processing queue, check timeout, verify Swarm task exists
}
EOF

cat <<EOF > internal/orchestrator/notifier/webhook.go
package notifier

import "${MODULE_PATH}/pkg/types"

// SendResult handles Phase 4: Finalization.
func SendResult(url string, result *types.ExecutionResult) error {
	// TODO: POST request with retries
	return nil
}
EOF

# --- INTERNAL: BOOTSTRAPPER ---

cat <<EOF > internal/bootstrapper/executor/exec.go
package executor

import (
	"context"
	"${MODULE_PATH}/pkg/types"
)

// Run executes the user code as a child process.
func Run(ctx context.Context, cmd []string, limits types.ResourceLimits) (*types.ExecutionResult, error) {
	// TODO: os.StartProcess, capture pipes, wait
	return &types.ExecutionResult{}, nil
}
EOF

cat <<EOF > internal/bootstrapper/executor/limits.go
package executor

// ApplyLimits enforces soft limits via setrlimit.
func ApplyLimits(memMB int, cpuCores float64) error {
	// TODO: syscall.Setrlimit for RLIMIT_AS, RLIMIT_CPU, etc.
	return nil
}
EOF

cat <<EOF > internal/bootstrapper/streamer/buffer.go
package streamer

import "bytes"

// LimitBuffer captures output up to a max size to prevent OOM.
type LimitBuffer struct {
	buf bytes.Buffer
	max int
}

func (b *LimitBuffer) Write(p []byte) (n int, err error) {
	// TODO: Enforce max size
	return b.buf.Write(p)
}
EOF

# --- CMD (Entry Points) ---

cat <<EOF > cmd/orchestrator/main.go
package main

import (
	"log"
	"${MODULE_PATH}/internal/orchestrator/api"
	"${MODULE_PATH}/pkg/store"
)

func main() {
	log.Println("Starting Orchestrator...")
	
	// 1. Init Redis
	redisStore := store.NewClient("localhost:6379")

	// 2. Start API Server
	server := api.NewServer(redisStore)
	if err := server.Start("8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
EOF

cat <<EOF > cmd/bootstrapper/main.go
package main

import (
	"log"
	"os"
	"${MODULE_PATH}/internal/bootstrapper/executor"
	"${MODULE_PATH}/pkg/store"
)

func main() {
	log.Println("Starting Bootstrapper (PID 1)...")

	jobID := os.Getenv("JOB_ID")
	if jobID == "" {
		log.Fatal("JOB_ID env var missing")
	}

	// 1. Connect to Redis
	// _ := store.NewClient(os.Getenv("REDIS_ADDR"))

	// 2. Fetch Code
	// 3. executor.Run()
	// 4. Report results
}
EOF

# --- INFRASTRUCTURE FILES ---

cat <<EOF > images/base/Dockerfile
# Base Builder: Compiles the Go Bootstrapper 
FROM golang:1.21-alpine as builder
WORKDIR /app
COPY go.mod go.sum ./
COPY pkg/ pkg/
COPY internal/bootstrapper/ internal/bootstrapper/
COPY cmd/bootstrapper/ cmd/bootstrapper/
RUN go build -o /bootstrapper cmd/bootstrapper/main.go
EOF

cat <<EOF > images/python/Dockerfile
# Language Image: Python 3.11 + Injected Bootstrapper 
FROM python:3.11-slim
COPY --from=base-builder /bootstrapper /usr/local/bin/bootstrapper
RUN useradd -m -u 1001 codeuser
ENTRYPOINT ["/usr/local/bin/bootstrapper"]
EOF

# 5. Finalizing
echo "🧹 Tidy up dependencies..."
go mod tidy

echo "✅ Project initialized! Run 'go build ./cmd/orchestrator' to test."

cat <<EOF > .gitignore
/bin/
*.exe
*.test
.env
.vscode/
.idea/
.DS_Store
dump.rdb
EOF

# Generate .dockerignore
cat <<EOF > .dockerignore
.git/
bin/
.env
*.log
*.pdf
.vscode/
.idea/
.DS_Store
EOF

echo "✅ Git and Docker ignore files created."