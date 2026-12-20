# Milestone 5 Source Code Audit

**Date**: December 2026  
**Auditor**: Senior Distributed Systems Engineer

---

## 1. Existing Implemented Components

### Coordinator (`cmd/coordinator`, `internal/coordinator`)
- âœ… gRPC server on configurable address (default 0.0.0.0:50051)
- âœ… HTTP dashboard API on configurable address (default 0.0.0.0:8080)
- âœ… Worker registration with auth token validation
- âœ… Worker heartbeat processing
- âœ… Lease-based task scheduling (worker-pull model)
- âœ… Lease management with expiration/recovery
- âœ… Task queue with FIFO ordering
- âœ… SQLite persistence (modernc.org/sqlite)
- âœ… Job creation and task generation
- âœ… Result aggregation (Monte Carlo Pi)
- âœ… Coordinator restart recovery
- âœ… Graceful shutdown

### Worker (`cmd/worker`, `internal/worker`)
- âœ… gRPC client connection to coordinator
- âœ… Shared-token authentication via gRPC metadata
- âœ… Worker registration with capabilities
- âœ… Periodic heartbeat with active task/lease reporting
- âœ… Task request loop with exponential backoff
- âœ… Concurrent task execution (configurable slots)
- âœ… Task execution via registered handlers
- âœ… Result submission with lease validation
- âœ… Failure reporting with retry logic
- âœ… Graceful shutdown with task cancellation
- âœ… Auto-reconnection with exponential backoff

### Computation (`internal/compute`)
- âœ… Monte Carlo Pi handler (fully implemented)
- âš ï¸ Mandelbrot handler (task generation only, no computation/aggregation)
- âš ï¸ Matrix Multiply handler (placeholder only)

### Storage (`internal/storage`)
- âœ… SQLite with WAL mode
- âœ… Migrations for workers, jobs, tasks, task_attempts tables
- âœ… Indexes for common queries

### Dashboard (`internal/dashboard`)
- âœ… HTTP API (health, cluster, workers, jobs, task-types)
- âœ… WebSocket for real-time updates
- âš ï¸ Wildcard CORS and WebSocket origin acceptance

### Scripts
- âœ… build.ps1 (builds coordinator, worker, neuronctl)
- âš ï¸ start-coordinator.ps1 (uses ConvertFrom-Yaml)
- âš ï¸ start-worker.ps1 (uses ConvertFrom-Yaml, multiple --task-type args)
- âš ï¸ start-cluster.ps1 (local testing only)

### Tests
- âœ… 9 unit tests in tests/unit/coordinator_test.go
- âœ… 3 integration tests in tests/integration/lan_test.go

---

## 2. Confirmed Defects

| # | File | Component | Description | Impact | Severity |
|---|------|-----------|-------------|--------|----------|
| 1 | cmd/worker/main.go | Worker | Only registers Monte Carlo Pi handler but advertises mandelbrot, matrix_multiply | Workers claim capabilities they don't have | High |
| 2 | configs/config.example.yaml | Config | Lists mandelbrot, matrix_multiply as supported_task_types | Misleading configuration | High |
| 3 | scripts/start-worker.ps1 | Script | Passes multiple --task-type args; worker expects comma-separated | Worker receives wrong task types | High |
| 4 | cmd/coordinator/main.go | Auth | Falls back to "insecure-default-token-change-in-production" | Insecure default credential | Critical |
| 5 | cmd/worker/main.go | Auth | Falls back to "insecure-default-token-change-in-production" | Insecure default credential | Critical |
| 6 | cmd/neuronctl/main.go | Auth | Falls back to "insecure-default-token-change-in-production" | Insecure default credential | Critical |
| 7 | internal/dashboard/http.go | HTTP | CORS allows all origins (*) | Security exposure | Medium |
| 8 | internal/dashboard/http.go | WebSocket | CheckOrigin allows all origins | Security exposure | Medium |
| 9 | cmd/coordinator/main.go | HTTP | HTTP listens on 0.0.0.0:8080 by default | Dashboard exposed to LAN | Medium |
| 10 | scripts/start-*.ps1 | Scripts | Use ConvertFrom-Yaml (not standard in PowerShell 5.1) | Scripts may fail on clean Windows | Medium |
| 11 | .gitignore | Repo | go.sum is ignored | Non-reproducible builds | Medium |
| 12 | internal/coordinator/scheduler.go | Scheduler | createMatrixMultiplyTasks returns empty slice | Jobs with 0 tasks hang pending | High |
| 13 | internal/coordinator/aggregator.go | Aggregator | Mandelbrot/Matrix aggregation are placeholders | Results not aggregated | High |

---

## 3. Potential Reliability Risks

| # | Component | Risk | Mitigation |
|---|-----------|------|------------|
| 1 | Task Queue | No deterministic tie-breaking for equal creation timestamps | Add task ID as secondary sort key |
| 2 | Lease Manager | No explicit logging of lease recovery | Add "Recovered expired lease" log |
| 3 | Worker Agent | Potential goroutine leaks on reconnect | Ensure context cancellation propagates |
| 4 | HTTP Dashboard | No authentication on API endpoints | Add auth or restrict to localhost |
| 5 | Database | Windows file locking on restart | Add retry/backoff on DB open |

---

## 4. Security Concerns

