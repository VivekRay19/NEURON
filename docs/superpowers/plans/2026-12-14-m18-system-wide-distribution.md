# M18: System-wide Automatic, Manual & Hybrid Distribution Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement system-wide distribution control with Manual, Automatic, and Hybrid modes, host resource protection, network-aware scheduling, and dynamic workload rebalancing — building on the M17 compatibility/intelligence foundation.

**Architecture:** Create a new `internal/distribution` package for policy engine, host protection, network monitoring, and rebalancing. Extend existing scheduler (`internal/coordinator/scheduler.go`) with network-aware scoring and rebalancing hooks. Add Wails bindings and a new "Distribution Control" frontend page with four sections: Mode Selector, Application Policies, Host Resource Protection, Network Intelligence, Distribution Activity, Rebalancing.

**Tech Stack:** Go 1.23+, Wails v2.17.2, React 18, TypeScript, Zustand, gRPC, SQLite, zerolog. Reuse existing M17 types from `internal/discovery` (compatibility, decomposition, estimator) and `internal/coordinator` (scheduler, worker capability matcher).

**Spec:** This plan implements the M18 objectives from the master prompt and `docs/ROADMAP.md` (M18 detailed section).

## Global Constraints

- Go 1.23+; no CGO dependencies (pure Go SQLite via `modernc.org/sqlite`)
- Wails v2.17.2 binding generation must work (preserve build-mode detection fix)
- All Go code must pass `go build ./...`, `go vet ./...`, `go test ./...`
- Frontend TypeScript (`npx tsc --noEmit`) and Vite (`npm run build`) must pass
- Full Wails build (`wails build -platform windows -clean`) must succeed
- No arbitrary process injection or transparent Windows app offloading
- Only workloads with supported adapters may be distributed
- M13 security (TLS/mTLS, RBAC, adapter trust) must be preserved
- Existing M1-M17 functionality must not regress
- Race detector unavailable on Windows; document honestly

## Review Focus

| Input Class / Failure Mode | Expected Behavior | Test Location |
|---|---|---|
| Unsupported workload with Automatic mode enabled | Never automatically submitted; stays in discovery only | Distribution policy engine tests |
| Foreground app starts consuming CPU while background workloads running | Background workloads throttled/suspended within 5s | Host resource protection integration tests |
| Network latency spikes between coordinator and worker | Scheduler prefers lower-latency workers; transfer cost factored into score | Network-aware scheduler tests |
| Worker disconnects with checkpointable tasks in progress | Tasks reassigned to other workers using checkpoints; no duplicate execution | Rebalancing engine tests |
| Automatic mode enabled but no trusted adapters available | No workloads submitted; audit log explains why | Distribution policy engine tests |

---

## Task 1: Distribution Policy Types & Persistence ✅ COMPLETE

**Files:**
- Created: `internal/distribution/types.go`
- Created: `internal/distribution/persistence.go`
- Created: `internal/distribution/persistence_test.go`
- Modified: `internal/storage/sqlite.go` (added migrations)

**Interfaces:**
- Consumes: M17 `WorkloadCompatibility`, `DiscoveredApplication` types
- Produces: `DistributionMode`, `DistributionPolicy`, `ApplicationPolicy`, persistence CRUD

- [x] **Step 1: Write failing test for policy persistence**

```go
func TestDistributionPolicyPersistence(t *testing.T) {
    db := setupTestDB(t)
    store := NewDistributionPolicyStore(db)
    
    policy := &DistributionPolicy{
        ApplicationID: "test-app",
        Mode:          ModeAutomatic,
        Enabled:       true,
        MinBenefitThreshold: 1.5,
        MaxResourceAllocation: ResourceAllocation{
            CPUPercent: 50,
            MemoryMB: 4096,
        },
    }
    
    err := store.SavePolicy(policy)
    assert.NoError(t, err)
    
    loaded, err := store.GetPolicy("test-app")
    assert.NoError(t, err)
    assert.Equal(t, policy.Mode, loaded.Mode)
    assert.Equal(t, policy.MinBenefitThreshold, loaded.MinBenefitThreshold)
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `go test ./internal/distribution/... -run TestDistributionPolicyPersistence -v`
Expected: FAIL (types/persistence not implemented)

- [x] **Step 3: Implement types in `internal/distribution/types.go`**

```go
type DistributionMode string
const (
    ModeManual     DistributionMode = "manual"
    ModeAutomatic  DistributionMode = "automatic"
    ModeHybrid     DistributionMode = "hybrid"
)

type DistributionPolicy struct {
    ApplicationID       string
    Mode                DistributionMode
    Enabled             bool
    RequireApproval     bool
    AllowedWorkloadTypes []string
    ApprovedAdapterIDs   []string
    MinCompatibilityConfidence float64
    MinBenefitThreshold  float64
    MaxResourceAllocation ResourceAllocation
    NetworkConstraints   NetworkConstraints
    LocalExecutionPreference bool
    Priority            int
    CreatedAt           time.Time
    UpdatedAt           time.Time
}

type ResourceAllocation struct {
    CPUPercent      int
    MemoryMB        int64
    DiskMB          int64
    GPUCount        int
    MaxConcurrentTasks int
}

type NetworkConstraints struct {
    MaxLatencyMs      int
    MinBandwidthMBps  float64
    AllowedWorkerIDs  []string
    ExcludedWorkerIDs []string
}
```

- [x] **Step 4: Implement persistence in `internal/distribution/persistence.go`**

```go
type DistributionPolicyStore struct {
    db *storage.DB
}

