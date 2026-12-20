# NEURON Adapter SDK

**Status:** Implemented (M12)
**Package:** `github.com/neuron/pkg/adapter`
**API version:** `adapter.AdapterAPIVersion` (currently `1`)

The Adapter SDK lets application integrations plan work as NEURON tasks without
forking the coordinator. Adapters describe what to execute, how tasks depend on
each other, which resources they need, and how results combine. The coordinator
remains responsible for scheduling, leases, retries, checkpoints, and fair-share
allocation.

> NEURON does not split arbitrary applications automatically. An adapter must
> understand the application's workload format, inputs, and outputs.

---

## Package Layout

| File | Contents |
|---|---|
| `pkg/adapter/manifest.go` | `AdapterManifest`, `ApplicationIdentity`, manifest validation |
| `pkg/adapter/interface.go` | `ApplicationAdapter`, optional capability interfaces, `BaseAdapter` |
| `pkg/adapter/workload.go` | Requests, plans, task definitions, resources, dependencies, results |
| `pkg/adapter/registry.go` | Thread-safe adapter registry, enable/disable, lookup |
| `pkg/adapter/runtime.go` | `WorkloadRuntime`, `WorkloadBridge`, lifecycle and aggregation |
| `pkg/adapter/assets.go` | SHA-256 verified, content-addressed asset cache |

The SDK is a normal Go package outside `internal/`, so adapters can live in
separate modules and import it directly.

---

## Adapter Manifest

Every adapter declares a manifest. The registry validates it before the adapter
can receive workloads.

```go
func (a *MyAdapter) Manifest() adapter.AdapterManifest {
    return adapter.AdapterManifest{
        ID:          "com.example.my-adapter", // reverse-DNS, unique
        Name:        "My Application Adapter",
        Version:     "1.0.0",
        APIVersion:  adapter.AdapterAPIVersion,
        Description: "Distributes frame rendering for MyApp",
        Publisher:   "Example Corp",
        SupportedOS:   []string{"windows", "linux", "darwin"},
        SupportedArch: []string{"amd64", "arm64"},
        SupportedWorkloadTypes: []string{"myapp-render"},
        SupportsDiscovery:   true,
        SupportsAggregation: true,
    }
}
```

Validation rules:

- `ID`, `Name`, and `Version` are required.
- `ID` must be a reverse-DNS-style identifier (at least one dot, no spaces).
- `APIVersion` must be positive and must not exceed the coordinator's
  `AdapterAPIVersion`. A newer adapter is rejected instead of being misread.
- Registering an existing ID with a different version is rejected. Registering
  the same version replaces the implementation.

---

## ApplicationAdapter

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

`BaseAdapter` provides default implementations. Embed it and override the
methods your adapter supports. Optional capabilities are advertised with
`AdapterCapability` values: `discovery`, `planning`, `aggregation`,
`checkpointing`, `streaming`, `dependencies`, `resource_requirements`.

The runtime calls `Plan` and `Validate` during submission, and
`AggregateResults` after every task reaches a terminal state.
`OnWorkloadStateChange` is best effort; a callback error or panic does not fail
the workload.

---

## Workload Requests

```go
request := adapter.WorkloadRequest{
    WorkloadID:   "render-2026-12-12",
    AdapterID:    "com.example.my-adapter", // optional if WorkloadType is unique
    WorkloadType: "myapp-render",
    Config: map[string]any{
        "input_directory": `D:\Projects\scene`,
        "frame_start":     1,
        "frame_end":       100,
    },
    Priority:    5, // 0..10
    ShareWeight: 2, // 1..10, zero means coordinator default
}
```

`WorkloadID` and `WorkloadType` are required. IDs may contain letters, digits,
`.`, `_`, `:`, and `-`. If `AdapterID` is omitted, the registry resolves the
single enabled adapter supporting the workload type; multiple matches are an
error and require an explicit `AdapterID`.

---

## Workload Plans

