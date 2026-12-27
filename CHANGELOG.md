# NEURON Changelog
     
All notable changes to this project will be documented in this file.
     
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Official NEURON Logo Integration** (`assets/branding/`): Added the unchanged uploaded logo source (`neuron-logo-original.png`), a centered 1024x1024 high-resolution PNG master (`neuron-icon.png`), and a 7-frame Windows ICO (`neuron.ico`) containing 16, 24, 32, 48, 64, 128, and 256 px frames
- **Branding Asset Generator** (`scripts/generate-branding-icons.py`): Reproducible Pillow-based workflow that crops/resizes proportionally without redrawing or altering the artwork, packs the multiresolution ICO, verifies all frames, and syncs `build/appicon.png` and `build/windows/icon.ico`
- **Desktop Branding Integration**: Official logo applied to the executable icon resource, Wails window/taskbar icon, expanded and collapsed sidebar, onboarding Welcome step, initialization screen, and embedded favicon; replaced the previous placeholder SVG favicons

### Changed

- **Windows Build/Packaging Icon Configuration** (`wails.json`): Pointed NSIS installer/uninstaller/shortcut icon references to the existing `build/windows/icon.ico` and removed stale references to non-existent installer bitmap files; preserved the `neuron-desktop.exe` executable name
- **Desktop Branding Documentation**: Documented the canonical branding assets, regeneration workflow, Wails icon inputs, installer limitations, and Windows icon-cache refresh guidance in `README.md`

### Fixed

- **Desktop Startup Reliability**: Preserved background mDNS startup, structured startup logging, and resolution of relative discovery database paths under `%APPDATA%\NEURON` so the desktop app launches when started from File Explorer or other working directories

## [0.24.0] - 2026-12-20

### Added - Milestone 23: Polyglot Runtime, Security & Fault-Tolerant Execution (Foundation)

- **Language Evaluation Matrix** (`docs/architecture/M23_LANGUAGE_EVALUATION.md`): Comprehensive assessment of Go, Rust, Python, C/C++, TypeScript, WebAssembly for NEURON suitability with numerical scoring matrix
- **Rust Execution Runtime** (`runtimes/rust/`): Memory-safe native runtime with JSON-lines protocol version 1; deterministic workloads (rust_vector_sum, rust_vector_dot, rust_vector_scale); health check via --health flag; bounded protocol (10 MB max)
- **Go RustExecutor Bridge** (`internal/execution/rust_executor.go`): TaskExecutor interface implementation; process management via exec.CommandContext; protocol version validation; request/response ID validation; timeout and cancellation support; controlled environment variables
- **Error Classification System** (`internal/execution/error_classification.go`): 12 standard error categories (RUNTIME_UNAVAILABLE, RUNTIME_CRASH, WORKER_UNAVAILABLE, RESOURCE_EXHAUSTED, INPUT_INVALID, OUTPUT_INVALID, ASSET_INTEGRITY_FAILURE, TIMEOUT, CANCELLED, CAPABILITY_MISMATCH, SECURITY_VIOLATION, INTERNAL_ERROR); retry eligibility classification; recovery level determination (5 levels)
- **Runtime Registry Integration** (`internal/worker/agent.go`): Worker capability discovery for Rust runtime; health check integration; runtime registration in worker agent; graceful degradation when Rust unavailable
- **Architecture Documentation**: 7 comprehensive architecture documents covering language evaluation, polyglot architecture, execution contract, recovery design, security architecture, runtime selection, and acceptance criteria
- **Unit Tests**: Rust executor tests (task types, runtime ID, missing runtime, health check, cancel); error classification tests (all 12 categories, recovery levels)

### Added - Milestone 23 Phase 2: Runtime Hardening & Recovery

- **Rust Runtime Hardening**: Replaced handwritten JSON parser with serde_json; typed request/response structures; proper Unicode and escaped-string handling; numeric validation; missing-field validation; malformed JSON rejection; bounded request/response sizes (10 MB); input size limits (1M values); finite number validation
- **Go RustExecutor Bridge Hardening**: Concurrent stdout/stderr draining (deadlock prevention); bounded output capture; request/response ID validation; protocol version validation; structured error propagation; timeout and cancellation support; controlled environment variables; Windows-compatible process execution
- **Circuit Breakers** (`internal/execution/circuit_breaker.go`): Three-state state machine (CLOSED/OPEN/HALF_OPEN); configurable failure threshold, observation window, cooldown, max half-open probes; thread-safe state transitions; invalid-input and cancellation errors do not trip the breaker; security violations fail closed
- **Error Classification Integration** (`internal/worker/agent.go`): Integrated ClassifyError into worker agent execution path; replaced string-based isRetryableError with structured classification; circuit breaker records failures; structured error metadata (category, code, component, timestamp, retry eligibility)
- **Runtime Selection & Performance Tracking** (`internal/worker/agent.go`): Runtime selection reason recording (RuntimeSelectionRecord); historical performance tracking (PerformanceTracker); execution duration, success/failure, retry count metrics; retention policies (1000 entries per runtime/task type)
- **Dashboard Runtime Monitoring** (`internal/dashboard/http.go`, `desktop/frontend/src/pages/Runtimes.tsx`): Runtime health status (healthy/degraded/unavailable); circuit breaker state display; worker compatibility table; /api/runtimes endpoint; recovery timeline section
- **Integration Tests** (`tests/unit/rust_integration_test.go`): Go-to-Rust interoperability tests with fake binary; vector sum/dot/scale execution; invalid payload rejection; unsupported task type; context cancellation; missing runtime error; concurrent executions

### Added - Milestone 23 Phase 3: Runtime Reliability & Production Monitoring

- **Go-Rust Protocol Compatibility**: Fixed field name mismatch (Go `json:"version"` â†’ `json:"protocol_version"` to match Rust serde); added strict task ID validation; health check validates runtime identity, version, and protocol version
- **Deadlock-Free Process Communication**: Concurrent goroutine-based stdout/stderr draining; bounded output capture (10 MB response, 64 KB stderr); request size validated before execution; process terminated on cancellation/timeout/limit exceeded
- **Rust Input/Output Boundaries**: Bounded input reader enforces MAX_REQUEST_BYTES during reading; response size checked before writing; no partial JSON output; structured size-limit failure
- **Circuit Breaker Observation Window**: Time-windowed failure tracking; expired failures evicted; FailureCount() returns in-window failures; CooldownRemaining() reports remaining cooldown; thread-safe concurrent access
- **Circuit Breaker Retry Semantics**: OPEN circuit reports Retryable: true for coordinator reassignment; security violations remain non-retryable
- **Runtime Telemetry & Recovery Persistence**: SQLite `runtime_telemetry` and `recovery_events` tables with migrations; Upsert/GetRuntimeTelemetry; Record/GetRecoveryEvents with pagination; CleanupOldRecoveryEvents with retention
- **Dashboard Monitoring API**: `/api/runtimes/telemetry`, `/api/runtimes/circuit-breakers`, `/api/recovery-events` endpoints
- **Performance Tracking Integration**: PerformanceTracker.Record() connected to successful and failed executions; records runtime ID, workload type, duration, success/failure, worker ID, error category
- **Storage & Telemetry Tests** (`tests/unit/storage_telemetry_test.go`): Telemetry upsert/retrieval; recovery event persistence/pagination/cleanup
- **Circuit Breaker Tests** (`tests/unit/circuit_breaker_test.go`): Observation window, expiry, concurrent access, GetInfo, cooldown tracking

### Added - Milestone 23 Phase 4: Final Implementation & Production Hardening

- **Durable Distributed Runtime Telemetry**: Added `ReportRuntimeTelemetry` gRPC RPC with protobuf regeneration; coordinator-side handler with worker identity validation; SQLite `runtime_telemetry` persistence; worker-side telemetry reporting integrated into heartbeat loop; authenticated worker identity verification; upsert semantics for duplicate protection
- **Distributed Circuit Breaker Propagation**: Circuit breaker states persisted via `runtime_telemetry` table; worker telemetry includes circuit breaker state in heartbeat reports; coordinator distinguishes worker online/offline from runtime healthy/unavailable; stale telemetry detection via timestamps
- **Coordinator-Level Cross-Runtime Failover**: Error classification integration in `ReportTaskFailure` handler; retry eligibility checking via `FailTask` mechanism; retry budget enforcement via `MaxAttempts`; compatible alternative worker discovery via `findCompatibleAlternativeWorkers`; recovery event persistence for all failover decisions; lease fencing via `ValidateLease`; security failures remain non-retryable (fail closed)
- **Dashboard Security**: `/api/recovery-events` endpoint with job ownership authorization; unauthenticated access rejected (401); authorized job history filtering by owner_id; unauthorized rejection (403); pagination with bounded results (max 1000); deterministic ordering
- **Project Rebranding**: Complete NEXUS → NEURON rebranding across Go module path, internal imports, executable names, environment variables, database filenames, data directories, Wails application, frontend, documentation, and GitHub URLs; backward-compatible aliases for NEXUS_* environment variables and legacy database paths

### Fixed - Milestone 23 Phase 7: Critical Failover Repair

