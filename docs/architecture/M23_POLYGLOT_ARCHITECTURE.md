# M23 Polyglot Architecture

**Date**: December 20, 2026  
**Milestone**: M23 - Polyglot Runtime, Security & Fault-Tolerant Execution  
**Status**: IN PROGRESS (Foundation Complete)

---

## Overview

NEURON M23 introduces a polyglot execution architecture that enables the platform to use appropriate programming languages for different responsibilities while maintaining a unified execution model.

---

## Architecture Principles

1. **Language Responsibility**: Each language is used where its strengths provide measurable value
2. **Unified Execution Contract**: All runtimes follow the same execution interface
3. **Backward Compatibility**: Existing Go, Python, Blender, FFmpeg workloads continue unchanged
4. **Security First**: Every runtime follows security policies; violations fail closed
5. **Graceful Degradation**: Missing runtimes don't break existing functionality

---

## Component Architecture

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚                     NEURON CONTROL PLANE (Go)                     â”‚
â”‚  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â” â”‚
â”‚  â”‚ Coordinator â”‚  â”‚ Scheduler    â”‚  â”‚ Runtime Registry       â”‚ â”‚
â”‚  â”‚  - Jobs     â”‚  â”‚  - Fair-shareâ”‚  â”‚  - Capability Discoveryâ”‚ â”‚
â”‚  â”‚  - Workers  â”‚  â”‚  - Priority  â”‚  â”‚  - Health Checks       â”‚ â”‚
â”‚  â”‚  - Leases   â”‚  â”‚  - Matching  â”‚  â”‚  - Selection           â”‚ â”‚
â”‚  â”‚  - Recovery â”‚  â”‚  - Leasing   â”‚  â”‚  - Failover            â”‚ â”‚
â”‚  â””â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”˜  â””â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”˜  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜ â”‚
â”‚         â”‚                â”‚                      â”‚              â”‚
â”‚         â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”´â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜              â”‚
â”‚                          â”‚                                      â”‚
â”‚                    gRPC / Protocol Buffers                      â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                           â”‚
         â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
         â”‚                 â”‚                 â”‚
         â–¼                 â–¼                 â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â” â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â” â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚  Go Worker     â”‚ â”‚  Python Worker â”‚ â”‚  Rust Worker   â”‚
â”‚  (Legacy +     â”‚ â”‚  (AI/ML)       â”‚ â”‚  (Native)      â”‚
â”‚   New)         â”‚ â”‚                â”‚ â”‚                â”‚
â”‚                â”‚ â”‚                â”‚ â”‚                â”‚
â”‚ Implements:    â”‚ â”‚ Implements:    â”‚ â”‚ Implements:    â”‚
â”‚  - TaskExecutorâ”‚ â”‚  - TaskExecutorâ”‚ â”‚  - TaskExecutorâ”‚
â”‚  - Go runtime  â”‚ â”‚  - AI inferenceâ”‚ â”‚  - JSON-lines  â”‚
â”‚  - Mandelbrot  â”‚ â”‚  - ONNX/PT/TF  â”‚ â”‚    protocol    â”‚
â”‚  - Pi calc     â”‚ â”‚                â”‚ â”‚  - Vector ops  â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜ â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜ â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

---

## Execution Runtimes

### Go Runtime (Primary)

**Role**: Control plane, legacy workloads, coordination

**Task Types**:
- `monte_carlo_pi` - Monte Carlo Pi estimation
- `mandelbrot` - Mandelbrot tile rendering
- `batch-text-analysis-task` - Text analysis

**Implementation**: `internal/execution/go_executor.go`

**Status**: âœ… COMPLETE (existing)

---

### Python Runtime (AI/ML)

**Role**: AI inference, machine learning, data processing

**Task Types**:
- `python_script` - General Python execution
- `python_batch` - Batch processing
- `python_ai_inference` - Single AI inference
- `python_ai_inference_distributed` - Distributed AI inference
- `python_ml_train` - ML training
- `python_data_processing` - Data processing

**Implementation**: `internal/execution/python_executor.go`

**Status**: âœ… COMPLETE (M19-M22)

---

### Rust Runtime (Native Execution)

**Role**: Memory-safe native computation, performance-critical workloads

**Task Types**:
- `rust_vector_sum` - Vector summation
- `rust_vector_dot` - Vector dot product
- `rust_vector_scale` - Vector scaling

**Implementation**: 
- Runtime: `runtimes/rust/src/main.rs`
- Go bridge: `internal/execution/rust_executor.go`

**Status**: âœ… FOUNDATION COMPLETE (M23)

**Protocol**: JSON-lines over stdin/stdout (version 1)

---

### Blender Runtime (3D Rendering)

**Role**: Distributed 3D rendering

**Task Types**:
- `blender_render_frame` - Frame-based rendering
- `blender_render_tile` - Tile-based rendering

**Implementation**: `internal/execution/blender_executor.go`

**Status**: âœ… COMPLETE (M20)

---

### FFmpeg Runtime (Video Processing)

**Role**: Distributed video/audio processing

**Task Types**:
- `ffmpeg_transcode` - Video transcoding
- `ffmpeg_video_segment` - Video segmentation
- `ffmpeg_audio_process` - Audio processing
- `ffmpeg_probe` - Media inspection
- `ffmpeg_concat` - Video concatenation

**Implementation**: `internal/execution/ffmpeg_executor.go`

**Status**: âœ… COMPLETE (M21)

