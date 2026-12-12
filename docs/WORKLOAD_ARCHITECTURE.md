# NEXUS Workload Architecture

## Overview

This document describes the workload execution model, task definitions, application adapters, input/dependency management, worker compatibility, task execution, result collection, checkpointing, artifact management, and extension interfaces.

---

## Workload Execution Model

### Core Concepts

```
┌─────────────┐     gRPC      ┌─────────────┐
│ Coordinator │◄─────────────►│   Worker    │
│  (Server)   │   LeaseTask   │  (Agent)    │
│             │  SubmitResult │             │
│             │  Heartbeat    │             │
└──────▲──────┘               └──────▲──────┘
       │                            │
       │ HTTP/WS                    │
       │                            │
       ▼                            ▼
┌─────────────┐               ┌─────────────┐
│  Dashboard  │               │  Compute    │
│  (Browser)  │               │  Handlers   │
└─────────────┘               └─────────────┘
       │                            │
       ▼                            ▼
┌─────────────────────────────────────────┐
│           SQLite Database               │
│  (Jobs, Tasks, Leases, Workers, Logs)   │
└─────────────────────────────────────────┘
```

### Task Lifecycle

```
CREATE
  │
  ▼
QUEUED ──(first lease)──► RUNNING ──(all tasks terminal)──► COMPLETED/FAILED
  │                           │
  │                    (cancel) │
  └───────────────► CANCELLED   │
        (releases leases)       │
                                ▼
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

### Interface (Planned M12)

```go
type ApplicationAdapter interface {
    // Unique identifier for this adapter
    AdapterID() string

    // Human-readable name
    DisplayName() string

    // Supported task types this adapter can produce
    SupportedTaskTypes() []compute.TaskType

    // Discover workloads in the running application
    Discover(ctx context.Context, appState ApplicationState) ([]DiscoveredWorkload, error)

    // Extract tasks from a discovered workload
    ExtractTasks(ctx context.Context, workload DiscoveredWorkload) ([]Task, error)

    // Aggregate task results into application-level result
    AggregateResults(ctx context.Context, results []TaskResult) (ApplicationResult, error)

    // Validate worker compatibility for this adapter's tasks
    ValidateCompatibility(worker WorkerCapabilities) bool

    // Optional: estimate benefit of offloading
    EstimateBenefit(workload DiscoveredWorkload, cluster ClusterState) BenefitEstimate
}
```

### Current Built-in Handlers

| Handler | Task Types | Description |
|---------|------------|-------------|
| `MonteCarloPiHandler` | `monte_carlo_pi` | Parallel Pi estimation with checkpointing |
| `MandelbrotHandler` | `mandelbrot` | Tile-based fractal rendering |

### Registration (Worker Side)

```go
registry := compute.NewRegistry()
registry.Register(compute.NewMonteCarloPiHandler())
registry.Register(compute.NewMandelbrotHandler())
```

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
    Name        string
    URI         string          // file://, http://, s3://
    SHA256      string          // integrity verification
    SizeBytes   int64
    Required    bool
}
```

### Asset Distribution (Planned)

- Content-addressed storage (CAS) by SHA256
- Worker asset cache with LRU eviction
- Coordinator tracks asset availability per worker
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
   │
2. Coordinator selects task (scheduler)
   │
3. Coordinator creates Lease, returns Task + LeaseID
   │
4. Worker receives Task + Payload
   │
5. Worker looks up handler in registry
   │
6. If CheckpointableTaskHandler && checkpoint exists:
      ExecuteWithCheckpoint(ctx, payload, checkpoint, reporter)
      │
   Else:
      Execute(ctx, payload)
      │
7. Handler runs computation with cancellation support
   │
8. On checkpoint (if supported):
      reporter(checkpointData) -> SaveCheckpoint RPC
      │
9. On completion:
      SubmitResult RPC with result + execution time
      │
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
  │                                  │
  ├── SaveCheckpoint(seq=5, data) ──►│
  │                                  ├── Validate lease ownership
  │                                  ├── Validate seq > stored seq
  │                                  ├── Validate size ≤ 1MB
  │                                  ├── Persist to task.checkpoint_data
  │                                  ├── task.checkpoint_sequence = 5
  │                                  ├── task.checkpoint_updated_at = now
  │                                  ◄── Accepted
  │                                  │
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

- `GET /api/jobs/{job_id}/artifacts/{name}` — download artifact
- `GET /api/jobs/{job_id}/artifacts` — list artifacts

---

## Extension Interfaces

### Adding a New Workload

1. **Define Protobuf messages** in `api/nexus/v1/cluster.proto`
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
- Large inputs → external asset references (planned)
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

- End-to-end job submission → completion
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