- **Atomic Failover Reassignment** (`internal/coordinator/task_queue.go`): Added `FailAndRequeueTaskToWorker()` — atomic LEASED→QUEUED transition with `AssignedWorker` set to replacement worker, eliminating the intermediate unassigned QUEUED state that made targeted failover impossible
- **Coordinator-Authoritative Error Classification** (`internal/coordinator/scheduler.go`): `ReportTaskFailure()` always uses `execution.ClassifyError()` for coordinator-determined retry eligibility; worker-supplied `Retryable` is never trusted; SECURITY_VIOLATION, INPUT_INVALID, CAPABILITY_MISMATCH, ASSET_INTEGRITY_FAILURE, CANCELLED, RUNTIME_UNAVAILABLE, and INTERNAL_ERROR fail closed
- **Genuine Runtime Compatibility** (`internal/coordinator/scheduler.go`): `findCompatibleAlternativeWorkers()` now uses `RuntimeCompatibilityEngine.Evaluate()` for deep compatibility (required runtime ID, availability, circuit breaker status, OS/arch, CPU/memory/GPU, checkpoint) and falls back to enhanced runtime-capability checks for legacy tasks
- **Circuit Breaker Status Check**: Workers with `RuntimeCapability.Status == "open"` are excluded from failover candidates
- **Compatibility Engine Fix** (`internal/coordinator/runtime_compatibility.go`): Fixed `Compatible` field never initialized to `true` — `Evaluate()` was always returning incompatible

### Fixed - Milestone 23 Phase 8: Deep Correctness Audit, Failover Hardening, CI and Documentation

- **Task-Specific Compatibility** (`internal/coordinator/scheduler.go`): `findCompatibleAlternativeWorkers()` refactored to accept a task ID and evaluate compatibility against the failed task's own `PortableTaskSpec` metadata, not an arbitrary task sharing the same type
- **Target Worker Revalidation** (`internal/coordinator/task_queue.go`): `FailAndRequeueTaskToWorker()` revalidates target worker is online, has available slots, and supports the task type before committing reassignment; refuses reassignment if target is offline, full, or incompatible
- **Coordinator-Authoritative Retry Policy** (`internal/coordinator/scheduler.go`): `ReportTaskFailure()` always uses `execution.ClassifyError()` for retry eligibility; worker-supplied `Retryable` field is never trusted; unknown/malformed error categories fail safely
- **Deep Runtime Compatibility** (`internal/coordinator/runtime_compatibility.go`): Required runtime check now verifies `Available == true` and circuit breaker `Status != "open"`; memory/disk unknown-handling fails closed when available resources are 0; circuit breaker state checked for all runtimes supporting the task's workload type; `Compatible` field initialized to `true`
- **Recovery Event Accuracy** (`internal/coordinator/scheduler.go`): `recordRecoveryEvent()` uses nanosecond timestamp + taskID for EventID uniqueness, stores actual error code from classified error, stores runtime ID, logs storage errors at Warn level
- **Comprehensive Failover Tests** (`tests/unit/failover_test.go`): 17 tests covering full lifecycle, no alternative, budget exhaustion, wrong lease/worker, duplicate reports, security/input fail-closed, target worker offline/full/runtime-unavailable, concurrent reports, and 9 runtime compatibility scenarios including task-independent evaluation
- **CI Workflow** (`.github/workflows/ci.yml`): GitHub Actions with Go build/vet/test, Go race detector (Linux), TypeScript check + build, Rust fmt/clippy/test/build
- **Documentation Reconciliation**: README Go version (1.26+), ROADMAP Phase 7, MILESTONE_PROGRESS Phase 7+8, acceptance criteria updated, verification report test counts corrected

### Fixed - Milestone 23 Phase 8.2: CI Repair and Final Failover Correctness

- **Rust Compilation Fix** (`runtimes/rust/src/main.rs`): Fixed `E0425` error where variable `n` was referenced out of scope in `execute_vector_sum()`. Changed to use `num` (the match expression result).
- **Linux Go Build Fix** (`internal/process/manager.go`): Split Windows-specific code into `manager_windows.go` with `//go:build windows` constraint. Removed unconditional import of `golang.org/x/sys/windows`.
- **Linux Go Build Fix** (`internal/execution/isolation_unix.go`): Removed unused imports (`runtime`, `time`), unused variable (`cleanup`), fixed `readLimitedPipe()` parameter type from `*os.File` to `io.ReadCloser`.
- **Windows-Specific Code Isolation** (`internal/distribution/host_protection_stub.go`): Added stub `detectForegroundAppWindows()` for non-Windows platforms referenced by `host_protection.go`.
- **Rust Formatting** (`runtimes/rust/src/main.rs`): Applied `cargo fmt` to resolve formatting issues.
- **Fail-Closed Compatibility** (`internal/coordinator/task_queue.go`): `FailAndRequeueTaskToWorker()` now rejects reassignment when `PortableTaskSpec` JSON is malformed, schema version is unsupported, compatibility evaluation returns an error, or compatibility result is nil. Evaluates the exact task specification.
- **Failed-Over Tracking Concurrency** (`internal/coordinator/scheduler.go`): Every read, write, and delete of `failedOverTasks` is protected by `failedOverMu`. Mutex is never held during database writes.
- **Compatibility Snapshot Deep Copy** (`internal/coordinator/runtime_compatibility.go`): Deep-copies `GPUInfo`, `ExecutionCapability`, `ResourceInfo`, `CheckpointFeatures`, `RuntimeMetadata`, and `RuntimeCapability` structs in `Evaluate()`. `RefreshCache()` also uses deep copies.
- **Recovery Event Lifecycle** (`internal/coordinator/scheduler.go`): Recovery events are mutually exclusive per failure report (`recovery_assignment_committed`, `recovery_execution_succeeded`, `recovery_failed`, `recovery_no_alternative`, `retry_budget_exhausted`). Failed-over tracking cleaned up safely.
- **Error Category Validation** (`internal/coordinator/scheduler.go`): `ReportTaskFailure()` validates `ErrorCategory` against supported set; unknown/malformed categories fail safely; worker `Retryable` never trusted.
- **33 Failover Tests** (`tests/unit/failover_test.go`): Full lifecycle, target worker revalidation (offline/full/runtime-unavailable), concurrent reports, task-specific compatibility, error category validation (6 new tests).

### Fixed - Milestone 23 Phase 8.5: CI Repair and Final Failover Correctness

- **Linux Foreground App Detection Test Fix** (`internal/distribution/host_protection_test.go`): Fixed `TestHostProtectionForegroundAppDetection` to be platform-aware. On non-Windows, `ForegroundApp` is correctly empty (no desktop API available). On Windows, `ForegroundApp` may be populated if there's an active foreground window.
- **Audit Report SHA** (`docs/audits/M23_PHASE8_CORRECTNESS_AND_CI_AUDIT.md`): Updated final SHA to `541ea40d758d929e114c15bb2f24414ceeeae9ef`; marked status as VERIFIED.

### Fixed - Milestone 23 Phase 8.3: CI Repair and Final Failover Correctness

- **Linux Rust Executor Integration Tests** (`tests/unit/rust_integration_test.go`): Fixed fake Rust runtime script to use POSIX shell constructs (no bash `<<<` here-string or `read -ra` array). Replaced here-string redirection with `echo | sed` pipeline and bash array iteration with `set --` and `$@` for POSIX compliance across Linux/macOS CI runners.
- **Audit Report SHA** (`docs/audits/M23_PHASE8_CORRECTNESS_AND_CI_AUDIT.md`): Updated final SHA to `541ea40d758d929e114c15bb2f24414ceeeae9ef`; marked status as VERIFIED.

### Fixed - Milestone 22 Stabilization

- **Task Type Dispatch**: Fixed distributed inference tasks to use `python_ai_inference_distributed` task type instead of `python_ai_inference`
- **Device Information Propagation**: Fixed executor to preserve runner's actual_device instead of overwriting with requested device; added RequestedDevice, ActualDevice, ActualProvider, CPUFallback fields
- **Virtual Environment Security**: Removed automatic dependency installation from untrusted workload payloads; virtual environments must be pre-provisioned by administrator
- **Input Artifact Naming**: Replaced filepath.Base() with unique deterministic logical names (input_00000001_filename.npy) to prevent collisions
- **Custom Module Execution**: Disabled by default; requires explicit allow_custom_modules configuration
- **Aggregation Counting**: Fixed to count individual inputs instead of completed tasks; added missing/duplicate/invalid index detection
- **Runner Script Discovery**: Added NEURON_PYTHON_RUNNER environment variable override; checks executable directory for packaged runner
- **Strict GPU Mode**: Added strict_gpu config to reject CPU fallback when non-CPU device required

### Documentation - Milestone 22 & 23

- Updated `README.md` - M22 complete, M23 in progress with polyglot architecture overview
- Updated `docs/ROADMAP.md` - M22 complete, M23 renamed to "Polyglot Runtime, Security & Fault-Tolerant Execution" and marked in progress
- Updated `docs/MILESTONE_PROGRESS.md` - M22 complete, M23 foundation complete with detailed task breakdown
- Created `docs/audits/M22_POST_IMPLEMENTATION_AUDIT.md` - Comprehensive M22 audit report
- Created `docs/architecture/M23_LANGUAGE_EVALUATION.md` - Language evaluation matrix
- Created `docs/architecture/M23_POLYGLOT_ARCHITECTURE.md` - Polyglot architecture design
- Created `docs/architecture/M23_EXECUTION_CONTRACT.md` - Universal execution contract
- Created `docs/architecture/M23_RECOVERY_DESIGN.md` - Recovery architecture design
- Created `docs/architecture/M23_SECURITY_ARCHITECTURE.md` - Security architecture design
- Created `docs/architecture/M23_RUNTIME_SELECTION.md` - Runtime selection design
- Created `docs/architecture/M23_ACCEPTANCE_CRITERIA.md` - M23 acceptance criteria