`Plan` returns a `WorkloadPlan` containing explicit `TaskDefinition`s. Each task
becomes a row in the existing coordinator task queue.

```go
plan := adapter.WorkloadPlan{
    WorkloadID:   request.WorkloadID,
    AdapterID:    a.Manifest().ID,
    WorkloadType: request.WorkloadType,
    JobConfig: adapter.JobConfig{
        JobType:     "myapp-render",
        Priority:    request.Priority,
        ShareWeight: request.ShareWeight,
    },
    Tasks: []adapter.TaskDefinition{
        {
            TaskID:   request.WorkloadID + "-frame-1",
            TaskType: "myapp-render-task",
            Payload:  payloadJSON,
            ResourceNeeds: adapter.ResourceRequirements{
                CPUCores:    2,
                MemoryBytes: 1 << 30,
            },
            RetryPolicy: adapter.RetryPolicy{MaxRetries: 3},
        },
    },
    AggregationStrategy: "merge",
}
```

Plan validation checks:

- Required identifiers and at least one task.
- Unique task IDs and valid resource values.
- Dependency references exist and form an acyclic graph.
- Input dependency digests are valid lowercase SHA-256 values.

`TaskDefinition.EffectiveMaxAttempts` maps the retry policy to coordinator
attempts (`retries + 1`).

### Resource requirements

`ResourceRequirements` supports required and preferred CPU cores, memory, disk,
GPU count, OS, architecture, and tags. Requirements are validated and stored in
the job configuration for observability. **M12 does not yet enforce per-task
resource limits**; the coordinator schedules against worker-level capacity and
eligibility. Enforcement belongs to the execution-isolation milestone (M13).

### Task dependencies

Plans may express task dependencies, and the SDK rejects cycles. **M12 submits
all tasks to the queue immediately; per-task DAG gating is not yet enforced.**
Adapters that require strict ordering must encode it in a single task or wait
for DAG-aware scheduling in a later milestone.

### Input dependencies and assets

```go
plan.InputDependencies = []adapter.InputDependency{
    {
        Name:      "source",
        URL:       "https://example.com/dataset.zip",
        SHA256:    "<lowercase hex digest>",
        SizeBytes: 104857600,
        Required:  true,
    },
    {
        Name:   "config",
        Path:   "configs/render.json", // relative to the configured base directory
        SHA256: "<lowercase hex digest>",
    },
}
```

`adapter.NewAssetCache(root, adapter.WithAssetBaseDir(dir))` downloads or
imports assets, verifies SHA-256 and size, and stores them by content address at
`root/<first-two-hex>/<digest>`. Paths are resolved with traversal protection:
absolute paths, drive-qualified paths, and `..` escapes are rejected. Supported
sources are `http://`, `https://`, and `file://` URLs plus relative paths.

Attach a cache to the runtime with `runtime.SetAssetCache(cache)`. Required
dependencies fail submission; optional dependencies are skipped on error.

---

## Registry

```go
registry := adapter.NewAdapterRegistry()
if err := registry.Register(myAdapter); err != nil {
    log.Fatal(err)
}

// Lookup by ID or workload type.
adapterImpl, manifest, ok := registry.Get("com.example.my-adapter")
adapterImpl, manifest, err := registry.GetByWorkloadType("myapp-render")

// Enable/disable without unregistering.
registry.Disable("com.example.my-adapter")

// Introspection for dashboards.
all := registry.ListAll()          // includes disabled adapters
enabled := registry.ListEnabled()
stats := registry.Stats()
```

The registry is safe for concurrent use. `List` and `Get` only return enabled
adapters; `GetRegistration` and `ListAll` expose disabled ones for management
UIs.

---

## Workload Runtime

The runtime converts requests into plans, submits them through a
`WorkloadBridge`, monitors progress, and asks the adapter to aggregate results.

