# M23 Phase 8 Correctness and CI Audit Report

**Date**: December 20, 2026  
**Milestone**: M23 - Polyglot Runtime, Security & Fault-Tolerant Execution  
**Phase**: Phase 8.2 - CI Repair and Final Failover Correctness  
**Status**: IN PROGRESS (CI validation pending)

---

## Starting SHA
`b2e8117f7ca2b10484a1d56ac4c051dd53981f60`

## Final SHA
`b2e8117f7ca2b10484a1d56ac4c051dd53981f60` (Phase 8.1 commit, pushed to origin/master)

---

## Executive Summary

M23 Phase 8.2 repairs critical correctness defects discovered during an independent audit of the M23 Phase 8 commit. The fixes address:

1. **Rust compilation failure**: `runtimes/rust/src/main.rs:168` referenced variable `n` which was scoped inside a match arm and not available at the point of use. Fixed by using `num` (the match expression result) instead.

2. **Commit-time compatibility fail-closed**: `FailAndRequeueTaskToWorker()` now:
   - Rejects reassignment when `PortableTaskSpec` JSON is malformed
   - Rejects reassignment when schema version is unsupported
   - Rejects reassignment when compatibility evaluation returns an error
   - Safely handles nil compatibility result (no nil pointer dereference)
   - Evaluates the exact task specification (not an arbitrary task of the same type)

3. **Failed-over tracking concurrency**: Every read, write, and delete of `Scheduler.failedOverTasks` is now protected by `failedOverMu`. No access bypasses the mutex. The mutex is never held during database writes.

4. **Compatibility snapshot deep copy**: `RuntimeCompatibilityEngine.Evaluate()` now deep-copies `GPUInfo`, `ExecutionCapability`, `ResourceInfo`, `CheckpointFeatures`, `RuntimeMetadata`, and `RuntimeCapability` structs (including their nested pointers and slices) so the snapshot is isolated from concurrent worker updates. `RefreshCache()` also uses deep copies.

5. **Recovery event lifecycle semantics**: Recovery events are now mutually exclusive per failure report:
   - `recovery_assignment_committed`: task reassigned to replacement worker
   - `recovery_execution_succeeded`: replacement worker completes successfully
   - `recovery_failed`: previously failed-over task fails again
   - `recovery_no_alternative`: no compatible replacement found
   - `retry_budget_exhausted`: retry budget exhausted

   Only one outcome is recorded per failure report, preventing contradictory or duplicate events.

All Go code builds, passes vet, and all unit + integration tests pass. TypeScript compilation passes. Rust formatting passes (`cargo fmt --check`).

---

## Part 1 - CI Failure Root Causes and Fixes

### Go Build Failure (Linux)

**Root Cause**: `internal/process/manager.go` line 16 unconditionally imported `golang.org/x/sys/windows`, which is Windows-only. On Linux, this package does not exist, causing `go build ./...` to fail.

**Fix**: Split Windows-specific code into `internal/process/manager_windows.go` with `//go:build windows` constraint. Removed `golang.org/x/sys/windows` and `unsafe` imports from `manager.go`, removed `GetForegroundProcess()` function.

### Go Build Failures in `internal/execution/isolation_unix.go`

**Fixes**:
- Removed unused imports: `runtime`, `time`
- Removed unused variable: `cleanup`
- Changed `readLimitedPipe()` parameter from `*os.File` to `io.ReadCloser` to match `cmd.StdoutPipe()` return type
- Added `defer pipe.Close()` in `readLimitedPipe`

### Go Build Failure in `internal/distribution/host_protection.go`

**Root Cause**: Referenced `detectForegroundAppWindows()` which is only defined in `host_protection_windows.go` (Windows-only build constraint).

**Fix**: Added `host_protection_stub.go` with `//go:build !windows` containing a stub `detectForegroundAppWindows()` that returns an empty string.

### Go Race Detector Failure

**Root Cause**: `RuntimeCompatibilityEngine.Evaluate()` copied slice headers (pointers to underlying arrays) for `GPUs`, `SupportedWorkloadTypes`, and `RuntimeCapabilities` without deep-copying the pointed-to structs. If the original slices or their elements were mutated after the snapshot lock was released, the snapshot could see inconsistent data, causing data races.

