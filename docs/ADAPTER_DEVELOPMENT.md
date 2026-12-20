# Adapter Development Guide

**Status:** Implemented (M12)
**Applies to:** `github.com/neuron/pkg/adapter` API version 1

This guide walks through building a NEURON application adapter: the small Go
package that turns an application's work into NEURON tasks and turns task results
back into application output. The bundled
[`examples/adapters/batch-text-analysis`](../examples/adapters/batch-text-analysis)
adapter is the reference implementation for every step.

---

## 1. Decide What Can Be Distributed

An adapter is application-specific engineering, not a generic packager. Before
writing code, answer:

- **What is the unit of work?** A file, a frame, a tile, a sample batch, a
  shard of a dataset, a record range.
- **Are units independent?** NEURON schedules tasks in parallel and retries them
  individually. Units that mutate shared state need extra design.
- **Where do inputs live?** Local files, a URL, or generated data. Every input
  that workers need must be referenced by the plan (see section 6).
- **How do results combine?** Sum, merge, image assembly, frequency tables, or
  an ordered list. If no meaningful merge exists, the adapter can return each
  task's result as a list.
- **What worker capability is required?** Task type, CPU, memory, OS, GPU.

If the application cannot expose independent units, NEURON cannot currently
distribute it; do not wrap the whole application as one task and call it
distributed.

---

## 2. Create the Adapter Package

Adapters are normal Go packages. Keep the package importable so both the
coordinator and the worker can link it:

```text
my-adapter/
â”œâ”€â”€ go.mod
â”œâ”€â”€ adapter.go        // ApplicationAdapter implementation
â”œâ”€â”€ manifest.go       // manifest construction
â””â”€â”€ cmd/
    â””â”€â”€ my-adapter/
        â””â”€â”€ main.go   // optional plan/submit CLI
```

`go.mod`:

```go
module example.com/my-adapter

go 1.26.0

require github.com/NEURON v0.0.0

replace github.com/NEURON => ../path/to/neuron
```

A `replace` is appropriate while the SDK is versioned with the main repository.
Once the SDK has tagged releases, depend on a normal semantic version.

---

## 3. Implement the Manifest

The manifest is the adapter's stable identity. The ID is reverse-DNS and must
not change between releases; the version changes when behavior changes.

```go
// manifest.go
package myadapter

import "github.com/neuron/pkg/adapter"

const (
    AdapterID    = "com.example.my-adapter"
    WorkloadType = "myapp-render"
    TaskType     = "myapp-render-task"
)

func Manifest() adapter.AdapterManifest {
    return adapter.AdapterManifest{
        ID:          AdapterID,
        Name:        "MyApp Render Adapter",
        Version:     "1.0.0",
        APIVersion:  adapter.AdapterAPIVersion,
        Description: "Distributes frame rendering for MyApp",
        Publisher:   "Example Corp",
        SupportedOS:   []string{"windows", "linux", "darwin"},
        SupportedArch: []string{"amd64", "arm64"},
        SupportedWorkloadTypes: []string{WorkloadType},
        SupportsDiscovery:   true,
        SupportsAggregation: true,
        RequiredCapabilities: []adapter.AdapterCapability{
            adapter.CapabilityDependencies,
        },
    }
}
```

Validation happens on registration. A manifest with a newer `APIVersion` than
the coordinator supports is rejected deliberately so old coordinators never
misinterpret a new contract.

---

## 4. Implement `ApplicationAdapter`

Embed `adapter.BaseAdapter` to get default implementations, then override what
you need.

```go
// adapter.go
package myadapter

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/neuron/pkg/adapter"
)

type Adapter struct {
    adapter.BaseAdapter
    manifest adapter.AdapterManifest
}

func NewAdapter() *Adapter {
    return &Adapter{manifest: Manifest()}
}

func (a *Adapter) Manifest() adapter.AdapterManifest { return a.manifest }

// OptionalCapabilities advertises what the adapter actually implements.
func (a *Adapter) OptionalCapabilities() []adapter.AdapterCapability {
    return []adapter.AdapterCapability{
        adapter.CapabilityDiscovery,
        adapter.CapabilityPlanning,
        adapter.CapabilityAggregation,
        adapter.CapabilityDependencies,
    }
}
```

### Discovery (optional)

