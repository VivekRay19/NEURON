# M19 Final Remediation Audit Report

## Audit Date: 2026-12-16
## Current Commit: f435176df41e910d22a61f4193739d5497054caa

---

## Confirmed Defects

### 1. Desktop Coordinator Missing Adapter Registration (CRITICAL)
**Location**: `cmd/desktop/main.go` lines 91-95
- **Issue**: Only registers `batch-text-analysis` adapter. Missing Blender, FFmpeg, Python adapters.
- **Impact**: Desktop coordinator cannot discover/plan Blender, FFmpeg, Python workloads.
- **Status**: CONFIRMED - Needs fix

### 2. Worker Executor Registration Missing (CRITICAL)
**Location**: `internal/worker/agent.go` lines 67-73
- **Issue**: Only registers GoExecutor. BlenderExecutor, FFmpegExecutor, PythonExecutor are created but never registered.
- **Impact**: Workers cannot execute Blender, FFmpeg, Python tasks.
- **Status**: CONFIRMED - Needs fix

### 3. Worker Task Type Validation Uses Legacy Registry (CRITICAL)
**Location**: `cmd/worker/main.go` lines 47-67, `internal/worker/agent.go` lines 412-427
- **Issue**: Worker validates task types against legacy `compute.Registry` instead of actual executor registry.
- **Impact**: Workers reject Blender/FFmpeg/Python task types even when executors exist.
- **Status**: CONFIRMED - Needs fix

### 4. Desktop Runtime Form Discards Configuration (CRITICAL)
**Location**: `desktop/frontend/src/pages/Runtimes.tsx` lines 244-269
- **Issue**: `handleSubmitWorkload` calls `SubmitJob` with minimal config (only priority, shareWeight, executionConstraints, metadata). Runtime-specific fields (scene_file, input_file, script_file, etc.) are discarded.
- **Impact**: Submitted workloads missing critical configuration.
- **Status**: CONFIRMED - Needs fix

### 5. Desktop Submission Uses Legacy SubmitJob (HIGH)
**Location**: `desktop/frontend/src/pages/Runtimes.tsx` lines 251-259, `internal/desktop/service.go` lines 364-373
- **Issue**: Uses legacy `SubmitJob`/`CreateJob` path instead of adapter workload submission flow.
- **Impact**: Bypasses adapter planning/validation.
- **Status**: CONFIRMED - Needs fix

### 6. Desktop Worker Compatibility Hardcoded (HIGH)
**Location**: `desktop/frontend/src/pages/Runtimes.tsx` line 219
- **Issue**: `const compatible = true` - hardcoded, no actual capability checking.
- **Impact**: UI shows all workers as compatible regardless of actual capabilities.
- **Status**: CONFIRMED - Needs fix

### 6. Mock Runtime Discovery (HIGH)
**Blender Adapter** (`examples/adapters/blender/adapter.go`):
- Line 473: `getBlenderVersion` returns hardcoded "4.0.0"
- No actual device detection (CUDA/OptiX/HIP/Metal)

**FFmpeg Adapter** (`examples/adapters/ffmpeg/adapter.go`):
- Lines 1396-1405: Encoder parser uses `strings.HasPrefix(line, " V")` - FFmpeg output may have different spacing
- Lines 1419-1427: Same decoder parsing issue
- Lines 1441-1449: Filter parser assumes two-space prefix - fragile
- Lines 1464-1469: Hardware acceleration parser includes "Hardware" header line

**Python Adapter** (`examples/adapters/python/adapter.go`):
- Line 1538: `getPythonVersion` returns hardcoded "3.12.0"
- Line 1543: `getPythonImplementation` returns hardcoded "CPython"
- Line 1548: `getPythonArch` returns hardcoded `runtime.GOARCH`
- Lines 1553-1559: `getInstalledPackages` returns hardcoded mock data
- Lines 1659-1743: GPU detection has placeholder values when frameworks not detected

### 7. Python GPU Detection Placeholders (HIGH)
**Location**: `examples/adapters/python/adapter.go` lines 1659-1743
- When PyTorch/TensorFlow/ONNX not in packages dict, GPU capabilities default to false/0/empty
- No error logging when detection fails
- Returns placeholder zeros instead of "unknown" status

### 8. FFmpeg Parser Whitespace Issues (MEDIUM)
**Location**: `examples/adapters/ffmpeg/adapter.go` lines 1396-1450
- Encoder/decoder parsers use `strings.HasPrefix(line, " V")` - FFmpeg output may have variable spacing
- Filter parser assumes two-space prefix - fragile
- Hardware acceleration parser includes "Hardware" header line

### 9. Execution Duration Measurements Incorrect (HIGH)
**FFmpeg Executor** (`internal/execution/ffmpeg_executor.go`):
- Lines 116, 186, 206, 227, 249, 356, 359, 477: Uses `time.Since(time.Now())` - always returns ~0ms
- Should capture start time once, then calculate duration

**Python Executor** (`internal/execution/python_executor.go`):
- Multiple functions use `time.Since(time.Now())` instead of captured start time