### Not Included in M23 Foundation

- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work)
- Circuit breakers (future work)
- Cross-runtime task migration (future work)
- Historical performance tracking (future work)
- Dashboard runtime monitoring (future work)
- Physical multi-machine validation (not performed)

## [0.23.0] - 2026-12-18

### Added - Milestone 22: Distributed AI Computing

- **Python Adapter - Distributed Inference** (`examples/adapters/python/adapter.go`): Added `python_ai_inference_distributed` workload type with mathematically correct batch decomposition, configurable task batch sizes, secure static runner integration, multi-framework support (ONNX Runtime, PyTorch, TensorFlow), full M19 asset pipeline integration
- **Python Executor - Static Runner & Asset Pipeline** (`internal/execution/python_executor.go`): Input artifact resolution via `resolveInputFile()`, temporary output directories with cleanup, static inference runner (`inference_runner.py`) via JSON config on stdin, multi-framework support (ONNX Runtime CPU/CUDA, PyTorch CPU/CUDA/MPS, TensorFlow), virtual environment support, output artifact upload via WorkerAssetManager
- **Static Inference Runner** (`internal/execution/python_runner/inference_runner.py`): Secure JSON-config-driven execution (no code interpolation), multi-framework support (ONNX Runtime CPU/CUDA/CoreML, PyTorch CPU/CUDA/MPS, TensorFlow CPU/GPU), virtual environment support, input format support (.npy, .npz, .json), custom module fallback, virtual environment isolation
- **Python Manifest Update** (`examples/adapters/python/manifest.go`): Added `python_ai_inference_distributed` workload type and capability
- **Integration Tests Updated** (`tests/integration/m19_runtime_adapters_test.go`): Added PythonAIInferenceDistributed test with 4 inputs, batch size 2 = 2 tasks; cross-runtime compatibility test

### Fixed - Milestone 22

- Fixed AI inference to use M19 asset pipeline (InputArtifacts for model/input, WorkerAssetManager for outputs)
- Replaced unsafe `fmt.Sprintf` code interpolation with secure static runner + JSON config
- Added distributed inference workload type with mathematically correct batch decomposition
- Python executor now properly resolves input files from input artifacts (downloaded by worker)
- Output files written to task-specific temp directories and uploaded as artifacts

### Documentation - Milestone 22 Completion

- Updated `README.md` - M22 marked complete, added AI inference workloads to supported table
- Updated `docs/ROADMAP.md` - M22 marked complete with detailed deliverables
- Updated `docs/MILESTONE_PROGRESS.md` - M22 marked complete with detailed task breakdown
- Updated `CHANGELOG.md` - Added M22 entry

## [0.22.0] - 2026-12-18

### Added - Milestone 21: Distributed Video Processing using FFmpeg

- **FFmpeg Adapter - Asset Pipeline Integration** (`examples/adapters/ffmpeg/adapter.go`): All workloads (transcode, video_segment, audio_process, probe, concat) use M19 asset pipeline; input files resolved from InputArtifacts; output files uploaded via WorkerAssetManager
- **FFmpeg Adapter - Segment Decomposition** (`examples/adapters/ffmpeg/adapter.go`): Mathematically correct segment calculation using math.Ceil; complete timeline coverage with final partial segment handling; configurable segment duration and overlap
- **FFmpeg Adapter - Video Concatenation** (`examples/adapters/ffmpeg/adapter.go`): New `ffmpeg_concat` workload type; concat demuxer for lossless segment assembly; segment artifact download via asset pipeline; final video verification via FFprobe
- **FFmpeg Executor - Asset Pipeline Integration** (`internal/execution/ffmpeg_executor.go`): Input files from InputArtifacts; temp output directories with cleanup; segment extraction via -ss/-t; transcoding with full codec support; audio processing with filters; concat demuxer execution; output artifact upload
- **FFmpeg Manifest Update** (`examples/adapters/ffmpeg/manifest.go`): Added `ffmpeg_concat` workload type and capability
- **Integration Tests Updated** (`tests/integration/m19_runtime_adapters_test.go`): Updated for all FFmpeg workload types

### Fixed - Milestone 21

- Fixed segment calculation bug that could omit final partial segment (now uses math.Ceil)
- FFmpeg executor now properly resolves input files from input artifacts (downloaded by worker)
- Output files written to task-specific temp directories and uploaded as artifacts
- Video concatenation uses FFmpeg concat demuxer for actual video assembly

### Documentation - Milestone 21 Completion

- Updated `README.md` - M21 marked complete, added FFmpeg workloads to supported table
- Updated `docs/ROADMAP.md` - M21 marked complete with detailed deliverables
- Updated `docs/MILESTONE_PROGRESS.md` - M21 marked complete with detailed deliverables
- Updated `CHANGELOG.md` - Added M21 entry

## [0.21.0] - 2026-12-18

### Added - Milestone 20: Distributed 3D Rendering using Blender

- **Blender Adapter - Frame-Based Rendering** (`examples/adapters/blender/adapter.go`): Frame-range decomposition with configurable start/end/step, render engine/device selection, resolution/output format, scene file asset dependency via M19 asset pipeline, one task per frame, frame aggregation with metadata
- **Blender Adapter - Tile-Based Rendering** (`examples/adapters/blender/adapter.go`): Single frame divided into configurable tile grid, border rendering via Blender's --render-border, automatic edge tile handling, tile coordinates in payload/result, tile aggregation with grid metadata
- **Blender Executor** (`internal/execution/blender_executor.go`): Asset pipeline integration (scene file from input artifacts), temporary output directory per task, frame rendering via standard Blender CLI, tile rendering via border rendering, output artifact upload via M19 WorkerAssetManager, output artifact persistence via M19 PersistTaskOutputArtifact
- **Blender Manifest Update** (`examples/adapters/blender/manifest.go`): Added `blender_render_frame` and `blender_render_tile` workload types
- **Integration Tests Updated** (`tests/integration/m19_runtime_adapters_test.go`): Updated to use `blender_render_frame` workload type

### Fixed - Milestone 20

- Blender executor now properly resolves scene file from input artifacts (downloaded by worker)
- Tile rendering uses correct border coordinate calculation (normalized 0.0-1.0)
- Output files written to task-specific temp directory and uploaded as artifacts

### Documentation - Milestone 20 Completion

- Updated `README.md` - M20 marked complete, added Blender workloads to supported table
- Updated `docs/ROADMAP.md` - M20 definition corrected to "Distributed 3D Rendering using Blender", added M20 section
- Updated `docs/MILESTONE_PROGRESS.md` - M20 marked complete with detailed deliverables
- Updated `CHANGELOG.md` - Added M20 entry

## [0.20.0] - 2026-12-16

### Added - Milestone 19: Native Application Integrations (Tasks 19.5-19.9)

- **Blender Adapter** (`examples/adapters/blender/`): Frame-based distributed rendering with scene file validation, frame range decomposition, render engine/device selection, and result aggregation
- **FFmpeg Adapter** (`examples/adapters/ffmpeg/`): Video/audio transcoding, segment-based distributed processing, audio processing, media probing; hardware acceleration detection (NVENC, QSV, VAAPI, AMF, CUDA, VideoToolbox)
- **Python AI Adapter** (`examples/adapters/python/`): General Python script execution, batch processing, AI inference, ML training, data processing; virtual environment support, requirements.txt, dependency fingerprinting, PyTorch/TensorFlow/ONNX/JAX/scikit-learn/numpy/pandas detection
- **Desktop Runtime UI** (`desktop/frontend/src/pages/Runtimes.tsx`): Unified runtime management page with Blender/FFmpeg/Python cards, worker compatibility matrix, GPU info, workload submission modal with runtime-specific forms for all 10 workload types
- **Integration Tests** (`tests/integration/m19_runtime_adapters_test.go`): Adapter planning/validation/aggregation/discovery, cross-runtime compatibility, error handling, HTTP API end-to-end
- **Benchmark Tests** (`tests/benchmarks/m19_runtime_adapters_bench_test.go`): Adapter planning/validation/aggregation/discovery, concurrent execution, coordinator integration, resource validation
- **Adapters Page Update**: Uses real backend data from GetAdapters binding instead of mock data
- **Runtimes Navigation**: New sidebar item with CPU icon linking to Runtimes page

### Fixed - Milestone 19 Tasks 19.5-19.9

- Adapter manifests now include APIVersion field for validation
- Python adapter handles both []any and []string for input_files
- Tests/benchmarks skip gracefully when executables not found (CI-friendly)
- Mock files created for benchmarks to test adapter logic without actual executables

### Documentation - Milestone 19 Completion

- Updated `README.md` - M19 marked complete
- Updated `docs/ROADMAP.md` - M19 marked complete
- Updated `docs/MILESTONE_PROGRESS.md` - M19 all tasks complete with detailed deliverables
- Updated `docs/M19_HYBRID_RUNTIME_ARCHITECTURE.md` - Architecture updated for all 5 adapters

## [0.19.0] - 2026-12-15
   
All notable changes to this project will be documented in this file.
   
The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.19.0] - 2026-12-15