```go
type WorkloadBridge interface {
    CreatePlannedJob(ctx context.Context, plan WorkloadPlan) error
    GetJobProgress(ctx context.Context, jobID string) (JobProgress, bool, error)
    GetTaskResults(ctx context.Context, jobID string) ([]TaskResult, error)
    CancelJob(ctx context.Context, jobID string) error
}
```

The NEURON coordinator implements this interface with its existing scheduler;
there is no second queue. Runtime usage:

```go
runtime := adapter.NewWorkloadRuntime(bridge, registry)
runtime.SetPollInterval(500 * time.Millisecond)
runtime.SetAssetCache(cache)
runtime.Start()
defer runtime.Stop()

workloadID, err := runtime.SubmitWorkload(ctx, request)
status, ok := runtime.GetWorkloadStatus(workloadID)
result, ok := runtime.GetResult(workloadID)
err = runtime.CancelWorkload(ctx, workloadID)
workloads := runtime.ListWorkloads()
```

Workload states:

```
DISCOVERED â†’ VALIDATING â†’ QUEUED â†’ RUNNING â†’ AGGREGATING â†’ COMPLETED
                                                     â†˜ PARTIAL
                                                     â†˜ FAILED
                                                     â†˜ CANCELLED
```

`Partial` is terminal and means some tasks failed while others produced usable
output. Adapter panics during planning, validation, or aggregation are recovered
and reported as workload failures instead of crashing the coordinator.

---

## Coordinator HTTP API

The coordinator exposes adapters and workloads through the dashboard HTTP
server.

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/adapters` | List adapters with enabled state and capabilities |
| `GET` | `/api/adapters/{id}` | Manifest and registration details |
| `POST` | `/api/adapters/{id}/discover` | Run adapter discovery with an `ApplicationScope` body |
| `POST` | `/api/adapters/workloads` | Submit a `WorkloadRequest` |
| `GET` | `/api/workloads` | List workloads, newest first |
| `GET` | `/api/workloads/{id}` | Workload status and plan |
| `GET` | `/api/workloads/{id}/result` | Aggregated result (409 until complete) |
| `POST` | `/api/workloads/{id}/cancel` | Cancel an active workload |

Submission returns `202 Accepted` with `{"workload_id": "..."}`.

---

## Worker-Side Task Handlers

The SDK plans tasks; workers must be able to execute them. Implement the
existing worker handler interface:

```go
type MyTaskHandler struct{}

func (h *MyTaskHandler) Type() compute.TaskType {
    return compute.TaskType("myapp-render-task")
}

func (h *MyTaskHandler) Execute(ctx context.Context, payload []byte) ([]byte, error) {
    // Decode TaskDefinition.Payload, perform the work, return an opaque result.
}
```

Register the handler in the worker's `compute.Registry` and start the worker
with a matching supported task type:

```text
worker -task-type myapp-render-task
```

The bundled example at `examples/adapters/batch-text-analysis` registers its
handler in `cmd/worker/main.go` as a working reference. Out-of-tree adapters
currently need a worker build that links their handler; runtime plugin loading is
not part of M12.

---

## Example

`examples/adapters/batch-text-analysis` contains a complete adapter:

- Manifest and validation.
- Discovery of text-file workloads.
- One task per text file.
- Worker handler computing word, character, and line statistics.
- Result aggregation across tasks.
- CLI:`examples/adapters/batch-text-analysis/cmd/example-adapter`.

See [ADAPTER_DEVELOPMENT.md](ADAPTER_DEVELOPMENT.md) for a step-by-step guide and
[WORKLOAD_RUNTIME.md](WORKLOAD_RUNTIME.md) for the runtime contract.

---

## Security (M13)

### Adapter Trust & Registration
- **Trust Levels**: `Untrusted` (default) â†’ `Trusted` (admin-approved) â†’ `System` (built-in)
- **Explicit Trust**: Adapters cannot submit workloads until admin grants trust via dashboard
- **Permission Model**: 11 granular permissions; adapters declare `RequiredPermissions` in manifest
- **Enforcement**: Permissions checked at workload submission and task execution time

### Permission Model
```go
type AdapterPermission string

