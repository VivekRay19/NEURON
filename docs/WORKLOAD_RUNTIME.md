# Workload Runtime

**Status:** Implemented (M12)
**Package:** `github.com/neuron/pkg/adapter`
**Coordinator integration:** `internal/coordinator/planned_job.go`

The workload runtime is the bridge between application adapters and the existing
NEURON scheduler. It accepts an application-level `WorkloadRequest`, asks an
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
        â”‚  WorkloadRequest
        â–¼
WorkloadRuntime.SubmitWorkload
        â”‚
        â”œâ”€ resolve adapter (AdapterID or unique workload type)
        â”œâ”€ adapter.Plan(ctx, request)
        â”œâ”€ plan.Validate()
        â”œâ”€ adapter.Validate(ctx, plan)
        â”œâ”€ optional asset resolution (SHA-256 content-addressed cache)
        â–¼
WorkloadBridge.CreatePlannedJob
        â”‚
        â”œâ”€ INSERT jobs row (job_id = workload_id)
        â”œâ”€ AddJob to in-memory aggregator
        â””â”€ EnqueueTask for every TaskDefinition
        â–¼
Existing scheduler / task queue / leases / workers
        â”‚
        â–¼
WorkloadBridge.GetJobProgress + GetTaskResults
        â”‚
        â””â”€ adapter.AggregateResults
                â”‚
                â–¼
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
   â”‚
   â–¼
VALIDATING â”€â”€(plan/validate error)â”€â”€â–º FAILED
   â”‚
   â–¼
QUEUED
   â”‚
   â–¼
RUNNING
   â”‚
   â–¼
AGGREGATING â”€â”€(aggregation error)â”€â”€â–º FAILED
   â”‚
   â”œâ”€â”€â–º COMPLETED
   â”œâ”€â”€â–º PARTIAL
   â”œâ”€â”€â–º FAILED
   â””â”€â”€â–º CANCELLED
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

## Security (M13)

### Adapter Trust & Permissions
- **Trust Verification**: Only `Enabled=true` and `TrustLevel != Untrusted` adapters can submit workloads
- **Permission Enforcement**: `PermissionSubmitWorkloads` required at submission; resource permissions checked against adapter grants
- **Asset Access**: `read_input_assets` required for dependency resolution; `write_output_artifacts` for result artifacts

### Transport Security
- **TLS Required**: Workload submission via `/api/adapters/workloads` requires authenticated TLS session
- **Worker Identity**: Task execution bound to worker's mTLS certificate; results rejected if identity mismatch

### Adapter Permission Enforcement
At workload submission:
```go
if err := pm.CheckPermissions(adapterID, 
    security.PermissionSubmitWorkloads,
    security.PermissionReadInputAssets,
    security.PermissionRemoteExecution); err != nil {
    return fmt.Errorf("adapter %s lacks required permissions: %w", adapterID, err)
}
```

At task execution (worker):
```go
if task.ResourceNeeds.CPUCores > 0 && !pm.HasPermission(adapterID, security.PermissionRequestCPU) {
    return fmt.Errorf("adapter lacks CPU request permission")
}
```

### Asset Security
- **Dependency Staging**: All `InputDependencies` verified (SHA-256, size) before `CreatePlannedJob` succeeds
- **Cache Isolation**: Workers receive content-addressed cache paths; no user-supplied paths in payloads
- **Integrity**: SHA-256 verified on every cache access; corruption = immediate rejection

### Workload Persistence & Restart Safety
- **SQLite State**: `ActiveWorkload` snapshots persisted with plan, status, results, resolved assets
- **Restart Reconciliation**: On coordinator restart, workload state loaded; in-flight workloads reconciled with job queue; no duplicate aggregation
- **Idempotent Submission**: Duplicate `WorkloadID` rejected at submission

### Resource Enforcement
```go
// Scheduler checks hard requirements before task eligibility
if !worker.MeetsRequirements(task.ResourceNeeds) {
    continue // Skip worker
}
```

### Limitations
- **In-Memory Aggregation State**: Runtime monitors in-memory; completed aggregation survives restart, in-flight may need manual re-poll
- **DAG Not Execution-Gated**: Dependencies validated but tasks enqueued immediately
- **Resource Limits Not Enforced**: Requirements carried to job config but scheduler enforcement is best-effort
- **No Dynamic Plugin Loading**: Adapters must be linked into coordinator/worker binary

