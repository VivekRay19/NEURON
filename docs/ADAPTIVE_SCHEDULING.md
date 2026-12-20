# NEURON Adaptive Scheduling

## Overview

This document describes the evolution of NEURON scheduling from the current M9 implementation toward the long-term adaptive scheduling vision supporting manual, automatic, and hybrid distribution modes with host resource protection.

---

## Current Implementation (M9 - Complete)

### Scheduling Policies

| Policy | Description | Configuration |
|--------|-------------|---------------|
| `priority_fifo` | Legacy priority-aware FIFO | Default |
| `fair_share` | Weighted Deficit Round Robin | `SchedulingPolicy: "fair_share"` |

### Fair-Share Scheduling (Implemented)

**Algorithm:** Weighted Deficit Round Robin with Virtual Runtime

```
Virtual Runtime Increment = base_quantum * max_weight / share_weight
```

- `base_quantum`: 1,000,000 ns (1 ms)
- `max_weight`: 10 (configurable)
- `share_weight`: 1-10 per job (default 1)

**Selection Order:**
1. Highest effective priority
2. Lowest virtual runtime (least service received relative to weight)
3. Oldest task creation time (tiebreaker)

### Priority Aging (Implemented)

```
effective_priority = min(base_priority + eligible_wait_intervals, 10)
eligible_wait_intervals = floor((now - last_service_time) / aging_interval)
```

- Only counts newly-elapsed intervals since last service (not double-counting)
- `last_service_time` = `LastScheduledAt` or `CreatedAt`
- Runs every `PriorityAgingInterval` (default 30s)
- Only applies when `SchedulingPolicy == fair_share`

### Resource-Aware Matching (Implemented)

**Worker Suitability Score (0-100):**

| Factor | Weight | Calculation |
|--------|--------|-------------|
| Available slots | +20 max | `min(slots * 5, 20)` |
| CPU utilization | +15 max | `(100 - cpu%) / 100 * 15` (unknown = -5) |
| Memory utilization | +10 max | `(100 - mem%) / 100 * 10` (unknown = -3) |
| CPU cores | +10 max | `cores / 64 * 10` (normalized to 64 cores) |

**Hard Eligibility (reject if exceeded):**
- CPU utilization > `MaxWorkerCPUUtil` (default 90%)
- Memory utilization > `MaxWorkerMemoryUtil` (default 90%)
- Stale heartbeat > `WorkerHeartbeatStale` (default 30s)
- No available capacity

**Usage:**
- Fair-share: suitability as tiebreaker within same priority/virtual runtime
- Priority-FIFO with resource scoring: suitability as secondary sort key

### Lease-Specific Slot Reservations (Implemented)

- Anonymous reservation on `LeaseTask()` request
- Converted to lease-specific reservation after lease creation
- Heartbeat reconciliation: worker-reported active leases remove matching reservations
- `AvailableCapacity = AvailableSlots - len(Reservations)`
- Prevents double-counting (worker counts in AvailableSlots, coordinator in Reservations)

---

## Future Evolution: Adaptive Scheduling

### Goals

1. **Host Resource Protection** â€” Reserve capacity for foreground applications
2. **Network Cost Awareness** â€” Account for data transfer overhead
3. **GPU-Aware Scheduling** â€” Match GPU tasks to GPU workers
4. **Manual/Hybrid Allocation** â€” User-directed + automatic rebalancing
5. **Measured Performance Feedback** â€” Learn from actual task durations

---

## Layer 4 Architecture: Adaptive Scheduling

### 4.1 Computer Hardware Capability

```go
type HardwareCapabilities struct {
    CPUCores          int
    CPUMHz            int
    CPUFeatures       []string      // avx2, avx512f, neon, etc.
    MemoryBytes       int64
    GPUDevices        []GPUDevice
    NetworkBandwidth  int64         // Mbps to coordinator
    StorageType       string        // "nvme", "ssd", "hdd"
}
```

**Scheduler Usage:**
- Match task CPU feature requirements to worker capabilities
- Prefer workers with required GPU compute APIs (CUDA, OpenCL, Vulkan)
- Account for memory bandwidth for memory-intensive tasks

### 4.2 Current CPU and Memory Utilization

**Current (M9):** Heartbeat reports `cpu_utilization` and `memory_utilization` (0-100, -1 unknown)

**Future Enhancements:**
- Per-core utilization for NUMA-aware scheduling
- Memory pressure detection (page faults, swap activity)
- Thermal throttling awareness

### 4.3 Available GPU Resources

```go
type GPUDevice struct {
    Name        string
    Vendor      string        // "nvidia", "amd", "intel"
    VRAMBytes   int64
    ComputeAPIs []string      // "cuda", "opencl", "vulkan", "metal", "level_zero"
    Utilization float64       // 0-100%
    Temperature int           // Celsius
    PowerWatts  int
}
```

**Planned Scheduling:**
- Match CUDA tasks to NVIDIA GPUs with sufficient VRAM
- Prefer GPUs with lower utilization
- Track GPU memory fragmentation

### 4.4 Worker Performance History

```go
type WorkerPerformance struct {
    WorkerID            string
    TaskType            string
    CompletedCount      int64
    FailedCount         int64
    AvgDurationMs       float64
    StdDevDurationMs    float64
    AvgCheckpointFreq   float64     // checkpoints per task
    LastUpdated         time.Time
}
```