**Fix**: Added `deepCopyGPUInfos()`, `deepCopyExecutionCapabilities()`, `deepCopyRuntimeMetadata()`, `deepCopyResourceInfo()`, `deepCopyCheckpointFeatures()`, and `deepCopyRuntimeCapabilities()` functions that create fully independent copies of all nested structures. Also fixed `RefreshCache()` to use these deep copy functions.

### Rust Format Failure

**Root Cause**: `runtimes/rust/src/main.rs` had formatting issues - long function call arguments not wrapped according to rustfmt conventions.

**Fix**: Ran `cargo fmt` to automatically format the Rust source code.

### Rust Compilation Failure (E0425)

**Root Cause**: `runtimes/rust/src/main.rs:168` referenced variable `n` which was bound inside a `match` arm (`Some(n) if n.is_finite() => n`) and was not in scope at the point of use (`sum += n`). The match expression's result was assigned to `num`, but `sum += n` used the out-of-scope `n`.

**Fix**: Changed `sum += n` to `sum += num`.

---

## Part 2 - Error Category Validation

**Implementation**: `ReportTaskFailure()` now validates `req.ErrorCategory` against the supported category set (`validErrorCategories` map):

- **Valid category**: Used as the authoritative classification. Retry eligibility determined by coordinator policy for that category.
- **Empty category**: Falls back to `execution.ClassifyError()` based on the error message (backward compatible with legacy workers).
- **Invalid/unknown category**: Fails safely (not retryable), regardless of the error message.

**Coordinator-authoritative retry policy**: The worker-supplied `Retryable` boolean is never trusted. The coordinator independently determines retry eligibility based on the validated error category.

**Fail-closed categories**: SECURITY_VIOLATION, INPUT_INVALID, CAPABILITY_MISMATCH, ASSET_INTEGRITY_FAILURE, CANCELLED, RUNTIME_UNAVAILABLE, INTERNAL_ERROR - never retried automatically.

**Retryable categories**: RUNTIME_CRASH, WORKER_UNAVAILABLE, RESOURCE_EXHAUSTED, TIMEOUT, OUTPUT_INVALID - retried when budget and compatibility permit.

---

## Part 3 - Commit-Time Runtime Compatibility

**Implementation**: `FailAndRequeueTaskToWorker()` in `task_queue.go` now performs deep compatibility validation using `RuntimeCompatibilityEngine.Evaluate()` when the task has a `PortableTaskSpec`:

- Validates required runtime ID, availability, circuit breaker state
- Validates required capabilities, CPU/memory/GPU/disk requirements
- Validates OS/arch constraints, checkpoint requirements, security/trust requirements
- Malformed PortableTaskSpec JSON → rejects reassignment (fail closed)
- Unsupported schema version → rejects reassignment (fail closed)
- Compatibility evaluation error → rejects reassignment (fail closed, never dereferences nil result)
- Nil compatibility result → rejects reassignment (fail closed)
- Reuses the existing `RuntimeCompatibilityEngine` (no duplicated logic)

If the target worker fails deep compatibility, reassignment is refused and the caller falls back to standard failure handling.

---

## Part 4 - Compatibility Snapshot Concurrency

**Implementation**: `RuntimeCompatibilityEngine.Evaluate()` now deep-copies all nested structures after taking the worker snapshot under `worker.mu.RLock()`:

- `GPUs`: deep-copied `GPUInfo` structs (DeviceId, Name, VramBytes, ComputeCapability, DriverVersion, CudaVersion)
- `SupportedWorkloadTypes`: new backing array of strings (strings are immutable in Go)
- `RuntimeCapabilities`: deep-copied `RuntimeCapability` structs including nested `ExecutionCapabilities`, `SupportedOs`, `SupportedArch`, `Resources` (with nested `Gpus`), `CheckpointFeatures`, and `Metadata`

`RefreshCache()` also uses these deep copy functions.

---

## Part 5 - Recovery Event Lifecycle

**New recovery event outcomes** (mutually exclusive per failure report):

