# M23 Runtime Selection Design

**Date**: December 20, 2026  
**Milestone**: M23 - Polyglot Runtime, Security & Fault-Tolerant Execution  
**Status**: IN PROGRESS (Foundation Complete)

---

## Overview

NEURON M23 introduces a runtime selection layer that considers multiple factors when assigning tasks to workers. This document describes the selection criteria, compatibility requirements, and selection rules.

---

## Design Principles

1. **Compatibility First**: Reject incompatible runtimes before considering performance
2. **Health-Based**: Only select healthy, available runtimes
3. **Deterministic**: Selection rules are deterministic and reproducible
4. **No Speculative Complexity**: Simple rules initially; ML-based selection is future work
5. **Honest Selection**: Record selection reasons for auditing

---

## Selection Criteria (Priority Order)

### 1. Workload Compatibility (Mandatory)

The runtime must support the required task type:

```
TaskType âˆˆ Runtime.SupportedTaskTypes
```

**Implementation**: `ExecutorRegistry.Get(taskType)` returns compatible executor

**Failure**: Task not assignable to this runtime

---

### 2. Runtime Health (Mandatory)

The runtime must pass health checks:

```
Runtime.HealthCheck() == SUCCESS
```

**Implementation**: Worker performs health check at startup and periodically

**Failure**: Runtime not advertised in capabilities

---

### 3. Protocol Compatibility (Mandatory)

Protocol versions must match:

```
Task.ProtocolVersion âˆˆ Runtime.SupportedProtocolVersions
```

**Implementation**: Protocol version validated in request/response

**Failure**: Task rejected with protocol mismatch error

---

### 4. Operating System (Mandatory)

Runtime must support the worker's OS:

```
Worker.OS âˆˆ Runtime.SupportedOS
```

**Implementation**: Capability registration includes OS support

**Failure**: Runtime not available on this OS

---

### 5. CPU Architecture (Mandatory)

Runtime must support the worker's architecture:

```
Worker.Arch âˆˆ Runtime.SupportedArch
```

**Implementation**: Capability registration includes architecture support

**Failure**: Runtime not available on this architecture

---

### 6. CPU Requirements

Runtime must meet minimum CPU requirements:

```
Worker.CPUCores >= Task.ResourceNeeds.CPUCores
```

**Implementation**: Worker capability reporting includes CPU cores

**Failure**: Task not assignable due to insufficient CPU

---

### 7. Available RAM

Worker must have sufficient available memory:

```
Worker.AvailableMemory >= Task.ResourceNeeds.MemoryBytes
```

**Implementation**: Worker heartbeat reports available memory

**Failure**: Task not assignable due to insufficient memory

---

### 8. GPU Requirements

If task requires GPU, worker must have compatible GPU:

```
Task.RequiresGPU â†’ Worker.HasGPU && Worker.GPUCompatible
```

**Implementation**: Worker capability reporting includes GPU info

**Failure**: Task not assignable due to missing GPU

---

### 9. Execution Provider

For AI inference, execution provider must be available:

```
Task.RequestedProvider âˆˆ Worker.AvailableProviders
```

**Implementation**: Python runtime reports available execution providers

**Failure**: Task may fall back to CPU or fail (strict GPU mode)

---

### 10. Dependency Availability

Required dependencies must be installed:

```
Task.RequiredDependencies âŠ† Worker.InstalledDependencies
```

**Implementation**: Worker capability reporting includes installed packages

**Failure**: Task not assignable due to missing dependencies

---

### 11. Security Policy

Runtime must satisfy security requirements:

```
Task.SecurityPolicy âŠ† Runtime.SecurityCapabilities
```

**Implementation**: Security policy validation

**Failure**: Task not assignable due to security requirements

---

### 12. Historical Performance (Future)

**Status**: NOT IMPLEMENTED in M23 foundation

**Planned**: Track historical execution times per runtime/worker combination

**Use**: Prefer faster runtimes based on actual measurements

**Important**: Do not assume Rust is always faster than Go or C++. Use actual benchmark data.

---

## Selection Algorithm

### Current Implementation (M23 Foundation)

```
1. Filter workers by task type compatibility
2. Filter workers by runtime health
3. Filter workers by resource requirements
4. Select worker with lowest virtual runtime (fair-share)
5. Assign task to selected worker
```

### Future Implementation (Post-M23)

