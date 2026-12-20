# NEURON M19 â€” Hybrid Multi-Language Runtime Architecture Assessment and Plan

**Status:** Planning (Pre-Implementation)  
**Date:** December 2026  
**Baseline:** M18 Complete (Commit `6a5d680`)

---

## Table of Contents

1. [Current Architecture Assessment](#1-current-architecture-assessment)
2. [Go Coupling Analysis](#2-go-coupling-analysis)
3. [Hybrid Architecture Proposal](#3-hybrid-architecture-proposal)
4. [M19 Implementation Plan](#4-m19-implementation-plan)
5. [Future Rust Integration Plan](#5-future-rust-integration-plan)
6. [Roadmap Updates](#6-roadmap-updates)
7. [Risk Assessment](#7-risk-assessment)

---

## 1. Current Architecture Assessment

### 1.1 High-Level Components

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                      NEURON CONTROL PLANE (Go)                   â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â” â”‚
â”‚  â”‚ Coordinator â”‚  â”‚ Scheduler    â”‚  â”‚ Workload Runtime       â”‚ â”‚
â”‚  â”‚  - Jobs     â”‚  â”‚  - Fair-shareâ”‚  â”‚  - Adapter Registry    â”‚ â”‚
â”‚  â”‚  - Workers  â”‚  â”‚  - Priority  â”‚  â”‚  - Plan/Validate/Agg   â”‚ â”‚
â”‚  â”‚  - Leases   â”‚  â”‚  - Resource  â”‚  â”‚  - State Monitoring    â”‚ â”‚
â”‚  â”‚  - Tasks    â”‚  â”‚  - Network   â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜ â”‚
â”‚  â”‚  - Aggreg.  â”‚  â”‚  - Rebalance â”‚              â”‚              â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”˜  â””â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”˜              â”‚              â”‚
â”‚         â”‚                â”‚                      â–¼              â”‚
â”‚         â”‚         â”Œâ”€â”€â”€â”€â”€â”€â–¼â”€â”€â”€â”€â”€â”€â”€â”    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”    â”‚
â”‚         â”‚         â”‚ Worker       â”‚    â”‚ Asset Cache     â”‚    â”‚
â”‚         â”‚         â”‚ Registry     â”‚    â”‚ (Content-addr)  â”‚    â”‚
â”‚         â”‚         â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜    â”‚
â”‚         â–¼                                                        â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”                                           â”‚
â”‚  â”‚ SQLite + gRPC    â”‚                                           â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜                                           â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                              â”‚
                    gRPC / Protocol Buffers
                              â”‚
        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
        â–¼                     â–¼                     â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”    â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ Go Worker     â”‚    â”‚ Go Worker     â”‚    â”‚ Go Worker     â”‚
â”‚ (Agent)       â”‚    â”‚ (Agent)       â”‚    â”‚ (Agent)       â”‚
â”‚  - TaskRunner â”‚    â”‚  - TaskRunner â”‚    â”‚  - TaskRunner â”‚
â”‚  - compute    â”‚    â”‚  - compute    â”‚    â”‚  - compute    â”‚
â”‚    Registry   â”‚    â”‚    Registry   â”‚    â”‚    Registry   â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜    â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### 1.2 Execution Lifecycle (Current)

1. **Workload Submission:** `WorkloadRuntime.SubmitWorkload()` â†’ Adapter `Plan()` â†’ `WorkloadPlan`
2. **Plan Validation:** Adapter `Validate()` â†’ Bridge `CreatePlannedJob()` â†’ Coordinator creates Job + Tasks
3. **Task Enqueue:** Tasks inserted into `TaskQueue` with `TaskType`, `Payload`, `ResourceNeeds`
4. **Worker Lease:** Workers call `LeaseTask()` with `SupportedTaskTypes`
5. **Task Execution:** Worker looks up handler in `compute.Registry` â†’ `TaskHandler.Execute()`
6. **Result Submission:** Worker calls `SubmitResult()` â†’ Coordinator persists result
7. **Aggregation:** `WorkloadRuntime.PollOnce()` detects completion â†’ Adapter `AggregateResults()`

### 1.3 Adapter Ecosystem

| Component | Purpose | Key Types |
|-----------|---------|-----------|
| `ApplicationAdapter` | Core interface | `Manifest()`, `Discover()`, `Plan()`, `Validate()`, `AggregateResults()` |
| `AdapterManifest` | Metadata & capabilities | `ID`, `SupportedWorkloadTypes`, `RequiredCapabilities`, `ResourceRequirements` |
| `WorkloadPlan` | Execution plan | `Tasks[]`, `CompatibilityRequirements`, `ExecutionConstraints` |
| `TaskDefinition` | Schedulable unit | `TaskType`, `Payload`, `ResourceNeeds`, `Checkpointable` |
| `WorkloadRuntime` | Orchestrates adapters | `SubmitWorkload()`, `PollOnce()`, `GetResult()` |
| `WorkloadBridge` | Connects to scheduler | `CreatePlannedJob()`, `GetJobProgress()`, `GetTaskResults()` |

### 1.4 Current Task Execution Model

- **Go-only:** Workers register handlers in `compute.Registry` keyed by `TaskType` (string constant)
- **Payload:** Opaque `[]byte` (typically JSON or protobuf)
- **Task Types:** Hardcoded constants (`monte_carlo_pi`, `mandelbrot`, `matrix_multiply`)
- **Checkpointing:** Optional `CheckpointableTaskHandler.ExecuteWithCheckpoint()`
- **No language abstraction:** Workers are Go processes linking against Go compute package

---

## 2. Go Coupling Analysis

### 2.1 Direct Go Dependencies in Execution Path

| Layer | Coupling Point | Impact |
|-------|---------------|--------|
| **Worker Agent** | `internal/worker/agent.go` imports `internal/compute` | Workers must be Go binaries |
| **TaskRunner** | Calls `compute.TaskHandler.Execute()` directly | No pluggable execution runtime |
| **Compute Registry** | `compute.Registry` maps `TaskType` â†’ Go handler | Task types bound to Go implementations |
| **WorkloadRuntime** | Holds `ApplicationAdapter` (Go interface) | Adapters must be Go structs |
| **Scheduler Bridge** | `schedulerWorkloadBridge` embeds `*Server` | Tied to Go coordinator internals |
| **Protocol** | gRPC messages use Go-generated protobuf | Language-agnostic on wire, but payloads are Go-centric |

### 2.2 What Must Change for Multi-Language

| Requirement | Current State | Needed Change |
|-------------|---------------|---------------|
| **Worker registration** | Sends `supported_task_types` (Go task types) | Workers advertise **runtime capabilities** + **task type support** |
| **Task leasing** | Coordinator matches `TaskType` to worker's `SupportedTaskTypes` | Match **workload compatibility** to **worker runtime capabilities** |
| **Task execution** | Go `TaskHandler.Execute()` | **Language-agnostic execution contract** (gRPC or subprocess) |
| **Adapter planning** | Adapters produce Go `TaskDefinition` with `TaskType` strings | Adapters produce **portable task specifications** |
| **Result aggregation** | Go `AggregateResults()` | Language-agnostic aggregation or adapter-native |

### 2.3 What Can Stay (M18 Preserved)

- Coordinator core: jobs, leases, scheduling, network monitoring, rebalancing
- SQLite persistence, Wails frontend, Distribution Control Centre
- gRPC protocol (versioned, language-neutral on wire)
- Host protection, network-aware scheduling, checkpointing logic
- Security (mTLS, auth, audit logging)

---

## 3. Hybrid Architecture Proposal

### 3.1 Design Principles

1. **Language is a runtime property, not a coordinator concern** â€” Coordinator schedules based on capabilities, not implementation language
2. **Versioned execution contracts** â€” Workers implement gRPC service; new runtimes add service implementations
3. **Adapter-driven planning** â€” Adapters declare task requirements; scheduler matches to capable workers
4. **No FFI unless proven necessary** â€” Separate processes communicate via gRPC
5. **Backward compatibility** â€” Existing Go workers and adapters continue working unchanged

### 3.2 Component Responsibilities

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                      COORDINATOR (Go)                               â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”   â”‚
â”‚  â”‚ Scheduler                                                     â”‚   â”‚
â”‚  â”‚  - ScoreWorkerSuitability()  â†’  uses WorkerRuntimeCapability â”‚   â”‚
â”‚  â”‚  - CanScheduleWithNetwork()    â†’  matches requirements       â”‚   â”‚
â”‚  â”‚  - Rebalancer                  â†’  runtime-agnostic           â”‚   â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜   â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”   â”‚
â”‚  â”‚ Workload Runtime                                            â”‚   â”‚
â”‚  â”‚  - SubmitWorkload()    â†’  Adapter.Plan()  â†’ WorkloadPlan    â”‚   â”‚
â”‚  â”‚  - Tasks carry: TaskSpec (portable) + RuntimeRequirements   â”‚   â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜   â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”   â”‚
â”‚  â”‚ Worker Registry (Extended)                                  â”‚   â”‚
â”‚  â”‚  - Worker.RuntimeCapabilities: RuntimeCapability[]          â”‚   â”‚
â”‚  â”‚  - Worker.SupportedTaskTypes: string[] (legacy + new)       â”‚   â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜   â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                              â”‚
                    gRPC / Protocol Buffers (v2)
                              â”‚
        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
        â–¼                     â–¼                     â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â” â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â” â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ Go Worker         â”‚ â”‚ Rust Worker       â”‚ â”‚ Python Worker     â”‚
â”‚ (Legacy + New)    â”‚ â”‚ (New)             â”‚ â”‚ (Future)          â”‚
â”‚                   â”‚ â”‚                   â”‚ â”‚                   â”‚
â”‚ Implements:       â”‚ â”‚ Implements:       â”‚ â”‚ Implements:       â”‚
â”‚  - neuronCluster   â”‚ â”‚  - neuronCluster   â”‚ â”‚  - neuronCluster   â”‚
â”‚  - TaskExecutor   â”‚ â”‚  - TaskExecutor   â”‚ â”‚  - TaskExecutor   â”‚
â”‚  - (optional)     â”‚ â”‚  - Checkpointing  â”‚ â”‚  - Checkpointing  â”‚
â”‚    Checkpointing  â”‚ â”‚                   â”‚ â”‚                   â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜ â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜ â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### 3.3 New Protocol Contracts (v2)

#### Worker Capability Advertisement (Extended RegisterWorker)

```protobuf
message RuntimeCapability {
  string runtime_id = 1;           // e.g., "go", "rust", "python"
  string runtime_version = 2;      // e.g., "1.21", "1.75", "3.11"
  repeated string supported_task_types = 3;  // Task types this runtime can execute
  repeated AdapterCapability adapter_capabilities = 4;  // Adapter capabilities
  ResourceInfo resources = 5;      // CPU, memory, GPU, disk
  repeated string os = 6;          // "windows", "linux", "darwin"
  repeated string arch = 7;        // "amd64", "arm64"
  CheckpointFeatures checkpoint = 8;
}

message CheckpointFeatures {
  bool supports_checkpoint = 1;
  int64 max_checkpoint_bytes = 2;
  repeated string checkpoint_formats = 3;  // e.g., "json", "bincode", "msgpack"
}

message ResourceInfo {
  int32 cpu_cores = 1;
  int64 memory_bytes = 2;
  int64 disk_bytes = 3;
  repeated GPUInfo gpus = 4;
  int32 max_concurrent_tasks = 5;
}
```

#### Task Execution Contract (New TaskExecutor Service)

```protobuf
service TaskExecutor {
  // Execute a single task. Worker must have registered with compatible runtime.
  rpc ExecuteTask(ExecuteTaskRequest) returns (ExecuteTaskResponse);
  
  // Stream results for long-running tasks (optional)
  rpc ExecuteTaskStream(ExecuteTaskRequest) returns (stream ExecuteTaskProgress);
  
  // Cancel a running task
  rpc CancelTask(CancelTaskRequest) returns (CancelTaskResponse);
}

message ExecuteTaskRequest {
  string task_id = 1;
  string job_id = 2;
  string task_type = 3;              // e.g., "matrix_multiply"
  bytes payload = 4;                  // Opaque payload (protobuf/JSON)
  string lease_id = 5;
  int64 lease_expires_at = 6;
  bytes checkpoint_data = 7;          // For resume
  int64 checkpoint_sequence = 8;
  TaskExecutionConstraints constraints = 9;
}

message ExecuteTaskResponse {
  bool accepted = 1;
  string rejection_reason = 2;
  bytes result = 3;
  int64 execution_time_ms = 4;
  bytes checkpoint_data = 5;          // Final checkpoint
  int64 checkpoint_sequence = 6;
  string error = 7;
}
```

#### Backward-Compatible LeaseTask (Extended)

```protobuf
message LeaseTaskRequest {
  string worker_id = 1;
  int32 available_slots = 2;
  repeated string supported_task_types = 3;  // Legacy
  // NEW: Full runtime capability advertisement
  repeated RuntimeCapability capabilities = 4;
}

message LeaseTaskResponse {
  bool has_task = 1;
  string task_id = 2;
  string job_id = 3;
  string task_type = 4;
  bytes payload = 5;
  string lease_id = 6;
  int32 attempt = 7;
  int64 lease_expires_at = 8;
  int32 retry_delay_ms = 9;
  bytes checkpoint_data = 10;
  int64 checkpoint_sequence = 11;
  // NEW: Execution hints
  string preferred_runtime = 12;      // e.g., "rust", "go"
  TaskExecutionMode execution_mode = 13;
}

enum TaskExecutionMode {
  EXECUTION_MODE_LEGACY = 0;          // Go TaskHandler via compute.Registry
  EXECUTION_MODE_TASK_EXECUTOR = 1;   // New TaskExecutor gRPC service
}
```

### 3.4 Adapter Contract Evolution

**Current:** Adapters produce `TaskDefinition` with `TaskType` string (Go compute type)

**Proposed:** Adapters produce portable `TaskSpec`:

```go
type TaskSpec struct {
    TaskID             string
    TaskType           string           // Logical type, e.g., "matrix_multiply"
    Payload            []byte           // Opaque, defined by adapter
    ResourceNeeds      ResourceRequirements
    RuntimeRequirements RuntimeRequirements  // NEW: declares what runtime can execute
    Dependencies       []string
    RetryPolicy        RetryPolicy
    Checkpointable     bool
    MaxRetries         int
    Timeout            time.Duration
    Metadata           Metadata
}

type RuntimeRequirements struct {
    PreferredRuntimes   []string   // ["rust", "go"] - ordered preference
    RequiredCapabilities []string  // e.g., ["avx2", "cuda_11"]
    MinRuntimeVersion   map[string]string  // runtime -> min version
    ExcludedRuntimes    []string   // Runtimes that cannot execute this
}
```

**Scheduler Matching Logic:**
1. Filter workers by `CompatibilityRequirements` (task types, OS, arch, capabilities)
2. Filter by `RuntimeRequirements` (preferred/excluded runtimes, min versions)
3. Score by network cost, resource fit, host protection
4. Assign to highest-scoring compatible worker

### 3.5 Migration Strategy

| Phase | Coordinator | Go Workers | New Workers | Adapters |
|-------|-------------|------------|-------------|----------|
| **M19a** | Accept `RuntimeCapability` in registration; extend `LeaseTaskResponse` with `execution_mode` | Continue using `TaskHandler` (legacy mode) | N/A | Produce `RuntimeRequirements` in `TaskSpec` |
| **M19b** | Implement `TaskExecutor` service routing; prefer `EXECUTION_MODE_TASK_EXECUTOR` | Optionally implement `TaskExecutor` for new tasks | Implement `TaskExecutor` gRPC service | Use `TaskSpec.RuntimeRequirements` |
| **M20** | Full Rust worker integration | Legacy mode deprecated | Rust worker production-ready | Benchmarks drive runtime selection |
| **M22** | Intelligent runtime scoring (historical performance) | Full migration to `TaskExecutor` | Python/C++ runtimes supported | Automatic runtime selection |

---

## 4. M19 Implementation Plan

### M19 Scope: Native Application Integrations + Hybrid Runtime Foundation

**Objective:** Deliver Blender, FFmpeg, Python adapters while establishing the multi-language runtime foundation.

### Task Breakdown

#### Task 19.1: Extend Worker Registration & Capability Advertisement

**Files:**
- `api/neuron/v1/cluster.proto` â€” Add `RuntimeCapability`, `ResourceInfo`, `CheckpointFeatures`
- `internal/coordinator/registry.go` â€” Extend `Worker` struct with `RuntimeCapabilities`
- `internal/coordinator/server.go` â€” Update `RegisterWorker` handler
- `internal/worker/agent.go` â€” Send capabilities on registration
- `internal/worker/config.go` â€” Add `RuntimeCapabilities` to `Config`

**Dependencies:** None (foundational)

**Implementation:**
1. Add protobuf messages for `RuntimeCapability` and related types
2. Extend `Worker` struct: `RuntimeCapabilities []RuntimeCapability`
3. Update `RegisterWorker` to parse and store capabilities
4. Go worker: populate default capabilities from `compute.Registry.SupportedTypes()`
5. Add `Worker.GetRuntimeCapabilities()` for scheduler queries

**Tests:**
- Unit: Worker registration with capabilities round-trip
- Integration: Coordinator accepts and stores capabilities
- Protobuf: Generated code compiles for Go

**Deliverables:** Workers advertise runtime capabilities; coordinator stores them

---

#### Task 19.2: Portable Task Specification & Adapter Contract Update

**Files:**
- `pkg/adapter/workload.go` â€” Add `RuntimeRequirements` to `TaskDefinition`/`WorkloadPlan`
- `pkg/adapter/interface.go` â€” Update `Plan()` return type documentation
- `internal/coordinator/planned_job.go` â€” Bridge reads `RuntimeRequirements`
- `examples/adapters/batch-text-analysis/adapter.go` â€” Update example

**Dependencies:** Task 19.1

**Implementation:**
1. Add `RuntimeRequirements` struct to `workload.go`
2. Update `TaskDefinition` and `WorkloadPlan` with `RuntimeRequirements`
3. Update `WorkloadPlan.Validate()` to validate runtime requirements
4. Bridge extracts `RuntimeRequirements` into job config for scheduler
5. Update batch-text-analysis adapter as reference implementation

**Tests:**
- Unit: `TaskDefinition.Validate()` with runtime requirements
- Unit: Adapter produces valid `RuntimeRequirements`
- Integration: Plan with runtime requirements submits successfully

**Deliverables:** Adapters can declare runtime preferences; tasks carry portable specs

---

#### Task 19.3: Scheduler Runtime-Aware Matching

**Files:**
- `internal/coordinator/scheduler.go` â€” Extend `scoreWorkerSuitability`, `CanScheduleWithNetwork`
- `internal/coordinator/worker_capability.go` â€” Add runtime filtering
- `internal/interfaces/interfaces.go` â€” Add `RuntimeMatcher` interface if needed

**Dependencies:** Task 19.1, 19.2

**Implementation:**
1. Add `RuntimeRequirements` to `WorkerSuitability` scoring context
2. Implement `matchRuntimeRequirements(worker, requirements) bool`
3. Score bonus for preferred runtime match; penalty for excluded runtime
4. `CanScheduleWithNetwork` filters by runtime compatibility first
5. Preserve Go-only behavior when no runtime requirements specified

**Tests:**
- Unit: Runtime matching logic (preferred, excluded, version)
- Unit: Scheduler scores workers with runtime preferences
- Integration: Task with `PreferredRuntimes: ["rust"]` routes to Rust worker
- Integration: Go worker still receives tasks when no preference specified

**Deliverables:** Scheduler routes tasks based on runtime capabilities

---

#### Task 19.4: TaskExecutor gRPC Service (New Execution Contract)

**Files:**
- `api/neuron/v1/executor.proto` â€” New `TaskExecutor` service
- `internal/coordinator/server.go` â€” Register `TaskExecutor` service
- `internal/worker/agent.go` â€” Optionally implement `TaskExecutor` client
- `internal/worker/task_executor.go` â€” New: Go `TaskExecutor` server implementation

**Dependencies:** Task 19.1

**Implementation:**
1. Define `TaskExecutor` service in `executor.proto`
2. Generate Go stubs
3. Implement Go `TaskExecutor` server wrapping `compute.Registry` (legacy bridge)
4. Coordinator routes: if worker supports `TaskExecutor` service â†’ use it; else legacy `LeaseTask`
5. Add `ExecutionMode` to `LeaseTaskResponse`

**Tests:**
- Unit: TaskExecutor server executes known task types
- Integration: Go worker via TaskExecutor produces same results as legacy
- Integration: Coordinator falls back to legacy when executor unavailable

**Deliverables:** Language-agnostic task execution contract; Go backward compatibility

---

#### Task 19.5: Blender Adapter (Native Integration)

**Files:**
- `examples/adapters/blender/` â€” New adapter package
- `examples/adapters/blender/adapter.go` â€” Implements `ApplicationAdapter`
- `examples/adapters/blender/manifest.go` â€” Blender manifest
- `examples/adapters/blender/blender.go` â€” Blender-specific logic (Python API)

**Dependencies:** Task 19.2 (adapter contract), Task 19.3 (scheduler routing)

**Implementation:**
1. Manifest: `supported_workload_types: ["3d_rendering", "blender_tile", "blender_frame"]`
2. Discovery: Detect Blender install, parse version, enumerate scenes
3. Plan: Generate tile/frame tasks with `RuntimeRequirements: PreferredRuntimes: ["rust", "go"]`
4. Aggregate: Combine rendered tiles/frames into output
5. Payload: Blender-specific (scene path, frame range, render settings)

**Tests:**
- Unit: Blender manifest validation
- Unit: Plan generates valid tile/frame tasks
- Integration: End-to-end Blender render (requires Blender install)
- Documentation: Adapter development guide

**Deliverables:** Working Blender adapter demonstrating multi-runtime planning

---

#### Task 19.6: FFmpeg Adapter (Native Integration)

**Files:**
- `examples/adapters/ffmpeg/` â€” New adapter package
- Similar structure to Blender adapter

**Dependencies:** Task 19.2, 19.3

**Implementation:**
1. Workload types: `video_transcoding`, `ffmpeg_frame`, `ffmpeg_filter`
2. Plan: Argument-parallel or filter-graph splitting
3. Runtime requirements: CPU-intensive, prefers Rust for SIMD
4. Aggregate: FFmpeg concat/encode of frame sequences

**Tests:** Similar to Blender adapter

---

#### Task 19.7: Python AI Inference Adapter (Native Integration)

**Files:**
- `examples/adapters/python-ai/` â€” New adapter package

**Dependencies:** Task 19.2, 19.3

**Implementation:**
1. Workload types: `ai_inference`, `batch_inference`
2. Plan: Data-parallel batches across workers
3. Runtime requirements: Python runtime, GPU preferred, specific packages
4. Model asset management via `InputDependency` + `AssetCache`

**Tests:** Similar structure

---

#### Task 19.8: Adapter Registry & Discovery UI Updates

**Files:**
- `desktop/frontend/src/pages/WorkloadIntelligence.tsx` â€” Show runtime requirements
- `desktop/frontend/src/pages/Adapters.tsx` â€” Show adapter runtime capabilities
- `internal/desktop/app.go` â€” Wails methods for adapter runtime info

**Dependencies:** Task 19.2

**Implementation:**
- Display `RuntimeRequirements` in workload intelligence page
- Show worker runtime capabilities in cluster view
- Filter compatible workers by runtime in UI

**Tests:** Frontend TypeScript compilation, manual UI verification

---

#### Task 19.9: Integration Tests & Benchmarks

**Files:**
- `tests/integration/multi_runtime_test.go` â€” New integration test
- `tests/benchmarks/` â€” Go vs Rust benchmark harness

**Dependencies:** All prior tasks

**Implementation:**
1. Integration test: Submit workload with runtime preference â†’ verify routing
2. Integration test: Mixed Go + Rust worker cluster (simulated)
3. Benchmark: Equivalent Go/Rust implementations of matrix multiply, Monte Carlo
4. Document benchmark methodology and results

**Tests:** All integration tests pass; benchmarks produce comparable results

---

### M19 Dependency Graph

```
19.1 (Worker Capabilities)
    â”‚
    â”œâ”€â”€ 19.2 (Task Spec + Adapter Contract)
    â”‚       â”‚
    â”‚       â”œâ”€â”€ 19.3 (Scheduler Runtime Matching)
    â”‚       â”‚       â”‚
    â”‚       â”‚       â”œâ”€â”€ 19.4 (TaskExecutor gRPC)
    â”‚       â”‚       â”‚       â”‚
    â”‚       â”‚       â”‚       â”œâ”€â”€ 19.5 (Blender Adapter)
    â”‚       â”‚       â”‚       â”œâ”€â”€ 19.6 (FFmpeg Adapter)
    â”‚       â”‚       â”‚       â”œâ”€â”€ 19.7 (Python AI Adapter)
    â”‚       â”‚       â”‚       â”‚
    â”‚       â”‚       â”‚       â””â”€â”€ 19.8 (UI Updates)
    â”‚       â”‚       â”‚               â”‚
    â”‚       â”‚       â”‚               â””â”€â”€ 19.9 (Integration Tests)
    â”‚       â”‚       â”‚
    â”‚       â”‚       â””â”€â”€ (19.5, 19.6, 19.7 depend on 19.3 + 19.4)
    â”‚       â”‚
    â”‚       â””â”€â”€ (19.5, 19.6, 19.7 depend on 19.2)
    â”‚
    â””â”€â”€ (19.4 depends on 19.1)
```

---

## 5. Future Rust Integration Plan

### 5.1 Rust Worker Architecture

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                    RUST WORKER (Separate Binary)            â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”‚
â”‚  â”‚ neuronCluster Client (gRPC)                            â”‚  â”‚
â”‚  â”‚  - RegisterWorker (sends RustRuntimeCapability)       â”‚  â”‚
â”‚  â”‚  - Heartbeat                                          â”‚  â”‚
â”‚  â”‚  - LeaseTask / TaskExecutor                           â”‚  â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜  â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”‚
â”‚  â”‚ TaskExecutor Server (gRPC)                            â”‚  â”‚
â”‚  â”‚  - ExecuteTask: routes to registered TaskHandler      â”‚  â”‚
â”‚  â”‚  - ExecuteTaskStream: optional streaming              â”‚  â”‚
â”‚  â”‚  - CancelTask                                         â”‚  â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜  â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”‚
â”‚  â”‚ Compute Registry (Rust)                               â”‚  â”‚
â”‚  â”‚  - TaskHandler trait (async)                          â”‚  â”‚
â”‚  â”‚  - CheckpointableTaskHandler trait                    â”‚  â”‚
â”‚  â”‚  - Built-in: matrix_multiply, monte_carlo, simd_ops   â”‚  â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜  â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### 5.2 Key Rust Crates

| Crate | Purpose |
|-------|---------|
| `neuron-protocol` | Generated gRPC from `cluster.proto`, `executor.proto` |
| `neuron-worker` | Worker agent library (registration, heartbeat, task loop) |
| `neuron-compute` | Compute registry, task handlers, checkpointing |
| `neuron-adapter` | (Optional) Adapter SDK port for Rust-native adapters |

### 5.3 Rust Task Handler Trait

```rust
// neuron-compute/src/lib.rs
use async_trait::async_trait;
use neuron_protocol::{ExecuteTaskRequest, ExecuteTaskResponse};

#[async_trait]
pub trait TaskHandler: Send + Sync {
    fn task_type(&self) -> &str;
    
    async fn execute(&self, ctx: Context, payload: &[u8]) -> Result<Vec<u8>, Error>;
}

#[async_trait]
pub trait CheckpointableTaskHandler: TaskHandler {
    async fn execute_with_checkpoint(
        &self,
        ctx: Context,
        payload: &[u8],
        checkpoint: Option<&[u8]>,
        reporter: CheckpointReporter,
    ) -> Result<Vec<u8>, Error>;
}

pub type CheckpointReporter = Box<dyn Fn(&[u8]) -> Result<(), Error> + Send + Sync>;
```

### 5.4 Registration & Discovery Flow

1. **Rust worker starts** â†’ loads `neuron-worker` config (coordinator addr, auth token)
2. **RegisterWorker** â†’ sends `RuntimeCapability { runtime_id: "rust", runtime_version: "1.75", supported_task_types: ["matrix_multiply", "monte_carlo"], ... }`
3. **Coordinator stores** â†’ `Worker.RuntimeCapabilities` includes Rust entry
4. **Scheduler** â†’ when task has `PreferredRuntimes: ["rust"]`, scores Rust workers higher
5. **LeaseTask** â†’ coordinator assigns to Rust worker; response includes `execution_mode: TASK_EXECUTOR`
6. **Rust worker** â†’ calls `TaskExecutor.ExecuteTask` â†’ runs handler â†’ returns result

### 5.5 M19 Architectural Decisions Required

| Decision | Options | Recommendation |
|----------|---------|----------------|
| **TaskExecutor transport** | gRPC vs subprocess stdin/stdout | gRPC (consistent with cluster protocol) |
| **Payload serialization** | Protobuf-only vs JSON+Protobuf | Protobuf for new types; JSON backward-compat |
| **Checkpoint format** | Language-specific vs portable | Portable (JSON/MessagePack) with language tag |
| **Runtime version negotiation** | Coordinator-driven vs worker-driven | Worker advertises; coordinator matches requirements |
| **Go worker migration** | Big bang vs gradual | Gradual: legacy `TaskHandler` supported until M22 |

---

## 6. Roadmap Updates

### 6.1 Current Roadmap Inconsistencies

| Document | Issue | Fix |
|----------|-------|-----|
| `ROADMAP.md` | M19 listed as "Native Application Integrations" but M20/M21 also cover integrations | Restructure: M19 = Integrations + Runtime Foundation; M20 = Rust Worker; M21 = Rust Adapters + Benchmarks |
| `MILESTONE_PROGRESS.md` | Next Actions lists M19-M22 as separate but overlapping | Consolidate into clear dependency chain |
| `ROADMAP.md` | Verification Status table stops at M11 | Extend through M18 and add M19+ |

### 6.2 Recommended Milestone Sequence

| Milestone | Objective | Key Deliverables |
|-----------|-----------|------------------|
| **M19** | **Native Application Integrations & Hybrid Runtime Foundation** | Blender, FFmpeg, Python adapters; Worker capability advertisement; Portable TaskSpec; Scheduler runtime matching; TaskExecutor gRPC service |
| **M20** | **Rust Execution Worker & Runtime Integration** | `neuron-worker` crate; Rust `TaskExecutor` server; Rust compute registry; Checkpointing; Mixed Go+Rust cluster test |
| **M21** | **Rust Compute Adapters & Go/Rust Benchmarking** | Rust matrix, Monte Carlo, SIMD handlers; Benchmark harness; Performance comparison; Runtime selection heuristics |
| **M22** | **Intelligent Hybrid Runtime Scheduling** | Historical performance tracking; Automatic runtime selection; Cost-aware scheduling; Legacy Go mode deprecation |
| **M23** | **Additional Runtime Support (Python, C++)** | Python worker (AI inference); C++ worker (video encoding); Runtime SDK pattern; Plugin architecture |

### 6.3 Updated Verification Checklist (Add to MILESTONE_PROGRESS.md)

| Check | M19 | M20 | M21 | M22 | M23 |
|-------|-----|-----|-----|-----|-----|
| `go build ./...` | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] |
| `cargo build --release` | N/A | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] |
| `go test ./...` | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] |
| `cargo test` | N/A | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] |
| Multi-runtime integration test | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] |
| Benchmark Go vs Rust | N/A | [PLANNED] | [PLANNED] | [PLANNED] | N/A |
| Docs updated | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] | [PLANNED] |

---

## 7. Risk Assessment

### 7.1 Protocol Compatibility

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Protobuf changes break existing Go workers | Medium | High | Strict versioning; `executor.proto` separate from `cluster.proto`; backward-compatible field additions only |
| Go worker legacy path diverges | Medium | Medium | Maintain legacy `LeaseTask` path until M22; test both paths in CI |
| Capability negotiation mismatch | Low | High | Comprehensive integration tests; schema validation on registration |

### 7.2 Worker Lifecycle

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Rust worker crashes don't trigger lease recovery | Medium | High | Reuse existing lease manager; Rust worker implements same heartbeat/lease semantics |
| Mixed-language cluster state inconsistency | Low | High | Coordinator is single source of truth; workers are stateless |
| Rust worker registration race with Go workers | Low | Medium | Registry keyed by worker_id; capabilities merged atomically |

### 7.3 Task Leases & Fencing

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Lease expiry handling differs between runtimes | Medium | High | Coordinator owns lease logic; workers only renew via heartbeat; same for all runtimes |
| Checkpoint format incompatibility | Medium | Medium | Define portable checkpoint envelope (JSON with `runtime`, `version`, `data`) |
| Fencing token (lease_id) reuse across runtimes | Low | Critical | Lease IDs generated by coordinator; globally unique; runtime-agnostic |

### 7.4 Checkpointing & Retries

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Rust checkpoint not readable by Go (or vice versa) | Medium | High | Portable checkpoint format; adapter declares `checkpoint_formats` in manifest |
| Retry semantics differ (backoff, max attempts) | Low | Medium | Coordinator enforces `RetryPolicy`; workers report attempt number |
| Partial checkpoint corruption | Low | High | SHA-256 verification in `AssetCache` pattern; size limits |

### 7.5 Authentication & Runtime Trust

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Untrusted runtime executes arbitrary code | Medium | Critical | Adapter `Trusted` flag; `IsolationLevel` enforcement; mTLS for all workers |
| Runtime capability spoofing | Low | High | Coordinator validates capabilities against manifest; audit log on mismatch |
| Supply chain: malicious Rust crate | Low | Critical | Cargo.lock pinning; SBOM; trusted registry only |

### 7.6 Data-Transfer Overhead

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| gRPC overhead for small tasks | Medium | Medium | Batch small tasks; use `TaskBatchSize`; benchmark threshold |
| Large payload serialization (protobuf vs JSON) | Medium | Medium | Protobuf for new task types; profile and optimize |
| Cross-language checkpoint transfer | Low | Medium | Compressed checkpoint format; incremental checkpoints |

### 7.7 Windows Installation & Distribution

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Rust toolchain not on target machines | High | High | Pre-built binaries; `cargo-dist` for releases; NSIS installer includes Rust worker |
| MSVC vs GNU ABI compatibility | Medium | Medium | Use `msvc` target; test on clean Windows VMs |
| Python/Blender path discovery on Windows | Medium | Medium | Registry lookup; `where` command; configurable overrides |
| Antivirus false positives on Rust binaries | Medium | Low | Code signing; allowlist in documentation |

### 7.8 Build & CI Complexity

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| CI needs Rust toolchain + Go + Node | High | Medium | GitHub Actions: `actions-rs/toolchain`, `setup-go`, `setup-node`; matrix builds |
| Cross-compilation (Windows/Linux/macOS) | Medium | Medium | Separate CI jobs per platform; `cargo build --target` |
| Dependency management (Cargo.lock + go.mod + package-lock.json) | Medium | Low | Renovate/Dependabot for all three; pinned versions |
| Protobuf generation for multiple languages | Medium | Medium | `buf` for protobuf management; generate Go/Rust/Python from single source |

### 7.9 Backward Compatibility

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Existing adapters break with new TaskSpec | Low | High | `RuntimeRequirements` optional; default to Go runtime; adapters opt-in |
| Go workers stop receiving tasks | Low | High | Legacy `LeaseTask` path preserved; scheduler defaults to Go when no preference |
| Frontend shows stale worker capabilities | Medium | Medium | Frontend polls `GetWorkers` with capabilities; versioned API |
| Database schema changes | Low | Medium | SQLite migrations additive only; `distribution_` tables separate from runtime |

---

## Appendix: File Inventory for M19

### New Files
```
api/neuron/v1/executor.proto                    # TaskExecutor service
internal/coordinator/runtime_matcher.go        # Runtime requirement matching logic
internal/worker/task_executor.go               # Go TaskExecutor server implementation
examples/adapters/blender/adapter.go           # Blender adapter
examples/adapters/blender/manifest.go
examples/adapters/blender/blender.go
examples/adapters/ffmpeg/adapter.go            # FFmpeg adapter
examples/adapters/ffmpeg/manifest.go
examples/adapters/python-ai/adapter.py         # Python AI adapter (future)
tests/integration/multi_runtime_test.go        # Multi-runtime integration tests
```

### Modified Files
```
api/neuron/v1/cluster.proto                     # RuntimeCapability, extended LeaseTask
pkg/adapter/workload.go                        # RuntimeRequirements in TaskDefinition
pkg/adapter/interface.go                       # Updated documentation
internal/coordinator/registry.go               # Worker.RuntimeCapabilities
internal/coordinator/server.go                 # RegisterWorker, TaskExecutor service
internal/coordinator/planned_job.go            # Bridge extracts RuntimeRequirements
internal/coordinator/scheduler.go              # Runtime-aware scoring
internal/coordinator/worker_capability.go      # Runtime filtering
internal/worker/agent.go                       # Send capabilities, TaskExecutor client
internal/worker/config.go                      # RuntimeCapabilities config
internal/desktop/app.go                        # Wails methods for runtime info
desktop/frontend/src/pages/WorkloadIntelligence.tsx  # UI updates
```

### Generated Files (Do Not Edit)
```
api/neuron/v1/cluster.pb.go                     # Regenerated from cluster.proto
api/neuron/v1/executor.pb.go                    # Generated from executor.proto
desktop/frontend/wailsjs/go/models.ts          # Regenerated Wails bindings
desktop/frontend/wailsjs/go/desktop/App.d.ts   # Regenerated Wails bindings
```

---

## Conclusion

The proposed architecture evolves NEURON from a Go-only execution platform to a language-independent distributed computing system while preserving all M1â€“M18 functionality. The key insight is that **runtime capability advertisement** and **portable task specifications** enable the scheduler to make intelligent placement decisions without the coordinator needing to understand language-specific implementation details.

M19 delivers both the promised native application integrations (Blender, FFmpeg, Python) and the foundational runtime abstraction that makes M20â€“M23 possible. The phased approach ensures each milestone is independently testable and maintains backward compatibility with existing Go workers and adapters.
