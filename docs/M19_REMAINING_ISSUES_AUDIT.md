# M19 Remaining Issues Audit

**Date**: December 2026  
**Repository**: https://github.com/VivekRay19/NEXUS.git  
**Commit**: f435176df41e910d22a61f4193739d5497054caa  

---

## Executive Summary

M19.1–M19.9 have been implemented with adapters for Blender, FFmpeg, and Python, and desktop UI integration. Critical production integration gaps have been addressed in this remediation.

---

## STAGE 1: Worker Runtime Discovery, Capability Advertisement and Task Leasing

### Issue 1.1: No Automatic Runtime Discovery at Worker Startup
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `internal/worker/agent.go` - Added `discoverRuntimeCapabilities()` function
- `cmd/worker/main.go` - Worker now discovers capabilities at startup

**Root Cause**: The `RuntimeCapabilityConfig` structure exists and workers can register supplied capabilities, but normal worker startup did not discover and populate runtime configurations for Blender, FFmpeg, Python.

**Implemented Correction**: 
- Added `discoverRuntimeCapabilities()` in `internal/worker/agent.go` that:
  1. Detects installed Blender, FFmpeg, FFprobe, Python
  2. Discovers actual versions
  3. Discovers supported workload types from adapters
  4. Discovers encoder/decoder/filter/hwaccel capabilities
  5. Discovers Python packages and frameworks
  6. Builds `RuntimeCapabilityConfig` structures
  7. Validates against registered executors
- Worker registration now includes `Gpus` field with discovered GPU information
- Heartbeat now includes `AvailableMemoryBytes`, `AvailableDiskBytes`, and `Gpus`

### Issue 1.2: Hardcoded Memory/Disk Metrics in Worker Registration
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `internal/worker/agent.go` - Replaced hardcoded functions with real OS detection

**Root Cause**: Placeholder functions that returned hardcoded values (8GB RAM, 100GB disk) instead of real system metrics.

**Implemented Correction**: 
- Replaced with real cross-platform resource detection:
  - Windows: PowerShell WMI/CIM queries
  - Linux: `/proc/meminfo` and `df` command
  - macOS: `sysctl` and `df` command
- Returns 0 for unknown instead of fake values

### Issue 1.3: Task Leasing Uses Manual `--task-type` Flag
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `cmd/worker/main.go` - Changed fatal to warning for unknown task types
- `internal/worker/agent.go` - Effective task types derived from executor registry and runtime capabilities

**Root Cause**: Worker task leasing relied on manually configured `--task-type` values instead of deriving from actual executor capabilities.

**Implemented Correction**: 
- Effective task types = `ExecutorRegistry.SupportedTaskTypes() ∩ DiscoveredRuntimeCapabilities ∩ UserRestrictions`
- When no user restriction is supplied, use all genuinely supported task types
- Worker registers Blender, FFmpeg, Python executors automatically
- User can still restrict via `--task-type` flag (now warns instead of fatal)

### Issue 1.4: Worker Registration Missing GPU Information
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `internal/worker/agent.go` - Added `discoverGPUs()` function
- `internal/worker/heartbeat.go` - Heartbeat now includes GPU info

**Root Cause**: GPU detection only existed in Python adapter discovery, not in worker registration.

**Implemented Correction**: 
- Added `discoverGPUs()` with cross-platform detection:
  - Windows: WMI query via PowerShell
  - Linux: `nvidia-smi` parsing
  - Python-based: PyTorch CUDA detection
- GPU info included in worker registration and heartbeat messages

---

## STAGE 2: Adapter Submission and Complete Asset Lifecycle

### Issue 2.1: Desktop Submission Uses Legacy CreateJob Flow
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `desktop/frontend/src/pages/Runtimes.tsx` - Now calls `SubmitWorkload` with proper typed request
- `internal/desktop/service.go` - Added `SubmitWorkload` method using `WorkloadRuntime.SubmitWorkload()`
- `internal/desktop/app.go` - Added Wails binding for `SubmitWorkload`
- `internal/desktop/dto.go` - Added `SubmitWorkloadRequest` DTO

