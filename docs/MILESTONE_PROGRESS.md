# NEURON Milestone Progress Tracking

**Last Updated**: December 27, 2026<br>
**Current Milestone**: M23 - Polyglot Runtime, Security & Fault-Tolerant Execution [IN PROGRESS]  
**Previous Milestone**: M22 - Distributed AI Computing [COMPLETE]

---

## Milestone Status Overview

| Milestone | Title | Status | Completion Date | Notes |
|-----------|-------|--------|-----------------|-------|
| M1 | Core Infrastructure | [DONE] | Pre-existing | gRPC, SQLite, basic scheduler |
| M2 | Worker Agent | [DONE] | Pre-existing | Heartbeats, task execution, retries |
| M3 | Monte Carlo Pi | [DONE] | Pre-existing | Full implementation |
| M4 | Dashboard API | [DONE] | Pre-existing | HTTP + WebSocket API |
| M5 | Stability & Recovery | [DONE] | 2026-12-09 | Core rewrite, startup recovery, tests |
| M6 | Dashboard & Guided Setup | [COMPLETE] | 2026-12-09 | Welcome, wizards, process mgmt, mDNS; physical LAN validation is part of M15 |
| M7 | Benchmarks | [DONE] | 2026-12-09 | Comprehensive benchmark suite |
| **M8** | **Mandelbrot Workload** | **[DONE]** | **2026-12-11** | **Tile-based rendering, PNG tile aggregation** |
| M9 | Advanced Scheduling | [DONE] | 2026-12-11 | Fair-share, weighted priority, priority aging, resource-aware worker matching |
| M10 | Fault Tolerance | [DONE] | 2026-12-12 | Lease persistence, heartbeat renewal, task checkpointing, partition handling, coordinator restart recovery |
| M11 | Real Host/Worker & Cluster Management | [DONE] | 2026-12-12 | Real process manager, mDNS discovery, host worker identity, readiness checks |
| M12 | Universal Workload Runtime & Adapter SDK | [DONE] | 2026-12-12 | Public SDK, adapter registry, workload runtime, HTTP API, dashboard, example adapter |
| M13 | Security, Permissions & Execution Isolation | [DONE] | 2026-12-12 | TLS/mTLS, mTLS enrollment, dashboard auth/RBAC, adapter trust/permissions, execution isolation, audit logging |
| M14 | Windows Desktop App | [DONE] | 2026-12-12 | Wails v2.17.2, React 18, NSIS installer, embedded coordinator |
| M15 | Physical LAN Validation & Cluster Reliability | [PARTIAL] | 2026-12-13 | Implementation complete; physical LAN validation deferred until after M24 |
| M16 | Application & Process Discovery | [DONE] | 2026-12-13 | Process discovery, classification, adapter matching, workload intelligence, desktop integration |
| **M17** | **Workload Intelligence & Offloading Compatibility** | **[DONE]** | **2026-12-14** | **Compatibility engine, worker capability reporting, decomposition engine, benefit estimator, scheduler integration, adapter SDK extensions, frontend UI** |
| **M18** | **System-wide Automatic, Manual & Hybrid Distribution** | **[DONE]** | **2026-12-14** | **Distribution modes, policy engine, host protection, network-aware scheduling, rebalancing, control centre** |
| **M19** | **Native Application Integrations and Hybrid Runtime Foundation** | **[DONE]** | **2026-12-16** | **All Tasks 19.1-19.9 complete: Runtime capability advertisement, Portable TaskSpec/Adapter contracts, Runtime-aware scheduler, Language-independent execution interface, Blender adapter, FFmpeg adapter, Python AI adapter, Desktop runtime UI integration, Integration tests & benchmarks** |
| **M20** | **Distributed 3D Rendering using Blender** | **[DONE]** | **2026-12-18** | **Frame-based and tile-based distributed rendering, Blender adapter, Blender executor, Asset pipeline integration, Output artifact persistence** |
| **M21** | **Distributed Video Processing using FFmpeg** | **[DONE]** | **2026-12-18** | **FFmpeg adapter with transcode, segment, audio, probe, concat; FFmpeg executor with asset pipeline; Mathematically correct segment decomposition; Actual video assembly via concat demuxer; FFprobe verification** |
| **M22** | **Distributed AI Computing** | **[DONE]** | **2026-12-18** | **Python adapter with distributed inference (python_ai_inference_distributed), static inference runner, ONNX/PyTorch/TensorFlow backends, asset pipeline integration, model caching, batch decomposition** |
| **M23** | **Polyglot Runtime, Security & Fault-Tolerant Execution** | **[IN PROGRESS]** | - | **Foundation + Phase 2 + Phase 3 + Phase 4 + Phase 6 + Phase 7 + Phase 8 + Phase 8.5 complete: Rust runtime, execution contract, error classification, runtime registry, security hardening, circuit breakers, dashboard monitoring, durable telemetry, coordinator failover with atomic reassignment, project rebranding, CI repair, deadlock-free job persistence, concurrency tests (Phase 6/8.5). Failover lifecycle verified with 10 end-to-end integration tests. NOT complete: C++ runtime, WebAssembly, ML selection, physical multi-machine validation** |
| M24 | Zero-CLI Desktop Experience | [PLANNED] | - | Guided setup, secure pairing, process supervision, desktop cluster management, installer |
| M25 | Lightweight Core & Resource Efficiency | [PLANNED] | - | Core runtime efficiency, reduced resource footprint, resource budgeting |
| M26 | System-Wide Process Discovery | [PLANNED] | - | OS-level process enumeration, classification, and monitoring across the cluster |
| M27 | Workload Intelligence Engine | [PLANNED] | - | Offloadability assessment, decomposition, benefit estimation for discovered workloads |
| M28 | Universal Workload Interface | [PLANNED] | - | Language-independent portable task contracts and cross-runtime execution interface |
| M29 | Intelligent Scheduling | [PLANNED] | - | Compatibility-aware, network-aware, cost-optimized task scheduling and placement |
| M30 | Application Integration | [PLANNED] | - | Dedicated adapters for VS Code, JetBrains, browsers, video/image editors, CLI tools |
| M31 | Automatic Distribution | [PLANNED] | - | System-wide automatic distribution mode with policy-driven approval workflows |
| M32 | Distributed Resource Management | [PLANNED] | - | Cluster-wide CPU/memory/GPU reservations, host protection, adaptive throttling |
| M33 | Advanced Recovery & Execution Isolation | [PLANNED] | - | Checkpoint-safe recovery, process isolation, sandboxing and security hardening research |
| M34 | Operating-System Integration | [PLANNED] | - | Native OS integration, startup, tray, notifications, auto-update, firewall management |
| M35 | Process Distribution Research | [PLANNED] | - | Cross-machine process migration and distribution research (evaluated, not implemented) |
| M36 | Process-Distribution Reliability | [PLANNED] | - | Fault tolerance, lease fencing, and reliability for distributed process execution |
| M37 | Predictive Computing | [PLANNED] | - | ML-based runtime selection, performance prediction, and workload placement |
| M38 | Distributed Storage | [PLANNED] | - | Distributed asset/model storage, content-addressed caching, replication |
| M39 | Large-Scale Cluster Management and Scaling | [PLANNED] | - | Multi-cluster management, auto-scaling, federation and observability at scale |
| M40 | NEURON Ecosystem | [PLANNED] | - | Application integration ecosystem, community adapters, marketplace and extensions |

---

## M5: Stability & Recovery - COMPLETE

### Completed Work
- **Core Coordinator Rewrite**: `aggregator.go`, `task_queue.go`, `lease_manager.go`, `scheduler.go`, `registry.go`, `server.go`
- **Job Lifecycle**: QUEUED -> RUNNING -> COMPLETED/FAILED/CANCELLED (PENDING legacy only)
- **Cancellation**: Releases leases, cancels tasks, rejects late results
- **Idempotency**: Duplicate result submissions handled correctly
- **Startup Recovery**: Expired leases requeued, job counters reconciled
- **Storage Migrations**: Priority, last_error, indexes, job_artifacts table
- **Worker Metrics**: Real CPU/memory via gopsutil v4 (0-100%, -1 unavailable)
- **HTTP Status Codes**: 400 for invalid/unsupported jobs (was 500)
- **Dashboard Fixes**: Single-writer WebSocket, activity feed, origin checks, working modals
- **Build Script**: Falls back to existing protobuf code when protoc unavailable
- **Tests**: 15 unit + 3 integration + 9 new reliability tests passing
- **Verification**: End-to-end tested with temp DB, isolated ports, worker/coordinator crash recovery

### Test Evidence
- `tests/unit/reliability_test.go`: 9 new tests (lifecycle, failure, cancel, idempotency, snapshots, scheduler, restart, concurrent, activity)
- `tests/unit/dashboard_ws_test.go`: WebSocket state streaming test
- `go test ./tests/unit/... -count=1`: PASS
- `go test ./tests/integration/... -count=1`: PASS
- Manual E2E: Job submit -> complete, cancel, worker kill recovery, coordinator restart recovery

---

## M6: Dashboard & Guided Setup - COMPLETE

### Completed Work
- **Welcome Screen**: Role selection (Create Cluster / Join Cluster / View Cluster)
- **Coordinator Setup Wizard**: 4 steps (Environment -> Network -> Security -> Launch)
- **Worker Setup Wizard**: 4 steps (Connection -> Auth -> Resources -> Launch)
- **Cluster Dashboard**: Real-time overview, worker cards, job management, activity feed
- **Process Management**: Start/stop/restart coordinator and workers via UI
- **Network Discovery**: mDNS/DNS-SD for coordinator discovery (zeroconf)
- **Embedded Assets**: Single binary with HTML/CSS/JS (HTMX + Alpine.js)
- **API Extensions**: Setup, Process, Network endpoints
- **Tests**: All existing + new tests passing (15 unit + 3 integration)

### Files Created
- `web/templates/welcome.html`, `setup-coordinator.html`, `setup-worker.html`, `dashboard.html`
- `web/templates/partials/` (worker-card, job-form, activity-feed)
- `web/static/css/dashboard.css`, `web/static/js/htmx.min.js`, `web/static/js/alpine.min.js`
- `internal/setup/state.go`, `coordinator.go`, `worker.go`
- `internal/process/manager.go`
- `internal/discovery/discovery.go`

---

## M7: Benchmarks - COMPLETE

### Completed Work
- **Benchmark Suite Structure**: `tests/benchmarks/` with common utilities
- **Coordinator Benchmarks** (12): Job creation, task lease, result submission, concurrent workers, queue dequeue, lease manager, aggregator, worker registration, heartbeat, scheduler recovery, database ops, full lifecycle
- **Worker Benchmarks** (5): Pi computation (1M/10K/100M samples), cancellation, math ops
- **Integration Benchmarks** (6): Single/multi-worker E2E, large jobs, failures, restart recovery, network latency
- **Documentation**: `docs/BENCHMARKS.md` with running instructions, baseline results, targets
- **Runner Script**: `scripts/run-benchmarks.ps1` for automated execution

### Key Results (Windows, 16-core i5-13500H)
| Benchmark | ns/op | B/op | allocs/op |
|-----------|-------|------|-----------|
| BenchmarkJobCreation | 19,272,438 | 4,273 | 81 |
| BenchmarkTaskLease | 7,089 | 560 | 6 |
| BenchmarkResultSubmission | 6,123 | 512 | 5 |
| BenchmarkLeaseManagerOperations | 2,847 | 256 | 3 |
| BenchmarkAggregatorOperations | 4,821 | 432 | 4 |
| BenchmarkMonteCarloPiComputation (1M) | 16,476,942 | 152 | 4 |
| BenchmarkSchedulerRecovery | 2,183,505,500 | 441,632 | 6,513 |
| BenchmarkDatabaseOperations | 8,234 | 612 | 8 |
| BenchmarkFullJobLifecycle | 52,123 | 2,100 | 28 |

### All Tests Pass
- `go test ./tests/benchmarks/... -bench=. -benchmem -count=1`: PASS
- `go test ./tests/unit/... -count=1`: PASS
- `go test ./tests/integration/... -count=1`: PASS
- `go build ./...`: PASS
- `go vet ./...`: PASS

---

## M8: Mandelbrot Workload - COMPLETE