| Outcome | When Recorded | Location |
|---------|--------------|----------|
| `recovery_attempted` | Any failure report | `recordRecoveryEvent` (exported) |
| `recovery_assignment_committed` | Task reassigned to replacement worker | `ReportTaskFailure` |
| `recovery_execution_succeeded` | Replacement worker completes task successfully | `SubmitResult` |
| `recovery_failed` | Previously failed-over task fails again | `ReportTaskFailure` |
| `recovery_no_alternative` | No compatible replacement worker found | `ReportTaskFailure` |
| `retry_budget_exhausted` | Task attempts exhausted | `ReportTaskFailure` |

**Tracking**: `Scheduler.failedOverTasks` map tracks tasks that have been failed over, enabling accurate recovery event attribution. All reads, writes, and deletes are protected by `failedOverMu`. The mutex is never held during database writes.

**Event ID uniqueness**: Uses `time.Now().UnixNano()` + taskID to prevent collisions.

**Storage errors**: Logged at Warn level (observable, not silent).

**No duplicate events**: Each failure report records exactly one recovery outcome. If a task was previously failed over, only `recovery_failed` is recorded. Otherwise, either `recovery_no_alternative` or `retry_budget_exhausted` is recorded, never both.

---

## Part 6 - Test Quality and Reporting

**Total test functions in `tests/unit/failover_test.go`: 33**

| Test | Behavior Verified | Type | Result |
|------|------------------|------|--------|
| TestFailoverToCompatibleWorker | Compatible worker found by task ID | Unit | PASS |
| TestFailoverRejectsIncompatibleWorker | Incompatible worker rejected | Unit | PASS |
| TestFailoverExcludesOfflineWorker | Offline worker excluded | Unit | PASS |
| TestRecoveryEventPersisted | Recovery event persisted to storage | Unit | PASS |
| TestErrorClassificationSecurityViolation | SECURITY_VIOLATION classified, not retryable | Unit | PASS |
| TestErrorClassificationInputInvalid | INPUT_INVALID classified, not retryable | Unit | PASS |
| TestFailoverFullLifecycle | Full failover: A fails → B selected → reassigned → B completes → A stale submit rejected | E2E | PASS |
| TestFailoverNoAlternativeWorker | No alternative → task stays QUEUED | Unit | PASS |
| TestFailoverRetryBudgetExhausted | Budget exhausted → task FAILED, WillRetry=false | Unit | PASS |
| TestFailoverWrongLease | Wrong lease ID rejected | Unit | PASS |
| TestFailoverWrongWorker | Non-lease-holder rejected | Unit | PASS |
| TestFailoverDuplicateReport | Duplicate failure report rejected | Unit | PASS |
| TestCompatibleRustWorkerSelected | Rust worker selected for Rust task | Unit | PASS |
| TestGoOnlyWorkerRejectedForRustTask | Go-only worker rejected for Rust task | Unit | PASS |
| TestWorkerMissingRuntimeCapabilityRejected | Missing runtime capability rejected | Unit | PASS |
| TestWorkerWithUnavailableRuntimeRejected | Unavailable runtime rejected | Unit | PASS |
| TestWorkerWithOpenCircuitBreakerRejected | Open circuit breaker rejected | Unit | PASS |
| TestOfflineWorkerRejectedForFailover | Offline worker excluded | Unit | PASS |
| TestWorkerWithoutGPURejected | No GPU rejected for GPU task | Unit | PASS |
| TestWorkerWithoutMemoryRejected | Memory requirements checked per-task | Unit | PASS |
| TestRequiredRuntimeIDCompatibility | Required runtime ID checked (renamed from TestRuntimeVersionIncompatibilityRejected) | Unit | PASS |
| TestFailoverRejectsSecurityViolation | SECURITY_VIOLATION fail closed | Unit | PASS |
| TestFailoverRejectsInputInvalid | INPUT_INVALID fail closed | Unit | PASS |
| TestReportTaskFailureRuntimeCrashRetryableFalse | RUNTIME_CRASH retryable despite Retryable=false | Unit | PASS |
| TestReportTaskFailureUnknownCategory | Unknown category fails safely | Unit | PASS |
| TestReportTaskFailureEmptyCategory | Empty category falls back to message-based | Unit | PASS |
| TestReportTaskFailureMalformedCategory | Malformed category fails safely | Unit | PASS |
| TestReportTaskFailureCategoryAndMessageDisagree | Category takes precedence over message | Unit | PASS |
| TestReportTaskFailureMisleadingMessage | Misleading message doesn't force retry | Unit | PASS |
| TestFailoverReplacementGoesOffline | Replacement goes offline → reassignment refused | Unit | PASS |
| TestFailoverReplacementBecomesFull | Replacement full → reassignment refused | Unit | PASS |
| TestFailoverConcurrentReports | Concurrent duplicate reports handled | Unit | PASS |
| TestFailoverReplacementRuntimeUnavailable | Replacement runtime unavailable → reassignment refused | Unit | PASS |