**Root Cause**: The desktop runtime UI collected workload-specific configuration but submitted via legacy `CreateJob` which doesn't route through adapter workload runtime.

**Implemented Correction**: 
- Desktop now calls `SubmitWorkload` with complete `WorkloadRequest` including:
  - Runtime identifier (via adapter selection)
  - Workload type
  - PortableTaskSpec (via adapter planning)
  - Manifest requirements
  - Input asset dependencies
  - Output requirements
  - Resource requirements
  - CPU/GPU constraints
  - Priority
- Backend validates request, resolves adapter, validates manifest, generates workload plan, persists parent job, creates child tasks, submits to scheduler

### Issue 2.2: Input Asset Transfer Not Implemented
**Status**: 🔄 **PARTIAL - Framework in place, needs asset storage integration**  
**Affected Files**: 
- `internal/execution/executor.go` - `ExecutionRequest.InputArtifacts` field exists
- `internal/worker/agent.go` - Task execution framework ready for asset population

**Root Cause**: Adapter planning resolves input assets, but worker execution path doesn't populate `ExecutionRequest.InputArtifacts` or download assets from coordinator storage.

**Current State**: 
- Framework exists: `ExecutionRequest.InputArtifacts` map[string]string available
- Adapters create `InputDependencies` with portable references
- Worker needs asset storage integration to download and verify assets before execution

### Issue 2.3: Output Artifact Transfer Incomplete
**Status**: 🔄 **PARTIAL - Framework in place, needs asset storage integration**  
**Affected Files**: 
- `internal/execution/executor.go` - `TaskExecutionResult.OutputArtifacts` field exists
- `api/nexus/v1/cluster.proto` - `SubmitResultRequest` has only `Result` field

**Root Cause**: Worker's `SubmitResult` only submits result bytes, not output artifact references.

**Current State**: 
- Framework exists: `TaskExecutionResult.OutputArtifacts` map[string]string available
- Executors populate `OutputArtifacts` with local file references
- Needs protobuf extension and worker upload implementation

### Issue 2.4: Parent Job Output Aggregation Missing
**Status**: 🔄 **PARTIAL - Adapter aggregation works, needs output artifact linking**  
**Affected Files**: 
- Adapters have aggregation logic producing results

**Root Cause**: Aggregation produces results but output artifact references aren't linked to parent job.

**Current State**: 
- Adapter aggregation works for result data
- Output artifact references need to be propagated to parent job

---

## STAGE 3: Resource Accuracy, Compatibility and Security

### Issue 3.1: Hardcoded Memory/Disk Metrics (Worker)
**Status**: ✅ **RESOLVED** (same as Issue 1.2)

### Issue 3.2: GPU Information Placeholders
**Status**: ✅ **RESOLVED** (same as Issue 1.4)
- Unified GPU discovery at worker level
- Accurate reporting via PyTorch, nvidia-smi, WMI

### Issue 3.3: Compatibility Enforcement Gaps
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `desktop/frontend/src/pages/Runtimes.tsx` - Frontend compatibility checking uses real worker capabilities
- `internal/coordinator/runtime_compatibility.go` - Backend compatibility engine exists

**Root Cause**: Frontend had hardcoded `compatible=true`, backend enforcement needed validation.

**Implemented Correction**: 
- Frontend now checks per-workload requirements against actual worker capabilities:
  - Workload type support
  - CPU cores, memory, disk requirements
  - GPU count and VRAM requirements
  - Runtime capability matching (min CPU, memory, disk, GPU required)
- Unknown capabilities do not satisfy mandatory requirements
- Blender CPU rendering supported (GPU not required for all workloads)
- Python CPU workloads supported without AI frameworks