Discovery proposes work the user may choose to submit. It receives an
`ApplicationScope` and must not start computing.

```go
func (a *Adapter) Discover(ctx context.Context, scope adapter.ApplicationScope) ([]adapter.DiscoveredWorkload, error) {
    return []adapter.DiscoveredWorkload{{
        WorkloadID:   "render-scene-001",
        AdapterID:    a.manifest.ID,
        WorkloadType: WorkloadType,
        Name:         "Render: demo scene",
        Description:  "100 frames at 1920x1080",
        EstimatedTasks: 100,
        Config: map[string]any{
            "scene": `D:\Projects\demo\scene.blend`,
            "frame_start": 1,
            "frame_end":   100,
        },
    }}, nil
}
```

Discovery failures are surfaced to the caller; they do not crash the
coordinator.

### Planning

`Plan` converts a `WorkloadRequest` into explicit tasks. Validate the request
first: a clear error during planning is better than 500 failed tasks.

```go
type renderConfig struct {
    Scene       string `json:"scene"`
    FrameStart  int    `json:"frame_start"`
    FrameEnd    int    `json:"frame_end"`
    OutputDir   string `json:"output_dir"`
}

func (a *Adapter) Plan(ctx context.Context, request adapter.WorkloadRequest) (adapter.WorkloadPlan, error) {
    raw, err := json.Marshal(request.Config)
    if err != nil {
        return adapter.WorkloadPlan{}, fmt.Errorf("encode config: %w", err)
    }
    var config renderConfig
    if err := json.Unmarshal(raw, &config); err != nil {
        return adapter.WorkloadPlan{}, fmt.Errorf("decode config: %w", err)
    }
    if config.Scene == "" || config.FrameEnd < config.FrameStart {
        return adapter.WorkloadPlan{}, fmt.Errorf("invalid render configuration")
    }

    plan := adapter.WorkloadPlan{
        WorkloadID:   request.WorkloadID,
        AdapterID:    a.manifest.ID,
        WorkloadType: request.WorkloadType,
        JobConfig: adapter.JobConfig{
            JobType:     WorkloadType,
            Priority:    request.Priority,
            ShareWeight: request.ShareWeight,
        },
        AggregationStrategy: "merge",
    }

    for frame := config.FrameStart; frame <= config.FrameEnd; frame++ {
        payload, err := json.Marshal(map[string]any{
            "scene":      config.Scene,
            "frame":      frame,
            "output_dir": config.OutputDir,
        })
        if err != nil {
            return adapter.WorkloadPlan{}, err
        }
        plan.Tasks = append(plan.Tasks, adapter.TaskDefinition{
            TaskID:   fmt.Sprintf("%s-frame-%d", request.WorkloadID, frame),
            TaskType: TaskType,
            Payload:  payload,
            ResourceNeeds: adapter.ResourceRequirements{
                CPUCores:    1,
                MemoryBytes: 1024 * 1024 * 1024,
            },
            RetryPolicy: adapter.RetryPolicy{MaxRetries: 2},
        })
    }
    return plan, nil
}
```

Rules:

- Task IDs must be unique inside the plan.
- Payloads are opaque bytes owned by your adapter. JSON is convenient and
  debuggable; binary is allowed.
- `MaxRetries` becomes `MaxAttempts = MaxRetries + 1` in the coordinator.
- Do not create a queue, goroutine scheduler, or lease in the adapter. The
  runtime and coordinator own execution.
