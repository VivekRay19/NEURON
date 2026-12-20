# NEURON Physical Multi-Machine Test Checklist

## Overview
This checklist is for validating NEURON Cluster functionality across multiple physical Windows machines on a LAN. All tests should be performed with actual hardware (not VMs) to validate real-world network conditions.

## Prerequisites

### Hardware
- [ ] 4 Windows laptops/desktops (1 coordinator + 3 workers)
- [ ] All on same trusted Wi-Fi or wired LAN
- [ ] Same subnet (e.g., 192.168.1.x)
- [ ] Windows 10/11, 8GB+ RAM, 4+ cores each

### Software
- [ ] `neuron-desktop.exe` copied to all machines
- [ ] PowerShell 5.1+ (built-in) or PowerShell 7+
- [ ] Administrator rights (for firewall)
- [ ] Same `neuron_AUTH_TOKEN` on all machines

### Network
- [ ] All machines on same subnet (e.g., 192.168.1.x)
- [ ] Network profile = **Private** (not Public)
- [ ] Port 50051 (gRPC) and 8080 (HTTP) open on coordinator
- [ ] Firewall rules applied (see `docs/FIREWALL_TROUBLESHOOTING.md`)
- [ ] mDNS functional (UDP 5353) or manual IP fallback ready

---

## Test Execution Template

For each test:
1. **Setup**: Prepare environment per test requirements
2. **Execute**: Run test steps
3. **Observe**: Record observations, timing, errors
3. **Verify**: Check expected outcomes
4. **Record**: Pass/Fail, observations, timing, screenshots

---

## Test Cases

### LAN-01: Coordinator + 1 Physical Worker
**Objective**: Basic cluster formation with single worker

**Setup**:
- Coordinator: Laptop 1 (starts neuron-desktop.exe)
- Worker: Laptop 2 (starts neuron-worker.exe)

**Steps**:
1. Start coordinator on Laptop 1
2. Verify dashboard at `http://localhost:8080`
3. Start worker on Laptop 2 with `--id=worker-1 --slots=2`
4. Wait for worker to appear in dashboard
5. Submit Monte Carlo Pi job (1M samples)
6. Verify task assignment and completion

**Expected**:
- [ ] Worker appears "Online" in dashboard within 10s
- [ ] Job submits successfully
- [ ] Tasks distribute to worker
- [ ] Job completes with Pi â‰ˆ 3.14159
- [ ] Dashboard shows real-time progress

**Timing**: ~2 minutes
**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-02: Coordinator + 2 Physical Workers
**Objective**: Multi-worker cluster with load distribution

**Setup**:
- Coordinator: Laptop 1
- Workers: Laptop 2 (worker-1), Laptop 3 (worker-2)

**Steps**:
1. Start coordinator on Laptop 1
2. Start worker-1 on Laptop 2 (`--id=worker-1 --slots=2`)
3. Start worker-2 on Laptop 3 (`--id=worker-2 --slots=2`)
4. Verify both workers "Online" in dashboard
4. Submit Monte Carlo Pi (10M samples, 1M/task = 10 tasks)
5. Observe task distribution in dashboard

**Expected**:
- [ ] Both workers "Online" within 15s
- [ ] 10 tasks distribute across 2 workers (5 each, or balanced)
- [ ] All tasks complete successfully
- [ ] Pi estimate ~3.14159 (within 0.01)
- [ ] Dashboard shows real-time worker status updates

**Timing**: ~3 minutes
**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-03: Coordinator + 3 Physical Workers
**Objective**: Full 4-node cluster validation

**Setup**:
- Coordinator: Laptop 1
- Workers: Laptop 2, 3, 4 (worker-1, worker-2, worker-3)

**Steps**:
1. Start coordinator
2. Start all 3 workers (2 slots each = 6 total slots)
3. Submit Mandelbrot job (800x600, 16 tiles)
4. Monitor tile distribution across 3 workers
5. Verify image assembles correctly

**Expected**:
- [ ] All 3 workers "Online" within 20s
- [ ] 16 tiles distribute across 3 workers
- [ ] Image assembles correctly (no missing tiles)
- [ ] Render time reasonable (< 30s for 800x600)

**Timing**: ~5 minutes
**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-04: Worker Wi-Fi Disconnect/Reconnect
**Objective**: Validate network resilience

**Setup**: LAN-02 or LAN-03 configuration