### Added - Milestone 19: Language-Independent Execution Interface (Task 19.4)

- **Execution Interface** (`internal/execution/executor.go`): New TaskExecutor interface with Execute, Cancel, SupportedTaskTypes, RuntimeID, RuntimeVersion methods
- **Go Executor** (`internal/execution/go_executor.go`): Wraps compute.Registry, implements TaskExecutor interface, handles checkpointing, cancellation, and legacy Go task handlers
- **Protocol Buffers** (`api/NEURON/v1/cluster.proto`): Extended LeaseTaskResponse with PortableTaskSpec field (field 14) for language-independent task execution
- **Worker Agent** (`internal/worker/agent.go`): Replaced compute.Registry with execution.ExecutorRegistry, uses execution.TaskExecutor interface, handles PortableTaskSpec from LeaseTaskResponse
- **Protocol Buffers Regenerated**: `api/NEURON/v1/cluster.pb.go`, `cluster_grpc.pb.go`
- **Task Execution**: Uses execution.ExecutionRequest/TaskExecutionResult with portable task spec support
- **GoExecutor**: Wraps compute.Registry, implements TaskExecutor interface, handles checkpointing, cancellation, legacy Go task handlers
- **Backward Compatibility**: Legacy Go tasks without PortableTaskSpec continue working; existing compute.TaskHandler and CheckpointableTaskHandler work unchanged

### Fixed - Milestone 19 Task 19.4

- **Runtime Compatibility Enforcement**: Made mandatory (no longer gated by EnableResourceScoring)
- **Task-Level Compatibility**: PortableTaskSpec evaluated against worker RuntimeCapabilities during leasing
- **Fail-Closed Behavior**: Malformed PortableTaskSpec JSON, unsupported schema versions, unverifiable mandatory requirements now reject tasks
- **Task Metadata Persistence**: Added metadata_json column to tasks table for PortableTaskSpec persistence across restarts
- **Task-Level Compatibility During Leasing**: Evaluated against worker runtime capabilities atomically during leasing
- **Backward Compatibility**: Legacy tasks without PortableTaskSpec work unchanged; workers without RuntimeCapabilities assumed compatible

### Added - Milestone 19 Task 19.3 Audit Fixes

- **Runtime Compatibility Enforcement**: Now mandatory regardless of EnableResourceScoring setting
- **Task-Level PortableTaskSpec Compatibility**: Evaluated against worker runtime capabilities during leasing
- **Fail-Closed Behavior**: Malformed PortableTaskSpec JSON, unsupported schema versions, unverifiable mandatory requirements now reject tasks
- **Task Metadata Persistence**: Added metadata_json column to tasks table for PortableTaskSpec persistence across restarts
- **Task-Level Compatibility During Leasing**: Evaluated against worker runtime capabilities atomically during dequeue
- **Backward Compatibility**: Legacy Go tasks without PortableTaskSpec continue working; workers without RuntimeCapabilities assumed compatible

### Documentation - Milestone 19 Task 19.4

- Updated `README.md` - M19 marked In Development with Tasks 19.1-19.4 complete
- Updated `docs/ROADMAP.md` - M19 marked In Development, M1-M4 sections added, upcoming milestones updated
- Updated `docs/MILESTONE_PROGRESS.md` - M19 section with completed/pending tasks
- Updated `docs/ROADMAP.md` - M1-M4 sections added before M5, M19 status updated

## [0.18.0] - 2026-12-14

### Added - Milestone 18: System-wide Distribution Modes & Rebalancing

- **Distribution Policy Engine** (`internal/distribution/engine.go`): Evaluates per-application policies against M17 compatibility/benefit intelligence; supports manual/automatic/hybrid global modes with per-application overrides, approval workflows, resource ceilings, network constraints, adapter/workload allow-lists, local execution preference, and priority
- **Host Resource Protection** (`internal/distribution/host_protection.go`, `host_protection_windows.go`, `metrics.go`): CPU/memory/GPU reservations, foreground app detection via Windows API, adaptive throttle with hysteresis, local-worker-only scheduling throttling, config sanitization for NaN/Inf/out-of-bounds
- **Network Monitoring & Awareness** (`internal/distribution/network.go`): Per-worker latency/bandwidth/packet-loss measurements, recency-weighted aggregation, staleness detection, transfer cost estimation with payload-size awareness, conservative defaults for unknown links, immediate first measurement on startup
- **Network-Aware Scheduler Integration** (`internal/coordinator/scheduler.go`, `worker_capability.go`): Data-size-aware worker suitability scoring with network cost penalty, host protection throttle limited to `LocalWorkerID`, `CanScheduleWithNetwork` ordering by transfer cost, unhealthy-link exclusion (>500ms latency, >20% loss, cost >100)
- **Dynamic Workload Rebalancing** (`internal/coordinator/rebalancer.go`): Overload, disconnect, network degradation, and host-pressure triggers; checkpointed-task moves with lease/fencing validation; destination capacity and health checks; approval workflow for low-benefit plans; background evaluation with mode-aware auto-execution
- **Runtime Settings Persistence** (`internal/distribution/settings.go`, `internal/storage/sqlite.go`): `distribution_policies` and `distribution_settings` SQLite tables; `RuntimeSettings` loaded from DB on startup with config defaults; sanitization on load/save
- **Wails Bindings** (`internal/desktop/app.go`, `service_distribution.go`, `distribution_dto.go`): 14 new typed DTOs and bound methods (mode, policies, evaluation, host protection, network health, rebalance status/evaluate/approve/cancel, activity); no `map[string]any` in public bindings
- **Distribution Control Centre** (`desktop/frontend/src/pages/DistributionControl.tsx`): Six-section React page (Mode, Policies, Host Protection, Network Intelligence, Activity, Rebalancing) wired exclusively to real Wails APIs; live refresh, loading/error/empty states, no production mock data
- **Lifecycle Integration** (`internal/desktop/service.go`): Composition-root construction, immediate host metrics population, periodic loops (5s host metrics, 60s policy evaluation, 30s network measurement, 30s rebalance), idempotent start/stop, clean shutdown ordering

### Fixed - Milestone 18

- **Import Cycle Resolution**: Dependency inversion via `internal/interfaces` shared contracts; `interfacesâ†’discoveryâ†’coordinator` cycle broken by opaque `any` for `DistributionDecision.CompatResult`/`BenefitEstimate` while preserving concrete types internally
- **Duplicate Type Consolidation**: `DistributionMode`, `ResourceAllocation`, `NetworkConstraints` aliased from `interfaces`; single canonical definitions with field/behavior preservation
- **SQLite Temp DB Lock Fixes**: `t.TempDir()` for test isolation; connection close + background worker stop before DB cleanup; proper shutdown ordering
- **Throttle Semantics**: Deliberate bounds handling, NaN/Inf normalization to -1, clamping to [0,1], hysteresis with cooldown, immediate increase/deferred decrease
- **Rebalancer Test Fixtures**: Registered workers, heartbeats, genuinely running leased tasks, checkpoint metadata, lease/fencing re-validation, expired leases, invalid destinations, duplicate execution prevention, cancellation/approval paths, throttle bounds, DB cleanup ordering

### Documentation - Milestone 18

- Created `docs/M18_SYSTEM_WIDE_DISTRIBUTION.md` - Complete architecture and API documentation for distribution modes, policy engine, host protection, network-aware scheduling, rebalancing, persistence, security, APIs
- Created `docs/HOST_RESOURCE_PROTECTION.md` - CPU/memory/GPU reservations, foreground detection, thresholds, adaptive throttling, recovery
- Created `docs/NETWORK_AWARE_SCHEDULING.md` - Network measurement methodology, bandwidth/latency metrics, transfer-cost calculation, scheduler scoring, unknown/stale metrics handling
- Updated `README.md` - M18 marked complete with detailed feature list
- Updated `docs/ROADMAP.md` - M18 marked complete
- Updated `docs/MILESTONE_PROGRESS.md` - M18 section with deliverables, verification, limitations

### Limitations - Milestone 18

- **Manual mode is advisory** - NEURON records eligibility and recommendations but does not auto-execute; no force-distribute bypass for incompatible applications
- **Actual offload execution depends on adapters** - M18 provides policy/scheduling foundation; M19 adds native Blender/FFmpeg/Python integrations
- **Periodic network measurements** derive conservative values from worker-reported load with jitter; real RTT/throughput probes pending
- **GPU utilization not sampled** - reported as unavailable (-1) rather than inferred
- **Host protection is soft** - informs scheduling only; no OS-level CPU affinity or hard memory limits
- **Automatic mode executes approval-required rebalance plans** - operators wanting confirmation gate should use hybrid mode
- **Rebalancing only moves checkpointed/known-idempotent work** - streaming/non-checkpointable tasks never migrated

## [0.17.0] - 2026-12-14

### Added - Milestone 17: Workload Compatibility & Offloading Intelligence

