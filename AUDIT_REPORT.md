# M19 Production Readiness Audit Report

## Audit Date: 2026-12-16
## Repository Commit: 587ef27e5cedc7bc4e242e7f83d291c39c8c08c2

---

## Confirmed Defects

### 1. Production Adapter Registration (CRITICAL)
**Location**: `cmd/coordinator/main.go` line 197-199
- Only `batchtext.NewAdapter()` is registered
- Blender, FFmpeg, Python adapters are NOT registered in production coordinator startup
- Only test code registers them

### 2. Real Worker Execution (CRITICAL)
**Location**: `cmd/worker/main.go` lines 56-60
- Only GoExecutor registered (Monte Carlo Pi, Mandelbrot, batch-text-analysis)
- No Blender, FFmpeg, or Python executors registered
- No TaskExecutor implementations for Blender/FFmpeg/Python exist

### 3. Runtime Capability Discovery (CRITICAL)
**Locations**: 
- `examples/adapters/blender/adapter.go` line 431: `getBlenderVersion` returns hardcoded "4.0.0"
- `examples/adapters/ffmpeg/adapter.go` lines 1358-1363: Mock FFprobe metadata returned
- `examples/adapters/python/adapter.go` lines 1358-1395: Hardcoded Python version "3.12.0", mock package list

### 4. Worker Capability Advertisement (CRITICAL)
**Location**: `internal/worker/agent.go` - Workers don't discover/populate runtime capabilities during startup
- Workers register with only Go capabilities
- No runtime capability discovery during worker startup

### 5. Runtime-Aware Scheduling Enforcement (HIGH)
**Location**: `internal/coordinator/scheduler.go` - Need to verify runtime compatibility is enforced during task leasing
- Need to verify `getCompatibleTaskTypesForWorker()` filters by runtime capabilities

### 6. Desktop Workload Submission (HIGH)
**Location**: `desktop/frontend/src/pages/Runtimes.tsx` line 244-270
- `handleSubmitWorkload` calls `SubmitJob` with minimal config (priority, shareWeight, executionConstraints, metadata)
- Runtime-specific fields (scene_file, input_file, script_file, etc.) are NOT passed
- Uses legacy `SubmitJob` path instead of adapter-specific workload submission

### 7. Desktop Compatibility UI (HIGH)
**Location**: `desktop/frontend/src/pages/Runtimes.tsx` line 219
- `const compatible = true` - Hardcoded compatibility
- No actual capability checking

### 8. Mock Runtime Discovery (HIGH)
**Locations**:
- Blender adapter: Hardcoded Blender version, no actual executable detection
- FFmpeg adapter: Mock FFprobe metadata, mock encoders/decoders/filters/hardware
- Python adapter: Hardcoded Python version, mock package list, mock GPU capabilities

---

## Previously Reported Defects - Need Verification

- [ ] Desktop workload submission uses legacy SubmitJob path
- [ ] Worker runtime capability registration missing
- [ ] Adapter registration only in test code
- [ ] No Blender/FFmpeg/Python executors in worker

---

## Missing Tests

- [ ] Coordinator adapter registration tests
- [ ] Worker runtime discovery tests  
- [ ] Blender/FFmpeg/Python executor tests
- [ ] End-to-end Blender render test
- [ ] End-to-end FFmpeg transcode test
- [ ] End-to-end Python execution test
- [ ] Cross-runtime compatibility tests
- [ ] Fault injection tests

---

## Documentation Inconsistencies

- MILESTONE_PROGRESS.md claims M19.5-M19.9 complete, but runtime execution not implemented
- CHANGELOG.md v0.20.0 claims adapters implemented, but only adapters created, not registered/executed
- ROADMAP.md shows M19 complete, but runtime execution not working