**Steps**:
1. Start cluster, submit long job (60M Monte Carlo samples)
2. Wait for tasks to begin distributing
3. **Disconnect Wi-Fi** on one worker (Airplane mode or disconnect Wi-Fi)
5. Wait 30 seconds (suspect â†’ offline transition)
6. Observe: Tasks requeued, other workers continue
6. **Reconnect Wi-Fi** on worker
7. Observe: Worker reconnects, "Online" in dashboard, resumes tasks
8. Verify job completes correctly

**Expected**:
- [ ] Worker shows "Suspect" â†’ "Offline" in dashboard
- [ ] Leased tasks requeued to available workers
- [ ] Worker reconnects automatically on Wi-Fi restore
- [ ] Worker shows "Online" in dashboard
- [ ] Job completes with correct result
- [ ] No duplicate task execution

**Timing**: ~5-10 minutes
**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-05: Worker Process Crash Mid-Job
**Objective**: Validate crash recovery

**Setup**: LAN-02 configuration

**Steps**:
1. Submit Monte Carlo job (20M samples, 4M/task = 5 tasks)
2. Wait for worker to start processing a task
3. **Kill worker process** (Task Manager â†’ End Task)
4. Observe: Task lease expires, task requeued
5. **Restart worker** with same ID
7. Verify: Task resumes/completes, job finishes

**Expected**:
- [ ] Coordinator detects worker offline (lease expiry)
- [ ] Task requeued to available worker
- [ ] Worker restarts, re-registers, "Online" in dashboard
- [ ] Job completes with correct result
- [ ] No duplicate task execution

**Timing**: ~3 minutes
**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-06: Coordinator Restart with Active Jobs
**Objective**: Verify state persistence across coordinator restart

**Setup**: Any LAN configuration

**Steps**:
1. Start coordinator, submit Monte Carlo job (10M samples, 1M/task = 10 tasks)
2. Start worker, complete 3-4 tasks
3. **Stop coordinator** (Ctrl+C or close window)
5. **Restart coordinator** (same database)
6. Verify: Job state restored, remaining tasks queued
6. Start worker, complete remaining tasks
7. Verify: Job completes with all 10 tasks

**Expected**:
- [ ] Job state persists in SQLite
- [ ] Completed tasks remain completed
- [ ] Remaining tasks requeued
- [ ] Job completes with all tasks
- [ ] No duplicate task execution
- [ ] Pi estimate correct

**Timing**: ~3 minutes
**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-07: Invalid Authentication Token
**Objective**: Verify auth enforcement

**Steps**:
1. Start coordinator with token `valid-token`
2. Start worker with **different** token `invalid-token`
3. Observe: Worker registration rejected
4. Fix token, restart worker
5. Verify: Worker registers successfully

**Expected**:
- [ ] Worker registration rejected with "invalid authentication token"
- [ ] Dashboard shows no worker registered
- [ ] After fixing token, worker registers successfully

**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-08: Duplicate Worker ID
**Objective**: Verify worker ID uniqueness enforcement

**Steps**:
1. Start worker-1 with `--id=worker-1`
4. Start second worker with **same** `--id=worker-1`
4. Observe: Second registration rejected

**Expected**:
- [ ] Second worker registration rejected
- [ ] Dashboard shows only one worker-1
- [ ] Error message indicates duplicate ID

**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-09: Large Distributed Monte Carlo Pi (60M Samples)
**Objective**: Stress test with large workload

**Setup**: LAN-03 (3 workers, 2 slots each = 6 slots)

**Steps**:
1. Submit Monte Carlo Pi: 60M samples, 1M/task = 60 tasks
2. Monitor task distribution across 3 workers
3. Track completion rate
5. Verify final Pi estimate

**Expected**:
- [ ] 60 tasks distribute across 3 workers (~20 each)
- [ ] All tasks complete without failure
- [ ] Pi estimate within 0.01 of 3.14159
- [ ] Completion time reasonable (< 10 min)
- [ ] Dashboard shows real-time progress

**Timing**: ~10-15 minutes
**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

### LAN-10: Simultaneous Task Requests
**Objective**: Validate concurrent task leasing

**Setup**: Multiple workers requesting tasks simultaneously

**Steps**:
1. Start 3 workers (2 slots each)
4. Submit job with 30 tasks
4. Observe: All workers lease tasks concurrently
4. Verify: No lease conflicts, all tasks assigned

