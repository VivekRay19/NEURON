# Workload Runtime

**Status:** Implemented (M12)
**Package:** `github.com/nexus/pkg/adapter`
**Coordinator integration:** `internal/coordinator/planned_job.go`

The workload runtime is the bridge between application adapters and the existing
NEXUS scheduler. It accepts an application-level `WorkloadRequest`, asks an
adapter for a `WorkloadPlan`, submits the plan as a normal job, monitors task
progress, and aggregates results back into an `ApplicationResult`.

It intentionally does **not** create a parallel queue. Every planned task is
enqueued through `TaskQueue.EnqueueTask`, leased through the normal
`LeaseTask` path, retried by the normal failure path, and persisted in the same
SQLite tables as `monte_carlo_pi` and `mandelbrot`.

---

## End-to-End Flow

```
Client / CLI / Dashboard
        │  WorkloadRequest
        ▼
WorkloadRuntime.SubmitWorkload
        │
        ├─ resolve adapter (AdapterID or unique workload type)
        ├─ adapter.Plan(ctx, request)
        ├─ plan.Validate()
        ├─ adapter.Validate(ctx, plan)
        ├─ optional asset resolution (SHA-256 content-addressed cache)
        ▼
WorkloadBridge.CreatePlannedJob
        │
        ├─ INSERT jobs row (job_id = workload_id)
        ├─ AddJob to in-memory aggregator
        └─ EnqueueTask for every TaskDefinition
        ▼
Existing scheduler / task queue / leases / workers
        │
        ▼
WorkloadBridge.GetJobProgress + GetTaskResults
        │
        └─ adapter.AggregateResults
                │
                ▼
        ApplicationResult + ActiveWorkload snapshot
```

---

## Coordinator Integration

The coordinator owns an `AdapterRegistry` and a `WorkloadRuntime` created in
`NewServer`. `Start()` starts background monitoring and `Shutdown()` stops it.

```go
coord := coordinator.NewServer(config, db)
coord.RegisterAdapter(batchtext.NewAdapter())
coord.Start()

runtime := coord.WorkloadRuntime()
runtime.SetPollInterval(250 * time.Millisecond)
```

`Scheduler.CreatePlannedJob` maps a plan to a job:

- `job_id` is the workload ID. Duplicate IDs are rejected.
- `JobConfig.Priority` is clamped to `0..10`.
- `JobConfig.ShareWeight` is clamped to the coordinator's configured range.
- `JobConfig.JobType` defaults to the workload type.
- Plan dependencies and adapter metadata are stored in the job configuration
  JSON for observability.
- Each `TaskDefinition` becomes a `Task` with its task type, payload, priority,
  and `MaxAttempts = retries + 1`.

If any task fails to enqueue, already-enqueued tasks for that job are cancelled,
the job is marked failed, and the error is returned.

### Bridge implementation

`internal/coordinator/planned_job.go` implements the four bridge methods:

| Bridge method | Coordinator source |
|---|---|
| `CreatePlannedJob` | `Scheduler.CreatePlannedJob` |
| `GetJobProgress` | `Server.GetJobProgress` (aggregator snapshot) |
| `GetTaskResults` | `Server.GetAdapterTaskResults` (task queue) |
| `CancelJob` | `Server.CancelJob` (aggregator cancellation) |

Task statuses map to adapter results:

| Coordinator | Adapter |
|---|---|
| `QUEUED` | `PENDING` |
| `LEASED` | `RUNNING` |
| `COMPLETED` | `COMPLETED` |
| `FAILED` | `FAILED` |
| `CANCELLED` | `CANCELLED` |

---

## Runtime States

```
DISCOVERED
   │
   ▼
VALIDATING ──(plan/validate error)──► FAILED
   │
   ▼
QUEUED
   │
   ▼
RUNNING
   │
   ▼
AGGREGATING ──(aggregation error)──► FAILED
   │
   ├──► COMPLETED
   ├──► PARTIAL
   ├──► FAILED
   └──► CANCELLED
```

