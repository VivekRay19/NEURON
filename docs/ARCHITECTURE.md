# NEURON Architecture

## Overview

NEURON is a distributed computing platform with a **coordinator-worker** architecture. The coordinator manages job scheduling, task distribution, and result aggregation. Workers pull tasks, execute them, and submit results.

The architecture is organized into six layers representing the evolution from current implementation to the long-term vision.

---

## Current Architecture (Implemented)

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                      Wi-Fi Network (LAN)                        â”‚
â”‚                                                                 â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”     â”‚
â”‚  â”‚  Laptop 1    â”‚    â”‚  Laptop 2    â”‚    â”‚  Laptop 3    â”‚     â”‚
â”‚  â”‚  Coordinator â”‚â—„â”€â”€â”€â”‚  Worker 1    â”‚    â”‚  Worker 2    â”‚     â”‚
â”‚  â”‚  (Port 50051)â”‚    â”‚  (Slots: 2)  â”‚    â”‚  (Slots: 2)  â”‚     â”‚
â”‚  â”‚  (Port 8080) â”‚    â”‚              â”‚    â”‚              â”‚     â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜     â”‚
â”‚         â”‚                                          â–²            â”‚
â”‚         â”‚                                          â”‚            â”‚
â”‚         â–¼                                          â”‚            â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”                                 â”‚            â”‚
â”‚  â”‚  Laptop 4    â”‚                                 â”‚            â”‚
â”‚  â”‚  Worker 3    â”‚â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜            â”‚
â”‚  â”‚  (Slots: 2)  â”‚                                                â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜                                                â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### Components

| Component | Description |
|-----------|-------------|
| **Coordinator** | Central server managing job queue, worker registry, leases, and result aggregation |
| **Worker** | Independent agent that connects to coordinator, pulls tasks, executes them, returns results |
| **gRPC/Protobuf** | High-performance binary RPC for worker-coordinator communication |
| **HTTP/WebSocket** | Dashboard API for job submission, monitoring, and real-time updates |
| **Adapter SDK** | Public `pkg/adapter` contract for application-specific planning and aggregation |
| **Workload Runtime** | Converts adapter plans into coordinator jobs and aggregates results |
| **SQLite** | Persistent storage for jobs, tasks, workers, and execution history |

### Core Modules (Implemented)

| Module | File | Responsibility |
|--------|------|----------------|
| Server | `internal/coordinator/server.go` | gRPC server, HTTP/WS endpoints, lifecycle |
| Scheduler | `internal/coordinator/scheduler.go` | Task selection, fair-share, priority aging, worker eligibility |
| Task Queue | `internal/coordinator/task_queue.go` | Task state machine (QUEUEDâ†’LEASEDâ†’COMPLETED/FAILED) |
| Lease Manager | `internal/coordinator/lease_manager.go` | Lease creation, expiry, renewal, recovery |
| Aggregator | `internal/coordinator/aggregator.go` | Job progress, result aggregation, persistence |
| Worker Registry | `internal/coordinator/registry.go` | Worker registration, heartbeats, capacity tracking |
| Adapter Bridge | `internal/coordinator/planned_job.go` | Planned-job creation, adapter registry/runtime bridge |
| Adapter HTTP API | `internal/dashboard/adapters.go` | Adapter catalog, discovery, workload endpoints |
| Config | `internal/coordinator/config.go` | Configuration struct and defaults |

### Worker Modules (Implemented)

| Module | File | Responsibility |
|--------|------|----------------|
| Agent | `internal/worker/agent.go` | gRPC connection, registration, task request loop |
| Heartbeat | `internal/worker/heartbeat.go` | Periodic heartbeats with active task/lease reporting |
| Task Runner | `internal/worker/task_runner.go` | Task execution with timeout/cancellation |
| Config | `internal/worker/config.go` | Worker configuration |

### Compute Handlers (Implemented)

| Handler | Task Type | Description |
|---------|-----------|-------------|
| Pi | `monte_carlo_pi` | Monte Carlo Pi estimation with checkpointing |
| Mandelbrot | `mandelbrot` | Fractal tile rendering with HSV coloring |
| Batch text analysis (example) | `batch-text-analysis-task` | Word/line/character statistics per file, adapter SDK reference |