- **Compatibility Engine** (`internal/discovery/compatibility.go`): Comprehensive workload compatibility validation including adapter capabilities, version compatibility (SemVer), trust/permissions, resource requirements, security/isolation, and runtime (OS/arch/container) compatibility with detailed requirement checks and confidence scoring
- **Worker Capability Reporting** (extended `api/NEURON/v1/cluster.proto`, `internal/coordinator/registry.go`, `internal/coordinator/worker_capability.go`): Workers now report actual CPU cores, memory (bytes), disk (bytes), GPU info (VRAM, compute capability, driver/CUDA versions), OS, architecture, supported workload types, and adapter capabilities during registration and heartbeats
- **Real Worker Data Integration** (`internal/coordinator/worker_capability.go`): Replaced hardcoded defaults (8GB RAM, 100GB disk, Windows/AMD64) with actual worker-reported data; updated `FilterCompatibleWorkers`, `GetClusterCapacity`, `GetCompatibleWorkers` to use real capabilities
- **Decomposition Engine** (`internal/discovery/decomposition.go`): 10 decomposition strategies (batch_processing, data_parallel, tile_based_rendering, frame_based_rendering, chunk_based, monte_carlo, map_reduce, pipeline, model_parallel, pipeline_parallel) with task generation, partitioning schemes (by_file, by_chunk, by_tile, by_frame, by_sample), and aggregation schemes (merge, reduce, concat, composite)
- **Benefit Estimator** (`internal/discovery/estimator.go`): Comprehensive offloading benefit estimation with local/distributed execution time, overhead breakdown (communication, scheduling, serialization), speedup projections with uncertainty, break-even analysis (task count, data size), resource savings (CPU, memory, GPU), cost estimation, and confidence factors
- **Scheduler Integration** (`internal/coordinator/scheduler.go`): Added `CanScheduleWorkload` and `GetCompatibleWorkers` methods; integrated `WorkerCapabilityMatcher` for compatibility-aware task assignment
- **Adapter SDK Extensions** (`pkg/adapter/compatibility.go`, `pkg/adapter/manifest.go`, `pkg/adapter/workload.go`): 
  - `WorkloadMetadata` for adapter validation with detailed requirements
  - `GPURequirements` type with VRAM, compute capability, CUDA version
  - `AdapterManifest` extended with Min/MaxAdapterVersion, ResourceRequirements, Trusted, IsolationLevel
  - `ResourceRequirements` extended with GPURequirements field
- **Frontend Workload Intelligence Page** (`desktop/frontend/src/pages/WorkloadIntelligence.tsx`): Four-tab interface (Compatibility, Decomposition, Benefit Estimate, Execution Readiness) with real Wails bindings, loading/error/empty states, and responsive design
- **Wails Bindings** (`internal/desktop/app.go`): 5 new M17 methods (GetWorkloadCompatibility, GetDecompositionPlan, GetOffloadBenefitEstimate, GetClusterCapacity, GetCompatibleWorkers) with full DTO support
- **Build Fix**: Wails binding generation hang fixed with build-mode detection using Go build constraints (`buildmode.go`/`buildmode_production.go`) - minimal initialization during binding generation

### Fixed - Milestone 17

- **Worker Capability Matching**: Fixed hardcoded defaults; now uses actual worker-reported data from registration/heartbeats
- **Version Compatibility**: Implemented proper SemVer comparison logic (placeholder for full semver library integration)
- **Trust Validation**: Separated adapter trust from enabled status; uses `Manifest.Trusted` field
- **Resource Validation**: Fixed MB vs bytes conversion issues; proper GPU VRAM checking
- **Security Compatibility**: Proper isolation level checking against cluster capabilities
- **Duplicate Type Definitions**: Consolidated GPURequirements to `pkg/adapter/workload.go`
- **Frontend TypeScript**: Fixed all type mismatches between store interface and generated Wails bindings

### Documentation - Milestone 17

- Created `docs/M17_WORKLOAD_COMPATIBILITY.md` - Complete architecture and API documentation
- Created `docs/WORKLOAD_BENEFIT_ESTIMATION.md` - Estimation methodology, formulas, uncertainty modeling
- Updated `README.md` - M17 marked complete with detailed feature list
- Updated `docs/ROADMAP.md` - M17 marked complete
- Updated `docs/MILESTONE_PROGRESS.md` - M17 marked complete

### Limitations - Milestone 17

- **Transparent arbitrary offloading NOT implemented** - M17 is intelligence/preparation milestone only
- **SemVer comparison** uses placeholder logic; full semver library integration pending
- **Historical/measured estimates** not yet populated; relies on heuristics and adapter hints
- **Network topology awareness** (bandwidth/latency per worker) not yet integrated
- **GPU scheduling** basic VRAM check only; MIG, multi-GPU, and compute capability matching pending
- **Adapter validation interface** optional; not yet enforced for all adapters

## [0.16.0] - 2026-12-13

### Added - Milestone 16: Application & Process Discovery Intelligence

- **Process Discovery Engine** (`internal/discovery/process_discovery.go`): Cross-platform process enumeration using gopsutil v4 with Windows-specific extensions (priority, thread count, CPU/memory percentages)
- **Application Classification Registry** (`internal/discovery/app_classifier.go`): 12 categories (IDE, Development, Browser, Video, 3D, AI/ML, Data Processing, Office, Communication, Gaming, System, Unknown) with 80+ built-in rules covering VS Code, JetBrains IDEs, Chrome/Edge/Firefox, Blender, DaVinci Resolve, Premiere, Python/Jupyter, FFmpeg, and more
- **Application Registry** (`internal/discovery/app_registry.go`): SQLite persistence for discovered applications with process history, first/last seen timestamps, aggregated CPU/memory metrics
- **Adapter Matcher** (`internal/discovery/adapter_matcher.go`): Matches discovered applications to registered adapters by category/workload type with confidence scoring (0.0-1.0), executable path and name-based matching
- **Workload Intelligence** (`internal/discovery/workload_intelligence.go`): Offloadability assessment with 5 levels (Not Supported / Potential / Ready / Active / Unknown), resource estimation (CPU, RAM, GPU VRAM, disk, network), Amdahl's law speedup calculation, cost estimation, constraint identification
- **Application Discovery Service** (`internal/discovery/app_discovery.go`): Unified service orchestrating process discovery, classification, registry, adapter matching, and workload intelligence with periodic background tasks
- **Desktop Integration**: New "Applications" page in Wails app with search, filter (category, offload potential), sort (name, category, CPU%, memory%, potential), expandable detail view showing running processes, adapter matches, workload assessments with resource estimates, speedup predictions, and constraints
- **Wails Bindings**: 7 new backend methods (GetDiscoveredApplications, GetApplicationDetail, GetDiscoveryStatus, StartDiscovery, StopDiscovery, GetOffloadRecommendations, GetDiscoveryStatus)
- **Navigation**: Added "Applications" to View menu with Zap icon
- **mDNS Service Separation**: Renamed original discovery service to `MDNSDiscoveryService` (`internal/discovery/mdns.go`) to avoid naming conflicts

### Fixed - Milestone 16

- **Type Safety**: Fixed all Go compilation errors, unused imports, context leaks (go vet passes)
- **Frontend TypeScript**: Fixed unused imports, functional update type errors in Zustand store
- **Adapter Registry Integration**: Fixed type mismatches between discovery and adapter packages (RegisteredAdapter vs ApplicationAdapter)
- **MemoryPercent Type**: Fixed float32 to float64 conversion from gopsutil
- **Status Type**: Fixed []string to string conversion from gopsutil Status()
- **Duplicate Map Keys**: Removed duplicate CategoryVideo entries in workload estimates
- **Wails Binding Generation Hang**: Fixed Wails v2.17.2 binding generator hanging indefinitely at "Generating bindings:" by implementing build-mode detection with Go build constraints. The app now detects `-tags bindings` and runs minimal initialization (skips mDNS, application discovery, background tasks) during binding generation.

### Documentation - Milestone 16

- Created `docs/M16_APPLICATION_DISCOVERY.md` - Architecture documentation for application discovery system
- Created `docs/APPLICATION_ADAPTER_ARCHITECTURE.md` - Adapter architecture documentation
- Updated `README.md` milestone table (M16 marked complete)
- Updated `docs/ROADMAP.md` (M16 marked complete, M17 added for Workload Intelligence)
- Updated `docs/MILESTONE_PROGRESS.md` (M16 marked complete)

### Limitations - Milestone 16

- **Arbitrary application execution offloading NOT implemented** - M16 establishes the discovery and intelligence foundation only
- Classification heuristics may produce false positives/negatives; manual override not yet available
- Adapter matching requires manual trust approval for untrusted adapters
- Resource estimates are category-based heuristics, not measured per-application
- No GPU detection beyond category heuristics (NVIDIA/AMD vendor detection pending)
- SQLite registry at fixed path `data/discovery.db`; configurable path pending

## [0.15.0] - 2026-12-13
 
### Added - Milestone 15: Physical LAN Validation & Cluster Reliability
 
- **Network Discovery Enhancement**: Multi-interface mDNS/DNS-SD with `SetPreferredInterfaces()`, duplicate filtering in `handleServiceEntry()`, explicit interface selection for announcement/discovery
- **LAN Test Automation**: `scripts/lan-test.ps1` - full build pipeline (coordinator, worker, NEURONctl, frontend, Wails), configurable workers (1-3), workload types, sample counts, PowerShell commands for Windows compatibility
- **Workload Validation**: End-to-end verification of Monte Carlo Pi (30M samples, 30 tasks, 3 workers), Mandelbrot (800x600, 16 tiles), Batch Text Analysis - all verified via integration tests
- **Scheduler Validation**: Fair-share, priority aging, resource-aware matching, lease-specific reservations - verified via existing M9 test suite (6 tests)
- **Fault Tolerance Hardening**: Worker crash recovery, lease expiry/requeue, coordinator restart recovery, fencing tokens - verified via existing M10 test suite
- **Desktop Integration**: Wails v2.17.2 app with 10 pages, 30+ bindings, NSIS installer, Zustand state, embedded assets
 