- Terminal states are immutable.
- Every transition invokes `OnWorkloadStateChange` outside the runtime lock.
- Adapter callbacks, planning, validation, and aggregation are panic-guarded.
- `CancelWorkload` calls the bridge and marks the workload cancelled. Cancelling
  an already terminal workload is a no-op.

`ActiveWorkload` snapshots include the plan, result, task counts, resolved asset
paths, errors, and timestamps. `ListWorkloads` returns newest first.

---

## Monitoring and Aggregation

`Start` runs a ticker at `pollInterval` (default 500 ms). `PollOnce` is exported
for deterministic tests. Polls are serialized to prevent double aggregation.

When the bridge reports `COMPLETED`:

1. The runtime transitions to `AGGREGATING`.
2. It fetches every task result.
3. It calls `AggregateResults` with the plan and results.
4. It fills missing statistics (task counts, compute time, total duration).
5. It maps the application result status to a terminal workload state.

When the bridge reports `FAILED` or `CANCELLED`, the runtime records the job's
last error and transitions directly.

---

## Input Assets

`WorkloadRuntime.SetAssetCache` enables dependency resolution during submission.
For each plan input dependency:

- Required dependencies must resolve successfully.
- Optional dependencies are skipped on error.
- Resolved content-addressed paths are available in
  `ActiveWorkload.ResolvedAssets`.

The asset cache verifies SHA-256 and optional size before import, rejects path
traversal, and downloads with a size limit (`DefaultMaxAssetSize`, 512 MiB).
See [ADAPTER_SDK.md](ADAPTER_SDK.md#input-dependencies-and-assets).

---

## HTTP Surface

| Method | Path | Behavior |
|---|---|---|
| `POST` | `/api/adapters/workloads` | Submit a workload; `202` with workload ID |
| `GET` | `/api/workloads` | List workload snapshots |
| `GET` | `/api/workloads/{id}` | Status, counts, plan, error |
| `GET` | `/api/workloads/{id}/result` | Aggregated result; `409` before completion |
| `POST` | `/api/workloads/{id}/cancel` | Cancel active workload |

The dashboard renders adapters and workloads in the **Workload Integrations**
section and can display aggregated output.

---

## Failure and Restart Semantics

| Event | Behavior |
|---|---|
| Adapter planning error | Workload marked `FAILED`; nothing enqueued |
| Plan validation error | Workload marked `FAILED`; nothing enqueued |
| Bridge submission error | Workload marked `FAILED`; partial tasks rolled back |
| Worker task failure | Normal coordinator retry policy; failed tasks appear in results |
| Aggregation error or panic | Workload marked `FAILED`; task results remain persisted |
| Coordinator restart | Tasks and jobs recover; runtime workload snapshots do not |
| Cancellation | Queued/leased tasks cancelled through the existing path |

**Restart limitation:** the runtime's adapter/plan/result map is in memory. After
a coordinator restart, unfinished jobs continue to execute, but the adapter is
not automatically re-invoked to aggregate their results. A future milestone can
persist workload metadata and resume monitoring from the jobs table.

---

## Testing

- Unit tests: `tests/unit/adapter_sdk_test.go` cover manifests, registry,
  plans, assets, runtime submission, aggregation, cancellation, ambiguity, and
  panic recovery.
- Integration test: `tests/integration/adapter_workload_test.go` runs the bundled
  text-analysis adapter through the real coordinator, SQLite queue, leases,
  scheduler, worker handler, aggregation, and HTTP API with two logical workers.

Run sequentially to avoid fixed-port collisions:

```powershell
go test ./tests/unit/... -count=1
go test ./tests/integration/... -count=1
go vet ./...
go build ./...
```

The race detector is not available in the current Windows environment (no
64-bit GCC); it must not be reported as passing.