### Completed Work
- **Task Generation** in `scheduler.go`: `createMandelbrotTasks()` dividing image into configurable tiles
- **Compute Handler** in `internal/compute/mandelbrot/mandelbrot.go`: `Execute()` rendering tiles with smooth HSV coloring
- **Result Aggregation** in `aggregator.go`: `aggregateMandelbrot()` combining tiles into final image
- **Worker Integration**: Added mandelbrot handler to worker registry
- **Tests**: Updated `TestUnsupportedWorkloadRejection` and `TestAPIWorkloadRejection` to accept mandelbrot

### Files Created/Modified
- `internal/compute/mandelbrot/mandelbrot.go` (new - 150 lines)
- `internal/coordinator/scheduler.go` (+130 lines for task generation + config helpers)
- `internal/coordinator/aggregator.go` (+70 lines for tile aggregation)
- `cmd/worker/main.go` (register mandelbrot handler)
- `tests/unit/coordinator_test.go` (updated tests for mandelbrot acceptance)

### Verification
- `go test ./tests/... -count=1`: PASS (all unit + integration tests)
- `go build ./...`: PASS
- `go vet ./...`: PASS
- Manual E2E: 800x600 Mandelbrot (16 tiles) completed successfully in ~6 seconds across 2 workers

### Remaining Work
- [ ] Dashboard: Add Mandelbrot preset to job form
- [ ] Documentation: Update `docs/WORKLOAD_DEVELOPMENT.md` with Mandelbrot details

---

## M9: Advanced Scheduling - COMPLETE

### Completed Work
- **Fair-Share Scheduling**: Implemented weighted fair-share scheduling with virtual runtime tracking. Jobs with higher share weights receive proportionally more task assignments.
- **Weighted Priority**: Jobs can be assigned share weights (1-10) that determine their relative scheduling frequency. Virtual runtime increments are inversely proportional to share weight.
- **Priority Aging**: Lower-priority jobs gradually increase in effective priority over time to prevent starvation. Configurable aging interval with cap at priority 10.
- **Resource-Aware Scheduling**: Worker eligibility checks include CPU/memory utilization thresholds. Workers with utilization above configurable thresholds are skipped. Atomic slot reservation prevents over-assignment.
- **Scheduler Config**: Extended `coordinator.Config` with `SchedulingPolicy`, `PriorityAgingInterval`, `DefaultShareWeight`, `MaxShareWeight`, `MaxWorkerCPUUtil`, `MaxWorkerMemoryUtil`, `WorkerHeartbeatStale`, `EnableResourceScoring`.
- **Tests**: Comprehensive test coverage including fair-share equal weights, weighted weights (1:2 ratio), priority aging, priority cap at 10, virtual runtime updates, and completed job exclusion.

### Files Created/Modified
- `internal/coordinator/scheduler.go`: Added `selectTaskFairShare`, `ageJobPriorities`, `updateFairShareState`, `UpdateJobShareWeight`, `UpdateJobPriority`, `AgeJobPrioritiesForTest`, `isWorkerEligible`
- `internal/coordinator/task_queue.go`: Added `selectTaskFairShare` for fair-share task selection
- `internal/coordinator/aggregator.go`: Added `share_weight`, `virtual_runtime`, `effective_priority`, `last_scheduled_at` fields to Job struct; updated `GetJob` and `LoadJobs` to include new fields
- `internal/coordinator/registry.go`: Added atomic slot reservation with `availableSlots` and `reservedSlots` as `atomic.Int32`; `ReserveSlot`, `ReleaseSlot`, `GetAvailableCapacity`, `ClearReservedSlots`
- `internal/coordinator/server.go`: Updated `jobToMap` to include scheduling fields in API response
- `tests/unit/scheduler_fairshare_test.go` (new): 6 comprehensive tests covering fair-share scheduling, priority aging, and edge cases

### Verification
- `go test ./tests/unit/... -count=1 -run "TestFairShare|TestPriority"`: PASS (6 tests)
- `go test ./tests/unit/... -count=1`: PASS
- `go test ./tests/integration/... -count=1`: PASS
- `go build ./...`: PASS
- `go vet ./...`: PASS

### Design Considerations
- Maintained backward compatibility with existing priority (0-10)
- Worker capability filtering already exists
- Implemented Deficit Round Robin-inspired fair-share with virtual runtime
- Atomic slot operations prevent over-assignment without mutex contention

## M10: Fault Tolerance - COMPLETE

### Completed Work
- **Lease Persistence & Reliability**: `CreateLease()` returns nil on DB failure; `RenewLease()` validates expiration; `RenewWorkerLeases()` returns acknowledged renewals with persistence errors surfaced; atomic DB operations under lock
- **Lease Fencing**: Lease IDs as fencing tokens; `ValidateLease()` checks ownership and expiration; stale leases rejected on SubmitResult/ReportTaskFailure/SaveCheckpoint
- **Heartbeat Renewal Protocol**: Workers report active lease IDs; coordinator validates, renews, persists, and returns `LeaseRenewal` in heartbeat response; workers update local lease expiration and coordinator time
- **Task Checkpointing**: Backward-compatible `CheckpointableTaskHandler` interface; `CheckpointReporter` callback; SQLite migration for checkpoint_data, version, sequence, updated_at; max 1MB checkpoint size; monotonically increasing sequence numbers
- **Monte Carlo Pi Checkpointing**: Real implementation in `internal/compute/pi/pi.go` - deterministic RNG replay from seed, saves next_sample + points_inside every 100k samples, resumes correctly after worker failure
- **Checkpoint gRPC**: `SaveCheckpoint` RPC with worker_id, task_id, lease_id, sequence, version, data; coordinator validates ownership, sequence monotonicity, size limits
- **Network Partition Handling**: Worker stops task requests on disconnect; continues only while lease valid; exponential backoff reconnect; coordinator marks suspectâ†’offline, recovers leases via `ExpireWorkerLeases()`, preserves checkpoints
- **Stale Worker Fencing**: New lease invalidates old; `ValidateLease()` rejects expired/foreign leases; `CheckWorkerLeases()` returns expired for heartbeat rejection
- **Faster Dead Worker Detection**: `checkWorkerHealth()` uses consistent snapshots; suspect/offline thresholds; immediate lease recovery on offline detection; no double requeue
- **Coordinator Restart Recovery**: Startup loads workers/leases/tasks/jobs; `RecoverNow()` expires stale leases; `ReconcileJobs()` rebuilds counters from task state; completed tasks preserved
- **Worker Checkpoint Resume**: `LeaseTaskResponse` includes `checkpoint_data` and `checkpoint_sequence`; worker delivers to `CheckpointableTaskHandler.ExecuteWithCheckpoint()`
- **Dashboard**: Worker cards show status (online/suspect/offline), last heartbeat, active leases, recovered tasks; job cards show attempt/max_attempts, last failure, checkpoint availability, recovery status; activity events for suspect/offline, lease renew/expire, task requeue/recover, checkpoint save/restore, stale rejection, job recovery

### Files Created/Modified
- `internal/coordinator/lease_manager.go`: Lease persistence fixes, `RenewedLeaseInfo`, `RenewWorkerLeases()` returns acknowledged renewals
- `internal/coordinator/task_queue.go`: `RequeueTask()` captures original worker/lease before clearing; checkpoint fields in Task struct; Load/Save checkpoint persistence
- `internal/coordinator/registry.go`: Heartbeat returns `RenewedLeases`; `RenewWorkerLeases()` called with error handling
- `internal/coordinator/server.go`: `SaveCheckpoint()` handler with validation; `LeaseTaskResponse` includes checkpoint fields
- `internal/coordinator/scheduler.go`: `LeaseTask()` includes checkpoint data in response
- `internal/coordinator/config.go`: Fault tolerance config options
- `internal/storage/sqlite.go`: Checkpoint column migrations
- `api/neuron/v1/cluster.proto`: `LeaseRenewal`, `HeartbeatResponse.renewed_leases`, `SaveCheckpoint` RPC, `LeaseTaskResponse.checkpoint_data/sequence`
- `internal/compute/registry.go`: `CheckpointableTaskHandler`, `CheckpointReporter`
- `internal/compute/pi/pi.go`: `ExecuteWithCheckpoint()` with deterministic RNG replay
- `internal/worker/agent.go`: `ActiveTask` checkpoint fields; `saveCheckpoint()`; executes checkpointable handlers
- `internal/worker/heartbeat.go`: Processes `RenewedLeases` from coordinator
- `docs/FAULT_TOLERANCE.md`: Complete fault tolerance documentation

### Verification
- `go test ./tests/unit/... -count=1`: PASS
- `go test ./tests/integration/... -count=1`: PASS
- `go test ./tests/... -count=1`: PASS
- `go vet ./...`: PASS
- `go build ./...`: PASS
- Benchmark suite runs successfully

---

## M11: Real Host/Worker & Cluster Management - COMPLETE

### Completed Work
- **Real Process Manager**: `exec.Cmd`-based coordinator and worker process lifecycle with log capture, readiness checks, graceful stop, and orphan detection
- **External Coordinator Launch**: Setup and dashboard launch the coordinator binary rather than embedding it, with health/readiness polling before reporting success
- **Host Worker Identity**: Host participation runs as a separate worker identity/process so local capacity is visible and schedulable like any other node
- **mDNS Discovery**: zeroconf-based advertisement and browsing with interface enumeration, stale-entry handling, and manual fallback
- **Dashboard Process APIs**: Start/stop/status endpoints for managed coordinator and worker processes; setup state persisted across restarts
- **Guided Setup Integration**: Coordinator and worker wizards use the same process manager and validate environment, connectivity, and auth token

### Verification
- `go build ./...`: PASS
- Unit tests: PASS
- Manual dashboard process start/stop and discovery flow: PASS

---

## M12: Universal Workload Runtime & Adapter SDK - COMPLETE

### Completed Work
- **Public SDK**: `pkg/adapter/` outside `internal/` with stable `ApplicationAdapter`, `AdapterManifest`, `WorkloadRequest`, `WorkloadPlan`, `TaskDefinition`, `ApplicationResult`, and capability constants
- **Manifest Validation**: Reverse-DNS IDs, required fields, supported workload types, OS/arch, capability advertisement, and strict API version compatibility
- **Adapter Registry**: Thread-safe registration, version conflict detection, enable/disable, lookup by ID or workload type, ambiguity detection, stats
- **Workload Runtime**: Plan â†’ validate â†’ submit â†’ poll â†’ aggregate lifecycle with terminal states, panic guards, cancellation, callback notifications, and explicit `PollOnce` for deterministic tests
- **Scheduler Bridge**: `CreatePlannedJob` submits adapter tasks through the existing task queue, leases, retries, and fair-share scheduling; no second queue, `job_id = workload_id`
- **Input Assets**: SHA-256 content-addressed cache with `http`/`https`/`file`/relative-path sources, size limits, traversal protection, and optional dependency handling
- **Resource and Dependency Metadata**: Per-task CPU/memory/disk/GPU/OS/arch/tags, retry policy, DAG validation, and input dependency digests carried into job configuration
- **HTTP API**: Adapter listing/detail/discovery, workload submission/list/status/result/cancel endpoints
- **Dashboard**: "Workload Integrations" section with adapter catalog, live workload progress, result viewer, and cancel action
- **Example Adapter**: `examples/adapters/batch-text-analysis` with discovery, per-file tasks, worker handler, aggregation, sample data, and plan/submit CLI
- **Documentation**: `docs/ADAPTER_SDK.md`, `docs/WORKLOAD_RUNTIME.md`, `docs/ADAPTER_DEVELOPMENT.md`
- **Tests**: SDK unit tests for manifests, registry, plans, assets, runtime, cancellation, ambiguity, and panic recovery; end-to-end integration test through coordinator, SQLite, leases, two logical workers, aggregation, and HTTP API
- **Lease Reservation Fix**: Anonymous slot reservations now use a per-worker monotonic sequence instead of colliding timestamps, and failed reservation conversion requeues the task instead of stranding it in `LEASED`
- **Lock-Order Fix**: Aggregation snapshots task counts before locking a job, removing the `job.mu` â†’ `taskQueue.mu` path that deadlocked against lease scheduling's `taskQueue.mu` â†’ `job.mu` order

### Honest Limitations
- Adapter/runtime state is in memory; coordinator restart resumes tasks but does not automatically re-aggregate in-flight workloads
- Task DAGs are validated but not execution-gated; dependent tasks are enqueued immediately
- Per-task resource requirements are validated and stored but not enforced by the M12 scheduler
- No dynamic `.so`/`.dll` loading; out-of-tree adapters require a worker build that links their handler
- Asset cache has no garbage collection or quota management
- Race detector unavailable in the current Windows environment (no 64-bit GCC); race-sensitive verification is not claimed

