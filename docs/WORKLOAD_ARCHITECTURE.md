# NEURON Workload Architecture

## Overview

This document describes the workload execution model, task definitions, application adapters, input/dependency management, worker compatibility, task execution, result collection, checkpointing, artifact management, and extension interfaces.

---

## Workload Execution Model

### Core Concepts

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”     gRPC      â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ Coordinator â”‚â—„â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â–ºâ”‚   Worker    â”‚
â”‚  (Server)   â”‚   LeaseTask   â”‚  (Agent)    â”‚
â”‚             â”‚  SubmitResult â”‚             â”‚
â”‚             â”‚  Heartbeat    â”‚             â”‚
â””â”€â”€â”€â”€â”€â”€â–²â”€â”€â”€â”€â”€â”€â”˜               â””â”€â”€â”€â”€â”€â”€â–²â”€â”€â”€â”€â”€â”€â”˜
       â”‚                            â”‚
       â”‚ HTTP/WS                    â”‚
       â”‚                            â”‚
       â–¼                            â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”               â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚  Dashboard  â”‚               â”‚  Compute    â”‚
â”‚  (Browser)  â”‚               â”‚  Handlers   â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜               â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
       â”‚                            â”‚
       â–¼                            â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚           SQLite Database               â”‚
â”‚  (Jobs, Tasks, Leases, Workers, Logs)   â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### Task Lifecycle

```
CREATE
  â”‚
  â–¼
QUEUED â”€â”€(first lease)â”€â”€â–º RUNNING â”€â”€(all tasks terminal)â”€â”€â–º COMPLETED/FAILED
  â”‚                           â”‚
  â”‚                    (cancel) â”‚
  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â–º CANCELLED   â”‚
        (releases leases)       â”‚
                                â–¼
                          (partial failure)
```

### Task States

| State | Description | Terminal? |
|-------|-------------|-----------|
| `QUEUED` | Waiting for a worker to lease | No |
| `LEASED` | Assigned to a worker, lease active | No |
| `COMPLETED` | Finished successfully | Yes |
| `FAILED` | Failed permanently (retries exhausted) | Yes |
| `CANCELLED` | Cancelled by user or coordinator | Yes |

---

## Task Definitions

### Task Structure

```go
type Task struct {
    TaskID              string
    JobID               string
    TaskType            string          // e.g., "monte_carlo_pi", "mandelbrot"
    Priority            int             // 0-10
    Payload             []byte          // Protobuf-serialized task input
    Status              TaskStatus
    AssignedWorker      string
    LeaseID             string
    LeaseExpiresAt      time.Time
    Attempt             int
    MaxAttempts         int
    Result              []byte          // Protobuf-serialized task output
    ExecutionTimeMs     int64
    LastError           string
    CreatedAt           time.Time
    UpdatedAt           time.Time
    // Checkpoint fields (M10)
    CheckpointData      []byte
    CheckpointVersion   int32
    CheckpointSequence  int64
    CheckpointUpdatedAt time.Time
}
```

### Payload Examples

**Monte Carlo Pi:**
```protobuf
message MonteCarloPiPayload {
  int64 samples = 1;
  int64 seed = 2;
}
```

**Mandelbrot:**
```protobuf
message MandelbrotPayload {
  int32 tile_x = 1;
  int32 tile_y = 2;
  int32 tile_width = 3;
  int32 tile_height = 4;
  int32 image_width = 5;
  int32 image_height = 6;
  double x_min = 7;
  double x_max = 8;
  double y_min = 9;
  double y_max = 10;
  int32 max_iterations = 11;
}
```

---

## Application Adapters

### Interface (Implemented M12)

The public SDK lives in `pkg/adapter` and is importable outside the neuron
repository.

```go
type ApplicationAdapter interface {
    Manifest() AdapterManifest
    OptionalCapabilities() []AdapterCapability
    Discover(ctx context.Context, scope ApplicationScope) ([]DiscoveredWorkload, error)
    Plan(ctx context.Context, request WorkloadRequest) (WorkloadPlan, error)
    Validate(ctx context.Context, plan WorkloadPlan) error
    AggregateResults(ctx context.Context, plan WorkloadPlan, results []TaskResult) (ApplicationResult, error)
    OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState WorkloadState) error
}
```