---

## Six-Layer Architecture (Evolution)

The following layers represent the architectural evolution from current implementation toward the long-term vision. **Implemented layers are marked; planned layers are clearly identified.**

### Layer 1 â€” Desktop Experience âœ… IMPLEMENTED

**Current:** Web-based dashboard with HTMX + Alpine.js, served from embedded assets in coordinator binary.

**Features:**
- Cluster overview (workers, jobs, slots, health)
- Job submission with workload presets
- Real-time WebSocket updates
- Worker cards with CPU/memory, active tasks
- Job progress, results, cancellation
- Activity feed
- Setup wizards for coordinator and worker

**Future Evolution:**
- Native desktop application (Wails/Tauri)
- System tray integration
- Windows auto-start
- Native notifications

### Layer 2 â€” Application and Process Discovery ðŸŸ¡ PARTIAL / PLANNED

**Current:** Manual workload submission via dashboard/API. Worker reports CPU cores, memory, max concurrent tasks.

**Planned:**
- Windows application enumeration (installed apps, running processes)
- Process grouping by application
- CPU/memory monitoring per process
- GPU telemetry where supported
- Application status (running, idle, busy)
- Supported application registry

### Layer 3 â€” Workload Intelligence ðŸŸ¡ PARTIAL (SDK implemented in M12)

**Current (M12):** Built-in `monte_carlo_pi` and `mandelbrot` workloads plus the public adapter SDK for application-specific workloads.

- **Application Adapter SDK:** `pkg/adapter` defines manifests, plans, tasks, resources, dependencies, aggregation, registry, and runtime
- **Workload Discovery:** Adapters declare discoverable workloads and supported task types
- **Workload Plans:** Adapters produce explicit task definitions with retry policies, resource metadata, and dependency graphs
- **Input Dependencies:** SHA-256 verified, content-addressed asset cache with traversal protection
- **Result Aggregation:** Adapter-defined aggregation after every task reaches a terminal state
- **Example Integration:** `examples/adapters/batch-text-analysis` (discovery, planning, worker handler, aggregation, CLI)

**Still Planned:**
- Automatic Windows/macOS/Linux application enumeration and process discovery
- Task compatibility matching against detailed worker capabilities (ISA, GPU, installed tools)
- Offloading eligibility cost model (compute vs. transfer)
- Expected-benefit estimation before offloading
- DAG-aware scheduling and per-task resource enforcement

### Layer 4 â€” Adaptive Scheduling âœ… IMPLEMENTED (M9)

**Current Implementation:**
- **Fair-Share Scheduling:** Weighted Deficit Round Robin with virtual runtime
- **Priority Aging:** Lower-priority jobs age up over time (cap at 10)
- **Resource-Aware Matching:** Worker suitability scoring (slots, CPU%, memory%, cores)
- **Lease-Specific Reservations:** Atomic per-lease slot reservations with heartbeat reconciliation
- **Persistence:** Fair-share state survives coordinator restart

**Configuration:**
```go
Config{
    SchedulingPolicy:       "fair_share" | "priority_fifo",
    PriorityAgingInterval:  30 * time.Second,
    DefaultShareWeight:     1,
    MaxShareWeight:         10,
    MaxWorkerCPUUtil:       90.0,
    MaxWorkerMemoryUtil:    90.0,
    EnableResourceScoring:  false,
}
```

**Planned Evolution:**
- Host interactive performance protection (reserve capacity for foreground apps)
- Network transfer cost awareness
- GPU-aware scheduling
- Manual/hybrid allocation modes

### Layer 5 â€” Distributed Execution âœ… IMPLEMENTED (M5, M8, M10, M12)