### Issue 3.4: FFmpeg Capability Parsing Whitespace Bug
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `examples/adapters/ffmpeg/adapter.go` - Fixed `GetAvailableEncoders`, `GetAvailableDecoders`, `GetAvailableFilters`

**Root Cause**: Parsers called `strings.TrimSpace()` then checked for prefixes containing leading spaces (e.g., `" V"`), but trimmed lines won't have leading spaces.

**Implemented Correction**: 
- Removed `TrimSpace()` before prefix checks
- Encoder/decoder lines start with `" V"` or `" A"` (with leading space)
- Filter lines start with `"  "` (two spaces)
- Now correctly parses actual FFmpeg output format

### Issue 3.5: Python Executor Environment Exposure
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `internal/execution/python_executor.go` - Added `getControlledPythonEnv()`

**Root Cause**: Python execution inherited entire host environment by default.

**Implemented Correction**: 
- Implemented controlled environment policy with allowlisted variables only:
  - PATH, HOME, USER, USERNAME, TEMP, TMP, TMPDIR
  - PYTHONPATH, PYTHONHOME, VIRTUAL_ENV, CONDA_PREFIX, CONDA_DEFAULT_ENV
  - LANG, LC_ALL, LC_CTYPE
- User-provided environment variables from payload are added on top
- PATH always ensured present
- Prevents leaking sensitive host environment variables (API keys, tokens, etc.)

### Issue 3.6: Execution Timing Accuracy
**Status**: ✅ **RESOLVED**  
**Affected Files**: 
- `internal/execution/ffmpeg_executor.go` - Fixed to use captured `startTime`
- `internal/execution/python_executor.go` - Fixed to use captured `startTime`
- `internal/execution/blender_executor.go` - Verified correct

**Root Cause**: Some executors used `time.Since(time.Now())` which returns ~0ms.

**Implemented Correction**: 
- All executors now capture `startTime := time.Now()` at function entry
- Use `time.Since(startTime).Milliseconds()` for accurate duration
- Error paths also use captured startTime for timing

---

## STAGE 4: End-to-End Testing

### Issue 4.1: No Real Blender/FFmpeg/Python Execution Tests
**Status**: 🔄 **PENDING**  
**Affected Files**: 
- `tests/integration/m19_runtime_adapters_test.go` - Tests use mock/skip when executables not found

**Root Cause**: Integration tests gracefully skip when executables unavailable, but no mandatory real execution tests.

**Required Correction**: Add tests that execute real Blender/FFmpeg/Python where available.

### Issue 4.2: No Cross-Runtime Worker Tests
**Status**: 🔄 **PENDING**  
**Required Correction**: Test workers with different capability sets.

### Issue 4.3: No Fault Injection Tests for New Runtime Path
**Status**: 🔄 **PENDING**  
**Required Correction**: Test missing executable, invalid version, missing input asset, worker disconnect, etc.

---

## Summary of Completed Fixes

| Priority | Issue | Component | Status |
|----------|-------|-----------|--------|
| P0 | Automatic runtime discovery at worker startup | Worker Agent | ✅ Done |
| P0 | Real memory/disk metrics (replace hardcoded) | Worker Agent | ✅ Done |
| P0 | Task leasing from executor registry | Worker Agent | ✅ Done |
| P0 | Desktop → Adapter workload submission | Desktop/Coordinator | ✅ Done |
| P0 | Input asset transfer to workers | Worker/Coordinator/Storage | 🔄 Partial |
| P0 | Output artifact transfer from workers | Worker/Coordinator/Storage | 🔄 Partial |
| P1 | GPU discovery and reporting | Worker/Adapters | ✅ Done |
| P1 | FFmpeg parser whitespace fix | FFmpeg Adapter | ✅ Done |
| P1 | Python environment isolation | Python Executor | ✅ Done |
| P1 | Compatibility enforcement validation | Scheduler/Frontend | ✅ Done |
| P1 | Execution timing accuracy | All Executors | ✅ Done |
| P2 | Real execution integration tests | Tests | 🔄 Pending |
| P2 | Cross-runtime worker tests | Tests | 🔄 Pending |
| P2 | Fault injection tests | Tests | 🔄 Pending |

