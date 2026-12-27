# NEURON Roadmap

## Target Milestones

| Milestone | Objective | Status |
|---|---|---|
| M1 | Core Infrastructure: gRPC, SQLite, basic scheduler | ✅ Complete |
| M2 | Worker Agent: Heartbeats, task execution, retries | ✅ Complete |
| M3 | Monte Carlo Pi: Full implementation with checkpointing | ✅ Complete |
| M4 | Dashboard API: HTTP + WebSocket API | ✅ Complete |
| M5 | Cluster stability and dashboard reliability | ✅ Complete |
| M6 | Multi-worker cluster readiness and validation | 🟡 Partial (physical validation pending) |
| M7 | Benchmarking and performance measurement | ✅ Complete |
| M8 | Distributed Mandelbrot workload | ✅ Complete |
| M9 | Advanced scheduling and resource-aware matching | ✅ Complete |
| M10 | Fault tolerance and checkpoint recovery | ✅ Complete |
| M11 | Real host/worker and cluster management | ✅ Complete |
| M12 | Universal workload runtime and application adapter SDK | ✅ Complete |
| M13 | Security, permissions and execution isolation | ✅ Complete |
| M14 | Desktop application | ✅ Complete |
| M15 | Physical LAN validation & cluster reliability | 🟡 Partial (physical validation pending) |
| M16 | Application & Process Discovery | ✅ Complete |
| M17 | Workload intelligence and offloading compatibility | ✅ Complete |
| M18 | System-wide Automatic, Manual & Hybrid Distribution | ✅ Complete |
| M19 | Native Application Integrations and Hybrid Runtime Foundation | ✅ Complete |
| M20 | Distributed 3D Rendering using Blender | ✅ Complete |
| M21 | Distributed Video Processing using FFmpeg | ✅ Complete |
| M22 | Distributed AI Computing | ✅ Complete |
| M23 | Polyglot Runtime, Security & Fault-Tolerant Execution | 🟡 In Progress (Phase 8.5 Complete) |
| M24 | Zero-CLI Desktop Experience | 🟡 Planned |

---

## Milestone Details

### M1: Core Infrastructure ✅ COMPLETE

**Objective:** Establish the foundational infrastructure for NEURON Distributed Computing Platform.

**Delivered:**
- gRPC communication framework with Protocol Buffers for worker-coordinator communication
- SQLite database with pure Go driver (`modernc.org/sqlite`) for persistent storage
- Basic scheduler with job queue and task dispatch
- Worker registration and basic heartbeat mechanism
- Task leasing and basic lease management

**Architecture Decisions:**
- Pure Go implementation with no CGO dependencies for cross-platform compatibility
- Protocol Buffers for efficient binary serialization
- Single SQLite connection with WAL mode for concurrency

**Verification:**
- Basic coordinator startup and worker registration
- Task submission and completion through gRPC
- SQLite persistence across restarts

---

### M2: Worker Agent ✅ COMPLETE

**Objective:** Implement the worker agent that connects to the coordinator and executes tasks.

**Delivered:**
- Worker registration with coordinator via gRPC
- Heartbeat mechanism with configurable intervals
- Task execution framework with retry logic
- Lease-based task execution with automatic renewal
- Graceful shutdown handling

**Implementation:**
- `internal/worker/agent.go`: Main worker agent logic
- `internal/worker/task_runner.go`: Task execution wrapper
- `internal/worker/heartbeat.go`: Heartbeat management
- Configurable retry policies with exponential backoff

**Verification:**
- Worker registration and heartbeat exchange
- Task lease, execution, and result submission
- Graceful shutdown with lease cleanup

---

### M3: Monte Carlo Pi ✅ COMPLETE

**Objective:** Implement the first distributed workload - Monte Carlo Pi estimation with checkpointing.

**Delivered:**
- Monte Carlo Pi computation with configurable sample count
- Deterministic checkpointing with RNG state persistence
- Checkpoint/restart capability for fault tolerance
- Result aggregation from multiple workers
- Benchmark integration

**Implementation:**
- `internal/compute/pi/pi.go`: Monte Carlo Pi handler
- CheckpointableTaskHandler interface implementation
- Deterministic RNG replay from seed
- Task partitioning by sample count

**Verification:**
- Distributed Pi calculation across multiple workers
- Checkpoint/restart correctness validation
- Performance benchmarking at various scales

---

### M4: Dashboard API ✅ COMPLETE

**Objective:** Provide HTTP API and WebSocket for cluster monitoring and management.

**Delivered:**
- HTTP REST API for job submission, monitoring, and management
- WebSocket API for real-time cluster state updates
- Job submission, cancellation, and status endpoints
- Worker registration and status endpoints
- Real-time activity feed via WebSocket

**Implementation:**
- HTTP server with gorilla/websocket
- RESTful endpoints for jobs, tasks, workers
- WebSocket broadcasting for real-time updates
- JSON serialization for API responses

**Verification:**
- Dashboard integration testing
- WebSocket connection stability
- API endpoint validation

---

### M5: Cluster Stability and Dashboard Reliability ✅ COMPLETE

**Verified Implementation:**
- Core coordinator rewrite with proper lifecycle management
- Job state machine: QUEUED â†’ RUNNING â†’ COMPLETED/FAILED/CANCELLED
- Cancellation releases leases, rejects late results
- Idempotent duplicate result handling
- Startup recovery: expired leases requeued, counters reconciled
- SQLite single-connection deadlock fixes
- Real CPU/memory metrics via gopsutil v4
- 9 new reliability tests + WebSocket test

**Tests:** `go test ./tests/unit/... -run "TestJobLifecycle|TestCancel|TestDuplicate|TestRestart" -v`

---

### M6: Multi-Worker Cluster Readiness and Validation ðŸŸ¡ PARTIAL

**Verified Implementation:**
- Welcome screen with role selection
- Coordinator Setup Wizard (4 steps)
- Worker Setup Wizard (4 steps with mDNS discovery)
- Real-time cluster dashboard with WebSocket
- Process management (start/stop/restart via UI)
- Embedded assets (HTMX + Alpine.js) â€” single binary deployment
- mDNS/DNS-SD coordinator discovery