**Usage:**
- Predict task duration per worker
- Detect degraded workers (increasing duration)
- Prefer reliable workers for critical tasks

### 4.5 Task Execution Duration

```go
type TaskDurationEstimate struct {
    TaskType        string
    InputSize       int64
    P50DurationMs   float64
    P95DurationMs   float64
    Samples         int64
}
```

**Usage:**
- Estimate job completion time
- Detect stragglers early
- Rebalance long-running tasks

### 4.6 Manual Workload Percentages

**User Configuration:**
```go
type ManualAllocation struct {
    ApplicationID   string
    WorkerID        string
    Percentage      int           // 0-100, portion of worker capacity
    Priority        int           // Override default priority
}
```

**Scheduler Behavior:**
- Reserve `Percentage` of worker slots for specified application
- Remaining capacity goes to automatic pool
- Manual allocations cannot be preempted by automatic tasks

### 4.7 Automatic Allocation

**Algorithm:**
1. Collect all queued tasks from automatic pool
2. Score each worker for each task (suitability + estimated duration)
3. Assign to maximize throughput / minimize completion time
4. Respect manual allocation reservations

### 4.8 Hybrid Allocation

**Algorithm:**
1. Satisfy all manual allocations first
2. Distribute remaining capacity via automatic allocation
3. Allow manual override of automatic decisions
4. Dynamic rebalancing when worker conditions change

### 4.9 Host Interactive Performance Protection

**Problem:** Background distributed work degrades foreground application responsiveness.

**Solution:**
```go
type HostProtectionConfig struct {
    ReserveCPUPercent       int     // e.g., 20% always reserved
    ReserveMemoryPercent    int     // e.g., 15% always reserved
    ForegroundProcessNames  []string
    ThrottleOnForeground    bool
    MinWorkerSlots          int     // never go below this
}
```

**Implementation:**
- Monitor foreground process CPU/memory
- Reduce `MaxConcurrentTasks` reported to coordinator when foreground active
- Coordinator sees reduced `AvailableSlots`, schedules fewer tasks

### 4.9 Network Transfer Costs

```go
type NetworkCost struct {
    WorkerID           string
    BandwidthMbps      int64
    LatencyMs          int64
    TransferCostPerMB  float64     // estimated ms per MB
}
```

**Scheduler Usage:**
- For tasks with large inputs/outputs, prefer workers with lower transfer cost
- `TotalCost = ComputeCost + NetworkCost`
- May prefer slightly slower compute if network much faster

### 4.10 Workload Compatibility

```go
type WorkloadRequirements struct {
    TaskType            string
    RequiredCPUFeatures []string
    MinMemoryBytes      int64
    RequiredGPU         *GPURequirement
    InputSizeBytes      int64
    OutputSizeBytes     int64
    Checkpointable      bool
}

type GPURequirement struct {
    ComputeAPIs    []string
    MinVRAMBytes   int64
}
```

**Scheduler Behavior:**
- Only consider compatible workers
- If no compatible workers: task stays queued with reason
- Compatibility checked at task generation and lease time

---

## Configuration

```go
type SchedulingConfig struct {
    // Policy
    Policy                  string        // "priority_fifo" | "fair_share" | "adaptive"
    
    // Fair-share
    DefaultShareWeight      int           // 1-10
    MaxShareWeight          int           // 10
    PriorityAgingInterval   time.Duration // default 30s
    
    // Resource limits
    MaxWorkerCPUUtil        float64       // 0-100, default 90
    MaxWorkerMemoryUtil     float64       // 0-100, default 90
    WorkerHeartbeatStale    time.Duration // default 30s
    
    // Resource scoring
    EnableResourceScoring   bool          // default false
    
    // Host protection (planned)
    HostProtection          HostProtectionConfig
    
    // Network (planned)
    NetworkCostAwareness    bool
    
    // GPU (planned)
    GPUAwareScheduling      bool
}
```

---

## Monitoring and Metrics

### Scheduler Metrics

| Metric | Description |
|--------|-------------|
| `scheduler.queue_depth` | Tasks waiting per job |
| `scheduler.assignment_latency_ms` | Time from LeaseTask to task dispatch |
| `scheduler.fairness_index` | Jain's fairness index across jobs |
| `scheduler.priority_distribution` | Histogram of effective priorities |
| `worker.suitability_score` | Score per worker per task type |
| `scheduler.rebalance_count` | Automatic rebalancing events |

### Dashboard Display

- Per-job: priority, effective priority, share weight, virtual runtime, queue wait
- Per-worker: suitability score breakdown, current utilization, assigned tasks
- Cluster: fairness index, scheduling policy, resource utilization heatmap

---

## Migration Path

| Phase | Features | Milestone |
|-------|----------|-----------|
| 1 | Fair-share, priority aging, resource scoring | M9 âœ… |
| 2 | Lease-specific reservations, heartbeat reconciliation | M10 âœ… |
| 3 | Host protection, manual allocations | M11 |
| 4 | GPU-aware scheduling, network cost awareness | M12 |
| 5 | Performance history, adaptive rebalancing | M13+ |

---

*See also: `docs/ARCHITECTURE.md` (Layer 4), `docs/WORKLOAD_ARCHITECTURE.md` (task execution), `docs/ROADMAP.md` (milestone timeline)*