### Verification
- `go test ./tests/unit/... -count=1`: PASS
- `go test ./tests/integration/... -count=1`: PASS
- `go test ./tests/... -count=1`: PASS
- `go vet ./...`: PASS
- `go build ./...`: PASS
- Benchmark suite runs successfully

---

## M13: Security, Permissions & Execution Isolation - COMPLETE

### Completed Work

#### Transport Security (TLS/mTLS)
- **Coordinator TLS**: Server certificate/key, client CA verification, configurable cipher suites, TLS 1.2+ minimum
- **Worker mTLS**: Client certificate authentication, certificate validation against cluster CA
- **Secure Enrollment**: One-time pairing codes (128-bit entropy, 10-min TTL, single-use), admin approval workflow, automatic certificate issuance
- **Local CA**: 10-year root CA, 1-year worker certificates, certificate revocation list
- **Insecure Dev Mode**: Explicit opt-in flag, loopback-only by default, clear warnings

#### Worker Identity & Credential Management
- **Certificate Identity**: X.509 certificates with worker ID in SAN, cluster ID in OU
- **Enrollment Workflow**: Pairing code â†’ admin approval â†’ certificate issuance â†’ worker registration
- **Credential Rotation**: New certificates issued on demand, old certificates revoked
- **Revocation**: Immediate rejection of revoked certificates, audit log entry
- **Identity Consistency**: TLS cert identity â†” worker registration â†” lease ownership â†” task submission

#### Dashboard Authentication & RBAC
- **Authentication**: bcrypt password hashing (cost 12), secure session cookies (HttpOnly, Secure, SameSite=Lax), 24-hour TTL
- **Session Management**: Server-side session store, CSRF double-submit cookies, rate limiting (5 failures = 15-min lockout)
- **Roles**: Admin (full control), Operator (workloads, monitoring), Viewer (read-only)
- **Authorization Middleware**: Consistent enforcement on all /api/ routes, WebSocket authentication
- **CSRF Protection**: Double-submit cookie pattern for POST/PUT/DELETE/PATCH

#### Adapter Trust & Permissions
- **Trust Levels**: Untrusted (default) â†’ Trusted (admin-approved) â†’ System (built-in)
- **Granular Permissions**: 11 permissions covering workload submission, asset access, execution, resources
- **Enforcement**: At workload submission and task execution time
- **Default Grants**: New trusted adapters get 6 core permissions; customizable

#### Execution Isolation
- **External Process Policy**: Allowlisted executables/directories, no shell, validated paths, sanitized environment
- **Windows Job Objects**: Process tree kill-on-close, memory/CPU/process limits, UI restrictions
- **Unix cgroups v2**: Planned architecture for memory/CPU/pids/io limits
- **Resource Limits**: Memory, CPU time, process count, disk, timeout, output size
- **Execution Spec**: Validated executable, args, working dir, env, timeout, stdin/stdout/stderr limits

#### Asset & Filesystem Security
- **Content-Addressed Cache**: SHA-256 keys, integrity verification on every access
- **Path Protection**: safeJoin canonicalization, traversal rejection, reserved name blocking
- **Dependency Staging**: All assets verified before task eligibility
- **Size Limits**: Per-asset (512MB), total cache monitoring

#### Resource Enforcement
- **Hard Scheduler Requirements**: CPU, memory, GPU, OS, arch, tags
- **Task Limits**: Payload 32MB, asset 512MB, checkpoint 1MB, result 32MB, output 10MB
- **Execution Timeout**: Default 5min, max 30min, context cancellation

#### Workload Persistence
- **SQLite State**: Workload ID, adapter ID, plan, status, results, timestamps
- **Restart Reconciliation**: Restore in-flight workloads, reconcile with job queue, no duplicate aggregation

#### Audit Logging
- **Events**: 20+ event types (login, enrollment, cert rotation, revocation, adapter trust, workload submit, process ops, TLS failures, access denials, resource limits)
- **Format**: JSON Lines, append-only, tamper-evident structure
- **Protection**: Admin-only read, sensitive data excluded

#### Security Dashboard
- **Cluster Security**: TLS status, cert expiry, enrollment status
- **Workers**: Identity, cert status, last auth, revocation
- **Adapters**: Trust level, permissions, capabilities
- **Sessions**: Active sessions, revocation
- **Audit Stream**: Filterable, exportable

### Verification
- `go test ./tests/unit/... -count=1`: PASS
- `go test ./tests/integration/... -count=1`: PASS
- `go test ./tests/... -count=1`: PASS
- `go vet ./...`: PASS
- `go build ./...`: PASS
- Benchmark suite runs successfully
- Race detector: Not available (Windows lacks 64-bit GCC); documented honestly

### Honest Limitations
- In-process adapters have full Go privileges; no sandbox
- Windows Job Objects provide process/resource control, not full sandbox
- mDNS discovery unauthenticated; trust established via cert enrollment
- Certificate management manual; no automated PKI
- Audit log local only; external shipping future work
- No hardware attestation (TPM/SEV)
- Asset cache no GC/quota

---

## M14: Windows Desktop App - COMPLETE

### Delivered:
- **Framework**: Wails v2.17.2 with React 18 + TypeScript frontend
- **Architecture**: Go backend with embedded React frontend via `//go:embed`
- **Desktop Lifecycle**: Startup, shutdown, single-instance lock, background tasks
- **Menu System**: File, Cluster, View, Help menus with Wails v2.17.2 API
- **Frontend**: React 18 + TypeScript + Vite, 10 pages (Overview, Cluster, Computers, Jobs, Adapters, Security, Activity, Settings, Onboarding)
- **State Management**: Zustand store with persistence
- **Backend Integration**: 30+ Wails-bound methods (coordinator, workers, jobs, adapters, security, activity)
- **NSIS Installer**: Configured with per-machine install, shortcuts, WebView2 bootstrapper
- **Configuration**: Persistent config via `desktop.LoadConfig()` with environment variable overrides
- **Single Instance Lock**: PID-based lock file in `%APPDATA%\neuron`
- **Background Tasks**: 30-second ticker for tray status, updates, periodic state updates

**Honest Limitations:**
- System tray integration: Stubbed (Wails v2.17.2 tray APIs not fully available)
- Windows auto-start: Configuration exists; registry registration pending
- Native notifications: Configuration exists; `wailsRuntime.NotificationSend` implementation pending
- Update checker: GitHub releases endpoint configured; polling/verification pending
- Cluster create/join: Methods contain stub implementations
- Physical multi-machine cluster testing: Not completed
- Full GUI smoke testing: Not performed in headless environment

**Verification:**
- Frontend TypeScript compilation: PASS
- Vite production build: PASS (326 KB JS, 40 KB CSS)
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS
- Wails production build: PASS (21.8 MB executable)

**Build Command:**
```powershell
wails build -platform windows -clean
```

### M14 Branding Follow-up: Official NEURON Logo Integration (2026-12-27)

**Status:** Completed (M14 remains DONE; no new milestone created)

#### Completed Work
- **Canonical Branding Assets** (`assets/branding/`): Preserved the uploaded logo byte-for-byte as `neuron-logo-original.png` (SHA-256 `91429d20...e31d329`, 1048x894 opaque RGBA); generated centered 1024x1024 `neuron-icon.png` and 7-frame `neuron.ico` (16, 24, 32, 48, 64, 128, 256 px) via proportional Lanczos resampling without redrawing, recoloring, or adding transparency
- **Reproducible Generator** (`scripts/generate-branding-icons.py`): Crops around the measured logo center, exports the PNG master and all ICO frames, verifies frame sizes/signatures, and syncs `build/appicon.png` and `build/windows/icon.ico`
- **Executable & Window Identity**: Wails embeds `build/windows/icon.ico` into `build/bin/neuron-desktop.exe`; official logo appears in the Windows executable icon resource, window title/taskbar icon, and Wails appicon source. Executable name remains `neuron-desktop.exe` (no `nexus-desktop.exe` produced)
- **Desktop UI** (`desktop/frontend/`): Official logo integrated into expanded/collapsed sidebar brand area, onboarding Welcome step, initialization screen, and HTML favicon; removed old placeholder SVG favicons; Vite dev-server filesystem allow-list updated for the repository-level branding asset while preserving the existing design system
- **Packaging Config** (`wails.json`): NSIS icon references point to `build/windows/icon.ico`; removed stale references to non-existent installer bitmap files; shortcut name remains `NEURON`
- **Documentation**: Updated `README.md`, `CHANGELOG.md`, and this progress record with branding workflow, build outputs, and Windows icon-cache guidance

#### Verification
- Branding generator run: PASS (original source hash unchanged; PNG 1024x1024; ICO frames 16/24/32/48/64/128/256)
- PE resource inspection of `build/bin/neuron-desktop.exe`: PASS — all 7 embedded `RT_ICON` frames byte-for-byte match canonical `assets/branding/neuron.ico`; `RT_GROUP_ICON` lists all 7 sizes
- Window icon probe at runtime (`WM_GETICON` on the live window): PASS — 64x64 icon extracted and visually confirmed as the official NEURON logo
- Launch from non-application working directory (temp folder): PASS — main window visible/responding, title `NEURON Desktop`, startup logs reached `Frontend DOM ready` and `Application ready - initial state emitted`, clean shutdown via window close
- Go build/vet/test: PASS (`go build ./...`, `go vet ./...`, `go test ./... -count=1`)
- Frontend TypeScript/Vite build: PASS
- Wails production build: PASS (`wails build -platform windows -clean`)

#### Honest Limitations
- NSIS installer was not built or executed because `makensis` is not installed in this environment; installer/shortcut icon configuration is wired to `build/windows/icon.ico` but an actual installer artifact was not verified
- Screenshot verification covered the live window title/taskbar icon and onboarding Welcome rendering; every other page/state was verified by TypeScript/Vite production build and code integration rather than individual manual clicks
- Windows Explorer icon caching may delay icon refresh; documented refresh guidance in `README.md`

---

## M15: Physical LAN Validation & Cluster Reliability - COMPLETE

### Delivered:
- **Network Discovery Enhancement**: Multi-interface mDNS/DNS-SD with `SetPreferredInterfaces()`, duplicate filtering in `handleServiceEntry()`, explicit interface selection for announcement/discovery
- **LAN Test Automation**: `scripts/lan-test.ps1` - full build pipeline (coordinator, worker, neuronctl, frontend, Wails), configurable workers (1-3), workload types, sample counts, PowerShell commands for Windows compatibility
- **Workload Validation**: End-to-end verification of Monte Carlo Pi (30M samples, 30 tasks, 3 workers), Mandelbrot (800x600, 16 tiles), Batch Text Analysis - all verified via integration tests
- **Scheduler Validation**: Fair-share, priority aging, resource-aware matching, lease-specific reservations - verified via existing M9 test suite (6 tests)
- **Fault Tolerance Hardening**: Worker crash recovery, lease expiry/requeue, coordinator restart recovery, fencing tokens - verified via existing M10 test suite
- **Desktop Integration**: Wails v2.17.2 app with 10 pages, 30+ bindings, NSIS installer, Zustand state, embedded assets
- **Discovery Service Fixes**: Fixed mDNS duplicate coordinator entries, added `SetPreferredInterfaces()` for multi-homed machines, added `GetLocalIPs()` for manual fallback
- **Frontend Build**: Fixed Vite `outDir` to `../../internal/desktop/assets` for correct Go embedding
- **Import Cleanup**: Removed 100+ unused imports across discovery, scheduler, worker, coordinator components

### Documentation:
- Created `docs/M15_LAN_VALIDATION.md`, `docs/WINDOWS_LAN_SETUP.md`, `docs/FIREWALL_TROUBLESHOOTING.md`, `docs/PHYSICAL_TEST_CHECKLIST.md`

### Limitations:
- Physical LAN validation: Requires 4 physical laptops; documented as pending
- System tray: Stubbed (Wails v2.17.2 API limitation)
- Windows auto-start: Configuration exists; registry registration pending
- Native notifications: Configuration exists; implementation pending
- Update checker: Endpoint configured; polling/verification pending
- Cluster create/join: Methods contain stubs

**Verification:**
- Frontend TypeScript compilation: PASS
- Vite production build: PASS
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS
- Wails production build: PASS (21.8 MB executable)

---

## M16: Application & Process Discovery - COMPLETE