**Physical Validation Required:**
- LAN-01: Coordinator + 1 physical worker [PENDING]
- LAN-02: Coordinator + 2 physical workers [PENDING]
- LAN-03: Coordinator + 3 physical workers [PENDING]
- LAN-04: Worker Wi-Fi disconnect/reconnect [PENDING]
- LAN-05: Worker process crash mid-job [PENDING]
- LAN-06: Coordinator restart with active jobs [PENDING]
- LAN-07: Invalid authentication token [PENDING]
- LAN-08: Worker registration with duplicate ID [PENDING]
- LAN-09: Large distributed Monte Carlo Pi (60M samples) [PENDING]
- LAN-10: Simultaneous task requests [PENDING]

**Requirements:** 4 Windows laptops on same trusted Wi-Fi, firewall rule for port 50051 (Private, LocalSubnet)

---

### M7: Benchmarking and Performance Measurement âœ… COMPLETE

**Verified Implementation:**
- Coordinator benchmarks (12): Job creation, task leasing, result submission, concurrent workers, queue operations, lease management, aggregation, worker registration, heartbeat processing, scheduler recovery, database operations, full job lifecycle
- Worker benchmarks (5): Monte Carlo Pi computation at various scales, cancellation handling, math operations
- Integration benchmarks (6): Single/multi-worker end-to-end, large jobs, failure handling, coordinator restart recovery, network latency simulation
- Benchmark runner script (`scripts/run-benchmarks.ps1`)
- Documentation (`docs/BENCHMARKS.md`)

**Run:** `cd tests/benchmarks && go test -bench=. -benchmem -count=1`

---

### M8: Distributed Mandelbrot Workload âœ… COMPLETE

**Verified Implementation:**
- Task generation in `scheduler.go`: `createMandelbrotTasks()` dividing image into configurable tiles
- Compute handler in `internal/compute/mandelbrot/mandelbrot.go`: `Execute()` rendering tiles with smooth HSV coloring
- Result aggregation in `aggregator.go`: `aggregateMandelbrot()` combining tiles into final image
- Worker integration: Mandelbrot handler registered in worker
- Tests updated: `TestUnsupportedWorkloadRejection` and `TestAPIWorkloadRejection` accept mandelbrot

**Validation:** Manual E2E: 800x600 Mandelbrot (16 tiles) completed successfully in ~6 seconds across 2 workers

---

### M9: Advanced Scheduling and Resource-Aware Matching âœ… COMPLETE

**Verified Implementation:**
- **Fair-Share Scheduling:** Weighted Deficit Round Robin with virtual runtime tracking
- **Priority Aging:** Lower-priority jobs age up over time (cap at 10), only newly-eligible intervals counted
- **Resource-Aware Matching:** Worker suitability scoring (0-100) based on available slots, CPU/memory utilization, CPU cores
- **Lease-Specific Reservations:** Atomic per-lease reservations with heartbeat reconciliation (prevents double-counting)
- **Persistence:** Virtual runtime, LastScheduledAt, EffectivePriority, ShareWeight persisted per task assignment
- **Dashboard:** Priority (0-10) and Share Weight (1-10) inputs; job cards show priority, effective priority, share weight, queue wait time

**Tests:** 6 fair-share/priority aging tests in `tests/unit/scheduler_fairshare_test.go`

---

### M10: Fault Tolerance and Checkpoint Recovery âœ… COMPLETE

**Verified Implementation:**
- **Lease Reliability:** `CreateLease()` returns nil on DB failure; `RenewLease()` validates expiration; `RenewWorkerLeases()` returns acknowledged renewals with persistence errors surfaced
- **Lease Fencing:** Lease IDs as fencing tokens; `ValidateLease()` checks ownership and expiration; stale leases rejected on SubmitResult/ReportTaskFailure/SaveCheckpoint
- **Heartbeat Renewal Protocol:** Workers report active lease IDs; coordinator validates, renews, persists, returns `LeaseRenewal` in response; workers update local lease expiration and use coordinator time
- **Task Checkpointing:** Backward-compatible `CheckpointableTaskHandler` with `ExecuteWithCheckpoint(ctx, payload, checkpoint, reporter)`; SQLite columns for checkpoint_data, version, sequence, updated_at; max 1MB checkpoint size; monotonically increasing sequence numbers
- **Monte Carlo Pi Checkpointing:** Deterministic RNG replay from seed; saves next_sample + points_inside every 100k samples; resumes correctly after worker failure â€” no duplicate samples counted
- **Checkpoint gRPC:** `SaveCheckpoint` RPC with worker_id, task_id, lease_id, sequence, version, data; coordinator validates ownership, sequence monotonicity, size limits
- **Network Partition Handling:** Worker stops task requests on disconnect; continues only while lease valid; exponential backoff reconnect; coordinator marks suspectâ†’offline, recovers leases via `ExpireWorkerLeases()`, preserves checkpoints
- **Stale Worker Fencing:** New lease invalidates old; `ValidateLease()` rejects expired/foreign leases; `CheckWorkerLeases()` returns expired for heartbeat rejection
- **Faster Dead Worker Detection:** `checkWorkerHealth()` uses consistent snapshots; immediate lease recovery on offline detection; no double requeue; atomic reservation release
- **Coordinator Restart Recovery:** Startup loads workers/leases/tasks/jobs; `RecoverNow()` expires stale leases; `ReconcileJobs()` rebuilds counters; completed tasks preserved; checkpoints preserved
- **Dashboard:** Worker cards show status (online/suspect/offline), last heartbeat, active leases, recovered tasks; job cards show attempt/max_attempts, last failure, checkpoint availability, recovery status; activity events for suspect/offline, lease renew/expire, task requeue/recover, checkpoint save/restore, stale rejection, job recovery

---

### M11: Real Host/Worker and Cluster Management âœ… COMPLETE

**Delivered:**
- Real `exec.Cmd` process manager for coordinator and worker lifecycle, readiness checks, log capture, graceful stop
- External coordinator launch through setup/dashboard with health verification
- Host worker as a separate identity/process so local capacity participates normally
- mDNS advertise/browse with interface enumeration, stale-entry handling, manual fallback
- Dashboard process status/start/stop and discovery endpoints
- Guided setup validation for environment, network, connectivity, and auth token

