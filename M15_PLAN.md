# NEURON M15 - Physical LAN Validation & Cluster Reliability Implementation Plan

## Current State Assessment (Post M14)

### Completed Milestones (Verified)
- M5: Stability & Recovery âœ…
- M6: Dashboard & Guided Setup (partial - physical LAN validation pending) âœ…
- M7: Benchmarks âœ…
- M8: Mandelbrot Workload âœ…
- M9: Advanced Scheduling âœ…
- M10: Fault Tolerance & Checkpoint Recovery âœ…
- M11: Real Host/Worker & Cluster Management âœ…
- M12: Universal Workload Runtime & Adapter SDK âœ…
- M13: Security, Authentication, Permissions, Execution Isolation âœ…
- M14: Windows Desktop Application (Wails v2.17.2) âœ…

### Current Verified Status
- All Go tests pass: unit, integration, benchmarks
- Go vet: PASS
- Go build: PASS (all packages)
- Frontend TypeScript/JSX: PASS
- Frontend Vite build: PASS
- Wails desktop build: PASS (21.8 MB executable)
- Go vet: PASS
- All existing tests pass

### Current Limitations (Honestly Documented)
- System tray: Stubbed (Wails v2.17.2 tray APIs limited)
- Windows auto-start: Config exists, registry registration pending
- Native notifications: Config exists, implementation pending
- Update checker: Endpoint configured, polling/verification pending
- Cluster create/join: Methods contain stubs
- Physical LAN validation: Not done (requires 4 physical laptops)
- Full GUI smoke testing: Not performed (headless environment)

---

## M15 Implementation Plan

### Phase 1: Network Discovery & LAN Validation Infrastructure (Week 1)

#### 1.1 Network Discovery Enhancements
- [ ] Enhance `internal/discovery/discovery.go`:
  - Handle multiple network interfaces properly
  - Add explicit interface selection for multi-homed machines
  - Add fallback to manual coordinator address entry
  - Add duplicate discovery result filtering
  - Improve Windows firewall detection and guidance

#### 1.2 Discovery Testing
- [ ] Add unit tests for discovery service
- [ ] Add integration test for mDNS discovery across interfaces
- [ ] Test fallback to manual coordinator address entry
- [ ] Test duplicate coordinator filtering

#### 1.3 LAN Test Scripts
- [ ] Create `scripts/lan-test.ps1`:
  - Coordinator startup with LAN binding
  - Worker startup with discovery and manual fallback
  - Network connectivity verification
  - Firewall port validation (port 50051)
  - Cluster health verification

### Phase 2: Distributed Workload Validation (Week 2)

#### 2.1 Workload Runtime Validation
- [ ] Test Monte Carlo Pi workload end-to-end across multiple workers
- [ ] Test Mandelbrot workload end-to-end across multiple workers
- [ ] Test Batch Text Analysis adapter end-to-end
- [ ] Verify task splitting and distribution
- [ ] Verify result aggregation correctness
- [ ] Test progress tracking and completion reporting
- [ ] Test task retries and worker failure during execution

#### 2.2 Workload Validation Tests
- [ ] Add integration tests for each workload type
- [ ] Add large workload tests (60M+ samples Monte Carlo)
- [ ] Test workload cancellation
- [ ] Test duplicate result protection
- [ ] Test invalid/incomplete task result handling
- [ ] Document hardware, worker count, workload params, elapsed time

### Phase 3: Resource-Aware Scheduling Validation (Week 2-3)

#### 3.1 Scheduler Validation
- [ ] Test workers with different capacities
- [ ] Test CPU/memory limits enforcement
- [ ] Test workload resource requirements matching
- [ ] Test worker overload handling
- [ ] Test concurrent task execution
- [ ] Test fair-share behavior with different weights
- [ ] Test priority aging
- [ ] Test lease-specific resource reservations
- [ ] Test capacity release after task completion/failure
- [ ] Document GPU scheduling as limitation (not implemented)

#### 3.2 Scheduler Tests
- [ ] Add integration tests for resource-aware scheduling
- [ ] Test fair-share with weighted workers
- [ ] Test priority aging behavior
- [ ] Test resource limit enforcement
- [ ] Test capacity release on task completion/failure

### Phase 4: Fault Tolerance & Recovery Hardening (Week 3)