| # | Issue | Description | Fix |
|---|-------|-------------|-----|
| 1 | Insecure default tokens | Three entry points fall back to known weak token | Require explicit token, exit if missing |
| 2 | Plaintext gRPC | Tokens transmitted unencrypted | Document as LAN-only, prepare TLS |
| 3 | Dashboard exposure | HTTP on 0.0.0.0, wildcard CORS/WS origin | Default HTTP to 127.0.0.1, restrict origins |
| 4 | No API auth | Dashboard endpoints unauthenticated | Add token auth or restrict to localhost |

---

## 5. Missing Implementation

| # | Feature | Status |
|---|---------|--------|
| 1 | Mandelbrot computation handler | Not implemented |
| 2 | Mandelbrot result aggregation | Placeholder only |
| 3 | Matrix Multiply task generation | Returns empty slice |
| 4 | Matrix Multiply computation handler | Not implemented |
| 5 | Matrix Multiply result aggregation | Placeholder only |
| 6 | TLS for gRPC | Not implemented |
| 7 | Dashboard authentication | Not implemented |
| 8 | Network diagnostics script | Not created |
| 9 | Physical LAN test checklist | Documented but not executed |

---

## 6. Tests Already Passing

**Unit Tests (9)**:
- TestTaskSchedulingFIFO
- TestConcurrentTaskAssignment
- TestLeaseExpiration
- TestWorkerStateTransitions
- TestAuthentication
- TestResultAggregation
- TestPersistenceAndRecovery
- TestRetryLimits
- TestWorkerRegistrationDuplicate

**Integration Tests (3)**:
- TestLANSimulation
- TestWorkerCrashRecovery
- TestCoordinatorRestart

---

## 7. Tests Not Yet Performed

| Test ID | Scenario | Status |
|---------|----------|--------|
| LAN-01 | Coordinator + 1 physical worker | â³ Pending |
| LAN-02 | Coordinator + 2 physical workers | â³ Pending |
| LAN-03 | Coordinator + 3 physical workers | â³ Pending |
| LAN-04 | Worker Wi-Fi disconnect/reconnect | â³ Pending |
| LAN-05 | Worker process crash mid-job | â³ Pending |
| LAN-06 | Coordinator restart with active job | â³ Pending |
| LAN-07 | Invalid authentication token | â³ Pending |
| LAN-08 | Worker registration with duplicate ID | â³ Pending |
| LAN-09 | Large distributed Monte Carlo Pi | â³ Pending |
| LAN-10 | Simultaneous task requests | â³ Pending |

---

## 8. Proposed Fixes by Phase

### Phase 1: Supported Workload Consistency
1. Update `cmd/worker/main.go` to validate advertised task types against registered handlers, error on mismatch
2. Update `configs/config.example.yaml` to only list `monte_carlo_pi`
3. Fix `scripts/start-worker.ps1` to pass comma-separated task types
4. Update `internal/coordinator/scheduler.go` to reject unknown job types with clear error
5. Update `internal/coordinator/server.go` HTTP handler to reject unsupported job types (400/422)
6. Add tests for workload rejection

### Phase 2: Authentication Hardening
1. Remove insecure default token fallback in `cmd/coordinator/main.go`, `cmd/worker/main.go`, `cmd/neuronctl/main.go`
2. Require explicit `--auth-token` or `neuron_AUTH_TOKEN`, exit with clear error if missing
3. Add tests for missing/invalid/empty token on all RPCs

### Phase 3: HTTP/WebSocket Hardening
1. Change default HTTP listen to `127.0.0.1:8080` in `cmd/coordinator/main.go` and `scripts/start-coordinator.ps1`
2. Remove wildcard CORS in `internal/dashboard/http.go`, restrict to localhost
3. Implement proper WebSocket origin validation
4. Keep gRPC default at `0.0.0.0:50051` for LAN worker connectivity

### Phase 4: PowerShell Script Reliability
1. Remove `ConvertFrom-Yaml` dependency, use explicit CLI params and env vars
2. Fix `start-worker.ps1` to pass single comma-separated `--task-type`
3. Validate auth token exists before launching
4. Remove `go.sum` from `.gitignore`

### Phase 5: Reliability Audit
1. Add deterministic FIFO tie-breaking (task ID secondary key) in `task_queue.go`
2. Add explicit lease recovery logging in `lease_manager.go`
3. Verify worker reconnection goroutine cleanup

### Phase 6: Automated Testing
1. Add tests for unsupported workload rejection
2. Add tests for authentication on all business RPCs
3. Add stress tests (concurrent assignment, multi-worker)

### Phase 7: Physical LAN Deployment
1. Create `scripts/test-lan-connectivity.ps1`
2. Document firewall rules
3. Create physical test checklist

### Phase 8-9: Documentation
1. Update `docs/lan-deployment.md`
2. Create `docs/security.md`
3. Create `README.md`
4. Update `docs/lan-test-report.md` with accurate test counts

---

## 9. Verification Methods

| Fix | Verification |
|-----|--------------|
| Workload consistency | Unit test: submit mandelbrot â†’ expect 400/422 |
| Auth hardening | Unit test: missing token â†’ expect clear error exit |
| HTTP hardening | Integration test: HTTP on 127.0.0.1, CORS restricted |
| PowerShell fixes | Manual: run scripts on clean Windows 10/11 |
| FIFO tie-breaking | Unit test: equal timestamp tasks â†’ task ID order |
| Stress tests | `go test -count=50 ./tests/unit` |