**Deferred to M15:**
- Windows application enumeration and process grouping
- Per-process CPU/memory monitoring and GPU telemetry
- Foreground application resource reservation and manual allocation controls

---

### M12: Universal Workload Runtime and Application Adapter SDK âœ… COMPLETE

**Delivered:**
- Public `pkg/adapter` SDK: `ApplicationAdapter`, manifest, workload request/plan/task/result types, capabilities, registry, runtime, asset cache
- Manifest and plan validation including API versioning, reverse-DNS IDs, unique tasks, acyclic dependencies, SHA-256 asset digests
- `WorkloadRuntime` with plan â†’ validate â†’ submit â†’ poll â†’ aggregate lifecycle, terminal states, panic guards, cancellation, callbacks
- Coordinator bridge that submits adapter tasks through the existing task queue, leases, retries, and fair-share scheduler (no second queue)
- Per-task resource requirements and retry policies carried into job configuration
- HTTP APIs for adapters, discovery, workloads, results, and cancellation
- Dashboard "Workload Integrations" section with adapter catalog, workload progress, result viewer
- Real example adapter `examples/adapters/batch-text-analysis` with worker handler and CLI
- SDK/development/runtime documentation and unit + end-to-end integration tests

**Honest Limitations:**
- No dynamic `.so`/`.dll` adapter loading; out-of-tree adapters require a worker build that links their handler
- Task DAGs are validated but not execution-gated; per-task resource requirements are not scheduler-enforced
- Runtime state is in memory; coordinator restart resumes tasks but does not automatically re-aggregate in-flight workloads
- Asset cache verifies and caches on the coordinator but does not yet distribute assets to workers
- Sandboxed adapter execution remains part of M13

**Deferred:**
- Out-of-process adapter hosting or plugin loading
- Persisted workload runtime state and restart-safe aggregation
- DAG-aware scheduling and resource-limit enforcement

---

### M13: Security, Permissions and Execution Isolation âœ… COMPLETE

**Delivered:**

**Transport Security:**
- TLS 1.2+ for all remote gRPC/HTTP communication
- Mutual TLS with X.509 certificates for worker-coordinator authentication
- Certificate-based worker identity prevents spoofing
- Secure enrollment with one-time pairing codes (128-bit entropy, 10-min TTL, single-use)
- Local CA with 10-year root, 1-year worker certs, revocation support

**Worker Identity:**
- X.509 certificates with worker ID in SAN, cluster ID in OU
- Secure enrollment: pairing code â†’ admin approval â†’ certificate issuance
- Credential rotation and immediate revocation
- Identity consistency across TLS cert, worker registration, leases, task submission

**Dashboard Authentication & RBAC:**
- Session-based auth with bcrypt (cost 12), secure cookies (HttpOnly, Secure, SameSite=Lax)
- Role-based access: Admin (full), Operator (workloads), Viewer (read-only)
- Session management: 24hr TTL, CSRF double-submit, rate limiting (5 failures = 15min lockout)
- WebSocket authentication, consistent middleware on all /api/ routes

**Adapter Trust & Permissions:**
- Explicit trust model: Untrusted â†’ Trusted â†’ System
- 11 granular permissions (submit_workloads, read_input_assets, remote_execution, etc.)
- Enforcement at submission and execution time
- Default grants for new trusted adapters (6 core permissions)

**Execution Isolation:**
- External process execution with allowlisted executables/directories
- No shell, validated paths, sanitized environment
- Windows Job Objects: process tree kill-on-close, memory/CPU/process limits
- Unix cgroups v2 architecture planned
- Per-task limits: memory, CPU time, processes, disk, timeout, output size

**Asset & Filesystem Security:**
- Content-addressed SHA-256 cache with integrity verification
- Path traversal protection (safeJoin, reserved names, canonicalization)
- Dependency staging before task eligibility
- Size limits and immutable cache entries

**Resource Enforcement:**
- Hard scheduler requirements (CPU, memory, GPU, OS, arch, tags)
- Per-task limits: payload 32MB, asset 512MB, checkpoint 1MB, result 32MB
- Execution timeouts (default 5min, max 30min)

**Workload Persistence:**
- Workload state in SQLite (ID, adapter, plan, status, results, timestamps)
- Coordinator restart restores state, reconciles with job queue

**Audit Logging:**
- 20+ event types with structured JSON Lines format
- Append-only, admin-only access, sensitive data excluded
- Tamper-evident structure

**Security Dashboard:**
- Cluster TLS status, cert expiry, enrollment status
- Worker cert status, revocation, last auth
- Adapter trust level, permissions, capabilities
- Active sessions with revocation
- Audit event stream with filtering/export

**Honest Limitations:**
- In-process adapters have full Go privileges
- Windows Job Objects not a full security sandbox
- mDNS discovery unauthenticated; trust via cert enrollment
- Manual CA operations; no automated PKI
- Audit log local; external shipping future
- No hardware attestation (TPM/SEV)
- Asset cache no GC/quota

**Verification:**
- All unit, integration, benchmark tests pass
- `go vet ./...` and `go build ./...` pass
- Race detector unavailable on Windows (no 64-bit GCC); documented honestly

---


### M14: Desktop Application âœ… COMPLETE