### Fixed - Milestone 15
 
- **Discovery Service**: Fixed mDNS duplicate coordinator entries, added `SetPreferredInterfaces()` for multi-homed machines, added `GetLocalIPs()` for manual fallback
- **Frontend Build**: Fixed Vite `outDir` to `../../internal/desktop/assets` for correct Go embedding
- **Import Cleanup**: Removed 100+ unused imports across discovery, scheduler, worker, coordinator components
- **Documentation**: Created `docs/M15_LAN_VALIDATION.md`, `docs/WINDOWS_LAN_SETUP.md`, `docs/FIREWALL_TROUBLESHOOTING.md`, `docs/PHYSICAL_TEST_CHECKLIST.md`
 
### Limitations - Milestone 15
 
- Physical LAN validation: Requires 4 physical laptops; documented as pending
- System tray: Stubbed (Wails v2.17.2 API limitation)
- Windows auto-start: Configuration exists; registry registration pending
- Native notifications: Configuration exists; implementation pending
- Update checker: Endpoint configured; polling/verification pending
- Cluster create/join: Methods contain stubs
 
## [0.14.0] - 2026-12-12
 
### Added - Milestone 14: Windows Desktop Application
 
- **Wails v2.17.2 Desktop Application**: React 18 + TypeScript + Vite frontend with Go backend
- **Embedded Frontend Assets**: `//go:embed all:assets` with Vite output to `internal/desktop/assets`
- **Desktop Lifecycle**: Startup, shutdown, single-instance lock, background tasks
- **Menu System**: File, Cluster, View, Help menus using Wails v2.17.2 menu API
- **10 Dashboard Pages**: Overview, Cluster, Computers, Jobs, Adapters, Security, Activity, Settings, Onboarding
- **State Management**: Zustand store with persistence for theme, sidebar, settings, notifications
- **30+ Wails Bindings**: Coordinator, workers, jobs, adapters, security, activity, cluster management
- **NSIS Installer**: Per-machine install, shortcuts, WebView2 bootstrapper, NSIS configuration
- **Configuration Management**: `desktop.LoadConfig()` with environment variable overrides, persistent storage
- **Single Instance Lock**: PID-based lock file in `%APPDATA%\NEURON` with cleanup on exit
- **Background Tasks**: 30-second ticker for tray status, update checks, periodic state updates
- **Frontend Build**: Vite output to `internal/desktop/assets` for Go embedding
 
### Fixed - Milestone 14
 
- **Wails v2.17.2 Compatibility**: Fixed `MenuSetApplicationMenu` â†’ `MenuSetApplicationMenu`, `AddSubmenu` API, `BrowserOpenURL` context requirement
- **Frontend TypeScript/JSX**: Fixed all 38+ compilation errors across 10 page components
- **Runtime Context Usage**: Moved `EventsOn`, `MenuSetApplicationMenu`, `BrowserOpenURL` to `Startup` lifecycle hook
- **Shutdown Signature**: Changed to `func(ctx context.Context)` for Wails lifecycle compatibility
- **Frontend Build**: Fixed Vite `outDir` to `../../internal/desktop/assets` for Go embedding
- **Import Cleanup**: Removed 100+ unused imports across frontend components
- **ProcessStatus Serialization**: Added `processStatusToMap` helper to avoid mutex copy issues
 
### Limitations - Milestone 14
 
- System tray integration: Stubbed (Wails v2.17.2 tray APIs not fully available)
- Windows auto-start: Configuration exists; registry registration pending
- Native notifications: Configuration exists; `wailsRuntime.NotificationSend` implementation pending
- Update checker: GitHub releases endpoint configured; polling/verification pending
- Cluster create/join: Methods contain stub implementations
- Physical multi-machine cluster testing: Not completed
- Full GUI smoke testing: Not performed in headless environment
 
## [0.13.0] - 2026-12-12
 
### Added - Milestone 13: Security, Authentication, Permissions and Execution Isolation

- **TLS/mTLS Transport Security**: All remote gRPC and HTTP communication now uses TLS 1.2+ with mutual TLS for worker-coordinator authentication. Certificate-based worker identity prevents spoofing. Secure enrollment with one-time pairing codes.
- **Worker Identity & Credential Management**: X.509 certificate-based worker identity with enrollment, rotation, and revocation. Local CA with 10-year validity, 1-year worker certificates.
- **Dashboard Authentication & RBAC**: Session-based authentication with bcrypt password hashing, secure cookies (HttpOnly, Secure, SameSite), CSRF protection, role-based access control (Admin/Operator/Viewer), WebSocket authorization.
- **Adapter Trust & Permissions**: Explicit trust model (Untrusted/Trusted/System), granular permissions (submit_workloads, read_input_assets, remote_execution, etc.), enforcement at submission and execution time.
- **Execution Isolation**: External process execution with allowlisted executables, validated paths, no shell, resource limits (memory, CPU, processes), timeouts, output limits. Windows Job Objects for process tree management and resource control.
- **Asset & Filesystem Security**: Content-addressed SHA-256 cache with integrity verification, path traversal protection (safeJoin), size limits, secure dependency staging before task eligibility.
- **Resource Enforcement**: Hard scheduler requirements for CPU/memory/GPU, per-task limits on payload/result/checkpoint/output sizes, execution timeouts.
- **Workload Persistence**: Workload lifecycle state persisted to SQLite; coordinator restart restores workload state, reconciles with job queue, no duplicate aggregation.
- **Audit Logging**: Structured security events (login, enrollment, cert rotation, revocation, adapter trust changes, workload submission, process operations, TLS failures, access denials, resource limits) with tamper-evident append-only log.
- **Security Dashboard**: New Security section with cluster TLS status, worker certificate status, adapter trust/permissions, active sessions, audit event stream.

### Fixed - Milestone 13

- **Worker enrollment race**: Pairing code generation now uses cryptographically secure random bytes
- **Dashboard auth bypass**: Login/logout endpoints now properly public; other auth routes protected
- **CSRF gaps**: Added CSRF protection for all state-changing dashboard operations
- **Adapter permission bypass**: Enforcement now at both submission and execution time
- **Workload state loss on restart**: Workload runtime now persists state to SQLite and reconciles on coordinator restart
- **Audit log gaps**: All security-relevant operations now logged with actor, action, target, result

### Limitations - Milestone 13

- In-process adapters have full Go privileges; no sandboxing
- Windows Job Objects provide process/resource control but are not a full security sandbox
- mDNS discovery remains unauthenticated; initial trust established via certificate enrollment
- Certificate management requires manual CA operations; no automated PKI
- Audit log integrity relies on local file; external log shipping for tamper evidence is future work
- No hardware attestation (TPM/SEV) for worker identity
- Asset cache has no garbage collection or quota management

## [0.12.0] - 2026-12-12

### Added - Milestone 12: Universal Workload Runtime & Adapter SDK
- **Public Adapter SDK**: New `pkg/adapter` package outside `internal/` with `ApplicationAdapter`, `AdapterManifest`, `WorkloadRequest`, `WorkloadPlan`, `TaskDefinition`, `ApplicationResult`, capability constants, and `BaseAdapter`
- **Manifest and Plan Validation**: Reverse-DNS adapter IDs, required fields, supported workload types/OS/arch, strict API version compatibility, unique task IDs, resource validation, acyclic dependency graphs, and SHA-256 digest validation
- **Adapter Registry**: Thread-safe registration and replacement, version conflict detection, enable/disable, lookup by ID or workload type, ambiguity detection, and statistics
- **Workload Runtime**: Plan â†’ validate â†’ submit â†’ poll â†’ aggregate lifecycle with terminal states, state-change callbacks, cancellation, panic guards, background monitoring, and exported `PollOnce` for deterministic tests
- **Coordinator Bridge**: `Scheduler.CreatePlannedJob` submits adapter tasks through the existing task queue, leases, retries, and fair-share scheduling; job ID equals workload ID; no second queue
- **Input Assets**: SHA-256 content-addressed cache with `http`/`https`/`file`/relative sources, size limits, traversal protection, and required/optional dependency handling
- **Task Metadata**: Per-task CPU/memory/disk/GPU/OS/architecture/tags, retry policy mapped to coordinator attempts, dependency metadata, and input digests stored in job configuration
- **HTTP API**: Adapter list/detail/discovery, workload submit/list/status/result/cancel endpoints with JSON errors and 409 handling before aggregation completes
- **Dashboard**: "Workload Integrations" section with adapter catalog, live workload progress, result viewer, and cancellation
- **Example Adapter**: `examples/adapters/batch-text-analysis` with discovery, per-file tasks, worker task handler, aggregation, sample data, and plan/submit CLI
- **Tests**: SDK unit tests for manifests, registry, plans, assets, runtime, cancellation, ambiguity, and panic recovery; end-to-end integration test through SQLite, real leases, two logical workers, aggregation, and HTTP API
- **Documentation**: `docs/ADAPTER_SDK.md`, `docs/WORKLOAD_RUNTIME.md`, `docs/ADAPTER_DEVELOPMENT.md`