const (
    PermissionSubmitWorkloads         AdapterPermission = "submit_workloads"
    PermissionReadAppMetadata         AdapterPermission = "read_app_metadata"
    PermissionReadInputAssets         AdapterPermission = "read_input_assets"
    PermissionWriteOutputArtifacts    AdapterPermission = "write_output_artifacts"
    PermissionRemoteExecution         AdapterPermission = "remote_execution"
    PermissionRequestCPU              AdapterPermission = "request_cpu"
    PermissionRequestMemory           AdapterPermission = "request_memory"
    PermissionRequestGPU              AdapterPermission = "request_gpu"
    PermissionExecuteExternalProcess  AdapterPermission = "execute_external_process"
    PermissionNetworkAccess           AdapterPermission = "network_access"
    PermissionAdminOperations         AdapterPermission = "admin_operations"
)
```

### Manifest Security Fields
```go
type AdapterManifest struct {
    // ... existing fields ...
    RequiredPermissions []string `json:"required_permissions,omitempty"`
}
```

**Example:**
```go
Manifest: AdapterManifest{
    ID: "com.example.render-adapter",
    // ...
    RequiredPermissions: []string{
        security.PermissionSubmitWorkloads,
        security.PermissionReadInputAssets,
        security.PermissionRemoteExecution,
        security.PermissionRequestCPU,
        security.PermissionRequestMemory,
        security.PermissionRequestGPU,
    },
}
```

### Enforcement Points

1. **Workload Submission** (`/api/adapters/workloads`):
   - `PermissionSubmitWorkloads` required
   - Resource requirements validated against granted permissions
   - `PermissionReadInputAssets` required for `InputDependencies`

2. **Task Execution** (Worker):
   - `PermissionRequestCPU` checked for `ResourceNeeds.CPUCores > 0`
   - `PermissionRequestMemory` checked for `ResourceNeeds.MemoryBytes > 0`
   - `PermissionRequestGPU` checked for `ResourceNeeds.GPUCount > 0`
   - `PermissionExecuteExternalProcess` required for external process tasks
   - `PermissionNetworkAccess` required for network operations

3. **Asset Access**:
   - `read_input_assets` required for dependency resolution
   - `write_output_artifacts` required for result artifacts

### Trust Lifecycle
```
Register (Untrusted, Disabled)
    â†“ Admin review manifest
Trusted (Enabled, Permissions granted)
    â†“ Admin revokes trust
Untrusted (Disabled)
    â†“ Admin grants trust
Trusted
    â†“ Admin revokes certificate
Revoked (Cannot register)
```

### Default Permissions for New Trusted Adapters
```go
DefaultPermissions = {
    submit_workloads,
    read_input_assets,
    read_app_metadata,
    remote_execution,
    request_cpu,
    request_memory,
}
```
Configurable via `PermissionManager.SetDefaultPermissions()`.

### Security Best Practices for Adapter Authors
1. **Declare minimal permissions** â€” Only request what the adapter actually needs
2. **Validate inputs** â€” Never trust task payloads; schema-validate all config
3. **Limit resource requests** â€” Request only what tasks genuinely need
4. **Handle cancellation** â€” Respect `context.Context` cancellation in all methods
5. **Audit logging** â€” All permission checks and enforcement actions are logged

### Limitations (M12 + M13)
- Workload runtime state is in memory; after a coordinator restart the tasks
  continue but adapter aggregation is not automatically resumed.
- Per-task resource requirements are validated but not enforced by scheduler.
- Task dependency graphs are validated but not gated at execution time.
- Dynamic loading of external adapter binaries is not implemented; adapters are
  compiled into the coordinator and worker builds.
- Assets are verified by digest but there is no garbage collection or quota
  management yet.
- In-process adapters have full Go privileges; no sandbox isolation.
- The race detector cannot run in the current Windows build environment because
  no 64-bit GCC toolchain is installed. Race-sensitive tests are reported as
  skipped, not passed.