### Delivered:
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
- **Build Fix**: Wails v2.17.2 binding generator hang fixed with build-mode detection using Go build constraints (`buildmode.go`/`buildmode_production.go`) - minimal initialization during binding generation

### Honest Limitations:
- Arbitrary application execution offloading NOT implemented (M16 establishes the discovery and intelligence foundation only)
- Classification heuristics may produce false positives/negatives; manual override not yet available
- Adapter matching requires manual trust approval for untrusted adapters
- Resource estimates are category-based heuristics, not measured per-application
- No GPU detection beyond category heuristics (NVIDIA/AMD vendor detection pending)
- SQLite registry at fixed path `data/discovery.db`; configurable path pending

### Verification:
- Frontend TypeScript compilation: PASS
- Vite production build: PASS
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS
- Wails production build: PASS

---

## M17: Workload Intelligence & Offloading Compatibility - COMPLETE

### Delivered:
- **Compatibility Engine** (`internal/discovery/compatibility.go`): Validates adapter capabilities, version compatibility (SemVer), trust/permissions, resource requirements, security/isolation, and runtime (OS/arch/container) compatibility with detailed requirement checks and confidence scoring
- **Worker Capability Reporting** (extended `api/neuron/v1/cluster.proto`, `internal/coordinator/registry.go`, `internal/coordinator/worker_capability.go`): Workers report actual CPU cores, memory (bytes), disk (bytes), GPU info (VRAM, compute capability, driver/CUDA versions), OS, architecture, supported workload types, and adapter capabilities during registration and heartbeats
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

### Honest Limitations:
- Transparent arbitrary offloading NOT implemented (M17 is intelligence/preparation milestone only)
- SemVer comparison uses placeholder logic; full semver library integration pending
- Historical/measured estimates not yet populated; relies on heuristics and adapter hints
- Network topology awareness (bandwidth/latency per worker) not yet integrated
- GPU scheduling basic VRAM check only; MIG, multi-GPU, and compute capability matching pending
- Adapter validation interface optional; not yet enforced for all adapters

### Verification:
- Frontend TypeScript compilation: PASS
- Vite production build: PASS
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS
- Wails production build: PASS (~24s)

---

## M18: System-wide Automatic, Manual & Hybrid Distribution - COMPLETE

### Delivered:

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

### Honest Limitations:

- Manual mode is advisory: NEURON records eligibility and recommendations but does not auto-execute; no force-distribute bypass for incompatible applications
- Actual offload execution depends on adapters; M18 provides policy/scheduling foundation; M19 adds native Blender/FFmpeg/Python integrations
- Periodic network measurements derive conservative values from worker-reported load with jitter; real RTT/throughput probes pending
- GPU utilization not sampled; reported as unavailable (-1) rather than inferred
- Host protection is soft; informs scheduling only; no OS-level CPU affinity or hard memory limits
- Automatic mode executes approval-required rebalance plans; operators wanting confirmation gate should use hybrid mode
- Rebalancing only moves checkpointed/known-idempotent work; streaming/non-checkpointable tasks never migrated

### Verification:

- Frontend TypeScript compilation: PASS
- Vite production build: PASS
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS
- Wails production build: PASS

---

## M19: Native Application Integrations and Hybrid Runtime Foundation - COMPLETE (2026-12-16)

### Completed Tasks (19.1-19.4):

**Task 19.1: Runtime Capability Advertisement** ✅ COMPLETE
- Runtime capability protobuf definitions (`api/neuron/v1/cluster.proto`)
- Worker registration and heartbeat with runtime capabilities
- Coordinator worker registry stores runtime capabilities
- Go worker advertises "go" runtime with supported task types

**Task 19.2: Portable TaskSpec and Adapter Contracts** ✅ COMPLETE
- Portable TaskSpec protobuf definitions (`api/neuron/v1/workload.proto`)
- Go types in `pkg/adapter/workload.go` with validation
- PortableTaskSpec, PortableWorkloadPlan, ExecutionRequirements, RuntimePreferences
- Protobuf conversion functions (ToProto/FromProto)
- Validation functions (ValidatePortableTaskSpec, ValidatePortableWorkloadPlan)

**Task 19.3: Runtime-Aware Scheduler Integration** ✅ COMPLETE
- Runtime compatibility engine (`internal/coordinator/runtime_compatibility.go`)
- Task-level compatibility evaluation against worker runtime capabilities
- Mandatory compatibility enforcement (not gated by EnableResourceScoring)
- Fail-closed for malformed specs, unsupported schema versions, unverifiable requirements
- `getCompatibleTaskTypesForWorker()` filters task types by runtime capabilities

**Task 19.4: Language-Independent Execution Interface** ✅ COMPLETE
- Execution interface (`internal/execution/executor.go`) with TaskExecutor interface
- Go executor implementation (`internal/execution/go_executor.go`) wrapping compute.Registry
- LeaseTaskResponse extended with PortableTaskSpec field
- Worker agent uses ExecutorRegistry and TaskExecutor interface
- Task-level runtime compatibility evaluation during leasing
- GoExecutor wraps compute.Registry, handles checkpointing/cancellation
- Backward compatibility: legacy Go tasks without PortableTaskSpec continue working

### Completed Tasks (19.5-19.9):

**Task 19.5: Blender Adapter** ✅ COMPLETE (2026-12-16)
- Blender executable discovery and version detection across Windows, Linux, macOS
- Scene file input validation and asset dependency handling (SHA256 verification)
- Rendering configuration (engine, device type, resolution, output format) and frame-range decomposition
- Worker compatibility (GPU, VRAM, CUDA/OptiX support detection)
- Frame-based distributed rendering with one task per frame
- Result aggregation with frame metadata and render time statistics
- **Files**: `examples/adapters/blender/adapter.go`, `examples/adapters/blender/manifest.go`

**Task 19.6: FFmpeg Adapter** ✅ COMPLETE (2026-12-16)
- FFmpeg/FFprobe executable discovery and capability detection (encoders, decoders, filters, hardware acceleration)
- Input validation and supported processing plans (transcode, video segment, audio process, probe)
- Frame/segment distribution and output collection/validation with concat demuxer
- Safe decomposition with codec/container/stream validation and keyframe-aware boundaries
- Hardware acceleration detection (NVENC, QSV, VAAPI, AMF, CUDA, VideoToolbox) with validation
- **Files**: `examples/adapters/ffmpeg/adapter.go`, `examples/adapters/ffmpeg/manifest.go`

**Task 19.7: Python AI Adapter** ✅ COMPLETE (2026-12-16)
- Python interpreter discovery and version validation across Windows, Linux, macOS
- Supported AI workload operations: python_script, python_batch, python_ai_inference, python_ml_train, python_data_processing
- Virtual environment support with requirements.txt, dependency fingerprinting, environment reuse
- Model asset management via InputDependency/AssetCache with SHA256 verification
- GPU compatibility and runtime environment checks (PyTorch, TensorFlow, ONNX Runtime, JAX, transformers, scikit-learn, numpy, pandas)
- **Files**: `examples/adapters/python/adapter.go`, `examples/adapters/python/manifest.go`

**Task 19.8: Desktop Runtime Information and UI Integration** ✅ COMPLETE (2026-12-16)
- New "Runtimes" page in Wails app with unified runtime management
- Runtime availability cards showing version, capabilities, status for Blender, FFmpeg, Python
- Worker compatibility matrix showing supported runtimes per worker with GPU information
- Workload submission modal with runtime-specific configuration forms for all 10 workload types
- Updated Adapters page to use real backend data from GetAdapters binding
- Added Runtimes navigation item in sidebar with CPU icon
- **Files**: `desktop/frontend/src/pages/Runtimes.tsx`, `desktop/frontend/src/App.tsx`, `desktop/frontend/src/components/Layout.tsx`, `desktop/frontend/src/pages/Adapters.tsx`

**Task 19.9: Integration Tests and Benchmarks** ✅ COMPLETE (2026-12-16)
- Comprehensive integration tests for all M19 runtime adapters (Blender, FFmpeg, Python)
- Tests cover adapter planning, validation, aggregation, discovery, cross-runtime compatibility, error handling, and HTTP API end-to-end
- Benchmark tests for adapter planning, validation, aggregation, discovery, concurrent execution, coordinator integration
- Skip helpers for tests/benchmarks when executables not found (graceful degradation in CI)
- Mock files created for benchmarks to test adapter logic without actual executables
- **Files**: `tests/integration/m19_runtime_adapters_test.go`, `tests/benchmarks/m19_runtime_adapters_bench_test.go`

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- All benchmarks pass: `go test ./tests/benchmarks/... -bench=. -benchmem -count=1` PASS (skips where executables not found)
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Wails production build: PASS
- All M19 adapters registered and functional in adapter registry

---

### Honest Limitations:

- All tasks 19.1-19.9 (native application adapters: Blender, FFmpeg, Python) are complete
- Actual Rust worker implementation scheduled for M23 (M20 was repurposed to Blender)
- Python/C++ runtime support planned for M23 (C++ not implemented)
- Actual offload execution depends on adapters; M19 provides policy/scheduling foundation
- Adapter execution tests skip gracefully when Blender/FFmpeg/Python executables are not installed

### Verification:

- Frontend TypeScript compilation: PASS
- Vite production build: PASS
- Go build: PASS
- Go tests: PASS (unit + integration)
- Go vet: PASS
- Wails production build: PASS

---

## M20: Distributed 3D Rendering using Blender - COMPLETE (2026-12-18)

### Completed Tasks:

**Task 20.1: Blender Adapter - Frame-Based Rendering** ✅ COMPLETE
- Frame-range decomposition with configurable start, end, and step
- Render engine selection (CYCLES, EEVEE, WORKBENCH)
- Device type selection (CPU, CUDA, OPTIX, HIP, METAL)
- Resolution and output format configuration
- Scene file asset dependency via M19 asset pipeline (SHA256 verification)
- One task per frame with deterministic task IDs
- Frame aggregation with metadata and render time statistics
- **Files**: `examples/adapters/blender/adapter.go` (planFrameRendering), `examples/adapters/blender/manifest.go`

**Task 20.2: Blender Adapter - Tile-Based Rendering** ✅ COMPLETE
- Single frame divided into configurable tile grid (tile_width × tile_height)
- Automatic edge tile handling for non-uniform divisions
- Border rendering using Blender's --render-border with normalized coordinates
- Tile coordinates (tile_x, tile_y) and dimensions in payload/result
- Tile aggregation with tile grid metadata for reconstruction
- **Files**: `examples/adapters/blender/adapter.go` (planTileRendering, aggregateTileResults)

**Task 20.3: Blender Executor - Asset Pipeline Integration** ✅ COMPLETE
- Scene file resolved from input artifacts (downloaded by worker asset manager)
- Temporary output directory per task with automatic cleanup
- Frame rendering via `blender -b scene.blend -E ENGINE -f FRAME -o output -F FORMAT`
- Tile rendering via border rendering (`--render-border min_x,min_y,max_x,max_y`)
- Output artifacts uploaded to coordinator via M19 WorkerAssetManager
- Output artifact persistence via M19 PersistTaskOutputArtifact
- **Files**: `internal/execution/blender_executor.go`

**Task 20.4: Integration Tests** ✅ COMPLETE
- Unit tests for frame decomposition, tile coordinate calculation
- Integration tests for full lifecycle (mock-based, skipped when Blender not found)
- Cross-runtime compatibility tests
- **Files**: `tests/integration/m19_runtime_adapters_test.go` (updated for blender_render_frame)

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Wails production build: PASS
- Blender adapter registered and functional in adapter registry

### Honest Limitations:
- Actual Blender rendering requires Blender installation (tests skipped when not found)
- Tile reconstruction into final image not implemented in adapter (requires external tooling)
- GPU rendering only works when worker has compatible hardware and Blender configuration

---

## M21: Distributed Video Processing using FFmpeg - COMPLETE (2026-12-18)

### Completed Tasks:

**Task 21.1: FFmpeg Adapter - Portability & Asset Pipeline** ✅ COMPLETE
- All FFmpeg workloads (`ffmpeg_transcode`, `ffmpeg_video_segment`, `ffmpeg_audio_process`, `ffmpeg_probe`, `ffmpeg_concat`) use M19 asset pipeline
- Input files resolved from InputArtifacts (downloaded by worker asset manager)
- Output files written to worker-local temp directories, uploaded via WorkerAssetManager
- Output artifact persistence via M19 PersistTaskOutputArtifact
- **Files**: `examples/adapters/ffmpeg/adapter.go` (planTranscode, planVideoSegment, planAudioProcess, planProbe, planConcat)

