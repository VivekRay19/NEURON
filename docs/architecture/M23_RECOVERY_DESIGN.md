# M23 Recovery Design

**Date**: December 20, 2026  
**Milestone**: M23 - Polyglot Runtime, Security & Fault-Tolerant Execution  
**Status**: IN PROGRESS (Foundation Complete)

---

## Overview

NEURON M23 builds a recovery foundation on top of existing lease-based task management, worker heartbeat monitoring, and task retry mechanisms. This document describes the error classification system, recovery levels, and retry safety mechanisms.

---

## Design Principles

1. **Build on Existing Infrastructure**: Reuse leases, heartbeats, retry, and requeue mechanisms
2. **No Duplicate Systems**: Don't create parallel task queues or retry engines
3. **Fail Closed**: Security violations never trigger insecure fallback
4. **Graceful Degradation**: Preserve successful outputs when possible
5. **Honest Reporting**: Never claim success when backend cannot verify it

---

## Error Classification System

### Standard Error Categories

| Category | Code | Description | Retry Eligible |
|----------|------|-------------|----------------|
| RUNTIME_UNAVAILABLE | E000/E100 | Runtime executable missing or failed health check | No |
| RUNTIME_CRASH | E001/E101 | Runtime process crashed unexpectedly | Yes |
| WORKER_UNAVAILABLE | E002/E102 | Worker not reachable or overloaded | Yes |
| RESOURCE_EXHAUSTED | E003/E103 | Insufficient CPU, memory, or disk | Yes |
| INPUT_INVALID | E004/E104 | Input data malformed or invalid | No |
| OUTPUT_INVALID | E005/E105 | Output data malformed or invalid | Yes |
| ASSET_INTEGRITY_FAILURE | E006/E106 | SHA256 or checksum mismatch | No |
| TIMEOUT | E007 | Execution exceeded time limit | Yes |
| CANCELLED | E008 | Task cancelled by user or system | No |
| CAPABILITY_MISMATCH | E009/E107 | Worker lacks required capabilities | No |
| SECURITY_VIOLATION | E010/E108 | Security policy violated | No |
| INTERNAL_ERROR | E011/E109 | Unexpected internal error | No |

### Error Structure

```go
type ClassifiedError struct {
    Category      ErrorCategory  // Classification category
    Code          string         // Machine-readable error code
    Component     string         // Which component failed
    Timestamp     time.Time      // When error occurred
    Message       string         // User-friendly explanation
    RetryEligible bool           // Can task be retried?
    DiagnosticRef string         // Reference to detailed diagnostics
}
```

---

## Recovery Levels

### Level 0: No Recovery

**When**: Task cancelled, input invalid, security violation, asset integrity failure

**Action**: Stop task, report problem clearly

**Rationale**: These failures cannot be resolved by retry or failover

---

### Level 1: Process Recovery

**When**: Runtime crash, timeout, output invalid

**Action**: Restart eligible failed executor processes within retry policy

**Implementation**: 
- Task requeued with attempt counter incremented
- Exponential backoff between retries
- Maximum retry limits enforced

**Rationale**: Transient failures may succeed on retry

---

### Level 2: Worker Failover

**When**: Worker unavailable, resource exhausted, capability mismatch

**Action**: Use existing lease expiration and requeue mechanisms to reassign eligible tasks to another compatible worker

**Implementation**:
- Lease expiration triggers task requeue
- Scheduler selects alternative compatible worker
- Task executed on new worker

**Rationale**: Different worker may have required resources or capabilities

---

### Level 3: Runtime Failover

**When**: Runtime unavailable, runtime crash (after process recovery exhausted)

**Action**: Select compatible alternative implementation only when it satisfies the same workload and result contract

**Implementation**: 
- Runtime registry tracks available runtimes
- Alternative runtime selected based on compatibility
- Task executed with alternative runtime

**Rationale**: Different runtime may be available and compatible

**Status**: NOT IMPLEMENTED in M23 foundation (future work)

---

### Level 4: Graceful Degradation

**When**: Partial failure in distributed workload

**Action**: Preserve successful outputs and continue unaffected workloads

**Implementation**:
- Aggregate results from successful tasks
- Report partial completion honestly
- Expose partial results with clear status

**Rationale**: Partial results are valuable; don't discard successful work

**Status**: IMPLEMENTED for distributed inference aggregation

---

### Level 5: Safe Failure

**When**: No safe recovery exists, security violation, unrecoverable error

**Action**: Stop the affected execution and clearly explain the problem

**Implementation**:
- Mark task as failed
- Report error to user
- Log diagnostic information
- Do not retry