`BaseAdapter` supplies defaults. An adapter produces explicit `TaskDefinition`s
with task type, payload, resource requirements, retry policy, and optional
dependency references. The `WorkloadRuntime` validates the plan, submits it
through `CreatePlannedJob`, polls progress, and calls `AggregateResults` once
every task is terminal.

See [ADAPTER_SDK.md](ADAPTER_SDK.md), [WORKLOAD_RUNTIME.md](WORKLOAD_RUNTIME.md),
and [ADAPTER_DEVELOPMENT.md](ADAPTER_DEVELOPMENT.md) for the full contract.

### Current Built-in and Example Handlers

| Handler | Task Types | Description |
|---------|------------|-------------|
| `MonteCarloPiHandler` | `monte_carlo_pi` | Parallel Pi estimation with checkpointing |
| `MandelbrotHandler` | `mandelbrot` | Tile-based fractal rendering |
| `BatchTextAnalysisTaskHandler` | `batch-text-analysis-task` | Example adapter worker: word/line/character statistics per file |

### Registration (Coordinator and Worker)

```go
// Coordinator: adapter catalog entry.
if err := coord.RegisterAdapter(batchtext.NewAdapter()); err != nil {
    log.Fatal().Err(err).Msg("register adapter")
}

// Worker: execution handler.
registry := compute.NewRegistry()
registry.Register(compute.NewMonteCarloPiHandler())
registry.Register(compute.NewMandelbrotHandler())
registry.Register(batchtext.NewBatchTextAnalysisTaskHandler())
```

There is no second queue: adapter tasks enter the existing `TaskQueue`, are
leased by workers, retried on failure, and counted by the existing aggregator.

---

## Input and Dependency Management

### Task Payload

- All task inputs are Protobuf-serialized in the `Payload` field
- Payload size should be reasonable (< 1MB recommended)
- Large assets should use external storage (planned)

### Input Dependencies

For workloads requiring external assets (textures, models, datasets):

```go
type InputDependency struct {
    Name      string
    Path      string // relative path resolved against the asset base directory
    URL       string // http://, https://, or file://
    SHA256    string // required lowercase hex digest
    SizeBytes int64  // optional size check
    Required  bool
}
```

The M12 `AssetCache` imports local files or downloads URLs, verifies SHA-256 and
optional size, and stores content by digest at `<root>/<first-two-hex>/<digest>`.
Path traversal, absolute paths, and unsupported URL schemes are rejected.
Required dependencies fail submission; optional dependencies are skipped.

### Asset Distribution (Current vs Planned)

**Current (M12):**
- Content-addressed storage by SHA-256
- Coordinator-side verification and caching
- Resolved paths recorded in `ActiveWorkload.ResolvedAssets`

**Planned:**
- Worker asset cache with LRU eviction
- Coordinator tracks asset availability per worker
- Asset transfer protocol and integrity re-verification on workers
- Pre-fetch assets before task lease

---

## Worker Compatibility

### Worker Capabilities

```go
type WorkerCapabilities struct {
    WorkerID            string
    CPUCores            int32
    CPUMHz              int32
    CPUFeatures         []string      // e.g., "avx2", "avx512f", "neon"
    MemoryBytes         int64
    GPUDevices          []GPUDevice
    SupportedTaskTypes  []string
    MaxConcurrentTasks  int32
    OS                  string        // "windows", "linux", "darwin"
    Arch                string        // "amd64", "arm64"
}

type GPUDevice struct {
    Name        string
    Vendor      string        // "nvidia", "amd", "intel"
    VRAMBytes   int64
    ComputeAPIs []string      // "cuda", "opencl", "vulkan", "metal", "level_zero"
}
```

### Compatibility Matching

```go
func IsCompatible(task Task, worker WorkerCapabilities) bool {
    // 1. Task type support
    if !slices.Contains(worker.SupportedTaskTypes, task.TaskType) {
        return false
    }

    // 2. CPU feature requirements
    if task.RequiredCPUFeatures != nil {
        if !hasAllFeatures(worker.CPUFeatures, task.RequiredCPUFeatures) {
            return false
        }
    }

    // 3. GPU requirements
    if task.RequiredGPU != nil {
        if !hasCompatibleGPU(worker.GPUDevices, task.RequiredGPU) {
            return false
        }
    }

    // 4. Memory requirements
    if task.MinMemoryBytes > 0 && worker.MemoryBytes < task.MinMemoryBytes {
        return false
    }

    return true
}
```