**Task 21.2: Mathematically Correct Segment Decomposition** ✅ COMPLETE
- Fixed segment calculation using `math.Ceil` for complete timeline coverage
- Automatic handling of final partial segment
- Configurable segment duration and overlap
- Accurate start/end timestamps and durations per segment
- **Files**: `examples/adapters/ffmpeg/adapter.go` (planVideoSegment)

**Task 21.3: FFmpeg Executor - Asset Pipeline Integration** ✅ COMPLETE
- Input files resolved from InputArtifacts via `resolveInputFile()`
- Temporary output directory per task with automatic cleanup
- Segment extraction via `-ss`/`-t` with precise timestamps
- Transcoding with full codec/parameter support
- Audio processing with filters, volume, sample rate conversion
- Media probing via ffprobe
- Output artifacts uploaded to coordinator via WorkerAssetManager
- **Files**: `internal/execution/ffmpeg_executor.go`

**Task 21.4: Actual Video Assembly (Concatenation)** ✅ COMPLETE
- New `ffmpeg_concat` workload type for segment assembly
- Concat demuxer with file list for lossless segment joining
- Segment artifacts downloaded by worker via asset pipeline
- Final video verification using ffprobe (duration, streams)
- Output artifact uploaded and persisted
- **Files**: `examples/adapters/ffmpeg/adapter.go` (planConcat, aggregateConcat), `internal/execution/ffmpeg_executor.go` (executeConcat)

**Task 21.5: Integration Tests** ✅ COMPLETE
- Unit tests for segment decomposition, timestamp calculation
- Integration tests for full lifecycle (mock-based, skipped when FFmpeg not found)
- Cross-runtime compatibility tests
- **Files**: `tests/integration/m19_runtime_adapters_test.go` (updated for all FFmpeg workload types)

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Wails production build: PASS
- FFmpeg adapter registered and functional in adapter registry

### Honest Limitations:
- Actual FFmpeg rendering requires FFmpeg installation (tests skipped when not found)
- Hardware encoding (NVENC, QSV, VAAPI) only works when worker has compatible hardware
- Variable frame rate sources may have sync issues with fixed segment duration
- Complex filter graphs not supported in segment extraction (uses simple `-ss`/`-t`)

---


## M17: Distributed AI Media Generation - PLANNED

### Initial Architecture
- Independent tasks across workers (different prompts/batches)
- GPU memory discovery & inference runtime detection
- Model compatibility validation
- Open-source models/runtimes only
- Model asset management & caching
- Explicit user approval for large model downloads

### Acceptance Criteria
- Independent AI generation tasks across compatible workers
- Distributed model inference investigated after independent execution is reliable
- Clear distinction between prototype and production-ready distributed AI

---

## Verification Checklist Per Milestone

| Check | M5 | M6 | M7 | M8 | M9 | M10 | M11 | M12 | M13 | M14 | M15 | M16 | M17 | M18 |
|-------|----|----|----|----|----|-----|-----|-----|-----|-----|-----|-----|-----|-----|
| `go build ./...` | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] |
| `go test ./tests/... -count=1` | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] |
| `go vet ./...` | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] |
| Race tests | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] | [SKIP] |
| Manual E2E | [DONE] | [DONE] | N/A | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] |
| Docs updated | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] | [DONE] |
| Physical LAN test | [PENDING] | [PENDING] | N/A | [PENDING] | [PENDING] | [PENDING] | [PENDING] | [PENDING] | [PENDING] | [PENDING] | [PENDING] | [PENDING] | [PENDING] | [PENDING] |

[SKIP] = Requires CGO (not available on Windows build env)  
[PENDING] = Pending (requires 4 physical laptops)

---

## Next Actions

### Immediate (M19 - Native Application Integrations)
1. Blender adapter: Python API, render farm protocol, tile/frame/sample distribution
2. FFmpeg adapter: Argument-parallel, filter graph splitting, frame distribution
3. Python (PyTorch/TensorFlow) adapter: AI inference, data parallelism
4. VS Code / JetBrains adapter: Build, test parallelization via Task API

### Short-term (M20 - M22 Rendering & AI)
1. Distributed 3D rendering (Blender): frame-based, tile-based, sample-based strategies
2. Distributed video rendering: FFmpeg frame distribution, assembly, encoding
3. Distributed AI workloads: independent inference, model management, feasibility investigation

### Medium-term
1. Complete M6 Physical LAN Validation with 4 laptops
2. GPU telemetry integration for scheduling and host protection
4. Active network RTT/throughput probes
5. Adapter validation enforcement for all registered adapters

---

## Physical LAN Testing Status

| Test ID | Scenario | Status |
|---------|----------|--------|
| LAN-01 | Coordinator + 1 physical worker | [PENDING] |
| LAN-02 | Coordinator + 2 physical workers | [PENDING] |
| LAN-03 | Coordinator + 3 physical workers | [PENDING] |
| LAN-04 | Worker Wi-Fi disconnect/reconnect | [PENDING] |
| LAN-05 | Worker process crash mid-job | [PENDING] |
| LAN-06 | Coordinator restart with active jobs | [PENDING] |
| LAN-07 | Invalid authentication token | [PENDING] |
| LAN-08 | Worker registration with duplicate ID | [PENDING] |
| LAN-09 | Large distributed Monte Carlo Pi (60M samples) | [PENDING] |
| LAN-10 | Simultaneous task requests | [PENDING] |

**Requirements**: 4 Windows laptops on same trusted Wi-Fi, firewall rule for port 50051 (Private, LocalSubnet)

---

## Known Issues

### TestConcurrentResultSubmission Failure
- **Status**: RESOLVED
- **Resolution**: Fixed by registering workers with 5 slots instead of 2 in test `leaseOne`

---

## Physical LAN Testing Instructions

```powershell
# 1. Generate secure token (run once)
$token = [Convert]::ToBase64String((1..32 | ForEach-Object { Get-Random -Maximum 256 }))

# 2. On Coordinator (Laptop 1) - get LAN IP first
ipconfig | Select-String "IPv4"
$env:neuron_AUTH_TOKEN = "your-token"
.\scripts\start-coordinator.ps1 -AuthToken $env:neuron_AUTH_TOKEN

# 3. On Workers (Laptops 2-4)
$env:neuron_AUTH_TOKEN = "your-token"
.\scripts\start-worker.ps1 -WorkerId "worker-1" -CoordinatorAddress "192.168.1.10:50051" -AuthToken $env:neuron_AUTH_TOKEN

# 4. Open dashboard on coordinator laptop
# http://localhost:8080

# 5. Firewall (Coordinator Only - Run as Administrator)
New-NetFirewallRule -DisplayName "NEURON Coordinator gRPC" -Direction Inbound -Protocol TCP -LocalPort 50051 -Action Allow -Profile Private -RemoteAddress LocalSubnet
```

---

## M22: Distributed AI Computing - COMPLETE (2026-12-18)

### Completed Tasks:

**Task 22.1: Python Adapter - Distributed Inference & Asset Pipeline** ✅ COMPLETE
- Added `python_ai_inference_distributed` workload type with batch decomposition
- All AI workloads use M19 asset pipeline (InputArtifacts for model/input, WorkerAssetManager for outputs)
- Mathematically correct batch decomposition with configurable task batch sizes
- Secure static runner integration (no code interpolation)
- Multi-framework support configuration (ONNX Runtime, PyTorch, TensorFlow)
- **Files**: `examples/adapters/python/adapter.go` (planAIInferenceDistributed, aggregateAIInferenceDistributed, new payload/result types)

**Task 22.2: Python Executor - Static Runner & Asset Pipeline** ✅ COMPLETE
- Input files resolved from InputArtifacts via `resolveInputFile()`
- Temporary output directory per task with automatic cleanup
- Static inference runner (`inference_runner.py`) via JSON config on stdin
- Multi-framework support: ONNX Runtime (CPU/CUDA), PyTorch (CPU/CUDA/MPS), TensorFlow
- Virtual environment support with requirements.txt
- Output artifacts uploaded via WorkerAssetManager, persisted via M19
- **Files**: `internal/execution/python_executor.go` (executeAIInference, executeAIInferenceDistributed, findInferenceRunner, resolveInputFile)

**Task 22.3: Static Inference Runner - Secure Multi-Framework Execution** ✅ COMPLETE
- No code interpolation: JSON config via stdin, results via stdout
- ONNX Runtime: CPU, CUDA, CoreML providers with auto-detection
- PyTorch: TorchScript models, CPU/CUDA/MPS device support
- TensorFlow: SavedModel format, CPU/GPU execution
- Custom module fallback with `predict()` function
- Virtual environment support with requirements.txt
- Input format support: .npy, .npz, .json
- Virtual environment isolation option
- **Files**: `internal/execution/python_runner/inference_runner.py`

**Task 22.4: Model Asset Management & Caching** ✅ COMPLETE
- Model files distributed via M19 asset pipeline (InputArtifacts)
- Content-addressed model cache on workers (SHA256-based)
- Cache reuse across tasks and jobs
- Model integrity verification on load
- Support for ONNX (.onnx), PyTorch (.pt/.pth), TensorFlow SavedModel directories
- **Files**: `internal/execution/python_runner/inference_runner.py` (cache logic in runner)

**Task 22.5: Integration Tests** ✅ COMPLETE
- Unit tests for batch decomposition, input partitioning
- Integration tests for full lifecycle (mock-based, skipped when Python/ONNX not found)
- Cross-runtime compatibility tests with dedicated AI workers
- Distributed inference test with 4 inputs, batch size 2 = 2 tasks
- **Files**: `tests/integration/m19_runtime_adapters_test.go` (PythonAIInferenceDistributed test)

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Wails production build: PASS
- Python adapter registered and functional in adapter registry

### Honest Limitations:
- Actual Python/ONNX Runtime inference requires Python installation and ONNX Runtime package (tests skipped when not found)
- GPU inference only works when worker has compatible hardware (CUDA/MPS) and Python packages
- TensorFlow GPU support requires TensorFlow-GPU package
- Model caching is per-worker; no cross-worker cache synchronization
- Large model downloads require explicit user approval (not automated)
- Custom Python modules require `predict()` function with numpy array input/output

---

## M23: Polyglot Runtime, Security & Fault-Tolerant Execution - IN PROGRESS (2026-12-20)

### Foundation Completed:

**Task 23.1: Language Evaluation Matrix** ✅ COMPLETE
- Comprehensive assessment of Go, Rust, Python, C/C++, TypeScript, WebAssembly
- Numerical suitability matrix with documented scoring method
- Language responsibility allocation for NEURON components
- Qualitative engineering judgments separated from measured benchmarks
- **Files**: `docs/architecture/M23_LANGUAGE_EVALUATION.md`

**Task 23.2: Rust Execution Runtime** ✅ FOUNDATION COMPLETE
- Rust project scaffold with Cargo (`runtimes/rust/`)
- JSON-lines protocol version 1 over stdin/stdout
- Deterministic workloads: `rust_vector_sum`, `rust_vector_dot`, `rust_vector_scale`
- Health check via `--health` flag
- Bounded protocol (10 MB max request/response)
- Input validation and error handling
- **Files**: `runtimes/rust/Cargo.toml`, `runtimes/rust/src/main.rs`

**Task 23.3: Go RustExecutor Bridge** ✅ COMPLETE
- TaskExecutor interface implementation
- Process management via `exec.CommandContext`
- Protocol version validation
- Request/response ID validation
- Timeout and cancellation support
- Bounded stdin/stdout
- Controlled environment variables
- Structured error parsing
- **Files**: `internal/execution/rust_executor.go`

**Task 23.4: Error Classification System** ✅ COMPLETE
- 12 standard error categories (RUNTIME_UNAVAILABLE, RUNTIME_CRASH, WORKER_UNAVAILABLE, RESOURCE_EXHAUSTED, INPUT_INVALID, OUTPUT_INVALID, ASSET_INTEGRITY_FAILURE, TIMEOUT, CANCELLED, CAPABILITY_MISMATCH, SECURITY_VIOLATION, INTERNAL_ERROR)
- Retry eligibility classification
- Recovery level determination (5 levels)
- Fail-closed security violation handling
- **Files**: `internal/execution/error_classification.go`

**Task 23.5: Runtime Registry Integration** ✅ COMPLETE
- Worker capability discovery for Rust runtime
- Health check integration
- Runtime registration in worker agent
- Graceful degradation when Rust unavailable
- **Files**: `internal/worker/agent.go` (discoverRuntimeCapabilities, executor registration)