**Expected**:
- [ ] Multiple workers lease tasks simultaneously
- [ ] No lease conflicts (same task to multiple workers)
- [ ] All 30 tasks assigned and completed
- [ ] Fair distribution across workers

**Result**: [ ] PASS / [ ] FAIL
**Notes**: ________________

---

## Mandelbrot Validation Tests

### MANDEL-01: Basic Render
- [ ] Submit 800x600 Mandelbrot job
- [ ] 16 tiles distribute across workers
- [ ] Image assembles correctly
- [ ] No missing/corrupted tiles

### MANDEL-02: High Resolution
- [ ] Submit 1920x1080 Mandelbrot
- [ ] 64+ tiles distribute
- [ ] Full HD image assembles correctly

### MANDEL-03: Concurrent with Monte Carlo
- [ ] Submit Mandelbrot + Monte Carlo simultaneously
- [ ] Both workloads complete
- [ ] Resources shared fairly

---

## Batch Text Analysis Tests

### BATCH-01: Basic Processing
- [ ] Submit batch-text-analysis workload
- [ ] Files discovered and processed
- [ ] Results aggregated correctly

### BATCH-02: Large Dataset
- [ ] Process 100+ text files
- [ ] Results aggregated correctly
- [ ] Performance acceptable

---

## Security & Enrollment Tests

### SEC-01: mTLS Enrollment
- [ ] Coordinator starts with TLS/mTLS
- [ ] Dashboard: Security â†’ Create Pairing Code
- [ ] Worker enrolls with pairing code
- [ ] Certificate issued, worker connects via mTLS
- [ ] Dashboard shows "Verified" certificate status

### SEC-02: Invalid Certificate Rejection
- [ ] Worker with expired cert â†’ rejected
- [ ] Worker with revoked cert â†’ rejected
- [ ] Worker with wrong CA â†’ rejected

### SEC-03: Dashboard RBAC
- [ ] Admin login â†’ full access
- [ ] Operator login â†’ workload access only
- [ ] Viewer login â†’ read-only
- [ ] Unauthenticated â†’ redirected to login

### SEC-04: Adapter Trust
- [ ] New adapter â†’ Untrusted by default
- [ ] Admin sets to Trusted â†’ can submit workloads
- [ ] Permissions enforced at submission/execution

### SEC-05: Audit Logging
- [ ] Events logged: login, enrollment, cert rotation, trust changes
- [ ] JSON Lines format, append-only
- [ ] Export capability works
- [ ] Filtering by actor/action/target works

---

## Performance Benchmarks (Automated)

Run via: `cd tests/benchmarks && go test -bench=. -benchmem -count=1`

| Benchmark | Target | Actual | Status |
|-----------|--------|--------|--------|
| Job Creation | < 50ms | ______ | [ ] |
| Task Lease | < 10ms | ______ | [ ] |
| Result Submission | < 5ms | ______ | [ ] |
| Lease Manager | < 3ms | ______ | [ ] |
| Aggregator | < 5ms | ______ | [ ] |
| Monte Carlo Pi (1M) | < 20ms | ______ | [ ] |
| Scheduler Recovery | < 2.5s | ______ | [ ] |
| Database Ops | < 10ms | ______ | [ ] |
| Full Job Lifecycle | < 60ms | ______ | [ ] |

---

## Post-Test Summary

### Overall Results
| Test Category | Total | Passed | Failed | Skipped |
|---------------|-------|--------|--------|---------|
| LAN Cluster | 10 | ___ | ___ | ___ |
| Mandelbrot | 3 | ___ | ___ | ___ |
| Batch Text | 2 | ___ | ___ | ___ |
| Security | 5 | ___ | ___ | ___ |
| Benchmarks | 9 | ___ | ___ | ___ |
| **Total** | **32** | **___** | **___** | **___** |

### Critical Issues Found
| ID | Test | Severity | Description |
|----|------|----------|-------------|
| 1 | | | |
| 2 | | | |
| 3 | | | |

### Recommendations
1. ________________________________________
2. ________________________________________
3. ________________________________________

---

## Sign-Off

**Test Engineer**: _________________________  
**Date**: _________________________  
**Environment**: _________________________  
**NEURON Version**: 0.14.0  
**Git Commit**: `3ed12d4`  

**Overall Result**: [ ] PASS - Ready for Release  [ ] FAIL - Blockers Exist

---

*Checklist Version: 1.0 | M15 LAN Validation | NEURON Distributed Computing Platform*