### Limitations - Milestone 12
- Adapter runtime state is in memory; coordinator restart resumes tasks but does not automatically re-aggregate in-flight workloads
- Task dependencies are validated but not execution-gated
- Per-task resource requirements are recorded but not scheduler-enforced
- No dynamic `.so`/`.dll` adapter loading; out-of-tree adapters require a worker build that links their handler
- Asset cache has no garbage collection or quota management and does not distribute assets to workers
- Race detector unavailable in the current Windows environment (no 64-bit GCC); not reported as passing

### Fixed - Milestone 12
- **Concurrent lease reservation race**: anonymous slot reservations used a timestamp that could repeat on Windows (coarse clock resolution), causing reservation conversion to fail after a task was already dequeued. Tasks could be stranded in `LEASED` with no worker. Reservations now use a per-worker monotonic sequence, and failed conversions requeue the task instead of releasing only the lease.
- **Queue/aggregator lock-order deadlock**: task completion held `job.mu` while reading task counts (which takes the task queue lock), while task leasing held the queue lock while checking job state. Under concurrent lease/submit load this inverted lock order deadlocked the coordinator. Aggregation now snapshots task counts before locking the job.

## [0.11.0] - 2026-12-12

### Added - Milestone 11: Real Host/Worker & Cluster Management
- **Real Process Manager**: `exec.Cmd`-based coordinator/worker lifecycle with log capture, readiness checks, graceful stop, and orphan handling
- **External Coordinator Launch**: Setup and dashboard start the coordinator binary and verify health before reporting success
- **Host Worker Identity**: Local participation runs as a separate worker process/identity
- **mDNS Discovery**: zeroconf advertisement/browsing with interface enumeration, stale-entry handling, and manual fallback
- **Dashboard APIs**: Process status/start/stop endpoints and discovery endpoints
- **Guided Setup Integration**: Coordinator and worker wizards share process management and environment/network/token validation

## [0.10.0] - 2026-12-12

### Added - Milestone 10: Fault Tolerance
- **Lease Reliability**: `CreateLease()` returns nil on DB failure; `RenewLease()` validates expiration; `RenewWorkerLeases()` returns acknowledged renewals with persistence errors surfaced; atomic DB operations under lock
- **Lease Fencing**: Lease IDs as fencing tokens; `ValidateLease()` checks ownership and expiration; stale leases rejected on SubmitResult/ReportTaskFailure/SaveCheckpoint
- **Heartbeat Renewal Protocol**: Workers report active lease IDs; coordinator validates, renews, persists, returns `LeaseRenewal` in heartbeat response; workers update local lease expiration and use coordinator time for clock sync
- **Task Checkpointing**: Backward-compatible `CheckpointableTaskHandler` interface; `CheckpointReporter` callback; SQLite migration for checkpoint_data, version, sequence, updated_at; max 1MB checkpoint size; monotonically increasing sequence numbers
- **Monte Carlo Pi Checkpointing**: Real implementation in `internal/compute/pi/pi.go` - deterministic RNG replay from seed, saves next_sample + points_inside every 100k samples, resumes correctly after worker failure
- **Checkpoint gRPC**: `SaveCheckpoint` RPC with worker_id, task_id, lease_id, sequence, version, data; coordinator validates ownership, sequence monotonicity, size limits
- **Network Partition Handling**: Worker stops task requests on disconnect; continues only while lease valid; exponential backoff reconnect; coordinator marks suspectâ†’offline, recovers leases via `ExpireWorkerLeases()`, preserves checkpoints
- **Stale Worker Fencing**: New lease invalidates old; `ValidateLease()` rejects expired/foreign leases; `CheckWorkerLeases()` returns expired for heartbeat rejection
- **Faster Dead Worker Detection**: `checkWorkerHealth()` uses consistent snapshots; suspect/offline thresholds; immediate lease recovery on offline detection; no double requeue
- **Coordinator Restart Recovery**: Startup loads workers/leases/tasks/jobs; `RecoverNow()` expires stale leases; `ReconcileJobs()` rebuilds counters from task state; completed tasks preserved
- **Worker Checkpoint Resume**: `LeaseTaskResponse` includes `checkpoint_data` and `checkpoint_sequence`; worker delivers to `CheckpointableTaskHandler.ExecuteWithCheckpoint()`
- **Dashboard Observability**: Worker cards show status (online/suspect/offline), last heartbeat, active leases, recovered tasks; job cards show attempt/max_attempts, last failure, checkpoint availability, recovery status; activity events for suspect/offline, lease renew/expire, task requeue/recover, checkpoint save/restore, stale rejection, job recovery

### Added - Milestone 9: Advanced Scheduling
- **Fair-Share Scheduling**: Weighted Deficit Round Robin with virtual runtime tracking (`scheduler.go`, `task_queue.go`)
  - Share weights (1-10) determine relative task allocation ratio
  - Virtual runtime increments inversely proportional to weight
  - Jobs with lowest virtual runtime scheduled first within same effective priority
- **Priority Aging**: Lower-priority jobs age up over time to prevent starvation
  - `effective_priority = min(base_priority + wait_intervals, 10)`
  - Configurable aging interval (default 30s)
  - Only counts elapsed intervals since last service (not double-counting)
- **Resource-Aware Scheduling**: Worker suitability scoring (0-100)
  - Factors: available slots, CPU/memory utilization, CPU cores
  - Hard eligibility: offline workers, no capacity, stale heartbeat, utilization > threshold
  - Soft preference: scores used as tiebreaker in fair-share and priority-FIFO-with-resource modes
- **Lease-Specific Slot Reservations**: Atomic reservation per lease ID
  - Anonymous reservation on LeaseTask request, converted to lease-specific after lease creation
  - Heartbeat reconciliation: worker-reported active leases remove matching reservations
  - Prevents double-counting (worker counts in AvailableSlots, coordinator in Reservations)
  - Released on: completion, failure, cancellation, requeue, expiry, unregister
- **Fair-Share Persistence**: Virtual runtime, LastScheduledAt, EffectivePriority, ShareWeight persisted per task assignment
  - Survives coordinator restart, reloaded on startup
- **Dashboard Enhancements**: Priority (0-10) and Share Weight (1-10) inputs on job form
  - Job cards display: priority, effective priority, share weight, queue wait time
  - Worker cards show: CPU/memory utilization, available slots, active tasks

### Added - Milestone 8: Mandelbrot Workload
- Task generation in `scheduler.go`: `createMandelbrotTasks()` dividing image into configurable tiles
- Compute handler in `internal/compute/mandelbrot/mandelbrot.go`: `Execute()` rendering tiles with smooth HSV coloring
- Result aggregation in `aggregator.go`: `aggregateMandelbrot()` combining tiles into final image
- Worker integration: Mandelbrot handler registered in worker
- Tests updated: `TestUnsupportedWorkloadRejection` and `TestAPIWorkloadRejection` accept mandelbrot

### Added - Milestone 7: Comprehensive benchmarking suite
- Coordinator benchmarks (12): Job creation, task leasing, result submission, concurrent workers, queue operations, lease management, aggregation, worker registration, heartbeat processing, scheduler recovery, database operations, full job lifecycle
- Worker benchmarks (5): Monte Carlo Pi computation at various scales, cancellation handling, math operations
- Integration benchmarks (6): Single/multi-worker end-to-end, large jobs, failure handling, coordinator restart recovery, network latency simulation
- Benchmark runner script (`scripts/run-benchmarks.ps1`)
- Documentation (`docs/BENCHMARKS.md`)

### Changed
- Milestone 5: Core coordinator stability improvements
  - Job lifecycle: QUEUED -> RUNNING -> COMPLETED/FAILED/CANCELLED (PENDING legacy only)
  - Cancellation releases leases and rejects late results
  - Duplicate result submissions handled idempotently
  - Startup recovery requeues expired leases and reconciles job counters
  - Lease expiry is state-neutral; task queue decides QUEUED vs FAILED based on retries
  - HTTP 400 for invalid/unsupported job requests (was 500)
  - Real CPU/memory metrics via gopsutil v4 (0-100%, -1 unavailable)
  - Build script falls back to existing protobuf code when protoc unavailable

### Fixed
- Milestone 5: SQLite single-connection deadlock in LoadLeases/LoadTasks
  - Deferred database writes until result sets are closed
- Milestone 5: Alpine.js syntax error in dashboard (`:aria-label` expression)
- Milestone 5: Duplicate page titles in coordinator routes
- Worker reconnection: Added mutex to prevent concurrent connection replacement
- Worker slot accounting: Fixed atomic slot reservation to prevent over-assignment
- **M9**: Priority aging double-counting elapsed intervals (now uses baseline since last service)
- **M9**: Worker capacity double-counting (heartbeat AvailableSlots + coordinator Reservations)
- **M9**: Data races in `isWorkerEligible` (now takes consistent snapshot under read lock)
- **M9**: Debug print statements removed from production code

## [0.9.0] - 2026-12-11

### Added - Milestone 9: Advanced Scheduling
- **Fair-Share Scheduling**: Weighted Deficit Round Robin with virtual runtime tracking (`scheduler.go`, `task_queue.go`)
  - Share weights (1-10) determine relative task allocation ratio
  - Virtual runtime increments inversely proportional to weight
  - Jobs with lowest virtual runtime scheduled first within same effective priority
- **Priority Aging**: Lower-priority jobs age up over time to prevent starvation
  - `effective_priority = min(base_priority + wait_intervals, 10)`
  - Configurable aging interval (default 30s)
  - Only counts elapsed intervals since last service (not double-counting)
