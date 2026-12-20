# M23 Universal Execution Contract

**Date**: December 20, 2026  
**Milestone**: M23 - Polyglot Runtime, Security & Fault-Tolerant Execution  
**Status**: IN PROGRESS (Foundation Complete)

---

## Overview

The Universal Execution Contract defines the common interface that all NEURON execution runtimes must implement. This enables language-independent task execution while maintaining consistency and compatibility.

---

## Contract Interface

### TaskExecutor Interface (Go)

All Go-based executors implement the `TaskExecutor` interface:

```go
type TaskExecutor interface {
    // Execute runs a task and returns the result.
    // The executor must respect context cancellation and deadlines.
    Execute(ctx context.Context, req *ExecutionRequest) (*TaskExecutionResult, error)

    // Cancel signals the executor to cancel any ongoing execution for the task.
    Cancel(taskID string) error

    // SupportedTaskTypes returns the task types this executor can handle.
    SupportedTaskTypes() []string

    // RuntimeID returns the unique identifier for this executor's runtime.
    RuntimeID() string

    // RuntimeVersion returns the version of this executor's runtime.
    RuntimeVersion() string
}
```

---

## Execution Request Contract

Every execution request contains:

| Field | Type | Description |
|-------|------|-------------|
| TaskID | string | Unique task identifier |
| JobID | string | Parent job identifier |
| TaskType | string | Type of task to execute |
| WorkloadID | string | Workload identifier |
| Payload | []byte | Task-specific payload (JSON) |
| InputArtifacts | map[string]string | Resolved input artifact paths |
| LeaseID | string | Lease identifier for fencing |
| LeaseExpiresAt | int64 | Lease expiration (Unix ms) |
| CheckpointData | []byte | Checkpoint data for resume |
| CheckpointSeq | int64 | Checkpoint sequence number |
| Timeout | int64 | Execution timeout (ms) |
| MaxRetries | int32 | Maximum retry attempts |
| AttemptNumber | int32 | Current attempt number |

---

## Execution Result Contract

Every execution result contains:

| Field | Type | Description |
|-------|------|-------------|
| TaskID | string | Task identifier |
| Status | ExecutionStatus | Execution status code |
| Result | []byte | Task result (JSON) |
| Error | string | Error message if failed |
| ExecutionTimeMs | int64 | Execution time in milliseconds |
| CheckpointData | []byte | Checkpoint data |
| CheckpointSeq | int64 | Checkpoint sequence |
| OutputArtifacts | map[string]string | Output artifact paths |
| ResourcesUsed | *ResourceUsage | Resource consumption |
| Metadata | map[string]string | Additional metadata |

---

## Execution Status Codes

| Code | Name | Description |
|------|------|-------------|
| 0 | UNSPECIFIED | Unspecified status |
| 1 | SUCCESS | Task completed successfully |
| 2 | FAILED | Task failed |
| 3 | CANCELLED | Task was cancelled |
| 4 | RETRYABLE | Task failed but can be retried |
| 5 | TIMEOUT | Task timed out |
| 6 | OOM | Out of memory |
| 7 | RESOURCE_EXHAUSTED | Resources exhausted |
| 8 | INVALID_INPUT | Input was invalid |
| 9 | UNSUPPORTED | Task type not supported |

---

## Local Runtime Protocol

For process-based runtimes (Rust), NEURON uses a bounded JSON-lines protocol.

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

### Protocol Constraints

| Constraint | Value | Rationale |
|------------|-------|-----------|
| Max Request Size | 10 MB | Prevent memory exhaustion |
| Max Response Size | 10 MB | Prevent memory exhaustion |
| Timeout | Configurable | Prevent hanging processes |
| Protocol Version | Required | Enable compatibility checking |
| Request ID Match | Required | Prevent response mismatch |

---

## Runtime Capability Contract

Every runtime must report:

| Field | Type | Description |
|-------|------|-------------|
| RuntimeID | string | Unique runtime identifier |
| Language | string | Programming language |
| RuntimeVersion | string | Runtime version |
| ProtocolVersion | string | Protocol version supported |
| SupportedTaskTypes | []string | Task types this runtime handles |
| ExecutionCapabilities | []ExecutionCapability | Specific capabilities |
| SupportedOS | []string | Operating systems supported |
| SupportedArch | []string | CPU architectures supported |
| MaxConcurrentTasks | int | Maximum concurrent tasks |
| CheckpointFeatures | CheckpointFeatures | Checkpoint support |
| Available | bool | Whether runtime is available |
| Metadata | map[string]string | Additional metadata |

---

## Health Check Contract

Runtimes must support health checking:

### Go/Python Runtime Health Check

```go
// Python runtime health check via Python executable
pythonPath, err := FindPythonExecutable()
version, err := GetPythonVersion(pythonPath)
```

### Rust Runtime Health Check

```
$ neuron-rust-runtime --health
{"runtime":"rust","version":"0.1.0","protocol":1}
```

### Health Check Requirements

1. Must complete within 5 seconds
2. Must return structured response
3. Must report protocol version
4. Must not require task execution

---

## Version Compatibility

### Protocol Versioning

- Protocol version is required in all requests/responses
- Version mismatch causes immediate failure
- Future versions must be backward compatible or explicitly versioned

### Runtime Versioning

- Runtime version reported in capability registration
- Version used for compatibility checking
- Major version changes require coordinator update

---

## Error Handling Contract

### Structured Errors

All errors must be classifiable into standard categories:

| Category | Retry Eligible | Recovery |
|----------|----------------|----------|
| RUNTIME_UNAVAILABLE | No | Fail safe |
| RUNTIME_CRASH | Yes | Process restart |
| WORKER_UNAVAILABLE | Yes | Worker failover |
| RESOURCE_EXHAUSTED | Yes | Worker failover |
| INPUT_INVALID | No | Fail safe |
| OUTPUT_INVALID | Yes | Process restart |
| ASSET_INTEGRITY_FAILURE | No | Fail safe |
| TIMEOUT | Yes | Process restart |
| CANCELLED | No | No recovery |
| CAPABILITY_MISMATCH | No | Worker failover |
| SECURITY_VIOLATION | No | Fail closed |
| INTERNAL_ERROR | No | Fail safe |

### Error Response Format

```json
{
  "version": 1,
  "request_id": "task-123",
  "status": "error",
  "result": null,
  "error": "descriptive error message"
}
```

---

## Implementation Requirements

### Mandatory Requirements

1. **Interface Compliance**: Implement TaskExecutor interface
2. **Timeout Support**: Respect context deadlines
3. **Cancellation Support**: Respond to context cancellation
4. **Error Classification**: Classify errors into standard categories
5. **Version Reporting**: Report runtime and protocol versions
6. **Health Check**: Support health checking
7. **Capability Reporting**: Report supported task types

### Recommended Requirements

1. **Checkpoint Support**: Save/restore execution state
2. **Resource Tracking**: Report resource consumption
3. **Progress Reporting**: Report execution progress
4. **Metadata**: Report additional execution metadata

---

## Current Implementations

| Runtime | Interface | Protocol | Status |
|---------|-----------|----------|--------|
| Go | TaskExecutor | Direct | âœ… COMPLETE |
| Python | TaskExecutor | JSON stdin/stdout | âœ… COMPLETE |
| Rust | TaskExecutor | JSON-lines | âœ… FOUNDATION |
| Blender | TaskExecutor | CLI arguments | âœ… COMPLETE |
| FFmpeg | TaskExecutor | CLI arguments | âœ… COMPLETE |

---

## References

- M23 Polyglot Architecture: `M23_POLYGLOT_ARCHITECTURE.md`
- M23 Language Evaluation: `M23_LANGUAGE_EVALUATION.md`
- M23 Recovery Design: `M23_RECOVERY_DESIGN.md`
- M23 Security Architecture: `M23_SECURITY_ARCHITECTURE.md`