func NewDistributionPolicyStore(db *storage.DB) *DistributionPolicyStore { ... }
func (s *DistributionPolicyStore) SavePolicy(p *DistributionPolicy) error { ... }
func (s *DistributionPolicyStore) GetPolicy(appID string) (*DistributionPolicy, error) { ... }
func (s *DistributionPolicyStore) ListPolicies() ([]*DistributionPolicy, error) { ... }
func (s *DistributionPolicyStore) DeletePolicy(appID string) error { ... }
```

- [x] **Step 5: Add SQLite migration in `internal/storage/sqlite.go`**

```go
// M18: Distribution policies
`CREATE TABLE IF NOT EXISTS distribution_policies (
    application_id TEXT PRIMARY KEY,
    mode TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT 1,
    require_approval BOOLEAN NOT NULL DEFAULT 0,
    allowed_workload_types TEXT,           -- JSON array
    approved_adapter_ids TEXT,             -- JSON array
    min_compatibility_confidence REAL,
    min_benefit_threshold REAL,
    max_cpu_percent INTEGER,
    max_memory_mb INTEGER,
    max_disk_mb INTEGER,
    max_gpu_count INTEGER,
    max_concurrent_tasks INTEGER,
    max_latency_ms INTEGER,
    min_bandwidth_mbps REAL,
    allowed_worker_ids TEXT,               -- JSON array
    excluded_worker_ids TEXT,              -- JSON array
    local_execution_preference BOOLEAN DEFAULT 0,
    priority INTEGER DEFAULT 0,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);`,
```

- [x] **Step 6: Run tests to verify**

Run: `go test ./internal/distribution/... -v`
Expected: PASS

- [x] **Step 7: Commit**

```bash
git add internal/distribution/types.go internal/distribution/persistence.go internal/distribution/persistence_test.go internal/storage/sqlite.go
git commit -m "m18: distribution policy types and persistence"
```

**Verification Results:**
- `go test ./internal/distribution/... -v` ✅ PASS (5 tests)
- `go build ./internal/distribution/...` ✅ PASS
- `go vet ./...` ✅ PASS
- `go test ./... -count=1` ✅ All tests PASS

- [ ] **Step 5: Add SQLite migrations in `internal/storage/sqlite.go`**

```go
// M18: Distribution policies
`CREATE TABLE IF NOT EXISTS distribution_policies (
    application_id TEXT PRIMARY KEY,
    mode TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT 1,
    require_approval BOOLEAN NOT NULL DEFAULT 0,
    allowed_workload_types TEXT,           -- JSON array
    approved_adapter_ids TEXT,             -- JSON array
    min_compatibility_confidence REAL,
    min_benefit_threshold REAL,
    max_cpu_percent INTEGER,
    max_memory_mb INTEGER,
    max_disk_mb INTEGER,
    max_gpu_count INTEGER,
    max_concurrent_tasks INTEGER,
    max_latency_ms INTEGER,
    min_bandwidth_mbps REAL,
    allowed_worker_ids TEXT,               -- JSON array
    excluded_worker_ids TEXT,              -- JSON array
    local_execution_preference BOOLEAN DEFAULT 0,
    priority INTEGER DEFAULT 0,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);`,
```

- [ ] **Step 6: Run tests to verify**

Run: `go test ./internal/distribution/... -v`
Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add internal/distribution/types.go internal/distribution/persistence.go internal/distribution/persistence_test.go internal/storage/sqlite.go
git commit -m "m18: distribution policy types and persistence"
```

---

## Task 2: Distribution Policy Engine ✅ COMPLETE

**Files:**
- Created: `internal/distribution/engine.go`
- Created: `internal/distribution/engine_test.go`

**Interfaces:**
- Consumes: `DistributionPolicyStore`, M17 `CompatibilityEngine`, `BenefitEstimator`, `DiscoveredApplication`
- Produces: `DistributionDecision`, `CanDistribute()`, `GetDecision()`

- [x] **Step 1: Write failing test for policy evaluation**

```go
func TestDistributionEngineEvaluate(t *testing.T) {
    engine := setupTestEngine(t)
    
    // App with compatible adapter, sufficient resources
    app := createTestApp("video-editor", CategoryVideo)
    compat := createTestCompat(OutcomeCompatibleAndBeneficial)
    estimate := createTestEstimate(2.5) // 2.5x speedup
    
    decision, err := engine.Evaluate(context.Background(), app, compat, estimate)
    assert.NoError(t, err)
    assert.True(t, decision.Allowed)
    assert.Equal(t, ModeAutomatic, decision.EffectiveMode)
    assert.Greater(t, decision.EstimatedBenefit.EstimatedSpeedup, 1.0)
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `go test ./internal/distribution/... -run TestDistributionEngineEvaluate -v`
Expected: FAIL

- [x] **Step 3: Implement `internal/distribution/engine.go`**

```go
type DistributionDecision struct {
    ApplicationID     string
    Allowed           bool
    EffectiveMode     DistributionMode
    PolicyApplied     *DistributionPolicy
    CompatResult      *WorkloadCompatibility
    BenefitEstimate   *OffloadBenefitEstimate
    ResourceCheck     ResourceCheckResult
    NetworkCheck      NetworkCheckResult
    RequiresApproval  bool
    Explanation       string
    Constraints       []string
    EvaluatedAt       time.Time
}

type ResourceCheckResult struct {
    Passed            bool
    Available         ResourceAllocation
    Required          ResourceAllocation
    HostProtection    HostProtectionStatus
}

type NetworkCheckResult struct {
    Passed            bool
    EstimatedTransferMB float64
    EstimatedLatencyMs int
    TransferCostScore float64
}

type HostProtectionStatus struct {
    CPUPressure       bool
    MemoryPressure    bool
    GPU Pressure      bool
    ForegroundApp     string
    ThrottleLevel     float64 // 0.0-1.0
}

type DistributionEngine struct {
    mu           sync.RWMutex
    policyStore  *DistributionPolicyStore
    compatEngine *CompatibilityEngine
    benefitEst   *BenefitEstimator
    hostProtection *HostProtection
    networkMonitor *NetworkMonitor
    globalMode   DistributionMode
}

func NewDistributionEngine(...) *DistributionEngine { ... }

func (e *DistributionEngine) SetGlobalMode(mode DistributionMode) { ... }