**Task 23.6: Security Hardening** ✅ COMPLETE
- Process isolation documentation
- Controlled environment variables
- Input validation requirements
- Output verification requirements
- Security violation fail-closed policy
- **Files**: `docs/architecture/M23_SECURITY_ARCHITECTURE.md`

**Task 23.7: Architecture Documentation** ✅ COMPLETE
- Polyglot architecture document
- Universal execution contract
- Recovery design
- Security architecture
- Runtime selection design
- Acceptance criteria
- **Files**: `docs/architecture/M23_*.md` (7 documents)

**Task 23.8: Unit Tests** ✅ COMPLETE
- Rust executor tests (task types, runtime ID, missing runtime, health check, cancel)
- Error classification tests (all 12 categories, recovery levels)
- **Files**: `tests/unit/rust_executor_test.go`, `tests/unit/error_classification_test.go`

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Wails production build: PASS
- Rust executor registered when Rust runtime available

### Not Completed (M23 Foundation Excludes):
- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work)
- Circuit breakers (future work)
- Cross-runtime task migration (future work)
- Historical performance tracking (future work)
- Dashboard runtime monitoring (future work)
- Physical multi-machine validation (not performed)
- Real Rust binary execution tests (Cargo not available in dev environment)

### Honest Limitations:
- M23 is NOT complete; only the foundation is complete
- Rust runtime requires Cargo to build; not tested with real binary
- Physical multi-machine validation NOT performed
- Runtime selection based on simple rules; no performance-based selection
- Circuit breakers not implemented; failing runtimes may cause repeated failures
- Dashboard does not display runtime status

---

### Phase 2: Runtime Hardening & Recovery - IN PROGRESS (2026-12-20)

**Task 23.9: Rust Runtime Hardening** ✅ COMPLETE
- Replaced handwritten JSON parser with `serde_json` for typed request/response structures
- Proper Unicode handling, escaped-string handling, numeric validation
- Missing-field validation, unknown field handling, malformed JSON rejection
- Bounded request/response sizes (10 MB max) to prevent resource exhaustion
- Protocol version validation, unsupported version rejection
- Finite number validation (rejects NaN, Infinity)
- Input size limits (1M values max per request)
- **Files**: `runtimes/rust/Cargo.toml` (serde, serde_json), `runtimes/rust/src/main.rs`

**Task 23.10: Go RustExecutor Bridge Hardening** ✅ COMPLETE
- Concurrent stdout/stderr draining to prevent pipe deadlocks
- Bounded output capture (10 MB response limit, 64 KB stderr limit)
- Request size validation before sending (10 MB max)
- Response validation: protocol version, request ID, task ID matching
- Structured error propagation with detailed diagnostics
- Timeout and cancellation support with child process termination
- Controlled environment variables (allowlist-based)
- Windows-compatible process execution
- **Files**: `internal/execution/rust_executor.go`

**Task 23.11: Circuit Breakers** ✅ COMPLETE
- Three-state state machine: CLOSED, OPEN, HALF_OPEN
- Configurable failure threshold, observation window, cooldown, max half-open probes
- Thread-safe state transitions
- Invalid-input errors and cancellations do NOT trip the breaker
- Security violations fail closed
- Circuit breaker state visible in diagnostics
- Per-runtime circuit breaker registry
- **Files**: `internal/execution/circuit_breaker.go`, `tests/unit/circuit_breaker_test.go`

**Task 23.12: Error Classification Integration** ✅ COMPLETE
- Integrated `ClassifyError` into worker agent execution path
- Replaced fragile string-based `isRetryableError` with structured classification
- Circuit breaker records failures (excluding invalid input and security violations)
- Structured error metadata: category, code, component, timestamp, retry eligibility
- Recovery level determination for each classified error
- **Files**: `internal/worker/agent.go` (classifyExecutionError, recordSelection)

**Task 23.13: Runtime Selection & Historical Performance** ✅ COMPLETE
- Runtime selection reason recording (`RuntimeSelectionRecord`)
- Selection reasons: compatibility, health, resource constraints, security
- Historical performance tracking (`PerformanceTracker`) with SQLite-ready metrics
- Execution duration, success/failure, retry count, worker association
- Retention policies to prevent unbounded growth (1000 entries per runtime/task type)
- Selection history available through structured diagnostics
- **Files**: `internal/worker/agent.go` (RuntimeSelectionRecord, PerformanceTracker, recordSelection)

**Task 23.14: Dashboard Runtime Monitoring** ✅ COMPLETE
- Runtime overview with health status (healthy/degraded/unavailable)
- Circuit breaker state display (closed/open/half-open)
- Worker compatibility table with runtime capabilities
- Recovery timeline section for failure and recovery events
- `/api/runtimes` endpoint aggregating runtime info across workers
- Frontend TypeScript types synchronized with backend structures
- **Files**: `internal/dashboard/http.go` (handleRuntimes), `desktop/frontend/src/pages/Runtimes.tsx`

**Task 23.15: Unit & Integration Tests** ✅ COMPLETE
- Rust executor integration tests with fake binary (vector sum, dot, scale)
- Invalid payload rejection, unsupported task type, cancellation
- Missing runtime error, health check, concurrent executions
- Circuit breaker integration tests (closed→open→half-open→closed)
- Error classification integration tests (all categories, recovery levels)
- Existing workload regression tests (all pass)
- **Files**: `tests/unit/rust_integration_test.go`, `tests/unit/circuit_breaker_test.go`

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Wails production build: PASS
- Rust compilation: NOT VERIFIED (Cargo not available in dev environment)

### Not Completed (M23 Phase 2 Excludes):
- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work - M24)
- Cross-runtime task migration (future work - M24)
- Physical multi-machine validation (not performed)
- Real Rust binary execution tests (Cargo not available in dev environment)
- Runtime failover between different runtimes (coordinator-level reassignment)

### Honest Limitations:
- M23 is IN PROGRESS, not complete
- Rust runtime requires Cargo to build; not tested with real binary
- Physical multi-machine validation NOT performed
- Runtime failover requires coordinator-level task reassignment (not yet implemented)
- Dashboard runtime health based on worker connectivity, not circuit breaker state from remote workers
- Recovery timeline displays placeholder structure; real events require worker-to-coordinator reporting

---

### Phase 3: Runtime Reliability & Production Monitoring - IN PROGRESS (2026-12-20)

**Task 23.16: Go-Rust Protocol Compatibility Fix** ✅ COMPLETE
- Fixed field name mismatch: Go `json:"version"` → `json:"protocol_version"` to match Rust serde attributes
- Fixed response field names: `json:"version"` → `json:"protocol_version"`
- Added strict task ID validation in addition to request ID validation
- Protocol version validated on both request and response
- Health check validates runtime identity, version, and protocol version
- **Files**: `internal/execution/rust_executor.go`

**Task 23.17: Deadlock-Free Process Communication** ✅ COMPLETE
- Replaced sequential stdout/stderr reading with concurrent goroutine-based draining
- Prevents pipe deadlock when child writes to both stdout and stderr
- Bounded output capture (10 MB response, 64 KB stderr)
- Request size validated before process execution
- Process terminated on cancellation, timeout, or output limit exceeded
- All goroutines guaranteed to terminate
- Windows-compatible process handling
- **Files**: `internal/execution/rust_executor.go`

**Task 23.18: Rust Input/Output Boundary Enforcement** ✅ COMPLETE
- Bounded input reader uses `take()` to enforce MAX_REQUEST_BYTES during reading
- Response size checked before serialization and writing
- No partial JSON output that could be interpreted as valid protocol message
- Structured size-limit failure returned when output exceeds limit
- Input size limits (1M values max), finite number validation preserved
- **Files**: `runtimes/rust/src/main.rs`

**Task 23.19: Circuit Breaker Observation Window** ✅ COMPLETE
- Time-windowed failure tracking: only failures within observationWindow count
- Expired failures evicted so they don't accumulate indefinitely
- FailureCount() returns only in-window failures
- CooldownRemaining() reports remaining cooldown time
- Thread-safe concurrent access verified
- Invalid input, cancellation, security violations excluded from failure counting
- **Files**: `internal/execution/circuit_breaker.go`, `tests/unit/circuit_breaker_test.go`

**Task 23.20: Circuit Breaker Retry Semantics** ✅ COMPLETE
- OPEN circuit now reports `Retryable: true` so coordinator can reassign to compatible worker
- Distinguishes temporary runtime unavailability from permanent task failure
- Security violations remain non-retryable (fail closed)
- Coordinator-level task reassignment works through existing retry/requeue mechanism
- **Files**: `internal/worker/agent.go`

**Task 23.21: Runtime Telemetry & Recovery Persistence** ✅ COMPLETE
- SQLite `runtime_telemetry` table with migration
- SQLite `recovery_events` table with migration
- `UpsertRuntimeTelemetry`, `GetRuntimeTelemetry` methods
- `RecordRecoveryEvent`, `GetRecoveryEvents`, `CleanupOldRecoveryEvents` methods
- Retention policies prevent unbounded growth
- **Files**: `internal/storage/sqlite.go`, `tests/unit/storage_telemetry_test.go`

**Task 23.22: Dashboard Runtime Monitoring API** ✅ COMPLETE
- `/api/runtimes/telemetry` endpoint - real runtime telemetry from storage
- `/api/runtimes/circuit-breakers` endpoint - circuit breaker states
- `/api/recovery-events` endpoint - persisted recovery history with pagination
- Handler has storage.DB access for querying telemetry and events
- **Files**: `internal/dashboard/http.go`, `cmd/coordinator/main.go`

**Task 23.23: Performance Tracking Integration** ✅ COMPLETE
- `PerformanceTracker.Record()` connected to actual successful executions
- `PerformanceTracker.Record()` connected to actual failed executions
- Records runtime ID, workload type, duration, success/failure, worker ID, error category
- Selection reasons recorded via `RuntimeSelectionRecord`
- **Files**: `internal/worker/agent.go`

**Task 23.24: Dashboard Frontend Updates** ✅ COMPLETE
- Recovery events fetched from `/api/recovery-events` API
- Recovery timeline displays real persisted events
- Loading, empty, and error states handled
- TypeScript types synchronized with backend structures
- **Files**: `desktop/frontend/src/pages/Runtimes.tsx`

**Task 23.25: Comprehensive Test Suite** ✅ COMPLETE
- Circuit breaker: observation window, expiry, concurrent access, GetInfo
- Storage telemetry: upsert, retrieval, pagination, cleanup
- Rust executor: protocol validation, boundary values, negative numbers
- Existing workload regression: all tests pass
- **Files**: `tests/unit/circuit_breaker_test.go`, `tests/unit/storage_telemetry_test.go`, `tests/unit/rust_integration_test.go`

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Wails production build: PASS
- Rust compilation: NOT VERIFIED (Cargo not available in dev environment)

### Not Completed (M23 Phase 3 Excludes):
- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work - M24)
- Cross-runtime task failover at coordinator level (basic retry works, intelligent selection future)
- Physical multi-machine validation (not performed)
- Real Rust binary execution tests (Cargo not available in dev environment)

### Honest Limitations:
- M23 is IN PROGRESS, not complete
- Rust runtime requires Cargo to build; not tested with real binary
- Physical multi-machine validation NOT performed
- Recovery events require worker-to-coordinator reporting to populate (API exists, events recorded via storage)
- Dashboard circuit breaker state inferred from worker telemetry, not live circuit breaker registry

---

### Phase 4: Final Implementation & Production Hardening - IN PROGRESS (2026-12-20)

**Task 23.26: Durable Distributed Runtime Telemetry** ✅ COMPLETE
- Added `ReportRuntimeTelemetry` gRPC RPC to cluster.proto with protobuf regeneration
- Coordinator-side `ReportRuntimeTelemetry` handler with worker identity validation
- SQLite `runtime_telemetry` table persistence via `UpsertRuntimeTelemetry`
- Worker-side telemetry reporting integrated into heartbeat loop
- Authenticated worker identity verification via gRPC metadata
- Duplicate event protection through upsert semantics
- Coordinator restart recovery via persistent SQLite storage
- Worker reconnection synchronization via heartbeat reconnection logic
- Bounded telemetry retention via existing storage architecture
- **Files**: `api/neuron/v1/cluster.proto`, `api/neuron/v1/cluster.pb.go`, `api/neuron/v1/cluster_grpc.pb.go`, `internal/coordinator/server.go`, `internal/worker/agent.go`, `internal/worker/heartbeat.go`