- Resource needs are validated and recorded in M12 but not yet enforced per
  task; see [ADAPTER_SDK.md](ADAPTER_SDK.md#limitations-m12).

### Validation

`Validate` is the last line of defense before submission. It runs after the
generic plan validation, so focus on application semantics.

```go
func (a *Adapter) Validate(ctx context.Context, plan adapter.WorkloadPlan) error {
    if plan.WorkloadType != WorkloadType {
        return fmt.Errorf("unsupported workload type %q", plan.WorkloadType)
    }
    for _, task := range plan.Tasks {
        if task.TaskType != TaskType {
            return fmt.Errorf("task %s has unexpected type %q", task.TaskID, task.TaskType)
        }
    }
    return nil
}
```

### Aggregation

`AggregateResults` runs once per workload after all tasks reach a terminal
state. It receives completed, failed, and cancelled results, so decide what
"success" means explicitly.

```go
type taskOutput struct {
    Frame      int    `json:"frame"`
    OutputPath string `json:"output_path"`
}

func (a *Adapter) AggregateResults(ctx context.Context, plan adapter.WorkloadPlan, results []adapter.TaskResult) (adapter.ApplicationResult, error) {
    output := adapter.ApplicationResult{
        WorkloadID: plan.WorkloadID,
        Status:     adapter.ApplicationResultStatusCompleted,
        CompletedAt: time.Now(),
    }

    frames := make([]taskOutput, 0, len(results))
    for _, result := range results {
        if result.Status != adapter.TaskResultStatusCompleted {
            output.Status = adapter.ApplicationResultStatusPartial
            output.Errors = append(output.Errors, adapter.TaskError{
                TaskID:  result.TaskID,
                Message: result.Error,
            })
            continue
        }
        var decoded taskOutput
        if err := json.Unmarshal(result.Result, &decoded); err != nil {
            return adapter.ApplicationResult{}, fmt.Errorf("decode %s: %w", result.TaskID, err)
        }
        frames = append(frames, decoded)
    }
    if len(frames) == 0 {
        output.Status = adapter.ApplicationResultStatusFailed
    }

    output.AggregatedOutput, _ = json.Marshal(map[string]any{"frames": frames})
    output.Statistics.TotalTasks = len(results)
    output.Statistics.CompletedTasks = len(frames)
    output.Statistics.FailedTasks = len(results) - len(frames)
    return output, nil
}
```

Use `adapter.ApplicationResultStatusPartial` when usable output exists but some
tasks failed. NEURON treats `PARTIAL` as terminal and still serves the result.

### State callbacks (optional)

```go
func (a *Adapter) OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState adapter.WorkloadState) error {
    log.Printf("workload %s: %s -> %s", workloadID, oldState, newState)
    return nil
}
```

Callbacks are best effort. A returned error or panic is logged and does not
change the workload outcome.

---

## 5. Implement the Worker Task Handler

Planning is only half an adapter. A worker must be able to execute each task.
Implement the existing handler interface from `internal/compute`:

```go
package myadapter

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/neuron/internal/compute"
)

type RenderTaskHandler struct{}

func NewRenderTaskHandler() *RenderTaskHandler { return &RenderTaskHandler{} }

func (h *RenderTaskHandler) Type() compute.TaskType {
    return compute.TaskType(TaskType)
}

func (h *RenderTaskHandler) Execute(ctx context.Context, payload []byte) ([]byte, error) {
    var input struct {
        Scene     string `json:"scene"`
        Frame     int    `json:"frame"`
        OutputDir string `json:"output_dir"`
    }
    if err := json.Unmarshal(payload, &input); err != nil {
        return nil, fmt.Errorf("decode task payload: %w", err)
    }

    // Launch the application, wait for completion, and verify its output.
    // Respect ctx cancellation so lease loss aborts work.
    outputPath, err := renderFrame(ctx, input.Scene, input.Frame, input.OutputDir)
    if err != nil {
        return nil, err
    }
    return json.Marshal(map[string]any{"frame": input.Frame, "output_path": outputPath})
}
```

Long-running handlers should implement
`compute.CheckpointableTaskHandler` when the work can resume safely. Pi's
implementation in `internal/compute/pi/pi.go` is the reference. Never write
checkpoint state that cannot be validated against the task payload.

Because the task handler interface lives under `internal/`, worker builds must
link the handler. Out-of-tree adapters currently need a custom worker build;
dynamic plugin loading is not part of M12.

---

## 6. Inputs and Assets

If workers need file inputs, declare them in the plan instead of assuming a
shared filesystem:

```go
plan.InputDependencies = []adapter.InputDependency{
    {
        Name:      "scene",
        Path:      `assets/scene.blend`, // relative to the configured asset base dir
        SHA256:    "2f...64-hex-chars",
        SizeBytes: 52428800,
        Required:  true,
    },
}
```

At submission the runtime can resolve dependencies through an `AssetCache`:

```go
cache, err := adapter.NewAssetCache(
    `D:\neuron-cache`,
    adapter.WithAssetBaseDir(`D:\Projects\demo`),
)
if err != nil {
    return err
}
runtime.SetAssetCache(cache)
```

Resolved content-addressed paths are recorded in
`ActiveWorkload.ResolvedAssets`; your task payload should reference the
dependency logically (by name or position), not by a coordinator-local path.
A production worker integration will need a distribution step before execution;
M12 verifies and caches assets on the coordinator.

For adapters that do not yet use the asset cache, either use network-accessible
paths or place inputs on workers through your own provisioning process. Be
explicit about this in the adapter's documentation.

---

## 7. Register the Adapter and Handler

Coordinator (`cmd/coordinator/main.go` in this repository):

```go
if err := coord.RegisterAdapter(myadapter.NewAdapter()); err != nil {
    log.Fatal().Err(err).Msg("register adapter")
}
```

Worker (`cmd/worker/main.go`):

```go
computeRegistry.Register(myadapter.NewRenderTaskHandler())
```

The worker's supported task types must include the adapter task type. In this
repository the example is wired for demonstration; production deployments may
prefer a dedicated worker build with only the handlers they need.

---

## 8. Submit and Observe

Through HTTP:

```json
POST /api/adapters/workloads
{
  "workload_id": "render-demo-001",
  "adapter_id": "com.example.my-adapter",
  "workload_type": "myapp-render",
  "config": {
    "scene": "D:\\Projects\\demo\\scene.blend",
    "frame_start": 1,
    "frame_end": 100,
    "output_dir": "D:\\Projects\\demo\\out"
  },
  "priority": 5,
  "share_weight": 2
}
```

Response: `202 Accepted` with `{"workload_id": "render-demo-001"}`.

Poll:

```text
GET /api/workloads/render-demo-001
GET /api/workloads/render-demo-001/result
```

The result endpoint returns `409 Conflict` until aggregation finishes. The
dashboard's **Workload Integrations** section shows the adapter catalog and live
workloads.

The bundled CLI demonstrates both paths:

```powershell
go run ./examples/adapters/batch-text-analysis/cmd/example-adapter -dir ./examples/adapters/batch-text-analysis/sample_data
go run ./examples/adapters/batch-text-analysis/cmd/example-adapter -mode submit -dir ./examples/adapters/batch-text-analysis/sample_data -coordinator http://127.0.0.1:8080
```

---

## 9. Test Your Adapter

At minimum:

1. **Manifest test** â€” validates, and ID/version are stable.
2. **Plan test** â€” expected task count, unique IDs, payload round-trip.
3. **Validation test** â€” rejects bad configuration with useful errors.
4. **Aggregation test** â€” completed, partial, and all-failed inputs.
5. **Handler test** â€” executes a representative payload without global state.
6. **End-to-end test** â€” register the adapter with a coordinator, register
   logical workers, lease tasks, submit results, poll, and assert the
   aggregated output. `tests/integration/adapter_workload_test.go` is the
   template.

Adapters must be safe for concurrent `Plan` and `AggregateResults` calls. Do not
keep mutable per-workload state on the adapter struct; derive it from the plan
and results.

---

## 10. Checklist

- [ ] Work unit is independent and meaningful.
- [ ] Manifest ID is reverse-DNS and unique; version bumped on behavior change.
- [ ] `APIVersion` is set to `adapter.AdapterAPIVersion`.
- [ ] Plan validates configuration before generating tasks.
- [ ] Task IDs are unique; task types match registered worker handlers.
- [ ] Retry policy is appropriate; tasks are idempotent or safe to retry.
- [ ] Aggregation handles completed, failed, partial, and empty result sets.
- [ ] Long handlers honor context cancellation.
- [ ] Required inputs are declared as dependencies or provisioned explicitly.
- [ ] Adapter has no queue, lease, or scheduler of its own.
- [ ] Unit and end-to-end tests cover the paths above.
- [ ] Documentation states what the adapter can and cannot distribute.

---

## Related Documentation

- [ADAPTER_SDK.md](ADAPTER_SDK.md) â€” SDK types, validation rules, HTTP API.
- [WORKLOAD_RUNTIME.md](WORKLOAD_RUNTIME.md) â€” runtime lifecycle and bridge.
- [WORKLOAD_ARCHITECTURE.md](WORKLOAD_ARCHITECTURE.md) â€” overall execution model.
- [APPLICATION_INTEGRATIONS.md](APPLICATION_INTEGRATIONS.md) â€” integration catalog
  and per-application plans.