---

## Runtime Registry

The Runtime Registry provides centralized runtime discovery, health checking, and selection.

### Capabilities

| Capability | Description |
|------------|-------------|
| Discovery | Detect available runtimes on worker |
| Health Check | Verify runtime is functional |
| Capability Reporting | Report supported task types |
| Version Tracking | Track runtime versions |
| Failover | Select alternative runtime on failure |

### Registration Flow

```
Worker Start
    â”‚
    â–¼
Discover Runtimes (Go, Python, Rust, Blender, FFmpeg)
    â”‚
    â–¼
Health Check Each Runtime
    â”‚
    â–¼
Build RuntimeCapability List
    â”‚
    â–¼
Register with Coordinator (gRPC)
    â”‚
    â–¼
Worker Ready for Task Assignment
```

---

## Local Runtime Protocol

For the Go-to-Rust process bridge, NEURON uses a bounded JSON-lines protocol.

### Protocol Version: 1

### Request Format
```json
{
  "version": 1,
  "request_id": "task-123",
  "operation": "rust_vector_sum",
  "payload": {
    "values": [1.0, 2.0, 3.0]
  }
}
```

### Response Format
```json
{
  "version": 1,
  "request_id": "task-123",
  "status": "success",
  "result": {
    "sum": 6.0,
    "count": 3
  },
  "error": null
}
```

### Security Constraints
- Maximum request size: 10 MB
- Maximum response size: 10 MB
- No shell interpolation
- Controlled environment variables
- Timeout enforcement
- Cancellation support

---

## Error Classification

All execution errors are classified into standard categories for recovery decisions.

### Error Categories

| Category | Retry Eligible | Recovery Level |
|----------|----------------|----------------|
| RUNTIME_UNAVAILABLE | No | Safe Failure |
| RUNTIME_CRASH | Yes | Process Restart |
| WORKER_UNAVAILABLE | Yes | Worker Failover |
| RESOURCE_EXHAUSTED | Yes | Worker Failover |
| INPUT_INVALID | No | Safe Failure |
| OUTPUT_INVALID | Yes | Process Restart |
| ASSET_INTEGRITY_FAILURE | No | Safe Failure |
| TIMEOUT | Yes | Process Restart |
| CANCELLED | No | None |
| CAPABILITY_MISMATCH | No | Worker Failover |
| SECURITY_VIOLATION | No | Safe Failure (FAIL CLOSED) |
| INTERNAL_ERROR | No | Safe Failure |

### Recovery Levels

1. **Level 1 - Process Recovery**: Restart eligible failed executor processes
2. **Level 2 - Worker Failover**: Reassign tasks to other compatible workers
3. **Level 3 - Runtime Failover**: Use compatible alternative runtime
4. **Level 4 - Graceful Degradation**: Preserve successful outputs, continue unaffected workloads
5. **Level 5 - Safe Failure**: Stop affected task, report problem clearly

---

## Security Architecture

### Process Isolation

Each runtime executes in a separate process:
- No shared memory between runtimes
- Controlled environment variables
- Timeout enforcement
- Cancellation support

### Security Policies

1. **Fail Closed**: Security violations never trigger insecure fallback
2. **Least Privilege**: Runtimes receive only necessary resources
3. **Input Validation**: All inputs validated before execution
4. **Output Verification**: All outputs verified after execution
5. **Asset Integrity**: SHA256 verification for all assets

### Runtime-Specific Security

| Runtime | Security Measures |
|---------|-------------------|
| Go | Memory safe, garbage collected |
| Python | Static runner, no code interpolation, custom modules disabled |
| Rust | Memory safe, no external dependencies, bounded protocol |
| Blender | Process isolation, controlled arguments |
| FFmpeg | Process isolation, controlled arguments |

---

## Backward Compatibility

### Preserved Functionality

- All M1-M22 workloads continue unchanged
- Existing Go workloads (Pi, Mandelbrot) unaffected
- Python AI inference unchanged
- Blender rendering unchanged
- FFmpeg processing unchanged

### Migration Path

No migration required. Rust runtime is additive:
- Workers without Rust continue operating normally
- Rust tasks only assigned to workers with Rust runtime
- No breaking changes to existing APIs

---

## Implementation Status

### M23 Foundation (COMPLETE)

- [x] Language evaluation matrix
- [x] Rust runtime scaffold
- [x] JSON-lines protocol
- [x] Go RustExecutor bridge
- [x] Error classification
- [x] Runtime registry integration
- [x] Worker capability discovery
- [x] Unit tests

### M23 Future Work (NOT IMPLEMENTED)

- [ ] Runtime selection based on measured performance
- [ ] Circuit breakers for failing runtimes
- [ ] Cross-runtime task migration
- [ ] WebAssembly plugin isolation
- [ ] C/C++ runtime integration
- [ ] Dashboard runtime monitoring
- [ ] Physical multi-machine validation

---

## References

- M23 Language Evaluation: `M23_LANGUAGE_EVALUATION.md`
- M23 Execution Contract: `M23_EXECUTION_CONTRACT.md`
- M23 Recovery Design: `M23_RECOVERY_DESIGN.md`
- M23 Security Architecture: `M23_SECURITY_ARCHITECTURE.md`
- M23 Runtime Selection: `M23_RUNTIME_SELECTION.md`
- M23 Acceptance Criteria: `M23_ACCEPTANCE_CRITERIA.md`