#### 4.1 Fault Tolerance Validation
- [ ] Test worker crash during task execution
- [ ] Test worker network disconnection
- [ ] Test worker reconnection and lease recovery
- [ ] Test lease expiration and task requeue
- [ ] Test heartbeat loss detection
- [ ] Test coordinator restart with active jobs
- [ ] Test database recovery after crash
- [ ] Test interrupted workload resumption
- [ ] Test duplicate task execution prevention
- [ ] Test stale worker state handling
- [ ] Test fencing token validation
- [ ] Test checkpoint recovery (Monte Carlo Pi)

#### 4.2 Recovery Tests
- [ ] Add regression tests for each fault scenario
- [ ] Test stale worker result rejection
- [ ] Test fencing token validation
- [ ] Test checkpoint resume correctness
- [ ] Verify no duplicate task execution after lease expiry

### Phase 5: Desktop Application Integration Hardening (Week 3-4)

#### 5.1 Desktop Integration Audit
- [ ] Verify coordinator setup wizard
- [ ] Verify worker setup wizard
- [ ] Verify cluster connection UI
- [ ] Verify worker/computer status display
- [ ] Verify job submission UI
- [ ] Verify workload monitoring UI
- [ ] Verify activity reporting
- [ ] Verify configuration persistence
- [ ] Test connection failure handling
- [ ] Test desktop shutdown behavior
- [ ] Verify error/diagnostic messages

#### 5.2 Desktop Fixes
- [ ] Fix M14 stubs (system tray, auto-start, notifications)
- [ ] Fix genuine integration issues
- [ ] Improve error/diagnostic messages
- [ ] Test desktop shutdown behavior
- [ ] Verify configuration persistence

### Phase 5: Testing Infrastructure & Physical LAN Test Kit (Week 4)

#### 6.1 Automated Testing Infrastructure
- [ ] Create `scripts/lan-test.ps1`:
  - Coordinator startup with LAN binding
  - Worker startup with discovery/manual fallback
  - Network connectivity diagnostics
  - Firewall and port validation (port 50051)
  - Cluster health verification

#### 6.2 Physical LAN Test Kit
- [ ] Create documented physical testing procedure for:
  1. One coordinator + one worker
  2. One coordinator + two workers
  3. Worker disconnect during workload
  4. Worker reconnect after interruption
  5. Coordinator restart
  6. Multiple concurrent workloads
  7. Different hardware capacities
  8. Manual coordinator connection when discovery fails
  9. Security/enrollment verification

#### 6.3 Test Documentation
- [ ] Document which tests are automated vs manual
- [ ] Create Windows LAN setup guide
- [ ] Create firewall and network troubleshooting guide
- [ ] Create physical multi-machine test checklist
- [ ] Document known limitations

### Phase 6: Reliability Improvements (Week 4)

#### 7.1 Reliability Fixes
- [ ] Fix concurrency bugs found during validation
- [ ] Fix race conditions
- [ ] Fix deadlocks
- [ ] Fix goroutine leaks
- [ ] Fix incorrect cancellation behavior
- [ ] Fix unreliable reconnection
- [ ] Fix incorrect lease handling
- [ ] Fix database consistency issues
- [ ] Fix resource accounting errors
- [ ] Fix inaccurate dashboard state
- [ ] Fix silent network failures
- [ ] Improve diagnostics

#### 7.2 Regression Tests
- [ ] Add regression test for each bug fix
- [ ] Run full test suite including new tests

### Phase 7: Documentation Updates (Week 4-5)

#### 8.1 Documentation Updates
- [ ] Update `README.md` milestone table (M15 complete)
- [ ] Update `docs/ROADMAP.md` (M15 complete)
- [ ] Update `docs/MILESTONE_PROGRESS.md` (M15 complete)
- [ ] Update `CHANGELOG.md` with M15 entry
- [ ] Create `docs/M15_LAN_VALIDATION.md`
- [ ] Create Windows LAN setup guide
- [ ] Create firewall and network troubleshooting guide
- [ ] Create physical multi-machine test checklist
- [ ] Document known limitations
- [ ] Add reproducible test commands

### Phase 8: Final Verification & GitHub Sync (Week 5)

#### 9.1 Final Verification
- [ ] Run all tests: `go test ./...`
- [ ] Run `go vet ./...`
- [ ] Go build all packages
- [ ] Frontend TypeScript checks
- [ ] Frontend production build
- [ ] Existing integration tests
- [ ] Existing workload tests
- [ ] Existing security tests
- [ ] New M15 regression tests
- [ ] Race detector where supported
- [ ] Windows-specific validation