---

## Task Execution

### Worker Execution Flow

```
1. Worker calls LeaseTask()
   â”‚
2. Coordinator selects task (scheduler)
   â”‚
3. Coordinator creates Lease, returns Task + LeaseID
   â”‚
4. Worker receives Task + Payload
   â”‚
5. Worker looks up handler in registry
   â”‚
6. If CheckpointableTaskHandler && checkpoint exists:
      ExecuteWithCheckpoint(ctx, payload, checkpoint, reporter)
      â”‚
   Else:
      Execute(ctx, payload)
      â”‚
7. Handler runs computation with cancellation support
   â”‚
8. On checkpoint (if supported):
      reporter(checkpointData) -> SaveCheckpoint RPC
      â”‚
9. On completion:
      SubmitResult RPC with result + execution time
      â”‚
10. On failure:
      ReportTaskFailure RPC with error + retryable flag
```

### Cancellation Support

All handlers must respect `context.Context`:

```go
func (h *MonteCarloPiHandler) Execute(ctx context.Context, payload []byte) ([]byte, error) {
    for i := int64(0); i < samples; i++ {
        if i % 16384 == 0 {
            select {
            case <-ctx.Done():
                return nil, ctx.Err()
            default:
            }
        }
        // ... computation
    }
}
```

---

## Result Collection

### Result Structure

```go
type TaskResult struct {
    TaskID          string
    LeaseID         string
    WorkerID        string
    Status          TaskStatus      // COMPLETED or FAILED
    Result          []byte          // Protobuf-serialized output
    ExecutionTimeMs int64
    ErrorMessage    string          // if FAILED
    CheckpointSeq   int64           // if checkpointed
}
```

### Aggregation

The `Aggregator` collects task results per job:

```go
func (a *Aggregator) OnTaskCompleted(jobID string, task *Task) {
    // 1. Deserialize result
    // 2. Aggregate into job-level result
    // 3. Update job counters
    // 4. Check if job complete
    // 5. Persist job state
}
```

### Monte Carlo Pi Aggregation

```go
totalInside += result.PointsInside
totalSamples += result.TotalSamples
estimate = 4.0 * totalInside / totalSamples
error = abs(estimate - math.Pi)
```

### Mandelbrot Aggregation

```go
tiles[tileKey] = result.PixelData
completedTiles++
if completedTiles == totalTiles {
    assembleFinalImage()
}
```

---

## Checkpointing (M10)

### Interface

```go
type CheckpointableTaskHandler interface {
    compute.TaskHandler
    ExecuteWithCheckpoint(ctx context.Context, payload []byte, checkpoint []byte, reporter CheckpointReporter) ([]byte, error)
}

type CheckpointReporter func(checkpointData []byte) error
```

### Checkpoint Structure (Monte Carlo Pi)

```json
{
  "seed": 123456789,
  "next_sample": 500000,
  "points_inside": 392699,
  "total_samples": 1000000
}
```

### Checkpoint Flow

```
Worker                          Coordinator
  â”‚                                  â”‚
  â”œâ”€â”€ SaveCheckpoint(seq=5, data) â”€â”€â–ºâ”‚
  â”‚                                  â”œâ”€â”€ Validate lease ownership
  â”‚                                  â”œâ”€â”€ Validate seq > stored seq
  â”‚                                  â”œâ”€â”€ Validate size â‰¤ 1MB
  â”‚                                  â”œâ”€â”€ Persist to task.checkpoint_data
  â”‚                                  â”œâ”€â”€ task.checkpoint_sequence = 5
  â”‚                                  â”œâ”€â”€ task.checkpoint_updated_at = now
  â”‚                                  â—„â”€â”€ Accepted
  â”‚                                  â”‚
```

### Resume on Reassignment

```
1. Original worker fails (no heartbeat)
2. Coordinator marks worker offline
3. ExpireWorkerLeases() reclaims leases
4. Task requeued with checkpoint_data preserved
5. New worker calls LeaseTask()
6. Coordinator returns Task + checkpoint_data + checkpoint_sequence
7. New worker delivers checkpoint to ExecuteWithCheckpoint()
8. Handler replays RNG to next_sample, continues from points_inside
```

### Checkpoint Storage

