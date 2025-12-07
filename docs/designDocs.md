# Architecture Design Document: Distributed Code Execution Engine (CEE)

# 1. Executive Summary
The Code Execution Engine (CEE) is a distributed, stateless system designed to execute untrusted user-submitted code securely and at scale. It uses gVisor for kernel-level sandboxing, Redis for centralized state, and Docker Swarm for compute orchestration. The system follows a decoupled Producer-Consumer architecture.

---

# 2. System Architecture Overview

Clients submit code via a REST API.  
The Orchestrator manages ingestion, scheduling, and job lifecycle.  
Each job executes inside a short-lived, language-specific container protected by gVisor.

## 2.1 Core Architectural Principles
1. **Shared-Nothing Architecture:** All components are stateless except Redis.  
2. **Isolation by Design:** Each job runs in a fresh ephemeral container.  
3. **Kernel-Level Sandboxing:** All syscalls intercepted by gVisor’s user-space kernel.  
4. **Asynchronous Execution:** API returns immediately; results delivered via Webhook.

---

# 3. Component Design

## 3.1 Orchestrator (Golang)
Responsibilities:
- API Gateway (`/exec`, `/check`)
- Job validation
- Scheduling (pop from Redis → dispatch to Swarm)
- Webhook delivery

## 3.2 Redis (State Store)
- **Queues:** `queue:pending`, `queue:processing`
- **State:** `job:{uuid}`
- Uses AOF for durability

## 3.3 Compute Grid (Docker Swarm + gVisor)
- Cluster of worker nodes using `runsc` runtime  
- Overlay network with **restricted outbound traffic**  
- No internet access for containers

## 3.4 Runner (Language-Specific Containers)
- Uses specialized images such as `runner-python`, `runner-go`, etc.  
- Includes minimal Golang **Bootstrapper** as PID 1  
- Enforces limits, fetches code from Redis, returns output

---

# 4. Detailed Data Flow

## Phase 1: Ingestion
1. Client → `POST /exec`  
2. Orchestrator generates UUID  
3. Writes `job:{uuid}` to Redis and pushes ID to `queue:pending`  
4. Returns `{ "id": uuid }`

## Phase 2: Scheduling
1. Orchestrator pulls from `queue:pending`  
2. Resolves correct Docker image (`python` → `runner-python:3.11`)  
3. Creates a **Swarm service** with:
   - `JOB_ID`
   - `REDIS_ADDR`
   - `runsc` runtime
4. Moves job to `queue:processing`

## Phase 3: Execution (Inside Container)
1. Bootstrapper starts → sets status to `running`  
2. Fetches code + stdin from Redis  
3. Writes code to `/tmp`  
4. Executes runtime as unprivileged user (`uid 1001`)  
5. Captures stdout/stderr  
6. Writes results back to Redis  
7. Sets status to `completed`  

## Phase 4: Finalization
1. Orchestrator detects completion  
2. Sends webhook to client  
3. Swarm cleans up container  

---

# 5. Security Specifications

## 5.1 Kernel Hardening (gVisor)
- Mitigates kernel-escape vulnerabilities (e.g., Dirty COW)  
- All syscalls intercepted by gVisor Sentry  

## 5.2 Network Isolation
- Outbound allowed ONLY to Redis  
- No inbound or external internet → prevents data exfiltration  

## 5.3 Resource Constraints

| Level | Constraint | Mechanism |
|-------|------------|-----------|
| Docker | CPU / Memory / PIDs | `--cpus`, `--memory`, `--pids-limit` |
| Bootstrapper | CPU/Process/Timeout | `setrlimit`, context timeout |

File system is read-only except `/tmp`.

---

# 6. Data Model (Redis Schema)

## 6.1 Keys
- `queue:pending`
- `queue:processing`
- `job:{uuid}`

## 6.2 Job Hash Structure

| Field | Type | Description |
|-------|------|-------------|
| id | String | UUID v4 |
| code_id | String | Client reference ID |
| lang | String | Runtime language |
| code | String | Source code |
| stdin | JSON[] | Inputs |
| limits | JSON | Memory, CPU, timeout |
| status | String | queued / running / completed |
| stdout | JSON[] | Outputs |
| stderr | String | Error logs |
| metrics | JSON | execution stats |

---

# 7. API Specification

## 7.1 Execute Code  
**POST /exec**

### Request
```json
{
  "codeid": "submission-8821",
  "code": "print(input())",
  "language": "python",
  "stdin": ["Test Case 1", "Test Case 2"],
  "limits": {
    "memory": 128,
    "cpu": 0.5,
    "timeout": 2000
  },
  "webhook_url": "https://client-api.com/callback"
}
````

### Response

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "queued",
  "queue_position": 4
}
```

---

## 7.2 Check Status

**GET /check/{id}**

### Response

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "running"
}
```

---

## 7.3 Webhook Payload

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "codeid": "submission-8821",
  "status": "completed",
  "stdout": ["Test Case 1", "Test Case 2"],
  "stderr": "",
  "metrics": {
    "cpu_usage": 12,
    "memory_usage": 1024,
    "exec_time": 45
  }
}
```

---

# 8. Container Image Strategy

### Build Strategy

1. Compile Bootstrapper
2. COPY binary into each language image
3. Create unprivileged user `codeuser`

### Supported Initial Images

* Python → `python:3.11-slim`
* NodeJS → `node:18-alpine`
* C++ → `gcc:12`
* Go → `golang:1.21-alpine`

---

# Failure Mode & Effects Analysis (FMEA)

## 1. State & Data Consistency Failures

### 1.1 Redis Single Point of Failure

* Impact: entire system halts
* Mitigation: Redis Sentinel or Redis Cluster

### 1.2 Zombie Jobs (“Lost Ack Problem”)

* Causes: orchestrator crash, runner crash
* Mitigation: **Reaper Routine** → reclaim jobs stuck in `queue:processing`

---

## 2. Compute & Orchestration Failures

### 2.1 Swarm Control Plane Saturation

* Trigger: sudden large traffic spike
* Mitigation:

  * Orchestrator rate limiting
  * Warm worker pools (pull-based model)

### 2.2 Orchestrator-Runner Network Partition

* Runner can't reach Redis
* Mitigation: Bootstrapper connection timeout + exit codes

---

## 3. Execution & Runtime Failures

### 3.1 gVisor Overhead

* Adds 100–500 ms latency
* Mitigation: warm pools (trade-off isolation)

### 3.2 Disk/Inode Exhaustion

* Leftover containers/volumes accumulate
* Mitigation: aggressive GC (`docker system prune`)

---

## 4. Security & Malicious User Failures

### 4.1 Resource Limit Evasion

* Many threads near memory limit
* Mitigation: `pids-limit`, CPU monitoring

### 4.2 Side-Channel Attacks

* Spectre/Meltdown class
* Mitigation: host microcode patches + node isolation

---

## 5. External Dependency Failures

### 5.1 Webhook Delivery Failures

* Client API unavailable
* Mitigation:

  * Retry with exponential backoff
  * Dead-letter queue

---