```
1. Filter runtimes by workload compatibility
2. Filter runtimes by health status
3. Filter runtimes by protocol compatibility
4. Filter runtimes by OS/architecture
5. Filter runtimes by resource requirements
6. Filter runtimes by GPU requirements
7. Filter runtimes by security policy
8. Rank remaining runtimes by:
   a. Historical performance (if available)
   b. Current load
   c. Resource efficiency
9. Select highest-ranked runtime
10. Record selection reason
```

---

## Selection Reason Recording

### Reason Format

```json
{
  "task_id": "task-123",
  "selected_runtime": "rust",
  "selected_worker": "worker-2",
  "reason": "compatible runtime with available resources",
  "rejected_runtimes": [
    {
      "runtime": "python",
      "reason": "task type not supported"
    },
    {
      "runtime": "go",
      "reason": "task type not supported"
    }
  ],
  "timestamp": "2026-12-20T12:00:00Z"
}
```

### Recorded Information

- Selected runtime and worker
- Selection reason
- Rejected runtimes and reasons
- Timestamp

---

## Runtime Compatibility Matrix

### Task Type â†’ Runtime Mapping

| Task Type | Go | Python | Rust | Blender | FFmpeg |
|-----------|----|--------|------|---------|--------|
| monte_carlo_pi | âœ… | âŒ | âŒ | âŒ | âŒ |
| mandelbrot | âœ… | âŒ | âŒ | âŒ | âŒ |
| batch-text-analysis-task | âœ… | âŒ | âŒ | âŒ | âŒ |
| python_script | âŒ | âœ… | âŒ | âŒ | âŒ |
| python_batch | âŒ | âœ… | âŒ | âŒ | âŒ |
| python_ai_inference | âŒ | âœ… | âŒ | âŒ | âŒ |
| python_ai_inference_distributed | âŒ | âœ… | âŒ | âŒ | âŒ |
| python_ml_train | âŒ | âœ… | âŒ | âŒ | âŒ |
| python_data_processing | âŒ | âœ… | âŒ | âŒ | âŒ |
| rust_vector_sum | âŒ | âŒ | âœ… | âŒ | âŒ |
| rust_vector_dot | âŒ | âŒ | âœ… | âŒ | âŒ |
| rust_vector_scale | âŒ | âŒ | âœ… | âŒ | âŒ |
| blender_render_frame | âŒ | âŒ | âŒ | âœ… | âŒ |
| blender_render_tile | âŒ | âŒ | âŒ | âœ… | âŒ |
| ffmpeg_transcode | âŒ | âŒ | âŒ | âŒ | âœ… |
| ffmpeg_video_segment | âŒ | âŒ | âŒ | âŒ | âœ… |
| ffmpeg_audio_process | âŒ | âŒ | âŒ | âŒ | âœ… |
| ffmpeg_probe | âŒ | âŒ | âŒ | âŒ | âœ… |
| ffmpeg_concat | âŒ | âŒ | âŒ | âŒ | âœ… |

---

## Failover Behavior

### Runtime Unavailable

When a runtime is unavailable:

1. Task not assignable to that runtime
2. Task queued for compatible runtime
3. No automatic fallback to incompatible runtime

### Worker Unavailable

When a worker is unavailable:

1. Lease expires
2. Task requeued
3. Task assigned to different compatible worker
4. No automatic fallback to incompatible runtime

### Resource Exhaustion

When resources are exhausted:

1. Task not assignable due to resource requirements
2. Task queued for worker with sufficient resources
3. No automatic resource limit reduction

---

## Implementation Status

### M23 Foundation (COMPLETE)

- [x] Task type compatibility filtering
- [x] Runtime health checking
- [x] Resource requirement filtering
- [x] Worker capability reporting
- [x] Executor registry integration

### M23 Future Work (NOT IMPLEMENTED)

- [ ] Historical performance tracking
- [ ] Runtime ranking by performance
- [ ] Selection reason recording
- [ ] Circuit breakers for failing runtimes
- [ ] Cross-runtime task migration

---

## Testing Requirements

### Unit Tests

- [x] Task type compatibility
- [x] Resource requirement filtering
- [x] Runtime health checking

### Integration Tests (Future)

- [ ] Multi-runtime selection
- [ ] Failover behavior
- [ ] Resource exhaustion handling

### Not Tested (M23 Foundation)

- [ ] Historical performance selection
- [ ] Multi-machine runtime selection

---

## References

- M23 Polyglot Architecture: `M23_POLYGLOT_ARCHITECTURE.md`
- M23 Execution Contract: `M23_EXECUTION_CONTRACT.md`
- M23 Recovery Design: `M23_RECOVERY_DESIGN.md`
- M23 Security Architecture: `M23_SECURITY_ARCHITECTURE.md`