SQLite columns (M10 migration):
```sql
ALTER TABLE tasks ADD COLUMN checkpoint_data BLOB;
ALTER TABLE tasks ADD COLUMN checkpoint_version INTEGER NOT NULL DEFAULT 0;
ALTER TABLE tasks ADD COLUMN checkpoint_sequence INTEGER NOT NULL DEFAULT 0;
ALTER TABLE tasks ADD COLUMN checkpoint_updated_at INTEGER;
```

### Constraints

- Max checkpoint size: 1 MB
- Sequence numbers must be monotonically increasing per task attempt
- Checkpoints are per-task, per-attempt
- Old workers cannot overwrite newer checkpoints (sequence validation)
- Invalid/malformed checkpoints rejected

---

## Artifact Management

### Job Artifacts Table

```sql
CREATE TABLE job_artifacts (
    job_id TEXT NOT NULL REFERENCES jobs(job_id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    content_type TEXT NOT NULL,
    data BLOB NOT NULL,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (job_id, name)
);
```

### Artifact Types

| Type | Content-Type | Example |
|------|--------------|---------|
| Rendered Image | `image/png` | Mandelbrot final image |
| Video | `video/mp4` | Assembled render frames |
| Log | `text/plain` | Execution logs |
| Data | `application/octet-stream` | Raw computation output |

### Access

- `GET /api/jobs/{job_id}/artifacts/{name}` â€” download artifact
- `GET /api/jobs/{job_id}/artifacts` â€” list artifacts

---

## Extension Interfaces

### Adding a New Workload

#### Preferred: application adapter (M12+)

1. **Implement an adapter** using `pkg/adapter` (manifest, plan, validation, aggregation)
2. **Implement a worker task handler** in `internal/compute` or your adapter package
3. **Register the adapter** with the coordinator and the handler with workers
4. **Test** planning, validation, aggregation, and an end-to-end lease/result flow
5. **Document** required inputs, worker capabilities, and limitations

See [ADAPTER_DEVELOPMENT.md](ADAPTER_DEVELOPMENT.md) for the complete guide.

#### Built-in workload (legacy path)

1. **Define Protobuf messages** in `api/neuron/v1/cluster.proto`
2. **Regenerate gRPC code**: `protoc ...`
3. **Implement `TaskHandler`** in `internal/compute/<name>/`
4. **Register handler** in `cmd/worker/main.go`
5. **Add task generation** in `scheduler.go` (`create<Name>Tasks()`)
6. **Add aggregation** in `aggregator.go` (`aggregate<Name>()`)
7. **Add dashboard preset** in `web/templates/partials/job-form.html`
8. **Write tests** in `tests/unit/`

### Checkpointable Handler

```go
func (h *MyHandler) ExecuteWithCheckpoint(ctx context.Context, payload []byte, checkpoint []byte, reporter compute.CheckpointReporter) ([]byte, error) {
    // 1. Restore state from checkpoint if provided
    // 2. Run computation loop
    // 3. Periodically call reporter(checkpointData)
    // 4. Return final result
}
```

---

## Performance Considerations

### Payload Size

- Keep task payloads small (< 100 KB ideal)
- Large inputs â†’ external asset references (planned)
- Use Protobuf for efficient serialization

### Checkpoint Frequency

- Too frequent: DB/network overhead
- Too infrequent: More rework on failure
- Monte Carlo Pi: every 100k samples (~16ms on modern CPU)
- Tune per workload

### Worker Selection

- Scheduler considers worker suitability (M9)
- Fair-share balances across jobs
- Resource scoring prefers underutilized workers

---

## Testing

### Unit Tests

- Handler execution: `Execute()` and `ExecuteWithCheckpoint()`
- Aggregation logic: verify mathematical correctness
- Checkpoint/restore: verify no duplicate work
- Edge cases: cancellation, zero samples, malformed input

### Integration Tests

- End-to-end job submission â†’ completion
- Worker crash recovery with checkpoint resume
- Coordinator restart recovery
- Concurrent jobs with fair-share scheduling

### Benchmarks

```bash
cd tests/benchmarks
go test -bench=. -benchmem -count=1
```

---

*See also: `docs/ARCHITECTURE.md` (system architecture), `docs/ADAPTIVE_SCHEDULING.md` (scheduling details), `docs/APPLICATION_INTEGRATIONS.md` (adapter ecosystem)*