func (e *DistributionEngine) Evaluate(ctx context.Context, app *DiscoveredApplication, compat *WorkloadCompatibility, estimate *OffloadBenefitEstimate) (*DistributionDecision, error) {
    // 1. Get application policy (or global default)
    // 2. Check if workload is supported by any adapter
    // 3. Run compatibility engine
    // 4. Run benefit estimator
    // 5. Check host resource protection
    // 6. Check network conditions
    // 7. Evaluate policy rules
    // 8. Return decision with explanation
}
```

- [x] **Step 4: Run tests to verify**

Run: `go test ./internal/distribution/... -v`
Expected: PASS

- [x] **Step 5: Commit**

```bash
git add internal/distribution/engine.go internal/distribution/engine_test.go
git commit -m "m18: distribution policy engine with evaluation logic"
```

**Verification Results:**
- `go test ./internal/distribution/... -v` ✅ PASS (17 tests)
- `go build ./...` ✅ PASS
- `go vet ./...` ✅ PASS
- `go test ./... -count=1` ✅ All tests PASS

---

## Task 3: Host Resource Protection ✅ COMPLETE

**Files:**
- Created: `internal/distribution/host_protection.go`
- Created: `internal/distribution/host_protection_test.go`
- Created: `internal/distribution/host_protection_windows.go`
- Modified: `internal/process/manager.go` (added foreground detection)

**Interfaces:**
- Consumes: Process discovery, system metrics (gopsutil)
- Produces: `HostProtection` with `UpdateMetrics()`, `GetStatus()`, `CanAllocateBackground()`, `GetReservation()`

- [x] **Step 1: Write failing test for CPU pressure detection**

```go
func TestHostProtectionCPUPressure(t *testing.T) {
    hp := NewHostProtection(&HostProtectionConfig{
        ReservedCPUPercent: 30,
        ReservedMemoryMB: 2048,
    })
    
    // Simulate high CPU usage
    hp.UpdateMetrics(SystemMetrics{
        CPUPercent: 85.0,
        MemoryPercent: 40.0,
    })
    
    status := hp.GetStatus()
    assert.True(t, status.CPUPressure)
    assert.Equal(t, 0.5, status.ThrottleLevel) // 50% throttle
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `go test ./internal/distribution/... -run TestHostProtectionCPUPressure -v`
Expected: FAIL

- [x] **Step 3: Implement `internal/distribution/host_protection.go`**

```go
type HostProtectionConfig struct {
    ReservedCPUPercent    int     // e.g., 30%
    ReservedMemoryMB      int64   // e.g., 2048
    ReservedGPUMB         int64
    MaxBackgroundCPUPercent float64
    MaxBackgroundMemoryPercent float64
    ForegroundThresholdCPU   float64
    ForegroundThresholdMem   float64
    ThrottleCooldownSec      int
    MinThrottleLevel         float64
    MaxThrottleLevel         float64
}

type HostProtection struct {
    mu           sync.RWMutex
    config       HostProtectionConfig
    currentMetrics SystemMetrics
    throttleLevel float64
    lastThrottleChange time.Time
    foregroundApp  string
    systemInfo      *SystemInfo
}

func NewHostProtection(config *HostProtectionConfig) *HostProtection { ... }

func (hp *HostProtection) UpdateMetrics(m SystemMetrics) {
    hp.mu.Lock()
    defer hp.mu.Unlock()
    hp.currentMetrics = m
    hp.updateThrottleLevel()
    hp.detectForegroundApp()
}

func (hp *HostProtection) GetStatus() HostProtectionStatus {
    hp.mu.RLock()
    defer hp.mu.RUnlock()
    return HostProtectionStatus{
        CPUPressure:   hp.currentMetrics.CPUPercent > float64(100-hp.config.ReservedCPUPercent),
        MemoryPressure: hp.currentMetrics.MemoryPercent > float64(100-hp.config.ReservedMemoryPercent),
        ThrottleLevel: hp.throttleLevel,
        ForegroundApp: hp.foregroundApp,
    }
}

func (hp *HostProtection) updateThrottleLevel() {
    // Hysteresis: only change throttle if sustained for cooldown period
    // Calculate pressure and adjust throttle level
}

func (hp *HostProtection) detectForegroundApp() {
    // Use process discovery to find foreground app
    // Windows: GetForegroundWindow + GetWindowThreadProcessId
}

func (hp *HostProtection) CanAllocateBackground(resources ResourceAllocation) bool {
    status := hp.GetStatus()
    if status.CPUPressure || status.MemoryPressure {
        return false
    }
    // Check against reserved capacity
    return true
}

func (hp *HostProtection) GetReservation() ResourceAllocation {
    // Return reserved capacity for scheduler
}
```

- [x] **Step 4: Add foreground detection to `internal/process/manager.go`** (Windows-specific)

```go
// GetForegroundProcess returns the PID of the foreground window's process
func GetForegroundProcess() (int, error) { ... }
```

- [x] **Step 5: Run tests**

Run: `go test ./internal/distribution/... -run TestHostProtection -v`
Expected: PASS

- [x] **Step 6: Commit**

```bash
git add internal/distribution/host_protection.go internal/distribution/host_protection_test.go internal/process/manager.go
git commit -m "m18: host resource protection with CPU/memory/GPU reservation and foreground detection"
```

**Verification Results:**
- `go test ./internal/distribution/... -v` ✅ PASS (22 tests)
- `go build ./...` ✅ PASS
- `go vet ./...` ✅ PASS
- `go test ./... -count=1` ✅ All tests PASS

---

## Task 4: Network Monitoring & Awareness ✅ COMPLETE

**Files:**
- Created: `internal/distribution/network.go`
- Created: `internal/distribution/network_test.go`

**Interfaces:**
- Consumes: Worker registry, gRPC connections
- Produces: `NetworkMonitor` with `RecordMeasurement()`, `GetHealth()`, `GetAllHealth()`, `EstimateTransferCost()`

- [x] **Step 1: Write failing test for network cost estimation**

```go
func TestNetworkMonitorEstimateTransfer(t *testing.T) {
    nm := NewNetworkMonitor()
    nm.RecordMeasurement("worker-1", NetworkMeasurement{
        LatencyMs: 5.0,
        BandwidthMBps: 800.0,
        Timestamp: time.Now(),
    })
    
    cost := nm.EstimateTransferCost("worker-1", 100*1024*1024) // 100MB
    assert.True(t, cost.TransferTimeSec > 0)
    assert.True(t, cost.CostScore > 0)
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `go test ./internal/distribution/... -run TestNetworkMonitorEstimateTransfer -v`
Expected: FAIL

- [x] **Step 3: Implement `internal/distribution/network.go`**

```go
type NetworkMeasurement struct {
    WorkerID       string
    LatencyMs      float64
    BandwidthMBps  float64
    PacketLossPct  float64
    Timestamp      time.Time
}

type NetworkHealth struct {
    WorkerID          string
    LatencyMs         float64
    BandwidthMBps     float64
    PacketLossPct     float64
    LastMeasurement   time.Time
    MeasurementCount  int
    IsStale           bool
}

type TransferCostEstimate struct {
    TransferTimeSec   float64
    CostScore         float64 // Lower = better
    DataSizeMB        float64
    BandwidthMBps     float64
    LatencyMs         float64
    OverheadPct       float64
}

type NetworkMonitor struct {
    mu            sync.RWMutex
    measurements  map[string][]NetworkMeasurement
    maxHistory    int
    stalenessTTL  time.Duration
    defaultLatencyMs float64
    defaultBandwidthMBps float64
}

func NewNetworkMonitor() *NetworkMonitor { ... }

func (nm *NetworkMonitor) RecordMeasurement(m NetworkMeasurement) { ... }

func (nm *NetworkMonitor) GetHealth(workerID string) *NetworkHealth { ... }

func (nm *NetworkMonitor) GetAllHealth() map[string]*NetworkHealth { ... }

func (nm *NetworkMonitor) EstimateTransferCost(workerID string, dataSizeBytes int64) TransferCostEstimate {
    health := nm.GetHealth(workerID)
    if health == nil || health.IsStale {
        // Use defaults
    }
    // Transfer time = data_size / bandwidth + latency * round_trips
    // Cost score incorporates latency, bandwidth, reliability
}

func (nm *NetworkMonitor) StartPeriodicMeasurement(coord *coordinator.Server, interval time.Duration) {
    // Periodically ping workers and measure transfer speed
}
```

- [x] **Step 4: Run tests**

Run: `go test ./internal/distribution/... -run TestNetworkMonitor -v`
Expected: PASS

- [x] **Step 5: Commit**

```bash
git add internal/distribution/network.go internal/distribution/network_test.go
git commit -m "m18: network monitoring with latency/bandwidth measurement and transfer cost estimation"
```

**Verification Results:**
- `go test ./internal/distribution/... -v` ✅ PASS (36 tests total)
- `go build ./...` ✅ PASS
- `go vet ./...` ✅ PASS
- `go test ./... -count=1` ✅ All tests PASS

---

## Task 5: Network-Aware Scheduler Integration ✅ COMPLETE

**Files:**
- Modified: `internal/coordinator/scheduler.go`
- Modified: `internal/coordinator/worker_capability.go`
- Created: `internal/coordinator/scheduler_network_test.go`

**Interfaces:**
- Consumes: `NetworkMonitor`, `HostProtection`, `WorkerCapabilityMatcher`
- Produces: Enhanced `scoreWorkerSuitability()` with network cost, `CanScheduleWithNetwork()`

- [x] **Step 1: Write failing test for network-aware scoring**

```go
func TestSchedulerNetworkAwareScoring(t *testing.T) {
    s := setupTestScheduler(t)
    
    // Worker with good resources but high latency
    worker1 := createTestWorker("worker-1", 8, 16*1024, 0)
    // Worker with fewer resources but low latency
    worker2 := createTestWorker("worker-2", 4, 8*1024, 0)
    
    nm := s.networkMonitor
    nm.RecordMeasurement("worker-1", NetworkMeasurement{LatencyMs: 50, BandwidthMBps: 100})
    nm.RecordMeasurement("worker-2", NetworkMeasurement{LatencyMs: 2, BandwidthMBps: 500})
    
    // Large data transfer should prefer worker2 despite fewer resources
    score1 := s.scoreWorkerSuitabilityForTask(worker1, "video_rendering", 100*1024*1024)
    score2 := s.scoreWorkerSuitabilityForTask(worker2, "video_rendering", 100*1024*1024)
    
    assert.Greater(t, score2.Score, score1.Score)
}
```

- [x] **Step 2: Run test to verify it fails**

Run: `go test ./internal/coordinator/... -run TestSchedulerNetworkAwareScoring -v`
Expected: FAIL

- [x] **Step 3: Modify `internal/coordinator/scheduler.go`**

```go
// Add network monitor to scheduler
type Scheduler struct {
    ...
    networkMonitor *distribution.NetworkMonitor
    hostProtection *distribution.HostProtection
}

// Modify scoreWorkerSuitability to accept dataSizeBytes parameter
func (s *Scheduler) scoreWorkerSuitability(worker *Worker, taskType string, dataSizeBytes int64) WorkerSuitability {
    // ... existing scoring ...
    
    // Add network cost factor
    if s.networkMonitor != nil && dataSizeBytes > 0 {
        cost := s.networkMonitor.EstimateTransferCost(worker.ID, dataSizeBytes)
        // Penalize score based on transfer cost
        networkPenalty := cost.CostScore * 10 // Weight factor
        score -= networkPenalty
        result.Reason += fmt.Sprintf("; network cost: %.2f", cost.CostScore)
    }
    
    // Apply host protection throttle
    if s.hostProtection != nil {
        status := s.hostProtection.GetStatus()
        if status.ThrottleLevel > 0 {
            score *= (1.0 - status.ThrottleLevel)
            result.Reason += fmt.Sprintf("; host throttle: %.0f%%", status.ThrottleLevel*100)
        }
    }
    ...
}

// Add new method for network-aware scheduling
func (s *Scheduler) CanScheduleWithNetwork(ctx context.Context, workloadType string, requirements adapter.ResourceRequirements, dataSizeBytes int64) (bool, []string, error) {
    // Check host protection
    // Check network conditions
    // Return compatible workers
}
```

- [x] **Step 4: Modify `internal/coordinator/worker_capability.go`** to expose network-aware filtering

```go
func (wcm *WorkerCapabilityMatcher) FilterCompatibleWorkersWithNetwork(
    ctx context.Context,
    requirements adapter.ResourceRequirements,
    dataSizeBytes int64,
    networkMonitor *distribution.NetworkMonitor,
) []string {
    // Filter by resources AND network cost
}
```

- [x] **Step 5: Run tests**

Run: `go test ./internal/coordinator/... -run TestSchedulerNetworkAwareScoring -v`
Expected: PASS

- [x] **Step 6: Commit**

```bash
git add internal/coordinator/scheduler.go internal/coordinator/worker_capability.go internal/coordinator/scheduler_network_test.go
git commit -m "m18: network-aware scheduler with transfer cost scoring and host protection integration"
```

**Verification Results:**
- `go test ./internal/coordinator/... -run TestSchedulerNetworkAwareScoring -v` ✅ PASS
- `go test ./internal/coordinator/... -v` ✅ PASS
- `go build ./...` ✅ PASS
- `go vet ./...` ✅ PASS
- `go test ./... -count=1` ✅ All tests PASS

---

## Task 5: Dynamic Workload Rebalancing

**Files:**
- Create: `internal/coordinator/rebalancer.go`
- Create: `internal/coordinator/rebalancer_test.go`

**Interfaces:**
- Consumes: Scheduler, WorkerRegistry, LeaseManager, TaskQueue, NetworkMonitor, HostProtection
- Produces: `Rebalancer` with `Evaluate()`, `GetPlan()`, `Execute()`

- [ ] **Step 1: Write failing test for rebalancing trigger**

```go
func TestRebalancerWorkerOverload(t *testing.T) {
    r := setupTestRebalancer(t)
    
    // Worker with high load
    overloadedWorker := createTestWorker("worker-1", 8, 16*1024, 95.0) // 95% CPU
    healthyWorker := createTestWorker("worker-2", 8, 16*1024, 20.0)
    
    plan, err := r.Evaluate(context.Background())
    assert.NoError(t, err)
    
    // Should propose moving tasks from overloaded to healthy worker
    assert.NotEmpty(t, plan.Moves)
    assert.Equal(t, "worker-1", plan.Moves[0].SourceWorkerID)
    assert.Equal(t, "worker-2", plan.Moves[0].DestWorkerID)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/coordinator/... -run TestRebalancerWorkerOverload -v`
Expected: FAIL

- [ ] **Step 3: Implement `internal/coordinator/rebalancer.go`**

```go
type RebalanceTrigger string
const (
    TriggerWorkerOverload    RebalanceTrigger = "worker_overload"
    TriggerWorkerDisconnect  RebalanceTrigger = "worker_disconnect"
    TriggerWorkerAvailable   RebalanceTrigger = "worker_available"
    TriggerNetworkDegraded   RebalanceTrigger = "network_degraded"
    TriggerHostPressure      RebalanceTrigger = "host_pressure"
    TriggerWorkerImproved    RebalanceTrigger = "worker_improved"
)

type RebalanceMove struct {
    TaskID          string
    SourceWorkerID  string
    DestWorkerID    string
    Reason          string
    EstimatedBenefit float64
    RequiresCheckpoint bool
}

type RebalancePlan struct {
    ID              string
    Trigger         RebalanceTrigger
    Moves           []RebalanceMove
    EstimatedBenefit float64
    ResourceDelta   ResourceDelta
    NetworkImpact   NetworkImpact
    SafetyChecks    []SafetyCheck
    CreatedAt       time.Time
    RequiresApproval bool
}

type Rebalancer struct {
    mu             sync.RWMutex
    server         *Server
    scheduler      *Scheduler
    networkMonitor *distribution.NetworkMonitor
    hostProtection *distribution.HostProtection
    cooldownPeriod time.Duration
    minImprovement float64
    lastRebalance  time.Time
    pendingPlan    *RebalancePlan
}

func NewRebalancer(server *Server) *Rebalancer { ... }

func (r *Rebalancer) Evaluate(ctx context.Context) (*RebalancePlan, error) {
    // 1. Check cooldown
    // 2. Check worker overload
    // 3. Check worker disconnect/reconnect
    // 4. Check network degradation
    // 5. Check host pressure
    // 6. Generate moves for checkpointable tasks only
    // 7. Validate safety (leases, fencing, no duplicate execution)
    // 8. Calculate expected benefit
    // 9. Return plan if benefit > minImprovement
}

func (r *Rebalancer) CanSafelyReassignTask(task *Task, destWorker string) (bool, string) {
    // 1. Task must be checkpointable OR retryable with idempotent handler
    // 2. Valid checkpoint must exist
    // 3. Lease must not be active (or must be expired)
    // 4. Fencing token check
    // 5. No duplicate execution possible
}

func (r *Rebalancer) ExecuteRebalance(ctx context.Context, plan *RebalancePlan) error {
    // 1. For each move:
    //    a. Wait for checkpoint or lease expiry
    //    b. Requeue task with new worker affinity
    //    c. Update lease fencing
    // 2. Record audit events
    // 3. Update metrics
}

func (r *Rebalancer) OnWorkerConditionChange(workerID string) {
    // Trigger evaluation when worker conditions change
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/coordinator/... -run TestRebalancer -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/coordinator/rebalancer.go internal/coordinator/rebalancer_test.go
git commit -m "m18: dynamic workload rebalancer with worker overload, disconnect, and network triggers"
```

---

## Task 6: Wails DTOs and Backend Bindings

**Files:**
- Modify: `internal/desktop/dto.go`
- Modify: `internal/desktop/app.go`
- Modify: `internal/desktop/service.go`

**Interfaces:**
- Consumes: Distribution engine, host protection, network monitor, rebalancer
- Produces: Wails-bound methods and DTOs for frontend

- [ ] **Step 1: Add DTOs to `internal/desktop/dto.go`**

```go
// DistributionModeDTO
type DistributionModeDTO string
const (
    ModeManualDTO    DistributionModeDTO = "manual"
    ModeAutomaticDTO DistributionModeDTO = "automatic"
    ModeHybridDTO    DistributionModeDTO = "hybrid"
)

// DistributionPolicyDTO
type DistributionPolicyDTO struct {
    ApplicationID           string                `json:"application_id"`
    Mode                    DistributionModeDTO   `json:"mode"`
    Enabled                 bool                  `json:"enabled"`
    RequireApproval         bool                  `json:"require_approval"`
    AllowedWorkloadTypes    []string              `json:"allowed_workload_types"`
    ApprovedAdapterIDs      []string              `json:"approved_adapter_ids"`
    MinCompatibilityConfidence float64            `json:"min_compatibility_confidence"`
    MinBenefitThreshold     float64               `json:"min_benefit_threshold"`
    MaxResourceAllocation   ResourceAllocationDTO `json:"max_resource_allocation"`
    NetworkConstraints      NetworkConstraintsDTO `json:"network_constraints"`
    LocalExecutionPreference bool                 `json:"local_execution_preference"`
    Priority                int                   `json:"priority"`
    CreatedAt               string                `json:"created_at"`
    UpdatedAt               string                `json:"updated_at"`
}

type ResourceAllocationDTO struct {
    CPUPercent           int   `json:"cpu_percent"`
    MemoryMB             int64 `json:"memory_mb"`
    DiskMB               int64 `json:"disk_mb"`
    GPUCount             int   `json:"gpu_count"`
    MaxConcurrentTasks   int   `json:"max_concurrent_tasks"`
}

type NetworkConstraintsDTO struct {
    MaxLatencyMs      int      `json:"max_latency_ms"`
    MinBandwidthMBps  float64  `json:"min_bandwidth_mbps"`
    AllowedWorkerIDs  []string `json:"allowed_worker_ids"`
    ExcludedWorkerIDs []string `json:"excluded_worker_ids"`
}

// DistributionDecisionDTO
type DistributionDecisionDTO struct {
    ApplicationID       string                  `json:"application_id"`
    Allowed             bool                    `json:"allowed"`
    EffectiveMode       DistributionModeDTO     `json:"effective_mode"`
    PolicyApplied       *DistributionPolicyDTO  `json:"policy_applied,omitempty"`
    CompatResult        *WorkloadCompatibilityDTO `json:"compat_result,omitempty"`
    BenefitEstimate     *OffloadBenefitEstimateDTO `json:"benefit_estimate,omitempty"`
    ResourceCheck       ResourceCheckResultDTO  `json:"resource_check"`
    NetworkCheck        NetworkCheckResultDTO   `json:"network_check"`
    RequiresApproval    bool                    `json:"requires_approval"`
    Explanation         string                  `json:"explanation"`
    Constraints         []string                `json:"constraints"`
    EvaluatedAt         string                  `json:"evaluated_at"`
}

// HostResourceProtectionDTO
type HostResourceProtectionDTO struct {
    ReservedCPUPercent    int     `json:"reserved_cpu_percent"`
    ReservedMemoryMB      int64   `json:"reserved_memory_mb"`
    ReservedGPUMB         int64   `json:"reserved_gpu_mb"`
    MaxBackgroundCPUPercent float64 `json:"max_background_cpu_percent"`
    MaxBackgroundMemoryPercent float64 `json:"max_background_memory_percent"`
    CurrentStatus         HostProtectionStatusDTO `json:"current_status"`
}

type HostProtectionStatusDTO struct {
    CPUPressure       bool    `json:"cpu_pressure"`
    MemoryPressure    bool    `json:"memory_pressure"`
    GPU Pressure      bool    `json:"gpu_pressure"`
    ForegroundApp     string  `json:"foreground_app"`
    ThrottleLevel     float64 `json:"throttle_level"`
}

// NetworkHealthDTO
type NetworkHealthDTO struct {
    WorkerID          string  `json:"worker_id"`
    LatencyMs         float64 `json:"latency_ms"`
    BandwidthMBps     float64 `json:"bandwidth_mbps"`
    PacketLossPct     float64 `json:"packet_loss_pct"`
    LastMeasurement   string  `json:"last_measurement"`
    IsStale           bool    `json:"is_stale"`
}

// RebalancerPlanDTO
type RebalancerPlanDTO struct {
    ID                string             `json:"id"`
    Trigger           string             `json:"trigger"`
    Moves             []RebalanceMoveDTO `json:"moves"`
    EstimatedBenefit  float64            `json:"estimated_benefit"`
    RequiresApproval  bool               `json:"requires_approval"`
    CreatedAt         string             `json:"created_at"`
}

type RebalanceMoveDTO struct {
    TaskID             string  `json:"task_id"`
    SourceWorkerID     string  `json:"source_worker_id"`
    DestWorkerID       string  `json:"dest_worker_id"`
    Reason             string  `json:"reason"`
    EstimatedBenefit   float64 `json:"estimated_benefit"`
    RequiresCheckpoint bool    `json:"requires_checkpoint"`
}
```

- [ ] **Step 2: Add Wails methods to `internal/desktop/app.go`**

```go
// Distribution mode
func (a *App) GetDistributionMode() DistributionModeDTO { ... }
func (a *App) SetDistributionMode(mode DistributionModeDTO) error { ... }

// Application policies
func (a *App) GetDistributionPolicies() []DistributionPolicyDTO { ... }
func (a *App) UpdateDistributionPolicy(policy DistributionPolicyDTO) error { ... }
func (a *App) DeleteDistributionPolicy(appID string) error { ... }

// Evaluation
func (a *App) EvaluateDistributionPolicy(appID string) *DistributionDecisionDTO { ... }

// Host resource protection
func (a *App) GetHostResourceProtection() *HostResourceProtectionDTO { ... }
func (a *App) UpdateHostResourceProtection(settings HostResourceProtectionDTO) error { ... }

// Network
func (a *App) GetNetworkHealth() []NetworkHealthDTO { ... }

// Rebalancing
func (a *App) GetRebalanceStatus() *RebalancerPlanDTO { ... }
func (a *App) GetRebalancePlan() *RebalancerPlanDTO { ... }
func (a *App) ApproveRebalancePlan(planID string) error { ... }
func (a *App) CancelRebalancePlan(planID string) error { ... }

// Distribution activity
func (a *App) GetDistributionActivity() []DistributionActivityDTO { ... }
```

- [ ] **Step 3: Implement service methods in `internal/desktop/service.go`**

```go
func (s *Service) GetDistributionMode() DistributionModeDTO { ... }
func (s *Service) SetDistributionMode(mode DistributionModeDTO) error { ... }
func (s *Service) GetDistributionPolicies() []DistributionPolicyDTO { ... }
func (s *Service) UpdateDistributionPolicy(policy DistributionPolicyDTO) error { ... }
func (s *Service) EvaluateDistributionPolicy(appID string) *DistributionDecisionDTO { ... }
func (s *Service) GetHostResourceProtection() *HostResourceProtectionDTO { ... }
func (s *Service) UpdateHostResourceProtection(settings HostResourceProtectionDTO) error { ... }
func (s *Service) GetNetworkHealth() []NetworkHealthDTO { ... }
func (s *Service) GetRebalanceStatus() *RebalancerPlanDTO { ... }
func (s *Service) GetRebalancePlan() *RebalancerPlanDTO { ... }
func (s *Service) ApproveRebalancePlan(planID string) error { ... }
func (s *Service) CancelRebalancePlan(planID string) error { ... }
```

- [ ] **Step 4: Regenerate Wails bindings**

Run: `wails build -platform windows -clean`

Expected: PASS (bindings generated successfully)

- [ ] **Step 5: Commit**

```bash
git add internal/desktop/dto.go internal/desktop/app.go internal/desktop/service.go desktop/frontend/wailsjs/go/desktop/App.d.ts desktop/frontend/wailsjs/go/desktop/App.js desktop/frontend/wailsjs/go/models.ts
git commit -m "m18: Wails DTOs and bindings for distribution control"
```

---

## Task 7: Frontend Distribution Control Centre

**Files:**
- Create: `desktop/frontend/src/pages/DistributionControl.tsx`
- Create: `desktop/frontend/src/components/distribution/*`
- Modify: `desktop/frontend/src/store/appStore.ts`
- Modify: `desktop/frontend/src/components/Layout.tsx`
- Modify: `desktop/frontend/src/App.tsx`

**Interfaces:**
- Consumes: Wails bindings from Task 6
- Produces: Complete Distribution Control Centre page

- [ ] **Step 1: Add store state and methods to `desktop/frontend/src/store/appStore.ts`**

```typescript
// Add to AppState
distributionMode: DistributionModeDTO
distributionPolicies: DistributionPolicyDTO[]
hostResourceProtection: HostResourceProtectionDTO | null
networkHealth: NetworkHealthDTO[]
rebalanceStatus: RebalancerPlanDTO | null
distributionActivity: DistributionActivityDTO[]

// Add methods
GetDistributionMode: () => Promise<DistributionModeDTO>
SetDistributionMode: (mode: DistributionModeDTO) => Promise<void>
GetDistributionPolicies: () => Promise<DistributionPolicyDTO[]>
UpdateDistributionPolicy: (policy: DistributionPolicyDTO) => Promise<void>
EvaluateDistributionPolicy: (appID: string) => Promise<DistributionDecisionDTO>
GetHostResourceProtection: () => Promise<HostResourceProtectionDTO>
UpdateHostResourceProtection: (settings: HostResourceProtectionDTO) => Promise<void>
GetNetworkHealth: () => Promise<NetworkHealthDTO[]>
GetRebalanceStatus: () => Promise<RebalancerPlanDTO | null>
GetRebalancePlan: () => Promise<RebalancerPlanDTO | null>
ApproveRebalancePlan: (planID: string) => Promise<void>
CancelRebalancePlan: (planID: string) => Promise<void>
GetDistributionActivity: () => Promise<DistributionActivityDTO[]>
```

- [ ] **Step 2: Create `desktop/frontend/src/pages/DistributionControl.tsx`**

Four-tab interface:
1. **Mode Selector** - Radio buttons for Manual/Automatic/Hybrid with explanations
2. **Application Policies** - Table with discovered apps, per-app mode, resource limits, approval requirements
3. **Host Resource Protection** - Sliders for CPU/RAM/GPU reservations, current usage gauges, foreground app display
4. **Network Intelligence** - Worker connectivity cards with latency/bandwidth, transfer cost estimates
5. **Distribution Activity** - Live feed of distribution decisions, pending approvals, rebalancing events
6. **Rebalancing** - Worker load visualization, proposed moves, approval dialog

- [ ] **Step 3: Add to navigation in `Layout.tsx` and `App.tsx`**

Add "Distribution Control" to View menu with appropriate icon.

- [ ] **Step 4: Verify frontend build**

Run: `cd desktop/frontend && npm run build`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add desktop/frontend/src/pages/DistributionControl.tsx desktop/frontend/src/components/distribution/ desktop/frontend/src/store/appStore.ts desktop/frontend/src/components/Layout.tsx desktop/frontend/src/App.tsx
git commit -m "m18: Distribution Control Centre frontend with mode selector, app policies, host protection, network intelligence, activity, and rebalancing"
```

---

## Task 8: Integration & Persistence

**Files:**
- Modify: `internal/desktop/service.go` (wire up distribution engine)
- Modify: `internal/coordinator/server.go` (initialize distribution components)
- Modify: `internal/desktop/config.go` (add distribution config)

**Interfaces:**
- Consumes: All previous tasks
- Produces: Fully integrated distribution system

- [ ] **Step 1: Initialize distribution components in `internal/coordinator/server.go`**

```go
// In NewServer()
s.hostProtection = distribution.NewHostProtection(distribution.DefaultHostProtectionConfig())
s.networkMonitor = distribution.NewNetworkMonitor()
s.distributionEngine = distribution.NewDistributionEngine(
    s.workerRegistry,
    s.adapterRegistry,
    s.taskQueue,
    s.leaseManager,
    s.hostProtection,
    s.networkMonitor,
)
s.rebalancer = coordinator.NewRebalancer(s)
```

- [ ] **Step 2: Wire up periodic tasks**

```go
// In server Start()
go s.distributionEngine.StartBackgroundEvaluation()
go s.networkMonitor.StartPeriodicMeasurement(s, 30*time.Second)
go s.rebalancer.StartBackgroundRebalancing()
```

- [ ] **Step 3: Add configuration**

```go
// internal/desktop/config.go
type DistributionConfig struct {
    GlobalMode                string  `json:"global_mode"`
    ReservedCPUPercent        int     `json:"reserved_cpu_percent"`
    ReservedMemoryMB          int64   `json:"reserved_memory_mb"`
    ReservedGPUMB             int64   `json:"reserved_gpu_mb"`
    MaxBackgroundCPUPercent   float64 `json:"max_background_cpu_percent"`
    MaxBackgroundMemoryPercent float64 `json:"max_background_memory_percent"`
    RebalanceCooldownSec      int     `json:"rebalance_cooldown_sec"`
    MinRebalanceImprovement   float64 `json:"min_rebalance_improvement"`
    NetworkMeasurementIntervalSec int   `json:"network_measurement_interval_sec"`
}
```

- [ ] **Step 4: Run full integration test**

Run: `go test ./tests/integration/... -v`

Expected: PASS

- [ ] **Step 5: Run full build and test suite**

Run: `go build ./... && go vet ./... && go test ./...`

Expected: PASS

- [ ] **Step 6: Full Wails build**

Run: `wails build -platform windows -clean`

Expected: PASS

- [ ] **Step 7: Commit**

```bash
git add internal/coordinator/server.go internal/desktop/service.go internal/desktop/config.go
git commit -m "m18: integrate distribution engine, host protection, network monitor, and rebalancer into coordinator and desktop"
```

---

## Task 9: Documentation

**Files:**
- Create: `docs/M18_SYSTEM_WIDE_DISTRIBUTION.md`
- Create: `docs/HOST_RESOURCE_PROTECTION.md`
- Create: `docs/NETWORK_AWARE_SCHEDULING.md`
- Modify: `docs/ROADMAP.md`
- Modify: `docs/MILESTONE_PROGRESS.md`
- Modify: `README.md`
- Modify: `CHANGELOG.md`

**Content Requirements:**

1. **M18_SYSTEM_WIDE_DISTRIBUTION.md** - Complete architecture and API documentation for distribution modes, policy engine, host protection, network-aware scheduling, rebalancing, persistence, security, APIs
2. **HOST_RESOURCE_PROTECTION.md** - CPU/memory/GPU reservations, foreground detection, thresholds, adaptive throttling, recovery
3. **NETWORK_AWARE_SCHEDULING.md** - Network measurement methodology, bandwidth/latency metrics, transfer-cost calculation, scheduler scoring, unknown/stale metrics handling
4. **ROADMAP.md** - Mark M18 complete, add M18 details to milestone table
5. **MILESTONE_PROGRESS.md** - Add M18 section with deliverables, verification, limitations
6. **README.md** - Update milestone table, feature list
7. **CHANGELOG.md** - Add M18 entry with Added/Fixed/Documentation sections

- [ ] **Step 1-7: Create/update all documentation files**

- [ ] **Step 8: Commit**

```bash
git add docs/M18_SYSTEM_WIDE_DISTRIBUTION.md docs/HOST_RESOURCE_PROTECTION.md docs/NETWORK_AWARE_SCHEDULING.md docs/ROADMAP.md docs/MILESTONE_PROGRESS.md README.md CHANGELOG.md
git commit -m "m18: documentation for system-wide distribution modes, host protection, network-aware scheduling, and rebalancing"
```

---

## Task 10: Final Verification & GitHub Sync

**Files:** All project files

- [ ] **Step 1: Run complete test suite**

Run: `go test ./... -count=1`
Expected: All PASS

- [ ] **Step 2: Run all quality checks**

Run: `go build ./... && go vet ./...`
Expected: PASS

Run: `cd desktop/frontend && npm run build`
Expected: PASS

Run: `wails build -platform windows -clean`
Expected: PASS (full build with bindings)

- [ ] **Step 3: Verify git status**

Run: `git status`
Expected: Only intended files staged

- [ ] **Step 4: Create final commit**

```bash
git commit -m "feat(m18): implement system-wide distribution modes and intelligent rebalancing

- Distribution Policy Engine: Manual/Automatic/Hybrid modes with per-application policies, approval workflows, resource limits, and network constraints
- Host Resource Protection: CPU/memory/GPU reservations, foreground app detection, adaptive throttling with hysteresis
- Network-Aware Scheduling: Latency/bandwidth measurement, transfer cost estimation, scheduler scoring integration
- Dynamic Rebalancing: Worker overload/disconnect/network degradation triggers, checkpoint-safe task migration, lease/fencing safety
- Wails Bindings & Frontend: Distribution Control Centre with 6 sections (Mode, Policies, Host Protection, Network, Activity, Rebalancing)
- Persistence: SQLite schema for policies, audit trail for decisions
- Documentation: M18_SYSTEM_WIDE_DISTRIBUTION.md, HOST_RESOURCE_PROTECTION.md, NETWORK_AWARE_SCHEDULING.md, updated ROADMAP/MILESTONE_PROGRESS/README/CHANGELOG
- All Go tests, vet, build pass; Frontend TypeScript/Vite build pass; Full Wails build with bindings pass"
```

- [ ] **Step 5: Push to GitHub**

Run: `git push origin master`
Expected: Success

- [ ] **Step 6: Verify remote**

Run: `git ls-remote origin master`
Expected: Commit SHA matches local

---

## Execution Order Summary

| Phase | Tasks | Dependencies |
|-------|-------|--------------|
| 1. Foundation | 1 (Types/Persistence) | M17 baseline |
| 2. Core Engine | 2 (Policy Engine) | Task 1 |
| 3. Host Protection | 3 (Host Protection) | Task 1 |
| 4. Network | 4 (Network Monitor) | Task 1 |
| 5. Scheduler Integration | 5 (Network-Aware Scheduler) | Tasks 3, 4 |
| 6. Rebalancing | 6 (Rebalancer) | Tasks 3, 4, 5 |
| 7. Wails Bindings | 7 (DTOs + Backend) | Tasks 1-6 |
| 8. Frontend | 8 (Distribution Control Centre) | Task 7 |
| 8. Integration | 9 (Full Integration) | Tasks 1-8 |
| 9. Documentation | 10 (Docs) | Tasks 1-9 |
| 10. Verification | 11 (Final Verification) | All tasks |

---

## Self-Review Checklist

- [ ] All M18 objectives from master prompt covered
- [ ] No arbitrary process injection or transparent Windows app offloading
- [ ] Only supported adapters can be distributed
- [ ] M13 security preserved (TLS/mTLS, RBAC, adapter trust)
- [ ] M17 compatibility/intelligence reused, not duplicated
- [ ] Build-mode detection fix preserved for Wails bindings
- [ ] All global constraints addressed
- [ ] Review Focus items have corresponding tests
- [ ] Type consistency across tasks verified
- [ ] Plan length proportional to spec (not a transcript)

---

**Plan saved to:** `docs/superpowers/plans/2026-12-14-m18-system-wide-distribution.md`