**Rationale**: Some failures cannot be safely recovered; honesty is critical

---

## Retry Safety Mechanisms

### Maximum Retries

- Configurable per-task retry limits
- Default: 3 retries
- Exhausted retries mark task as permanently failed

### Exponential Backoff

- Base delay: 1 second
- Multiplier: 2.0
- Maximum delay: 30 seconds
- Prevents retry storms

### Idempotency Protection

- Task IDs are unique per execution
- Lease fencing prevents duplicate execution
- Output artifact IDs prevent duplicate uploads

### Duplicate Result Prevention

- Coordinator rejects duplicate result submissions
- Idempotent result handling
- Lease validation on every submission

### Lease Fencing

- Each lease has unique lease ID
- Lease ID validated on every operation
- Expired leases rejected

### Circuit Breakers

**Status**: NOT IMPLEMENTED in M23 foundation (future work)

**Planned**: Track failure rates per runtime/worker; temporarily disable failing components

### Failure History

- Task attempt history recorded in database
- Failure reasons logged
- Diagnostic information preserved

---

## Fail-Closed Security

### Security Violations Never Retry

Security violations are classified as `SECURITY_VIOLATION` and:
- Never trigger insecure fallback
- Never retry automatically
- Always fail safe
- Log security event

### Examples of Security Violations

| Violation | Response |
|-----------|----------|
| Unauthorized access | Fail closed, no retry |
| Forbidden operation | Fail closed, no retry |
| Permission denied | Fail closed, no retry |
| TLS verification failure | Fail closed, no retry |
| Asset ownership violation | Fail closed, no retry |
| SHA256 mismatch | Fail closed, no retry |

### Never Bypass

Security violations must NEVER bypass:
- Authentication
- Authorization
- TLS/mTLS certificate validation
- Asset ownership checks
- SHA256 integrity verification
- Execution trust policy

---

## Implementation Status

### M23 Foundation (COMPLETE)

- [x] Error classification system
- [x] Standard error categories
- [x] Recovery level determination
- [x] Retry eligibility classification
- [x] Fail-closed security handling
- [x] Unit tests for error classification

### M23 Future Work (NOT IMPLEMENTED)

- [ ] Circuit breakers for failing runtimes
- [ ] Runtime failover (Level 3)
- [ ] Failure history analytics
- [ ] Automated recovery orchestration
- [ ] Dashboard recovery status display

---

## Integration with Existing Systems

### Lease Manager

- Lease expiration triggers task requeue
- Lease fencing prevents duplicate execution
- Lease renewal for long-running tasks

### Worker Registry

- Worker health monitoring
- Worker offline detection
- Task reassignment on worker failure

### Task Queue

- Task retry with attempt tracking
- Exponential backoff
- Maximum retry limits

### Artifact Store

- Output artifact persistence
- Checksum verification
- Duplicate prevention

---

## Recovery Decision Flow

```
Task Failure Occurs
        â”‚
        â–¼
Classify Error
        â”‚
        â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ Security Violation?â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
          â”‚
    Yes â”€â”€â”´â”€â”€ No
     â”‚         â”‚
     â–¼         â–¼
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚Fail    â”‚  â”‚ Retry Eligible?   â”‚
â”‚Closed  â”‚  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
â””â”€â”€â”€â”€â”€â”€â”€â”€â”˜            â”‚
                Yes â”€â”€â”´â”€â”€ No
                 â”‚         â”‚
                 â–¼         â–¼
        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
        â”‚Recovery    â”‚  â”‚ Determine Recovery â”‚
        â”‚Level 1-4   â”‚  â”‚ Level              â”‚
        â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
                 â”‚                â”‚
                 â–¼                â–¼
        â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”  â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
        â”‚Retry/Failoverâ”‚ â”‚Safe Failure (L5)  â”‚
        â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜  â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

---

## Testing Requirements

### Unit Tests

- Error classification for all categories
- Recovery level determination
- Retry eligibility classification
- Security violation detection

### Integration Tests

- Worker failure recovery
- Task retry with backoff
- Lease expiration handling
- Partial failure aggregation

### Not Tested (M23 Foundation)

- Circuit breaker behavior
- Runtime failover
- Multi-machine recovery

---

## References

- M23 Polyglot Architecture: `M23_POLYGLOT_ARCHITECTURE.md`
- M23 Execution Contract: `M23_EXECUTION_CONTRACT.md`
- M23 Security Architecture: `M23_SECURITY_ARCHITECTURE.md`
- M23 Acceptance Criteria: `M23_ACCEPTANCE_CRITERIA.md`