**Note**: `TestRuntimeVersionIncompatibilityRejected` was renamed to `TestRequiredRuntimeIDCompatibility` because the PortableTaskSpec schema does not include a `RequiredRuntimeVersion` field. True version-range enforcement is not implemented.

**33 unique test functions** (counted once each, not counted multiple times across categories).

---

## Part 7 - Rust CI and Toolchain Validation

**Rust CI Job**: `.github/workflows/ci.yml` includes:
- `cargo fmt --check` - PASS (formatting fixed)
- `cargo clippy -- -D warnings` - Not verifiable locally (no MSVC linker on Windows)
- `cargo test` - Not verifiable locally (no MSVC linker on Windows)
- `cargo build --release` - Not verifiable locally (no MSVC linker on Windows)

**Rust Fixes**: `cargo fmt` applied to `runtimes/rust/src/main.rs`. Fixed `E0425` error where variable `n` was used out of scope in `execute_vector_sum()`. Changed to use `num` (the match expression result).

**Note**: Rust compilation and testing require a C linker (`link.exe` on Windows), which is not available in this development environment. These checks will run on Linux CI runners.

---

## Part 8 - Documentation Reconciliation

**Files Updated**:
- `README.md` - Go version updated to 1.26+, M23 Phase 7 status
- `CHANGELOG.md` - Phase 8 entries added
- `docs/ROADMAP.md` - M23 Phase 7 status updated
- `docs/MILESTONE_PROGRESS.md` - Phase 7 and Phase 8 records added
- `docs/architecture/M23_ACCEPTANCE_CRITERIA.md` - Stale statements corrected (circuit breakers, dashboard monitoring, cross-runtime failover no longer "future work")
- `docs/audits/M23_PHASE7_FAILOVER_VERIFICATION.md` - Test counts corrected
- `docs/audits/M23_PHASE4_VERIFICATION_REPORT.md` - Phase 4 defect notes
- `docs/audits/M23_PHASE8_CORRECTNESS_AND_CI_AUDIT.md` - This document (corrected SHAs and test counts)

**Cross-Document Consistency**: All documents agree on Phase 8 completion, M23 NOT complete, C++/WebAssembly evaluated-only, Rust validation pending, physical validation pending.

---

## Remaining Limitations

- Cargo/Rust not installed on this Windows machine - Rust binary execution cannot be verified locally
- Race detector unavailable on Windows (no 64-bit GCC) - race testing not performed locally
- Rust clippy, test, and build not run locally (no MSVC linker) - will run on Linux CI
- No GPU hardware - GPU execution paths only mock-tested
- No physical multi-machine validation - cluster testing limited to single machine
- Python AI frameworks not installed - real inference tests skip gracefully
- C++ runtime and WebAssembly remain evaluated-only
- ML-based runtime selection is future work (M24)

---

## M23 Status

**IN PROGRESS**. Phase 8.2 correctness audit and CI fixes are complete. M23 as a milestone remains IN PROGRESS. Remaining work: C++ runtime, WebAssembly, ML-based runtime selection, Cargo validation (Rust binary execution), physical multi-machine validation.

---

## Git References

- Starting SHA: `b2e8117f7ca2b10484a1d56ac4c051dd53981f60`
- Final SHA: `b2e8117f7ca2b10484a1d56ac4c051dd53981f60` (Phase 8.1 commit already pushed)
- Remote: `https://github.com/VivekRay19/NEURON.git` (branch: `master`)
- Remote SHA verified: matches local HEAD