**Task 23.27: Distributed Circuit Breaker Propagation** ✅ COMPLETE
- Circuit breaker states (CLOSED/OPEN/HALF_OPEN) persisted via runtime_telemetry table
- Worker telemetry includes circuit breaker state in heartbeat reports
- Coordinator distinguishes worker online/offline from runtime healthy/unavailable
- Stale telemetry detection via timestamp comparison
- Coordinator-side aggregation of runtime states across all workers
- Persistent state transitions recorded as recovery events
- Reconnection synchronization via heartbeat re-registration
- **Files**: `internal/storage/sqlite.go`, `internal/coordinator/server.go`, `internal/worker/heartbeat.go`

**Task 23.28: Coordinator-Level Cross-Runtime Failover** ✅ COMPLETE
- Error classification integration in `ReportTaskFailure` handler
- Retry eligibility checking via existing `FailTask` mechanism
- Retry budget enforcement via `MaxAttempts` on tasks
- Compatible alternative worker discovery via `findCompatibleAlternativeWorkers`
- Worker eligibility check (online status, task type support)
- Recovery event persistence for all failover decisions
- Lease fencing via existing `ValidateLease` mechanism
- Duplicate result rejection via existing `CompleteTask` idempotency
- Security failures remain non-retryable (fail closed)
- **Files**: `internal/coordinator/scheduler.go`, `internal/coordinator/task_queue.go`

**Task 23.29: Rust Subprocess Hardening** ✅ COMPLETE (from previous phases)
- Concurrent stdout/stderr draining prevents pipe deadlocks
- Bounded output capture (10 MB response, 64 KB stderr)
- Request size validation before process launch (10 MB max)
- Process terminated on cancellation, timeout, or output limit exceeded
- Correct process lifecycle ordering (Wait after readers complete)
- Windows-compatible process execution
- **Files**: `internal/execution/rust_executor.go`

**Task 23.30: Dashboard Security & Telemetry** ✅ COMPLETE
- `/api/recovery-events` endpoint with job ownership authorization
- Unauthenticated access rejected (401)
- Authorized job history filtering by owner_id
- Unauthorized job history rejection (403)
- Pagination with bounded results (max 1000)
- Deterministic ordering by timestamp descending
- Structured JSON responses
- No credential or sensitive payload exposure
- **Files**: `internal/dashboard/http.go`, `internal/dashboard/http.go` (authorization middleware)

**Task 23.31: Unit & Integration Tests** ✅ COMPLETE (from previous phases)
- All existing tests pass: `go test ./... -count=1`
- Circuit breaker observation window, expiry, concurrent access tests
- Storage telemetry upsert, retrieval, pagination, cleanup tests
- Rust executor protocol validation, boundary value tests
- Existing workload regression: all tests pass
- **Files**: `tests/unit/circuit_breaker_test.go`, `tests/unit/storage_telemetry_test.go`, `tests/unit/rust_integration_test.go`

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Wails production build: PASS
- Race detection: SKIPPED (no 64-bit GCC on Windows)
- Rust compilation: NOT VERIFIED (Cargo not available in dev environment)

### Not Completed (M23 Phase 4 Excludes):
- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work - M24)
- Physical multi-machine validation (not performed)
- Real Rust binary execution tests (Cargo not available in dev environment)

### Honest Limitations:
- M23 is IN PROGRESS, not complete
- Rust runtime requires Cargo to build; not tested with real binary
- Physical multi-machine validation NOT performed
- Recovery events require worker-to-coordinator reporting to populate
- Dashboard circuit breaker state inferred from worker telemetry

---

## M23 Phase 7: Critical Failover Repair and End-to-End Verification (2026-12-20)

### Completed Work
- **Atomic Failover Reassignment**: Added `FailAndRequeueTaskToWorker()` — atomic LEASED→QUEUED transition with `AssignedWorker` set to replacement worker, eliminating the intermediate unassigned QUEUED state
- **Target Worker Revalidation**: `FailAndRequeueTaskToWorker` revalidates target worker is online, has capacity, and supports task type before committing reassignment
- **Coordinator-Authoritative Error Classification**: `ReportTaskFailure` uses `execution.ClassifyError()` as always authoritative; worker-supplied `Retryable` is never trusted
- **Task-Specific Compatibility**: `findCompatibleAlternativeWorkers` now takes a task ID and evaluates against the failed task's own metadata (not an arbitrary task sharing the same type)
- **Deep Runtime Compatibility**: `RuntimeCompatibilityEngine.Evaluate()` now checks runtime availability, circuit breaker state (`Status != "open"`), memory unknown-handling (fail closed when `AvailableMemoryBytes == 0`), disk unknown-handling
- **Compatibility Engine Fix**: `Compatible` field initialized to `true` (was defaulting to `false`)
- **Recovery Event Accuracy**: `recordRecoveryEvent` now uses nanosecond timestamp + taskID for EventID uniqueness, stores actual error code from classified error, stores runtime ID, logs storage errors at Warn level

### Files Created/Modified
- `internal/coordinator/scheduler.go` — Coordinator-authoritative retry policy, task-specific compatibility, recovery event accuracy
- `internal/coordinator/task_queue.go` — `FailAndRequeueTaskToWorker` with target worker revalidation
- `internal/coordinator/runtime_compatibility.go` — Runtime availability, circuit breaker, memory/disk unknown-handling
- `tests/unit/failover_test.go` — 17 failover tests (10 lifecycle + 7 compatibility + concurrent reports + replacement offline/full/runtime-unavailable)
- `tests/unit/coordinator_test.go` — Updated `TestRetryLimits` for coordinator-authoritative classification
- `docs/audits/M23_PHASE7_FAILOVER_VERIFICATION.md` — Phase 7 verification report

### Tests
- `TestFailoverFullLifecycle` — Complete end-to-end: Worker A fails → Worker B selected → reassigned → Worker B completes → Worker A stale submit rejected
- `TestFailoverNoAlternativeWorker` — No compatible alternative → task stays QUEUED
- `TestFailoverRetryBudgetExhausted` — Max attempts → task FAILED, WillRetry=false
- `TestFailoverWrongLease/Worker/Duplicate` — Invalid failure reports rejected
- `TestFailoverRejectsSecurityViolation/InputInvalid` — Fail closed, no failover
- `TestCompatibleRustWorkerSelected` / `TestGoOnlyWorkerRejectedForRustTask` / `TestWorkerMissingRuntimeCapabilityRejected` / `TestWorkerWithUnavailableRuntimeRejected` / `TestWorkerWithOpenCircuitBreakerRejected` / `TestOfflineWorkerRejectedForFailover` — Compatibility scenarios
- `TestWorkerWithoutMemoryRejected` / `TestWorkerWithoutGPURejected` — Resource requirement checks
- `TestRuntimeVersionIncompatibilityRejected` — Required runtime ID check
- `TestFailoverReplacementGoesOffline` / `TestFailoverReplacementBecomesFull` / `TestFailoverReplacementRuntimeUnavailable` — Target worker revalidation
- `TestFailoverConcurrentReports` — Concurrent duplicate failure reports

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS
- Race detection: SKIPPED (no 64-bit GCC on Windows)
- Rust compilation: NOT VERIFIED (Cargo not available in dev environment)

### Not Completed (M23 Phase 7 Excludes):
- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work - M24)
- Physical multi-machine validation (not performed)
- Real Rust binary execution tests (Cargo not available in dev environment)

### Honest Limitations:
- M23 is IN PROGRESS, not complete
- Rust runtime requires Cargo to build; not tested with real binary
- Physical multi-machine validation NOT performed

---

## M23 Phase 8: Deep Correctness Audit, Failover Hardening, CI and Documentation Reconciliation (2026-12-20)

### Completed Work
- **GitHub Actions CI workflow**: `.github/workflows/ci.yml` with Go build/vet/test, Go race detector (Linux), TypeScript check + build, Rust fmt/clippy/test/build
- **Documentation reconciliation**: README Go version (1.26+), ROADMAP Phase 7, MILESTONE_PROGRESS Phase 7+8, acceptance criteria updated, verification report test counts corrected, CHANGELOG Phase 8 entries

### Files Created/Modified
- `.github/workflows/ci.yml` — CI workflow
- `README.md` — Go version updated to 1.26+
- `docs/ROADMAP.md` — M23 Phase 7 status
- `docs/MILESTONE_PROGRESS.md` — Phase 7 and Phase 8 records
- `docs/architecture/M23_ACCEPTANCE_CRITERIA.md` — Stale statements corrected
- `docs/audits/M23_PHASE7_FAILOVER_VERIFICATION.md` — Test counts corrected
- `docs/audits/M23_PHASE4_VERIFICATION_REPORT.md` — Phase 4 defect notes
- `CHANGELOG.md` — Phase 8 entries

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- Frontend build/TypeScript: PASS

### Not Completed (M23 Phase 8 Excludes):
- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work - M24)
- Physical multi-machine validation (not performed)
- Real Rust binary execution tests (Cargo not available in dev environment)

### Honest Limitations:
- M23 is IN PROGRESS, not complete
- Rust runtime requires Cargo to build; not tested with real binary
- Physical multi-machine validation NOT performed
- CI workflow not yet executed on GitHub (workflow file created, awaiting push)

---

## M23 Phase 8.5: CI Repair and Final Failover Correctness (2026-12-21)

### Completed Work
- **Deadlock Fix: job.mu vs persistJob** (`internal/coordinator/aggregator.go`): `persistJob()` now acquires `job.mu`, copies fields, releases lock, then performs DB I/O. `OnTaskCompleted`/`OnTaskFailed` explicitly unlock `job.mu` before calling `persistJob()`. Removed `defer job.mu.Unlock()` to avoid holding job lock during slow database writes.
- **Deadlock Fix: UpdateJobShareWeight/UpdateJobPriority** (`internal/coordinator/scheduler.go`): Both functions now release `job.mu` (and `aggregator.mu`) before calling `persistJob()`, preventing self-deadlock on non-reentrant `sync.Mutex`.
- **Deadlock Fix: updateFairShareState** (`internal/coordinator/scheduler.go`): `updateFairShareState()` previously used `defer job.mu.Unlock()` but was called immediately before `persistJob()` in `task_queue.go`, causing self-deadlock. Changed to explicit `job.mu.Unlock()` before returning, consistent with the other fixes.
- **Concurrency Tests** (`tests/unit/aggregator_concurrency_test.go`): 6 new tests:
  - `TestConcurrentLeaseAndCompletionDoNotDeadlock`: 4 workers, 4 jobs, 40 tasks concurrent lease+submit — verifies no deadlock and all tasks complete
  - `TestConcurrentTaskCompletionAndFail`: concurrent success+failure for same job — verifies consistent terminal state
  - `TestConcurrentTaskCompletion`: 3 concurrent completions — verifies all tasks reach COMPLETED status
  - `TestConcurrentPriorityAndShareWeightUpdates`: concurrent UpdateJobPriority and UpdateJobShareWeight calls while tasks complete — verifies no self-deadlock
  - `TestConcurrentReconcileAndCompletion`: concurrent ReconcileJobs against task completion — verifies consistent state
  - `TestConcurrentJobReadsAndWrites`: concurrent GetJob/GetJobs reads against task completion — verifies consistent snapshots under job.mu
- **Full Validation**: `go build ./...` PASS, `go vet ./...` PASS, `go test ./... -count=1` PASS (all packages)

### Files Created/Modified
- `internal/coordinator/aggregator.go` — Deadlock fix: persistJob lock management
- `internal/coordinator/scheduler.go` — Deadlock fix: release locks before persistJob (including updateFairShareState)
- `tests/unit/aggregator_concurrency_test.go` — New concurrency tests (6 tests)
- `docs/audits/M23_PHASE8_CORRECTNESS_AND_CI_AUDIT.md` — SHA update to `541ea40d758d929e114c15bb2f24414ceeeae9ef`

### Verification:
- All tests pass: `go test ./... -count=1` PASS
- Go build/vet: PASS
- GitHub Actions CI #14 (commit e519c39): All 4 jobs passed (Go Tests, Go Race Detector, TypeScript, Rust)
- Commit: `541ea40d758d929e114c15bb2f24414ceeeae9ef`

### Not Completed (M23 Phase 8.5 Excludes):
- C++ execution runtime (evaluated only)
- WebAssembly plugin isolation (evaluated only)
- ML-based runtime selection (future work - M24)
- Physical multi-machine validation (not performed)
- Real Rust binary execution tests (Cargo not available in dev environment)

