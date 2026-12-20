# NEURON Scheduling System

## Overview

NEURON implements a sophisticated scheduling system that supports multiple policies for distributing computational tasks across worker nodes. The scheduler operates on a **worker-pull** model: workers request tasks via `LeaseTask`, and the coordinator selects the most appropriate task based on the configured scheduling policy.

## Scheduling Policies

### 1. Priority FIFO (`priority_fifo`)

The legacy scheduling policy. Tasks are ordered by:
1. Priority (higher first, range 0-10)
2. Creation time (older first)
3. Task ID (lexicographic tiebreaker)

This policy is simple and predictable but can lead to starvation of lower-priority jobs.

### 2. Weighted Fair-Share (`fair_share`)

The advanced scheduling policy implementing Deficit Round Robin-inspired fair queuing with virtual runtime tracking.

#### Core Concepts

**Share Weight (1-10)**
- Each job is assigned a `share_weight` (default: 1, max: 10)
- Weight determines the job's relative share of scheduling opportunities
- A job with weight 2 receives approximately 2x the tasks of a job with weight 1

**Virtual Runtime**
- Tracks the "service received" by each job, normalized by its weight
- Increment per scheduled task: `base_quantum * max_weight / share_weight`
- Jobs with lower virtual runtime are scheduled first (they've received less service relative to their weight)

**Effective Priority**
- Base priority (0-10) + priority aging bonus
- Capped at 10
- Scheduling first selects jobs with highest effective priority, then uses virtual runtime as tiebreaker within the same priority level

#### Algorithm

```
1. Collect all queued tasks compatible with worker capabilities
2. Group tasks by job
3. Find max effective priority among jobs with queued tasks
4. Filter to jobs at max effective priority
5. Among those, select job with lowest virtual runtime
6. Return oldest task from that job
7. Increment job's virtual runtime and update LastScheduledAt
8. Persist fair-share state to database
```

### Priority Aging

Prevents starvation of lower-priority jobs:

- `effective_priority = min(base_priority + eligible_wait_intervals, 10)`
- `eligible_wait_intervals = floor((now - last_service_time) / aging_interval)`
- `last_service_time` = `LastScheduledAt` (or `CreatedAt` if never scheduled)
- Runs every `PriorityAgingInterval` (default: 30 seconds)
- Resets when job receives a task (LastScheduledAt updated)
- Only applies to `QUEUED` and `RUNNING` jobs

## Resource-Aware Scheduling

When `EnableResourceScoring = true`, the scheduler evaluates worker suitability for each task type.

### Worker Suitability Scoring (0-100)

Factors (weights in parentheses):
1. **Available slots** (up to +20): More free slots = higher score
2. **CPU utilization** (up to +15): Lower utilization = higher score (unknown = -5)
3. **Memory utilization** (up to +10): Lower utilization = higher score (unknown = -3)
4. **CPU cores** (up to +10): More cores = higher score for CPU-intensive tasks

### Task-Type Awareness

- **Monte Carlo Pi**: CPU-intensive, benefits from high core count and low CPU utilization
- **Mandelbrot**: CPU-intensive, memory scales with tile size

### Eligibility vs Preference

- **Hard eligibility** (worker rejected if):
  - Not ONLINE
  - No available capacity (slots - reservations â‰¤ 0)
  - Stale heartbeat (> WorkerHeartbeatStale)
  - CPU utilization > MaxWorkerCPUUtil (when telemetry available)
  - Memory utilization > MaxWorkerMemoryUtil (when telemetry available)

- **Soft preference** (scoring):
  - Workers with better resource profiles get higher scores
  - Used as tiebreaker in fair-share and priority-FIFO-with-resource modes

## Worker Capacity Accounting

### Reservation System

To prevent over-assignment, the coordinator uses a **lease-specific reservation** system:

1. **Anonymous Reservation**: When worker requests task, reserve 1 slot anonymously
2. **Lease Creation**: Create lease with unique LeaseID
3. **Convert Reservation**: Convert anonymous â†’ lease-specific reservation
4. **On Completion/Failure/Cancellation**: Release lease-specific reservation
5. **On Heartbeat**: Reconcile reservations with worker-reported active leases

### Heartbeat Reconciliation

Workers report `AvailableSlots = MaxConcurrentTasks - ActiveTasks` in heartbeats.
This already accounts for running tasks. The coordinator's `Reservations` map tracks
leases granted but not yet reported in a heartbeat (in-flight leases).

```
AvailableCapacity = Worker.AvailableSlots - len(Worker.Reservations)
```

When heartbeat arrives:
- Update `AvailableSlots` from worker report
- Reconcile `Reservations`: remove entries for leases worker confirms active
- This prevents double-counting (worker counts it in AvailableSlots, coordinator would also count in Reservations)

### Guarantees

- No worker assigned more tasks than `MaxConcurrentTasks`
- Each active task counted exactly once (either in worker's AvailableSlots or coordinator's Reservations)
- Reservations released on: task completion, task failure, task cancellation, lease expiry, worker unregistration, requeue
- Coordinator restart safe: reservations rebuilt from persisted leases

## Configuration

```go
Config{
    // Scheduling
    SchedulingPolicy:       "fair_share" | "priority_fifo",
    PriorityAgingInterval:  30 * time.Second,
    DefaultShareWeight:     1,
    MaxShareWeight:         10,
    MaxWorkerCPUUtil:       90.0,    // percent
    MaxWorkerMemoryUtil:    90.0,    // percent
    WorkerHeartbeatStale:   30 * time.Second,
    EnableResourceScoring:  false,
}
```

## Persistence

Fair-share state persisted on every task assignment:
- `VirtualRuntime` (int64, nanoseconds)
- `LastScheduledAt` (timestamp)
- `EffectivePriority` (int, 0-10)
- `ShareWeight` (int, 1-10)

These survive coordinator restarts and are reloaded on startup.

## Known Limitations

1. **Task-count fairness, not CPU-time fairness**: Virtual runtime increments per task, not per CPU-second. Long-running tasks consume more resources but count as one scheduling unit.

2. **No global optimal assignment**: Worker-pull model means scheduler only scores the requesting worker, not all workers globally.

3. **Priority aging only during fair-share**: Aging only runs when `SchedulingPolicy == fair_share`.

4. **Missing telemetry handling**: Unknown CPU/memory utilization (-1) incurs small score penalty but doesn't block eligibility.

5. **Single-queue per coordinator**: No hierarchical fair queuing or per-user isolation.

## API Integration

### Job Creation (POST /api/jobs)

```json
{
  "job_type": "monte_carlo_pi",
  "config": {
    "samples": 30000000,
    "priority": 5,
    "share_weight": 2
  },
  "task_batch_size": 1000000
}
```

### Job Status Response

```json
{
  "job_id": "...",
  "priority": 5,
  "effective_priority": 7,
  "share_weight": 2,
  "virtual_runtime": 1234567890,
  "last_scheduled_at": 1699999999999,
  "queue_wait_ms": 45000,
  ...
}
```

### Worker Status Response

```json
{
  "worker_id": "...",
  "available_slots": 3,
  "max_concurrent_tasks": 4,
  "cpu_utilization": 45.2,
  "memory_utilization": 62.1,
  "active_tasks": 1,
  ...
}
```

## Testing

Key test scenarios in `tests/unit/scheduler_fairshare_test.go`:

- `TestFairShareSchedulingEqualWeights`: Two jobs, weight 1 each â†’ ~equal distribution
- `TestFairShareSchedulingWeightedWeights`: Jobs weight 1, 1, 2 â†’ weight-2 job gets ~2x tasks
- `TestPriorityAging`: Low-priority job ages up over time
- `TestPriorityCapAtTen`: Priority caps at 10
- `TestFairShareVirtualRuntimeUpdates`: VR increases on each schedule
- `TestFairShareWithCompletedJobs`: Completed jobs don't compete

Run with:
```bash
go test ./tests/unit/... -run "TestFairShare|TestPriority" -v
```