#### 9.2 GitHub Sync
- [ ] Review all changed files
- [ ] Run `git diff --check`
- [ ] Run test suite
- [ ] Review final diff
- [ ] Commit with message: `feat(m15): complete physical LAN validation and cluster reliability`
- [ ] Push to `origin master`
- [ ] Verify push succeeded

---

## M15 Success Criteria

### Automated Validation (Must Pass)
- [ ] All Go tests pass (`go test ./...`)
- [ ] Go vet passes
- [ ] Go build passes
- [ ] Frontend TypeScript compilation passes
- [ ] Frontend production build passes
- [ ] Wails desktop build passes
- [ ] All existing tests still pass
- [ ] New M15 regression tests pass

### Automated Integration Validation (Must Pass)
- [ ] LAN simulation test passes (3 workers)
- [ ] Worker crash recovery test passes
- [ ] Coordinator restart test passes
- [ ] Worker crash recovery test passes
- [ ] Coordinator restart test passes
- [ ] Workload validation tests pass (Monte Carlo, Mandelbrot, Batch Text)

### Physical LAN Validation (Documented as Pending)
- [ ] LAN-01: Coordinator + 1 physical worker [PENDING]
- [ ] LAN-02: Coordinator + 2 physical workers [PENDING]
- [ ] LAN-03: Coordinator + 3 physical workers [PENDING]
- [ ] LAN-04: Worker Wi-Fi disconnect/reconnect [PENDING]
- [ ] LAN-05: Worker process crash mid-job [PENDING]
- [ ] LAN-06: Coordinator restart with active jobs [PENDING]
- [ ] LAN-07: Invalid authentication token [PENDING]
- [ ] LAN-08: Worker registration with duplicate ID [PENDING]
- [ ] LAN-09: Large distributed Monte Carlo Pi (60M samples) [PENDING]
- [ ] LAN-10: Simultaneous task requests [PENDING]

### Documentation
- [ ] README.md milestone table updated
- [ ] ROADMAP.md updated
- [docs/MILESTONE_PROGRESS.md updated
- CHANGELOG.md updated with M15 entry
- docs/M15_LAN_VALIDATION.md created
- Windows LAN setup guide created
- Firewall/network troubleshooting guide created
- Physical multi-machine test checklist created
- Known limitations documented

---

## Risk Assessment & Mitigation

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Physical hardware unavailable | High | High | Document as pending, prepare scripts/harness |
| mDNS not working on Windows | Medium | Medium | Document fallback to manual connection |
| Race conditions in scheduler | Low | High | Add -race tests, fix any found |
| Worker reconnection instability | Medium | High | Add reconnection tests, fix if found |
| Database corruption on crash | Low | Critical | Test coordinator restart recovery |

---

## Estimated Timeline

- Week 1: Network discovery, LAN test scripts, discovery testing
- Week 2: Workload validation, scheduler validation
- Week 3: Fault tolerance hardening, desktop integration
- Week 4: Testing infrastructure, physical LAN test kit, reliability fixes
- Week 5: Final verification, documentation, GitHub sync

---

## Files to Create/Modify

### New Files
- `scripts/lan-test.ps1` - LAN test automation script
- `docs/M15_LAN_VALIDATION.md` - LAN validation documentation
- `docs/WINDOWS_LAN_SETUP.md` - Windows LAN setup guide
- `docs/FIREWALL_TROUBLESHOOTING.md` - Firewall/network troubleshooting
- `docs/PHYSICAL_TEST_CHECKLIST.md` - Physical test checklist
- `scripts/lan-test-scripts/` - LAN test automation scripts

### Modified Files
- `README.md` - Update milestone table
- `docs/ROADMAP.md` - Update M15 status
- `docs/MILESTONE_PROGRESS.md` - Update M15 status
- `CHANGELOG.md` - Add M15 entry
- `docs/ROADMAP.md` - Update M15 section
- `docs/MILESTONE_PROGRESS.md` - Update M15 status
- `CHANGELOG.md` - Add M15 entry
- Various test files - Add M15 regression tests
- Discovery, scheduler, worker, coordinator - Fixes as needed

---

## Next Steps

1. Begin Phase 1: Network Discovery & LAN Validation Infrastructure
2. Run baseline tests to establish baseline
3. Start implementing discovery enhancements
4. Create LAN test scripts
4. Begin workload validation
5. Continue through phases systematically

---

**Note:** Physical LAN validation with 4 laptops cannot be performed in the current headless environment. This is honestly documented as PENDING. The test scripts, harness, and procedures are prepared for when physical hardware is available.