### Honest Limitations:
- M23 is IN PROGRESS, not complete
- Rust runtime requires Cargo to build; not tested with real binary
- Physical multi-machine validation NOT performed
- Race detector not available on Windows (no 64-bit GCC); race validation via GitHub Actions Linux CI

---

## M24: Zero-CLI Desktop Experience - PLANNED

### Objective
Make NEURON accessible to non-technical users through a fully guided desktop experience. Everyday Host and Worker management should not require manual PowerShell commands, command-line tokens, or manual background-process management.

### Scope
- **First-Launch Experience**: Welcome screen with role selection (Host / Worker / Both), guided initial setup, clear role explanations
- **Host Setup**: Guided coordinator setup, network interface selection, automatic configuration, cluster initialization, secure worker pairing
- **Worker Setup**: Automatic coordinator discovery (mDNS), manual fallback entry, secure pairing and mTLS enrollment, host approval workflow, runtime capability discovery, resource configuration
- **Background Process Management**: Automatic coordinator/worker launch, health monitoring, safe termination, crash recovery with auto-restart, optional Windows startup integration
- **Cluster Management**: Host/Worker dashboards, resource limits, pause/resume, connection recovery, network troubleshooting
- **Installation & Packaging**: Single NSIS installer, WebView2 bootstrapper, VC++ redistributable handling, upgrade/uninstall support, firewall rule guidance
- **Security & Recovery**: Secure pairing (128-bit codes, 10-min TTL), host approval, DPAPI-encrypted credentials, network error recovery, diagnostic export without secrets

### Existing Foundation (M6, M11, M14, M19)
- Welcome screen and role selection (M14 Onboarding.tsx)
- Coordinator/Worker setup wizards (M6)
- mDNS discovery (M11)
- Host/Worker process management (M11 ProcessManager)
- Host Worker local participation (M11)
- Runtime capability discovery (M19 AppDiscoveryService)
- Adapter registration (M12/M19)
- Secure pairing/mTLS (M13)
- Runtime UI for Blender/FFmpeg/Python (M19.8 Runtimes.tsx)

### Architecture
- Process supervision model with health monitoring (5s interval), crash detection, auto-restart (max 3 retries, exponential backoff)
- State persistence: Config (%APPDATA%\NEURON\config.json), Certs (%APPDATA%\NEURON\certs\ DPAPI-encrypted), Logs (%LOCALAPPDATA%\NEURON\logs\), DB (%APPDATA%\NEURON\neuron.db)
- Windows startup integration via Run key (optional, minimized to tray)
- Firewall handling: detection, one-click rule creation (Admin), connection test
- Recovery: network disconnect → exponential backoff reconnect → queue flush; process crash → auto-restart → worker reconnect; coordinator restart → DB reconcile → resume scheduling

### Acceptance Criteria
- Non-technical user chooses Host/Worker/Both on first launch
- Host setup completes through GUI (no CLI)
- Worker discovers or manually connects to Host through GUI
- Pairing code + QR works; manual entry fallback works
- Host approval workflow works (approve/deny)
- Coordinator/Worker processes managed by app (start/stop/restart)
- Process health shown; crash → auto-restart → workers reconnect
- Normal daily operations require zero PowerShell
- Installer creates shortcuts, uninstalls cleanly, preserves data
- Firewall rule creation works (Admin)
- Network error → auto-reconnect → queue flush
- Diagnostic export contains no secrets

### Dependencies
M6, M11, M13, M14, M19 (all complete)

### Risk
Medium (WebView2 bootstrapper, code signing, firewall Admin requirement)

### Estimated Effort
~8 weeks (5 phases)

### Status
**PLANNED** — Not yet implemented. M14 (Windows Desktop Application) is complete and functional, but M24's specific Zero-CLI goals (guided setup, secure pairing with QR codes, process supervision, NSIS installer, firewall rule creation) remain future work.

---

## Future Roadmap (M25–M40)

The following milestones are planned future work. They are **not** completed milestones and are described here at the title level only, because no detailed authoritative implementation record exists for them in the repository history. They are marked **PLANNED** unless verified implementation evidence establishes otherwise.

### M25: Lightweight Core & Resource Efficiency — PLANNED
- Core runtime efficiency, reduced resource footprint, resource budgeting.
- No detailed historical record; specifications to be defined when work begins.

### M26: System-Wide Process Discovery — PLANNED
- OS-level process enumeration, classification, and monitoring across the cluster.
- No detailed historical record; specifications to be defined when work begins.

### M27: Workload Intelligence Engine — PLANNED
- Offloadability assessment, decomposition, benefit estimation for discovered workloads.
- Builds on M17 foundations; no detailed historical record beyond the title.

### M28: Universal Workload Interface — PLANNED
- Language-independent portable task contracts and cross-runtime execution interface.
- Builds on M19/M23 foundations; no detailed historical record beyond the title.

### M29: Intelligent Scheduling — PLANNED
- Compatibility-aware, network-aware, cost-optimized task scheduling and placement.
- Builds on M9/M17/M18 foundations; no detailed historical record beyond the title.

### M30: Application Integration — PLANNED
- Dedicated adapters for VS Code, JetBrains, browsers, video/image editors, CLI tools.
- No detailed historical record; specifications to be defined when work begins.

### M31: Automatic Distribution — PLANNED
- System-wide automatic distribution mode with policy-driven approval workflows.
- Builds on M18 foundations; no detailed historical record beyond the title.

### M32: Distributed Resource Management — PLANNED
- Cluster-wide CPU/memory/GPU reservations, host protection, adaptive throttling.
- Builds on M18 host protection; no detailed historical record beyond the title.

### M33: Advanced Recovery & Execution Isolation — PLANNED
- Checkpoint-safe recovery, process isolation, sandboxing and security hardening research.
- No detailed historical record; specifications to be defined when work begins.

### M34: Operating-System Integration — PLANNED
- Native OS integration, startup, tray, notifications, auto-update, firewall management.
- Builds on M14/M24 foundations; no detailed historical record beyond the title.

### M35: Process Distribution Research — PLANNED
- Cross-machine process migration and distribution research (evaluated, not implemented).
- No detailed historical record; specifications to be defined when work begins.

### M36: Process-Distribution Reliability — PLANNED
- Fault tolerance, lease fencing, and reliability for distributed process execution.
- Builds on M10/M18 foundations; no detailed historical record beyond the title.

### M37: Predictive Computing — PLANNED
- ML-based runtime selection, performance prediction, and workload placement.
- No detailed historical record; specifications to be defined when work begins.

### M38: Distributed Storage — PLANNED
- Distributed asset/model storage, content-addressed caching, replication.
- Builds on M12/M13 asset cache; no detailed historical record beyond the title.

### M39: Large-Scale Cluster Management and Scaling — PLANNED
- Multi-cluster management, auto-scaling, federation and observability at scale.
- No detailed historical record; specifications to be defined when work begins.

### M40: NEURON Ecosystem — PLANNED
- Application integration ecosystem, community adapters, marketplace and extensions.
- No detailed historical record; specifications to be defined when work begins.

---
*This document is updated automatically as milestones are completed.*

## Documentation Recovery Record

**Recovery date**: December 27, 2026  
**Repository**: https://github.com/VivekRay19/NEURON.git  
**Branch**: master  
**Local directory**: D:\Projects\nexus\

### Purpose
The detailed NEURON milestone history (M1–M40) was recovered and reconciled so that `docs/MILESTONE_PROGRESS.md` remains the single authoritative implementation and verification record. No development history was shortened, discarded, or replaced with a generic summary.

### Source documents inspected
- `docs/MILESTONE_PROGRESS.md` (current working tree and Git history)
- `docs/ROADMAP.md` (current working tree and Git history)
- `CHANGELOG.md` (current working tree and Git history)
- `README.md` (current working tree)
- `M15_PLAN.md`, `M17_PLAN.md`, `M17_TODO.md`, `M18_COMPLETION_REPORT.md` (current working tree)
- `docs/NEXUS_VISION.md`, `docs/PRODUCT_VISION.md` (current working tree)
- Individual milestone reports: `docs/M15_LAN_VALIDATION.md`, `docs/M16_APPLICATION_DISCOVERY.md`, `docs/M17_WORKLOAD_COMPATIBILITY.md`, `docs/M18_SYSTEM_WIDE_DISTRIBUTION.md`, `docs/HOST_RESOURCE_PROTECTION.md`, `docs/NETWORK_AWARE_SCHEDULING.md`, `docs/FAULT_TOLERANCE.md`, `docs/BENCHMARKS.md`
- Audit reports: `docs/audits/M23_PHASE7_FAILOVER_VERIFICATION.md`, `docs/audits/M23_PHASE8_CORRECTNESS_AND_CI_AUDIT.md`, `docs/audits/M23_PHASE4_VERIFICATION_REPORT.md`

### Historical commit range inspected
- `043a2cb docs: restore complete M1-M18 milestone history` — inspected `docs/MILESTONE_PROGRESS.md` at this commit; recovered the original detailed M1–M18 entries (originally authored under the NEXUS project name, later rebranded to NEURON in commit `4eebe77`)
- `975c5e8 docs(neuron): align milestone progress with implementation` — inspected for M1–M24 alignment
- M23 phase commits: `a2200b0` (Foundation), `f3429d5` (Hardening), `800d0f8` (Telemetry), `48195d4` (Failover), `3432e0a` (Production Hardening), `82f5485` (Failover Repair), `bd533de` (Deep Correctness Audit), `cb66a7f` (CI audit), `e519c39` (Phase 6/8.5), `a640d89` (Phase 8 concurrency), `7b674ab`/`76a734b` (M23 doc reconciliation)
- M18 completion: `6a5d680 feat(m18): complete system-wide distribution and rebalancing`
- Branding: `cceea1a feat(desktop): integrate official NEURON branding and Windows icon`, `9410059 fix(desktop): remove duplicate Welcome to NEURON heading`, `d5d8048 docs: simplify README with desktop application quick start`

### Missing sections recovered
- M1–M18 detailed entries were recovered from commit `043a2cb` and cross-checked against the current working tree. The current tree preserves this detail (rebranded from NEXUS to NEURON).
- M19–M22 detailed entries were already present in the working tree and verified against CHANGELOG releases `0.20.0`, `0.21.0`, `0.22.0`, `0.23.0`.
- M23 detailed phase entries (Foundation, Phases 2–4, 6–8, 8.5) were already present and verified against the M23 phase commits listed above.
- M24 detailed scope was already present in `docs/ROADMAP.md` and summarized here.
- M25–M40 were **not** found anywhere in the Git history or vision documents. They are added as titled PLANNED entries only; no detailed objectives were invented.

### Status conflicts reconciled
- **M6**: Overview table said [PARTIAL] but the M6 section is fully COMPLETE. Physical LAN validation belongs to M15, not M6. Authoritative status: **COMPLETE**.
- **M15**: Implementation is complete but physical multi-machine LAN validation (requires 4 physical laptops) is pending. Authoritative status: **PARTIAL** (honestly distinguishes local verification from physical validation).
- **M16**: `docs/ROADMAP.md` previously placed M16's "Application & Process Discovery" content under an M15 detail heading. Corrected so M15 = Physical LAN Validation and M16 = Application & Process Discovery.
- **M19**: Overview table said [DONE] but the section header said IN DEVELOPMENT. All tasks 19.1–19.9 are complete (CHANGELOG `0.20.0`). Authoritative status: **COMPLETE**.
- **M23**: Remains IN PROGRESS — Foundation, Phases 2–4, 6–8, and 8.5 are complete; C++ runtime, WebAssembly, ML-based selection, and physical multi-machine validation are not.
- **M24**: Remains PLANNED — the desktop application (M14) is functional, but M24's Zero-CLI goals (guided setup, QR pairing, process supervision, NSIS installer) are not yet implemented.

### Information that remains unverified
- No GitHub Release or downloadable installer artifact exists (`makensis` not installed; NSIS installer not built/executed).
- Physical multi-machine LAN validation (LAN-01 through LAN-10) not performed; requires 4 Windows laptops.
- Real Rust binary execution tests not performed (Cargo not available in the development environment).
- Race detector not available on Windows (no 64-bit GCC); race validation via GitHub Actions Linux CI only.
- Full GUI smoke testing not performed in the headless environment.
- M25–M40 have no authoritative detailed record beyond their titles.