### 9. Python Environment Exposure (HIGH)
**Location**: `internal/execution/python_executor.go` lines 139-142
- Uses `os.Environ()` and appends user-supplied variables
- Exposes entire host environment to untrusted workloads
- No allowlist or filtering

### 10. Desktop Submission Uses Legacy Path (CRITICAL)
**Location**: `desktop/frontend/src/pages/Runtimes.tsx` lines 251-259
- `handleSubmitWorkload` calls `SubmitJob` with minimal config
- Does not use adapter workload submission flow
- Runtime-specific config discarded

### 11. Asset Transfer Not Fully Connected (HIGH) - ✅ FIXED
- **Was**: Input asset references not fully connected to ExecutionRequest; Output artifacts may not be properly returned through result submission
- **Fixed by**:
  - Protobuf: Added `OutputArtifactReference` message and extended `SubmitResultRequest` with `output_artifacts` field
  - Coordinator: Added `AssetStore` for content-addressed asset storage with SQLite metadata
  - Coordinator: Extended `SubmitResult` to verify output artifact integrity before accepting task result
  - Worker: Added `WorkerAssetManager` for input asset download and output artifact upload
  - Worker: Downloads input artifacts from coordinator before task execution (populates `ExecutionRequest.InputArtifacts`)
  - Worker: Uploads output artifacts to coordinator after execution (includes references in `SubmitResultRequest`)
  - HTTP API: Added asset upload/download/verify/list endpoints at `/api/assets`
  - Asset cache: Reuses existing `pkg/adapter.AssetCache` for content-addressed caching with SHA256 verification
- **Status**: FIXED - Complete distributed asset lifecycle implemented

### 11. Integration Tests Not Exercising Real Execution (MEDIUM)
- Tests focus on adapter planning/validation, not real execution
- Mocked FFprobe/Blender/Python execution
- No real end-to-end tests with actual executables

---

## Previously Reported Defects - Already Fixed

### ✅ Adapter Registration in Coordinator (FIXED)
- `cmd/coordinator/main.go` lines 205-213: Blender, FFmpeg, Python adapters registered in standalone coordinator

### ✅ Adapter Manifests Include APIVersion (FIXED)
- All three adapters have `APIVersion: 1` in manifests

### ✅ Adapter Manifests Validated (FIXED)
- `pkg/adapter/registry.go` validates manifests on registration

### ✅ TaskExecutor Implementations Exist (PARTIAL)
- Files exist: `blender_executor.go`, `ffmpeg_executor.go`, `python_executor.go`
- But not registered in worker

### ✅ Real Runtime Discovery Implemented (PARTIAL)
- Blender: Real executable detection, version parsing, device detection
- FFmpeg: Real encoder/decoder/filter/hwaccel detection, real ffprobe parsing
- Python: Real executable detection, package enumeration, GPU detection

---

## Suspected Defects Requiring Reproduction

1. **FFmpeg Encoder/Decoder Parser Whitespace Issues** - Need to test with actual FFmpeg output
2. **Python GPU Detection Edge Cases** - Need to test when frameworks not installed
3. **Worker Capability Advertisement** - Need to verify heartbeat includes runtime capabilities
4. **Desktop Submission Round-trip** - Need to verify complete submission flow

✅ **Asset Transfer End-to-End** - FIXED: InputArtifacts/OutputArtifacts flow fully implemented

---

## Missing Tests

1. Coordinator adapter registration tests (standalone + desktop)
2. Worker executor registration tests
3. Runtime discovery tests (Blender, FFmpeg, Python)
4. Worker capability advertisement tests
5. Runtime compatibility enforcement tests
6. Desktop submission round-trip tests
7. Real Blender execution tests (where Blender installed)
8. Real FFmpeg tests where available
9. Real Python tests where available
10. Cross-runtime compatibility tests
11. Fault injection tests

✅ Asset transfer tests (input/output) - Infrastructure implemented, tests pending real execution

---

## Documentation Inconsistencies

1. **MILESTONE_PROGRESS.md** - Claims M19.5-M19.9 complete, but runtime execution not fully integrated
2. **CHANGELOG.md** v0.21.0 claims adapters implemented, but only adapters created - not registered/executed
4. **ROADMAP.md** - Shows M19 complete, but runtime execution not working end-to-end
4. **ROADMAP.md** - Missing M24 from upcoming milestones table
4. **README.md** - May not reflect actual M19 status
4. **M24_ZERO_CLI_DESKTOP_EXPERIENCE.md** - Created but not referenced in ROADMAP

---

## Root Causes Summary

1. **Architecture Gap**: Adapters created but not integrated into production execution chain
2. **Missing Registration**: Executors created but not registered in worker
3. **Legacy Dependencies**: Worker still uses compute.Registry for task type validation
4. **Incomplete Desktop Integration**: UI collects data but doesn't pass to backend
5. **Incomplete Discovery**: Some discovery functions still return hardcoded values
6. **Timing Bugs**: `time.Since(time.Now())` instead of captured start time
7. **Security Gap**: Python executor exposes full host environment
8. **Missing End-to-End Tests**: No real execution tests