**Current Implementation:**
- **Worker-Pull Task Assignment:** Workers request tasks via `LeaseTask`
- **Lease-Based Fault Tolerance:** Configurable lease duration, expiry, recovery
- **Task State Machine:** QUEUED â†’ LEASED â†’ COMPLETED/FAILED/CANCELLED
- **Checkpointing (M10):** `CheckpointableTaskHandler` interface, `SaveCheckpoint` RPC, Monte Carlo Pi implementation
- **Adapter Workloads (M12):** Plans submitted through the same queue/lease path, adapter aggregation after terminal task states
- **Asset Cache (M12):** SHA-256 content-addressed inputs with size limits and traversal protection
- **Result Validation:** Aggregator verifies task completion, updates job status
- **Artifact Management:** `job_artifacts` table for images/files

**Planned Evolution:**
- External asset store (S3-compatible, local file share) and asset distribution to workers
- DAG-aware task gating
- Per-task resource enforcement and sandboxing (M13)
- Streaming results for long-running tasks
- GPU task execution support

### Layer 5.5 â€” Security & Isolation âœ… IMPLEMENTED (M13)

**Transport Security:**
- **TLS/mTLS**: All remote gRPC/HTTP communication encrypted with TLS 1.2+
- **Mutual TLS**: Worker identity verified via X.509 certificates signed by cluster CA
- **Certificate Enrollment**: One-time pairing codes (128-bit entropy, 10-min TTL) with admin approval
- **Local CA**: 10-year root CA, 1-year worker certificates, revocation support
- **Insecure Dev Mode**: Explicit opt-in, loopback-only, clear warnings

**Worker Identity & Authorization:**
- **Certificate Identity**: Worker ID in SAN, cluster ID in OU, bound to lease/task submission
- **Secure Enrollment**: Pairing code â†’ admin approval â†’ certificate issuance
- **Credential Rotation**: New certificates on demand, immediate revocation
- **Identity Consistency**: TLS cert â†” worker registration â†” leases â†” task submission

**Dashboard Security:**
- **Authentication**: bcrypt (cost 12), secure cookies (HttpOnly, Secure, SameSite=Lax), 24hr TTL
- **RBAC**: Admin (full), Operator (workloads), Viewer (read-only)
- **Session Management**: Server-side store, CSRF double-submit, rate limiting (5 failures = 15min lockout)
- **WebSocket Auth**: Authenticated sessions required for real-time updates

**Adapter Trust & Permissions:**
- **Trust Levels**: Untrusted â†’ Trusted â†’ System (built-in)
- **11 Granular Permissions**: submit_workloads, read_input_assets, remote_execution, etc.
- **Enforcement**: At submission and task execution time
- **Default Grants**: 6 core permissions for new trusted adapters

**Execution Isolation:**
- **External Process Policy**: Allowlisted executables/dirs, no shell, validated paths
- **Windows Job Objects**: Process tree kill-on-close, memory/CPU/process limits
- **Unix cgroups v2**: Planned architecture for memory/CPU/pids/io limits
- **Per-Task Limits**: Memory, CPU time, processes, disk, timeout, output size

**Asset & Filesystem Security:**
- **Content-Addressed Cache**: SHA-256 keys, integrity verification on access
- **Path Protection**: safeJoin canonicalization, traversal rejection, reserved names
- **Dependency Staging**: All assets verified before task eligibility
- **Size Limits**: Per-asset (512MB), immutable cache entries

**Audit Logging:**
- **20+ Event Types**: Login, enrollment, cert rotation, revocation, adapter trust, workload submit, process ops, TLS failures, access denials, resource limits
- **Format**: JSON Lines, append-only, admin-only access, sensitive data excluded

### Layer 6 â€” Feedback and Optimization ðŸŸ¡ PLANNED

**Current:** Basic metrics (CPU%, memory%, task duration) reported in heartbeats.

**Planned:**
- **Measured Task Performance:** Actual vs. estimated duration per worker
- **Network Overhead Tracking:** Transfer time vs. compute time
- **Worker Contribution Scoring:** Reliability, speed, accuracy history
- **Host Responsiveness Monitoring:** Impact on foreground applications
- **Adaptive Redistribution:** Rebalance based on measured results
- **Predictive Scheduling:** Learn task duration distributions per worker

---

## Communication Protocols

### gRPC (Primary) â€” Protocol Buffers (`api/neuron/v1`)