---

## Files Modified

### Stage 1 - Worker Runtime Discovery
1. `internal/worker/agent.go` - Runtime discovery, real metrics, GPU detection
2. `internal/worker/heartbeat.go` - GPU and available resources in heartbeat
3. `cmd/worker/main.go` - Warn instead of fatal for unknown task types

### Stage 2 - Desktop Submission
4. `internal/desktop/service.go` - SubmitWorkload binding
5. `internal/desktop/app.go` - Wails binding for SubmitWorkload
6. `internal/desktop/dto.go` - SubmitWorkloadRequest DTO
7. `desktop/frontend/src/pages/Runtimes.tsx` - Use SubmitWorkload API
8. `desktop/frontend/src/store/appStore.ts` - Added SubmitWorkload to store

### Stage 3 - Resource Accuracy & Security
9. `examples/adapters/ffmpeg/adapter.go` - Fixed parser whitespace issues
10. `internal/execution/python_executor.go` - Restricted environment variables
11. `examples/adapters/blender/adapter.go` - Exported discovery functions
12. `examples/adapters/ffmpeg/adapter.go` - Exported discovery functions
13. `examples/adapters/python/adapter.go` - Exported discovery functions

### Stage 4 - Execution Accuracy
14. `internal/execution/ffmpeg_executor.go` - Fixed timing measurements
15. `internal/execution/python_executor.go` - Fixed timing and environment

---

## Validation Results

```powershell
# Go validation
go build ./...          ✅ PASS
go vet ./...            ✅ PASS
go test ./... -count=1  ✅ PASS (all unit, integration, benchmarks)

# Frontend validation
cd desktop/frontend && npx tsc --noEmit  ✅ PASS

# Wails build
wails build -platform windows -clean     ✅ PASS
```

---

## Remaining Work

1. **Asset Transfer Implementation**: Complete input asset download and output artifact upload in worker
2. **Protobuf Extension**: Add output artifact fields to `SubmitResultRequest` 
3. **Real Execution Tests**: Add tests with actual Blender/FFmpeg/Python executables
4. **Cross-Runtime Tests**: Test workers with different capability combinations
5. **Fault Injection**: Test missing executables, invalid versions, worker disconnects

---

## Git Commits

The following changes have been made to the working tree:

- `cmd/desktop/main.go` - Register Blender/FFmpeg/Python adapters
- `cmd/worker/main.go` - Warn instead of fatal for unknown task types
- `internal/worker/agent.go` - Runtime discovery, real metrics, GPU detection
- `internal/worker/heartbeat.go` - GPU and available resources in heartbeat
- `internal/coordinator/server.go` - Enhanced worker capability reporting
- `internal/desktop/service.go` - SubmitWorkload binding
- `internal/desktop/app.go` - Wails binding for SubmitWorkload
- `internal/desktop/dto.go` - SubmitWorkloadRequest DTO and enhanced WorkerDTO
- `internal/execution/ffmpeg_executor.go` - Fixed timing measurements
- `internal/execution/python_executor.go` - Fixed timing and environment isolation
- `examples/adapters/blender/adapter.go` - Exported discovery functions
- `examples/adapters/ffmpeg/adapter.go` - Exported functions, fixed parser whitespace
- `examples/adapters/python/adapter.go` - Exported discovery functions
- `desktop/frontend/src/pages/Runtimes.tsx` - Use SubmitWorkload API, fixed compatibility
- `desktop/frontend/src/store/appStore.ts` - Added SubmitWorkload to store
- `desktop/frontend/wailsjs/go/models.ts` - Regenerated bindings

All builds pass, all tests pass, TypeScript compiles cleanly, Wails build succeeds.