- **Resource-Aware Scheduling**: Worker suitability scoring (0-100)
  - Factors: available slots, CPU/memory utilization, CPU cores
  - Hard eligibility: offline workers, no capacity, stale heartbeat, utilization > threshold
  - Soft preference: scores used as tiebreaker in fair-share and priority-FIFO-with-resource modes
- **Lease-Specific Slot Reservations**: Atomic reservation per lease ID
  - Anonymous reservation on LeaseTask request, converted to lease-specific after lease creation
  - Heartbeat reconciliation: worker-reported active leases remove matching reservations
  - Prevents double-counting (worker counts in AvailableSlots, coordinator in Reservations)
  - Released on: completion, failure, cancellation, requeue, expiry, unregister
- **Fair-Share Persistence**: Virtual runtime, LastScheduledAt, EffectivePriority, ShareWeight persisted per task assignment
  - Survives coordinator restart, reloaded on startup
- **Dashboard Enhancements**: Priority (0-10) and Share Weight (1-10) inputs on job form
  - Job cards display: priority, effective priority, share weight, queue wait time
  - Worker cards show: CPU/memory utilization, available slots, active tasks

### Added - Milestone 8: Mandelbrot Workload
- Task generation in `scheduler.go`: `createMandelbrotTasks()` dividing image into configurable tiles
- Compute handler in `internal/compute/mandelbrot/mandelbrot.go`: `Execute()` rendering tiles with smooth HSV coloring
- Result aggregation in `aggregator.go`: `aggregateMandelbrot()` combining tiles into final image
- Worker integration: Mandelbrot handler registered in worker
- Tests updated: `TestUnsupportedWorkloadRejection` and `TestAPIWorkloadRejection` accept mandelbrot

### Added - Milestone 7: Comprehensive benchmarking suite
- Coordinator benchmarks (12): Job creation, task leasing, result submission, concurrent workers, queue operations, lease management, aggregation, worker registration, heartbeat processing, scheduler recovery, database operations, full job lifecycle
- Worker benchmarks (5): Monte Carlo Pi computation at various scales, cancellation handling, math operations
- Integration benchmarks (6): Single/multi-worker end-to-end, large jobs, failure handling, coordinator restart recovery, network latency simulation
- Benchmark runner script (`scripts/run-benchmarks.ps1`)
- Documentation (`docs/BENCHMARKS.md`)

### Changed
- Milestone 5: Core coordinator stability improvements
  - Job lifecycle: QUEUED -> RUNNING -> COMPLETED/FAILED/CANCELLED (PENDING legacy only)
  - Cancellation releases leases and rejects late results
  - Duplicate result submissions handled idempotently
  - Startup recovery requeues expired leases and reconciles job counters
  - Lease expiry is state-neutral; task queue decides QUEUED vs FAILED based on retries
  - HTTP 400 for invalid/unsupported job requests (was 500)
  - Real CPU/memory metrics via gopsutil v4 (0-100%, -1 unavailable)
  - Build script falls back to existing protobuf code when protoc unavailable

### Fixed
- Milestone 5: SQLite single-connection deadlock in LoadLeases/LoadTasks
  - Deferred database writes until result sets are closed
- Milestone 5: Alpine.js syntax error in dashboard (`:aria-label` expression)
- Milestone 5: Duplicate page titles in coordinator routes
- Worker reconnection: Added mutex to prevent concurrent connection replacement
- Worker slot accounting: Fixed atomic slot reservation to prevent over-assignment
- **M9**: Priority aging double-counting elapsed intervals (now uses baseline since last service)
- **M9**: Worker capacity double-counting (heartbeat AvailableSlots + coordinator Reservations)
- **M9**: Data races in `isWorkerEligible` (now takes consistent snapshot under read lock)
- **M9**: Debug print statements removed from production code

## [0.6.0] - 2026-12-09

### Added - Milestone 6: User-Friendly Dashboard & Guided Setup
- Welcome screen with role selection (Create Cluster / Join Cluster / View Cluster)
- Coordinator Setup Wizard (4 steps: Environment -> Network -> Security -> Launch)
- Worker Setup Wizard (4 steps: Connection -> Auth -> Resources -> Launch)
- Cluster Dashboard with real-time WebSocket updates
- Worker cards with live status, CPU/memory, active tasks
- Job submission UI with Monte Carlo Pi presets
- Activity feed with live updates
- Process management (start/stop/restart coordinator and workers)
- mDNS/DNS-SD coordinator discovery (zeroconf)
- Network connectivity test endpoint
- Embedded assets (HTMX 1.9.12, Alpine.js 3.13.5) - single binary deployment
- Extended HTTP API: Setup, Process, Network endpoints

### Files Created
- `web/templates/welcome.html`, `setup-coordinator.html`, `setup-worker.html`, `dashboard.html`
- `web/templates/partials/` (worker-card, job-form, activity-feed)
- `web/static/css/dashboard.css`, `web/static/js/htmx.min.js`, `web/static/js/alpine.min.js`
- `internal/setup/state.go`, `coordinator.go`, `worker.go`
- `internal/process/manager.go`
- `internal/discovery/discovery.go`

## [0.5.0] - 2026-12-09

### Added - Milestone 5: Stability & Recovery
- Comprehensive regression test suite (`tests/unit/reliability_test.go`, `tests/unit/dashboard_ws_test.go`)
- Job lifecycle tests: QUEUED->RUNNING->COMPLETED, all-failed->FAILED, cancel behavior
- Idempotency tests: duplicate submissions, scheduler start/stop
- Restart recovery test: expired leases requeued, completed tasks preserved
- Concurrent result submission test (race detector compatible)
- Activity feed verification test
- WebSocket state streaming test

### Changed - Core Coordinator Rewrite
- `aggregator.go`: Terminal job logic, cancellation, reconciliation, safe access
- `task_queue.go`: Copy APIs, lock-order fixes, cancellation, attempt IDs, startup repair
- `lease_manager.go`: Lease copies, expiry, worker lease renewal, ExpireWorkerLeases
- `scheduler.go`: Idempotent Start/Stop, recovery, health checks, config coercion, task limits
- `registry.go`: Constant-time token compare, reconnect preserving active tasks, lease renewal
- `server.go`: Activity API, removed dead HTTP handlers, jobToMap, active_task_ids, queued-task counts

### Storage Migrations
- Jobs/tasks: `priority` and `last_error` columns
- Indexes for common queries
- `job_artifacts` table

### Compute Handler Interface
- Changed to `Execute(ctx, payload)` with cancellation support
- Pi computation loop checks context cancellation

### Worker Improvements
- Synchronized client access
- Robust TaskRunner.Wait
- Reconnect/heartbeat lease renewal paths
- Real metrics in `internal/worker/metrics.go`

### Dashboard Fixes
- New single-writer WebSocket implementation (`internal/dashboard/ws.go`)
- `/api/activity` endpoint
- Proper 400/404/409 responses
- Origin checks
- `base.html` malformed `x-data` fixed
- `dashboard.html` rewritten with real activity, normalized workers/jobs, status badges, working modals, cancel feedback, clearAll, wss support
- Removed settings placeholder and duplicate worker modal
- Routes `/dashboard/workers` and `/dashboard/jobs` render dashboard template

### Dependencies
- Added `github.com/shirou/gopsutil/v4 v4.24.7` for real system metrics

## [0.4.0] - 2026-12-08

### Added
- Monte Carlo Pi estimation workload (fully implemented)
- gRPC communication with Protocol Buffers
- SQLite persistence (modernc.org/sqlite - pure Go)
- Worker registration, heartbeats, lease-based task scheduling
- HTTP dashboard API with WebSocket for real-time updates
- Coordinator restart recovery
- Task retry logic with configurable max attempts
- Basic authentication via shared token

### Tests
- Unit tests: Task scheduling, lease expiration, worker states, auth, aggregation, persistence, retries
- Integration tests: LAN simulation, worker crash recovery, coordinator restart

## [0.3.0] - 2026-12-07

### Added
- Initial project structure
- gRPC service definitions
- SQLite schema and migrations
- Basic coordinator and worker binaries

---

## Version History

| Version | Date | Milestone |
|---------|------|-----------|
| 0.8.0-dev | 2026-12-11 | M8 Mandelbrot Workload |
| 0.7.0 | 2026-12-09 | M7 Benchmarks |
| 0.6.0 | 2026-12-09 | M6 Dashboard & Guided Setup |
| 0.5.0 | 2026-12-09 | M5 Stability & Recovery |
| 0.4.0 | 2026-12-08 | Core Implementation |
| 0.3.0 | 2026-12-07 | Project Foundation |

---

## Upcoming (Milestone 9+)

### M9: Advanced Scheduling
- Fair-share scheduling
- Weighted priority allocation
- Resource-aware worker matching
- Backpressure handling

### M10: Fault Tolerance
- Task checkpointing
- Network partition handling
- Proactive lease renewal
- Faster dead worker detection

### M12: Plugin System
- Dynamic workload loading
- Plugin API and registry

### M13: Security/Admin
- TLS/mTLS for gRPC
- Dashboard authentication
- Admin API and audit logging

### M14: Windows Desktop App
- Wails v2 or Tauri v2 wrapper
- Embedded coordinator
- System tray, auto-start, installer