- `RegisterWorker` / `UnregisterWorker`
- `LeaseTask` / `SubmitResult` / `ReportTaskFailure`
- `Heartbeat` (includes active task/lease IDs, resource utilization, receives `LeaseRenewal` acknowledgements)
- `SaveCheckpoint` (M10)

### HTTP + WebSocket (Dashboard)

- REST endpoints: `/api/jobs`, `/api/workers`, `/api/cluster`, `/api/activity`
- Adapter/workload endpoints: `/api/adapters`, `/api/adapters/{id}/discover`, `/api/adapters/workloads`, `/api/workloads`, `/api/workloads/{id}`, `/api/workloads/{id}/result`, `/api/workloads/{id}/cancel`
- WebSocket: `/ws` for real-time state updates
- Template rendering via `html/template`

---

## Storage

### Database: SQLite (`modernc.org/sqlite` â€” pure Go, no CGO)

- Single connection with WAL mode
- Schema migrations on startup
- Tables: `jobs`, `tasks`, `leases`, `workers`, `task_attempts`, `job_artifacts`, `schema_migrations`

### Key Tables

| Table | Purpose |
|-------|---------|
| `jobs` | Job metadata, scheduling state (priority, share_weight, virtual_runtime, effective_priority), result aggregation |
| `tasks` | Task state, lease info, checkpoint data (M10), payload/result |
| `leases` | Lease ownership, expiration, renewal |
| `workers` | Registration, status, last heartbeat |
| `task_attempts` | Execution history per attempt |
| `job_artifacts` | Binary artifacts (rendered images, etc.) |

---

## Concurrency Model

### Lock Ordering (Critical)

```
1. TaskQueue.mu (RWMutex)
2. Aggregator.mu (RWMutex)
3. Job.mu (Mutex)
4. WorkerRegistry.mu (RWMutex)
5. Worker.mu (RWMutex)
6. LeaseManager.mu (Mutex)
```

**Never** acquire locks out of order. Database operations **must** happen outside queue/aggregator locks to avoid SQLite single-connection deadlocks.

### Atomic Operations

- Worker slot reservations: `atomic.Int32` (no mutex)
- Task state transitions: Under `TaskQueue.mu`
- Lease operations: Under `LeaseManager.mu`

---

## Deployment

### Single Binary

```
neuron-coordinator  (server + dashboard assets embedded)
neuron-worker       (agent + compute handlers)
```

### Configuration

Environment variables or config file:
```bash
neuron_AUTH_TOKEN="secure-token"
neuron_COORDINATOR_ADDR=":50051"
neuron_HTTP_ADDR=":8080"
neuron_DB_PATH="./data/neuron.db"
```

### Network

- gRPC: TCP 50051 (configurable)
- HTTP/WS: TCP 8080 (configurable)
- mDNS: UDP 5353 (coordinator discovery)

---

## Security

- Bearer token authentication (shared secret)
- Constant-time token comparison
- No TLS in current version (planned M13)
- Workers authenticate on registration and each RPC

---

## Scalability Considerations

### Current Limits

| Resource | Limit | Reason |
|----------|-------|--------|
| Max tasks/job | 50,000 | Memory, scheduling latency |
| Max samples/job | 1 trillion | 64-bit integer |
| Workers | ~1000 | Single SQLite connection |
| Lease duration | 20s default | Balance recovery vs overhead |

### Bottlenecks

1. **SQLite single writer**: All writes serialized
2. **In-memory job/task maps**: O(N) scans for scheduling
3. **Single coordinator**: No HA/failover

---

## Known Limitations

1. **Race detector unavailable on Windows** â€” Requires 64-bit GCC toolchain (`cc1.exe: sorry, unimplemented: 64-bit mode not compiled in`). Cannot run `go test -race`.
2. **Single coordinator** â€” No HA/failover or leader election.
3. **Mandelbrot checkpointing** â€” Not implemented (tile-based complexity).
4. **Physical LAN validation** â€” Requires 4 laptops; documented but not yet executed.
5. **No application discovery** â€” Layer 2 not yet implemented.