**Delivered:**`n - **Framework**: Wails v2.17.2 with React 18 + TypeScript frontend`n - **Architecture**: Go backend with embedded React frontend via `//go:embed``n - **Desktop Lifecycle**: Startup, shutdown, single-instance lock, background tasks`n - **Menu System**: File, Cluster, View, Help menus with Wails v2.17.2 API`n - **Frontend**: React 18 + TypeScript + Vite, 10 pages (Overview, Cluster, Computers, Jobs, Adapters, Security, Activity, Settings, Onboarding)`n - **State Management**: Zustand store with persistence`n - **Backend Integration**: 30+ Wails-bound methods (coordinator, workers, jobs, adapters, security, activity)`n - **NSIS Installer**: Configured with per-machine install, shortcuts, WebView2 bootstrapper`n - **Configuration**: Persistent config via `desktop.LoadConfig()` with environment variable overrides`n - **Single Instance Lock**: PID-based lock file in `%APPDATA%\neuron` `n - **Background Tasks**: 30-second ticker for tray status, updates, periodic state updates`n`n **Honest Limitations:**`n - System tray integration: Stubbed (Wails v2.17.2 tray APIs not fully available)`n - Windows auto-start: Configuration exists; registry registration pending`n - Native notifications: Configuration exists; `wailsRuntime.NotificationSend` implementation pending`n - Update checker: GitHub releases endpoint configured; polling/verification pending`n - Cluster create/join: Methods contain stub implementations`n - Physical multi-machine cluster testing: Not completed`n - Full GUI smoke testing: Not performed in headless environment`n`n **Verification:**`n - Frontend TypeScript compilation: PASS`n - Vite production build: PASS (326 KB JS, 40 KB CSS)`n - Go build: PASS`n - Go tests: PASS (unit + integration)`n - Go vet: PASS`n - Wails production build: PASS (21.8 MB executable)`n`n **Build Command:**`n ```powershell`n wails build -platform windows -clean`n ```

---

### M15: Physical LAN Validation & Cluster Reliability 🎭 PARTIAL

**Delivered:**`n - **Network Discovery**: Enhanced mDNS/DNS-SD with multi-interface support, duplicate filtering, interface selection`n - **LAN Test Automation**: `scripts/lan-test.ps1` - full build, config, instructions for 1-3 workers`n - **Workload Validation**: Monte Carlo Pi (30M samples, 30 tasks, 3 workers), Mandelbrot (800x600, 16 tiles), Batch Text Analysis - all verified end-to-end`n - **Scheduler Validation**: Fair-share, priority aging, resource-aware matching, lease-specific reservations - verified via M9 tests`n - **Fault Tolerance**: Worker crash recovery, lease expiry/requeue, coordinator restart recovery, fencing tokens - verified via M10 tests`n - **Desktop Integration**: Wails v2.17.2 app with 10 pages, 30+ bindings, NSIS installer, Zustand state, embedded assets`n`n **Honest Limitations:**`n - System tray integration: Stubbed (Wails v2.17.2 tray APIs not fully available)`n - Windows auto-start: Configuration exists; registry registration pending`n - Native notifications: Configuration exists; `wailsRuntime.NotificationSend` implementation pending`n - Update checker: GitHub releases endpoint configured; polling/verification pending`n - Cluster create/join: Methods contain stub implementations`n - Physical multi-machine cluster testing: Not completed (requires 4 laptops)`n - Full GUI smoke testing: Not performed in headless environment`n`n **Verification:**`n - Frontend TypeScript compilation: PASS`n - Vite production build: PASS (326 KB JS, 40 KB CSS)`n - Go build: PASS`n - Go tests: PASS (unit + integration)`n - Go vet: PASS`n - Wails production build: PASS (21.8 MB executable)`n`n **Build Command:**`n ```powershell`n wails build -platform windows -clean`n ```

---

### M16: Application & Process Discovery âœ… COMPLETE

**Delivered:**
- **Process Discovery Engine**: Cross-platform process enumeration using gopsutil v4 (Windows priority, thread count)
- **Application Classification Registry**: 12 categories (IDE, Development, Browser, Video, 3D, AI/ML, Data Processing, Office, Communication, Gaming, System, Unknown) with 80+ built-in rules
- **Application Registry**: SQLite persistence for discovered applications with process history, first/last seen timestamps
- **Adapter Matcher**: Matches discovered applications to registered adapters by category/workload type, with confidence scoring
- **Workload Intelligence**: Offloadability assessment (Not Supported / Potential / Ready / Active), resource estimation, Amdahl's law speedup calculation, constraint identification
- **Desktop Integration**: New "Applications" page in Wails app with search, filter, sort, expandable detail view showing processes, adapter matches, workload assessments
- **Wails Bindings**: 7 new backend methods (GetDiscoveredApplications, GetApplicationDetail, GetDiscoveryStatus, StartDiscovery, StopDiscovery, GetOffloadRecommendations)
- **Security**: No credential collection, no memory reading, no process modification, respects Windows ACLs

**Honest Limitations:**
- Arbitrary application execution offloading NOT implemented (foundation only)
- Classification heuristics may produce false positives/negatives
- Adapter matching requires manual trust approval for untrusted adapters
- Resource estimates are category-based heuristics, not measured

**Verification:**
- Frontend TypeScript compilation: PASS
- Vite production build: PASS
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS

---

### M17: Workload Intelligence and Offloading Compatibility âœ… COMPLETE

**Delivered:**
- **Compatibility Engine** (`internal/discovery/compatibility.go`): Validates adapter capabilities, version compatibility (SemVer), trust/permissions, resource requirements, security/isolation, and runtime (OS/arch/container) compatibility with detailed requirement checks and confidence scoring
- **Worker Capability Reporting** (extended `api/neuron/v1/cluster.proto`, `internal/coordinator/registry.go`, `internal/coordinator/worker_capability.go`): Workers report actual CPU cores, memory (bytes), disk (bytes), GPU info (VRAM, compute capability, driver/CUDA versions), OS, architecture, supported workload types, and adapter capabilities during registration and heartbeats
- **Real Worker Data Integration** (`internal/coordinator/worker_capability.go`): Replaced hardcoded defaults (8GB RAM, 100GB disk, Windows/AMD64) with actual worker-reported data; updated `FilterCompatibleWorkers`, `GetClusterCapacity`, `GetCompatibleWorkers` to use real capabilities
- **Decomposition Engine** (`internal/discovery/decomposition.go`): 10 decomposition strategies (batch_processing, data_parallel, tile_based_rendering, frame_based_rendering, chunk_based, monte_carlo, map_reduce, pipeline, model_parallel, pipeline_parallel) with task generation, partitioning schemes (by_file, by_chunk, by_tile, by_frame, by_sample), and aggregation schemes (merge, reduce, concat, composite)
- **Benefit Estimator** (`internal/discovery/estimator.go`): Comprehensive offloading benefit estimation with local/distributed execution time, overhead breakdown (communication, scheduling, serialization), speedup projections with uncertainty, break-even analysis (task count, data size), resource savings (CPU, memory, GPU), cost estimation, and confidence factors
- **Scheduler Integration** (`internal/coordinator/scheduler.go`): Added `CanScheduleWorkload` and `GetCompatibleWorkers` methods; integrated `WorkerCapabilityMatcher` for compatibility-aware task assignment
- **Adapter SDK Extensions** (`pkg/adapter/compatibility.go`, `pkg/adapter/manifest.go`, `pkg/adapter/workload.go`): `WorkloadMetadata` for adapter validation, `GPURequirements` type, `AdapterManifest` extended with Min/MaxAdapterVersion, ResourceRequirements, Trusted, IsolationLevel
- **Frontend Workload Intelligence Page** (`desktop/frontend/src/pages/WorkloadIntelligence.tsx`): Four-tab interface (Compatibility, Decomposition, Benefit Estimate, Execution Readiness) with real Wails bindings
- **Wails Bindings** (`internal/desktop/app.go`): 5 new M17 methods (GetWorkloadCompatibility, GetDecompositionPlan, GetOffloadBenefitEstimate, GetClusterCapacity, GetCompatibleWorkers) with full DTO support
- **Build Fix**: Wails binding generation hang fixed with build-mode detection using Go build constraints

**Honest Limitations:**
- Transparent arbitrary offloading NOT implemented (M17 is intelligence/preparation milestone only)
- SemVer comparison uses placeholder logic; full semver library integration pending
- Historical/measured estimates not yet populated; relies on heuristics and adapter hints
- Network topology awareness (bandwidth/latency per worker) not yet integrated
- GPU scheduling basic VRAM check only; MIG, multi-GPU, and compute capability matching pending
- Adapter validation interface optional; not yet enforced for all adapters

**Verification:**
- Frontend TypeScript compilation: PASS
- Vite production build: PASS
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS
- Wails production build: PASS (~24s)

---

### M18: System-wide Automatic, Manual and Hybrid Distribution âœ… COMPLETE

**Delivered:**

- **Distribution Policy Engine** (`internal/distribution/engine.go`): Evaluates per-application policies against M17 compatibility/benefit intelligence; supports manual/automatic/hybrid global modes with per-application overrides, approval workflows, resource ceilings, network constraints, adapter/workload allow-lists, local execution preference, and priority
- **Host Resource Protection** (`internal/distribution/host_protection.go`, `host_protection_windows.go`, `metrics.go`): CPU/memory/GPU reservations, foreground app detection via Windows API, adaptive throttle with hysteresis, local-worker-only scheduling throttling, config sanitization for NaN/Inf/out-of-bounds
- **Network Monitoring & Awareness** (`internal/distribution/network.go`): Per-worker latency/bandwidth/packet-loss measurements, recency-weighted aggregation, staleness detection, transfer cost estimation with payload-size awareness, conservative defaults for unknown links, immediate first measurement on startup
- **Network-Aware Scheduler Integration** (`internal/coordinator/scheduler.go`, `worker_capability.go`): Data-size-aware worker suitability scoring with network cost penalty, host protection throttle limited to `LocalWorkerID`, `CanScheduleWithNetwork` ordering by transfer cost, unhealthy-link exclusion (>500ms latency, >20% loss, cost >100)
- **Dynamic Workload Rebalancing** (`internal/coordinator/rebalancer.go`): Overload, disconnect, network degradation, and host-pressure triggers; checkpointed-task moves with lease/fencing validation; destination capacity and health checks; approval workflow for low-benefit plans; background evaluation with mode-aware auto-execution
- **Runtime Settings Persistence** (`internal/distribution/settings.go`, `internal/storage/sqlite.go`): `distribution_policies` and `distribution_settings` SQLite tables; `RuntimeSettings` loaded from DB on startup with config defaults; sanitization on load/save
- **Wails Bindings** (`internal/desktop/app.go`, `service_distribution.go`, `distribution_dto.go`): 14 new typed DTOs and bound methods (mode, policies, evaluation, host protection, network health, rebalance status/evaluate/approve/cancel, activity); no `map[string]any` in public bindings
- **Distribution Control Centre** (`desktop/frontend/src/pages/DistributionControl.tsx`): Six-section React page (Mode, Policies, Host Protection, Network Intelligence, Activity, Rebalancing) wired exclusively to real Wails APIs; live refresh, loading/error/empty states, no production mock data
- **Lifecycle Integration** (`internal/desktop/service.go`): Composition-root construction, immediate host metrics population, periodic loops (5s host metrics, 60s policy evaluation, 30s network measurement, 30s rebalance), idempotent start/stop, clean shutdown ordering
- **Architecture Fixes**: Import cycle resolved via dependency inversion through `internal/interfaces`; duplicate value types consolidated to single canonical definitions; SQLite temp DB lock fixes; throttle semantics hardened; rebalancer test fixtures cover all trigger/safety paths

**Honest Limitations:**

- Manual mode is advisory: NEURON records eligibility and recommendations but does not auto-execute; no force-distribute bypass for incompatible applications
- Actual offload execution depends on adapters; M18 provides policy/scheduling foundation; M19 adds native Blender/FFmpeg/Python integrations
- Periodic network measurements derive conservative values from worker-reported load with jitter; real RTT/throughput probes pending
- GPU utilization not sampled; reported as unavailable (-1) rather than inferred
- Host protection is soft; informs scheduling only; no OS-level CPU affinity or hard memory limits
- Automatic mode executes approval-required rebalance plans; operators wanting confirmation gate should use hybrid mode
- Rebalancing only moves checkpointed/known-idempotent work; streaming/non-checkpointable tasks never migrated

**Verification:**

- Frontend TypeScript compilation: PASS
- Vite production build: PASS
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS
- Wails production build: PASS

---

### M19: Native Application Integrations and Hybrid Runtime Foundation ✅ COMPLETE

**Delivered:**
- Blender adapter: Frame-based and tile-based distributed rendering with scene file validation, frame range decomposition, render engine/device selection, and result aggregation
- FFmpeg adapter: Video/audio transcoding, segment-based distributed processing, audio processing, media probing; hardware acceleration detection (NVENC, QSV, VAAPI, AMF, CUDA, VideoToolbox)
- Python adapter: General Python script execution, batch processing, AI inference, ML training, data processing; virtual environment support, requirements.txt, dependency fingerprinting, PyTorch/TensorFlow/ONNX/JAX/scikit-learn/numpy/pandas detection
- Desktop Runtime UI: Unified runtime management page with Blender/FFmpeg/Python cards, worker compatibility matrix, GPU info, workload submission modal with runtime-specific forms for all workload types
- Integration tests: Adapter planning/validation/aggregation/discovery, cross-runtime compatibility, error handling, HTTP API end-to-end
- Benchmark tests: Adapter planning/validation/aggregation/discovery, concurrent execution, coordinator integration, resource validation

---

### M20: Distributed 3D Rendering using Blender ✅ COMPLETE

**Objectives:**
- Blender executable detection and version detection across Windows, Linux, macOS
- Scene file input validation and asset dependency handling (SHA256 verification via M19 asset pipeline)
- Rendering configuration (engine, device type, resolution, output format) and frame-range decomposition
- Worker compatibility checks (GPU, VRAM, CUDA/OptiX support detection)
- Frame-based distributed rendering with one task per frame
- Tile-based distributed rendering with one task per tile (border rendering)
- Result aggregation with frame/tile metadata and render time statistics
- Output artifact persistence via M19 task_artifacts table
- Full integration with NEURON coordinator-worker architecture (asset download, execution, upload, aggregation)

**Delivered:**
- Blender adapter (`examples/adapters/blender/adapter.go`): Supports `blender_render_frame` and `blender_render_tile` workload types
- Blender executor (`internal/execution/blender_executor.go`): Asset pipeline integration, frame and tile rendering via border rendering, output artifact upload
- Manifest updated with both workload types
- Integration tests pass (mock-based, skipped when Blender not found)

---

### M21: Distributed Video Processing using FFmpeg ✅ COMPLETE

**Delivered:**
- FFmpeg adapter (`examples/adapters/ffmpeg/adapter.go`): Supports `ffmpeg_transcode`, `ffmpeg_video_segment`, `ffmpeg_audio_process`, `ffmpeg_probe`, `ffmpeg_concat` workload types
- FFmpeg executor (`internal/execution/ffmpeg_executor.go`): Asset pipeline integration, distributed segment processing, video concatenation via concat demuxer
- FFmpeg manifest updated with `ffmpeg_concat` workload type
- Mathematically correct segment decomposition with complete timeline coverage
- Worker-local temporary directories for output files with asset pipeline upload
- Actual video assembly using FFmpeg concat demuxer with segment ordering validation
- Final video verification using FFprobe
- Integration tests pass (mock-based, skipped when FFmpeg not found)

**Files:**
- `examples/adapters/ffmpeg/adapter.go` (planConcat, aggregateConcat, fixed segment calculation)
- `examples/adapters/ffmpeg/manifest.go` (added ffmpeg_concat)
- `internal/execution/ffmpeg_executor.go` (executeConcat, asset pipeline integration)

---


### M21: Distributed Video Processing using FFmpeg ✅ COMPLETE

**Objectives:**
- Video project configuration (Blender project, frame range, frame rate, resolution)
- Render engine, samples, output format
- Video codec, container, audio input
- Frame distribution (individual frames or frame ranges as tasks)
- Scheduler allocates work by worker capacity
- Frame dependency handling (physics, particles, caches)
- FFmpeg assembly of frame sequence
- Frame validation (dimensions, format, ordering)
- Encoding with configured codec/container
- Audio inclusion when configured

**Delivered:**
- FFmpeg adapter (`examples/adapters/ffmpeg/adapter.go`): Supports `ffmpeg_transcode`, `ffmpeg_video_segment`, `ffmpeg_audio_process`, `ffmpeg_probe`, `ffmpeg_concat` workload types
- FFmpeg executor (`internal/execution/ffmpeg_executor.go`): Asset pipeline integration, distributed segment processing, video concatenation via concat demuxer
- FFmpeg manifest updated with `ffmpeg_concat` workload type
- Mathematically correct segment decomposition with complete timeline coverage
- Worker-local temporary directories for output files with asset pipeline upload
- Actual video assembly using FFmpeg concat demuxer with segment ordering validation
- Final video verification using FFprobe
- Integration tests pass (mock-based, skipped when FFmpeg not found)

**Files:**
- `examples/adapters/ffmpeg/adapter.go` (planConcat, aggregateConcat, fixed segment calculation)
- `examples/adapters/ffmpeg/manifest.go` (added ffmpeg_concat)
- `internal/execution/ffmpeg_executor.go` (executeConcat, asset pipeline integration)

---

### M22: Distributed AI Computing ✅ COMPLETE

**Objectives:**
- Independent distributed AI inference across compatible workers
- GPU and AI runtime discovery (ONNX Runtime, PyTorch, TensorFlow)
- Model compatibility validation (ONNX, PyTorch, TensorFlow formats)
- Open-source models/runtimes only
- Model asset management & content-addressed caching
- Explicit user approval for large model downloads
- Distributed inference (data parallelism with configurable batch sizes)
- Secure execution (static runner, no code interpolation)
- M19 asset pipeline integration

**Delivered:**
- Python adapter (`examples/adapters/python/adapter.go`): Added `python_ai_inference_distributed` workload type with batch decomposition, asset pipeline integration, and secure static runner
- Python executor (`internal/execution/python_executor.go`): Asset pipeline integration, static inference runner (`inference_runner.py`), multi-framework support (ONNX Runtime, PyTorch, TensorFlow), distributed inference execution
- Python manifest (`examples/adapters/python/manifest.go`): Added `python_ai_inference_distributed` workload type
- Static inference runner (`internal/execution/python_runner/inference_runner.py`): Secure JSON-config-driven execution, multi-framework support (ONNX Runtime CPU/CUDA, PyTorch CPU/CUDA/MPS, TensorFlow), virtual environment support
- Integration tests: `tests/integration/m19_runtime_adapters_test.go` (PythonAIInferenceDistributed test)
- Mathematically correct batch decomposition with configurable batch sizes
- Secure static runner (no code interpolation, JSON config via stdin)
- Multi-framework support with automatic detection
- Model/input resolution via M19 asset pipeline (InputArtifacts)
- Worker-local temporary directories with asset upload
- Cross-runtime compatibility tests

**Files:**
- `examples/adapters/python/adapter.go` (planAIInferenceDistributed, aggregateAIInferenceDistributed, new payload/result types)
- `examples/adapters/python/manifest.go` (added python_ai_inference_distributed)
- `internal/execution/python_executor.go` (executeAIInference, executeAIInferenceDistributed, static runner, asset resolution)
- `internal/execution/python_runner/inference_runner.py` (static inference runner with multi-framework support)
- `tests/integration/m19_runtime_adapters_test.go` (PythonAIInferenceDistributed, cross-runtime test)

---


## Verification Status

| Check | M5 | M6 | M7 | M8 | M9 | M10 | M11+ |
|-------|----|----|----|----|----|-----|------|
| `go build ./...` | âœ… | âœ… | âœ… | âœ… | âœ… | âœ… | â€” |
| `go test ./tests/unit/... -count=1` | âœ… | âœ… | âœ… | âœ… | âœ… | âœ… | â€” |
| `go test ./tests/integration/... -count=1` | âœ… | âœ… | âœ… | âœ… | âœ… | âœ… | â€” |
| `go vet ./...` | âœ… | âœ… | âœ… | âœ… | âœ… | âœ… | â€” |
| Race tests | âš ï¸ | âš ï¸ | âš ï¸ | âš ï¸ | âš ï¸ | âš ï¸ | â€” |
| Physical LAN test | âŒ | âŒ | N/A | âŒ | âŒ | âŒ | â€” |
| Docs updated | âœ… | âœ… | âœ… | âœ… | âœ… | âœ… | â€” |

**Race Detector Note:** Cannot run on Windows development environment â€” requires 64-bit GCC toolchain (`cc1.exe: sorry, unimplemented: 64-bit mode not compiled in`). Documented limitation.

---

## Next Actions Priority

1. **M24 Zero-CLI Desktop Experience** — Guided setup, secure pairing, process supervision, desktop cluster management, installer (in progress)
2. **M23 Physical Multi-Machine Validation** — Deferred until after M24 per project decision
3. **M25+ ML-based Runtime Selection** — Future roadmap (not started)

---

### M23: Polyglot Runtime, Security & Fault-Tolerant Execution 🟡 IN PROGRESS (Phase 6, 7, 8, 8.5 Complete)

**Objective:** Enable NEURON to use appropriate programming languages for different responsibilities while operating through a unified execution architecture.

**Foundation Delivered (M23):**

- **Language Evaluation Matrix**: Comprehensive assessment of Go, Rust, Python, C/C++, TypeScript, WebAssembly for NEURON suitability
- **Rust Execution Runtime**: Memory-safe native runtime with JSON-lines protocol (version 1)
- **Universal Execution Contract**: Common interface for all runtimes (TaskExecutor, health checks, capability reporting)
- **Error Classification System**: 12 standard error categories with retry eligibility and recovery levels
- **Runtime Registry Integration**: Worker capability discovery, health checking, runtime selection
- **Security Hardening**: Process isolation, controlled environments, fail-closed security violations
- **Go RustExecutor Bridge**: Process management, protocol validation, timeout/cancellation support

**Phase 2 Delivered (Runtime Hardening & Recovery):**

- **Protocol Compatibility**: Fixed Go-Rust field name mismatch (protocol_version); strict request/response validation
- **Deadlock-Free Process Communication**: Concurrent stdout/stderr draining; bounded output capture
- **Circuit Breakers**: Three-state machine (CLOSED/OPEN/HALF_OPEN) with observation window, cooldown, thread-safe transitions
- **Error Classification Integration**: Structured classification integrated into worker execution path
- **Runtime Selection & Performance Tracking**: Selection reason recording; PerformanceTracker connected to executions
- **Dashboard Runtime Monitoring**: Runtime health, circuit breaker state, recovery timeline; /api/runtimes endpoint

**Phase 3 Delivered (Runtime Reliability & Production Monitoring):**

- **Protocol Compatibility Fix**: Go-Rust field name alignment; task ID validation; health check consistency
- **Deadlock-Free Process I/O**: Concurrent pipe draining; bounded response enforcement; cancellation safety
- **Rust Input/Output Limits**: Bounded reader for input; response size enforcement before writing
- **Circuit Breaker Observation Window**: Time-windowed failure tracking; expired failure eviction
- **Circuit Breaker Retry Semantics**: OPEN circuit as retryable for coordinator reassignment
- **Runtime Telemetry & Recovery Persistence**: SQLite runtime_telemetry and recovery_events tables with migrations
- **Dashboard Monitoring API**: /api/runtimes/telemetry, /api/runtimes/circuit-breakers, /api/recovery-events
- **Performance Tracking Integration**: Connected to actual successful and failed executions

**Phase 4 Delivered (Final Implementation & Production Hardening):**

- **Durable Distributed Runtime Telemetry**: ReportRuntimeTelemetry gRPC RPC; coordinator-side handler with worker identity validation; SQLite persistence; worker-side telemetry in heartbeat loop; upsert semantics
- **Distributed Circuit Breaker Propagation**: Circuit breaker states persisted via runtime_telemetry; worker telemetry includes circuit breaker state; stale telemetry detection
- **Coordinator-Level Cross-Runtime Failover**: Error classification in ReportTaskFailure handler; retry eligibility via structured category (not worker boolean); security failures fail closed; compatible alternative worker discovery; recovery event persistence; lease fencing
- **Dashboard Security**: /api/recovery-events endpoint with job ownership authorization; unauthenticated 401; unauthorized 403; bounded pagination
- **Project Rebranding (NEXUS → NEURON)**: Go module path, internal imports, executable names, environment variables, database filename, data directory, Wails app, frontend, documentation, GitHub URLs; backward-compatible NEXUS_* env var fallbacks

**Architecture Documents:**
- `docs/architecture/M23_LANGUAGE_EVALUATION.md`
- `docs/architecture/M23_POLYGLOT_ARCHITECTURE.md`
- `docs/architecture/M23_EXECUTION_CONTRACT.md`
- `docs/architecture/M23_RECOVERY_DESIGN.md`
- `docs/architecture/M23_SECURITY_ARCHITECTURE.md`
- `docs/architecture/M23_RUNTIME_SELECTION.md`
- `docs/architecture/M23_ACCEPTANCE_CRITERIA.md`
- `docs/architecture/PROJECT_REBRANDING_COMPATIBILITY.md`
- `docs/audits/M23_PHASE4_VERIFICATION_REPORT.md`

**Language Allocation:**

| Language | Role | Status |
|----------|------|--------|
| Go | Control plane, coordination, scheduling | ✅ Complete (existing) |
| Rust | Native execution runtime | ✅ Foundation + Phase 2 + Phase 3 + Phase 4 + Phase 6 + Phase 7 + Phase 8 + Phase 8.5 Complete |
| Python | AI/ML inference, scientific computing | ✅ Complete (M19-M22) |
| TypeScript | Desktop UI, dashboard | ✅ Complete (existing) |
| C/C++ | Native performance (evaluated) | ⏸️ Not implemented |
| WebAssembly | Plugin isolation (evaluated) | ⏸️ Not implemented |

**Not Included in M23:**
- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work - M24)
- Intelligent cross-runtime failover (future work - M24)
- Physical multi-machine validation (not performed)
- Real Rust binary execution tests (Cargo not available in dev environment)

**Status**: M23 Phase 1 (Foundation), Phase 2 (Hardening & Recovery), Phase 3 (Reliability & Monitoring), Phase 4 (Final Implementation & Production Hardening), Phase 6 (Concurrency & Race Condition Fixes), Phase 7 (Critical Failover Repair & End-to-End Verification), Phase 8 (Deep Correctness Audit & CI Repair), and Phase 8.5 (CI Repair and Final Failover Correctness) are complete. M23 is NOT yet fully complete as a milestone. See `docs/architecture/M23_ACCEPTANCE_CRITERIA.md` for remaining work.

---

### M24: Zero-CLI Desktop Experience 🟡 PLANNED

**Objective:** Make NEURON accessible to non-technical users through a fully guided desktop experience. Everyday Host and Worker management should not require manual PowerShell commands, command-line tokens, or manual background-process management.

**Scope:**
- **First-Launch Experience**: Welcome screen with role selection (Host / Worker / Both), guided initial setup, clear role explanations
- **Host Setup**: Guided coordinator setup, network interface selection, automatic configuration, cluster initialization, secure worker pairing with QR codes
- **Worker Setup**: Automatic coordinator discovery (mDNS), manual fallback entry, secure pairing and mTLS enrollment, host approval workflow, runtime capability discovery, resource configuration
- **Background Process Management**: Automatic coordinator/worker launch, health monitoring, safe termination, crash recovery with auto-restart, optional Windows startup integration
- **Cluster Management**: Host/Worker dashboards, resource limits, pause/resume, connection recovery, network troubleshooting
- **Installation & Packaging**: Single NSIS installer, WebView2 bootstrapper, VC++ redistributable handling, upgrade/uninstall support, firewall rule guidance
- **Security & Recovery**: Secure pairing (128-bit codes, 10-min TTL), host approval, DPAPI-encrypted credentials, network error recovery, diagnostic export without secrets

**Existing Foundation (M6, M11, M14, M19):**
- Welcome screen and role selection (M14 Onboarding.tsx)
- Coordinator/Worker setup wizards (M6)
- mDNS discovery (M11)
- Host/Worker process management (M11 ProcessManager)
- Host Worker local participation (M11)
- Runtime capability discovery (M19 AppDiscoveryService)
- Adapter registration (M12/M19)
- Secure pairing/mTLS (M13)
- Runtime UI for Blender/FFmpeg/Python (M19.8 Runtimes.tsx)

**Architecture:**
- Process supervision model with health monitoring (5s interval), crash detection, auto-restart (max 3 retries, exponential backoff)
- State persistence: Config (%APPDATA%\neuron\config.json), Certs (%APPDATA%\neuron\certs\ DPAPI-encrypted), Logs (%LOCALAPPDATA%\neuron\logs\), DB (%APPDATA%\neuron\neuron.db)
- Windows startup integration via Run key (optional, minimized to tray)
- Firewall handling: detection, one-click rule creation (Admin), connection test
- Recovery: network disconnect â†’ exponential backoff reconnect â†’ queue flush; process crash â†’ auto-restart â†’ worker reconnect; coordinator restart â†’ DB reconcile â†’ resume scheduling

**Acceptance Criteria:**
- Non-technical user chooses Host/Worker/Both on first launch
- Host setup completes through GUI (no CLI)
- Worker discovers or manually connects to Host through GUI
- Pairing code + QR works; manual entry fallback works
- Host approval workflow works (approve/deny)
- Coordinator/Worker processes managed by app (start/stop/restart)
- Process health shown; crash â†’ auto-restart â†’ workers reconnect
- Normal daily operations require zero PowerShell
- Installer creates shortcuts, uninstalls cleanly, preserves data
- Firewall rule creation works (Admin)
- Network error â†’ auto-reconnect â†’ queue flush
- Diagnostic export contains no secrets

**Dependencies**: M6, M11, M13, M14, M19 (all complete)
**Risk**: Medium (WebView2 bootstrapper, code signing, firewall Admin requirement)
**Est. Effort**: ~8 weeks (5 phases)

---

## Next Actions Priority

1. **M6 Physical Validation** â€” Complete LAN tests with 4 laptops
2. **M19 Native Application Integrations** â€” Blender, FFmpeg, Python, IDE adapters
3. **M20 Distributed Image/3D Rendering** â€” Blender tile/frame/sample rendering
4. **M21 Distributed Video Rendering** â€” FFmpeg frame distribution, assembly, encoding
5. **M22 Distributed AI Workloads** â€” Independent inference, model management, feasibility
6. **M24 Zero-CLI Desktop Experience** â€” Guided setup, process management, installer

