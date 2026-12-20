# Host Resource Protection

**Milestone:** M18 â€” System-wide Distribution  
**Status:** Complete  
**Primary implementation:** `internal/distribution/host_protection.go`, `host_protection_windows.go`, `metrics.go`

---

## 1. Purpose

Host resource protection keeps the desktop responsive while NEURON distributes background work. It reserves capacity for the user's foreground applications, detects when the host is under pressure, and produces an adaptive throttle level that the scheduler uses when scoring the bundled host worker.

The protection is deliberately **soft**: it changes scheduling decisions and can defer local work, but M18 does not impose OS-level CPU affinity, cgroups, or hard memory limits.

---

## 2. Configuration

`HostProtectionConfig` (JSON persisted inside the `distribution_settings` runtime record):

| Field | Default | Bounds / behaviour |
|---|---|---|
| `reserved_cpu_percent` | `30` | Clamped to 0â€“100. |
| `reserved_memory_mb` | `2048` | Clamped to â‰¥ 0. |
| `reserved_gpu_mb` | `1024` | Clamped to â‰¥ 0. |
| `max_background_cpu_percent` | `50` | Clamped to 0â€“100; 0 is replaced with the default. |
| `max_background_memory_percent` | `60` | Clamped to 0â€“100; 0 is replaced with the default. |
| `foreground_threshold_cpu` | `10.0` | Non-positive/NaN/Inf replaced with the default. |
| `foreground_threshold_mem` | `5.0` | Non-positive/NaN/Inf replaced with the default. |
| `throttle_cooldown_sec` | `30` | Non-positive replaced with the default. |
| `min_throttle_level` | `0.0` | Clamped to 0â€“1. |
| `max_throttle_level` | `1.0` | Clamped to 0â€“1; 0 replaced with default; raised to at least `min`. |

Settings are sanitized in three places: construction, settings load/save, and `UpdateConfig`. The UI cannot persist NaN, Inf, negative reservations, inverted throttle bounds, or zero-length config values.

---

## 3. Metrics collection

`CollectSystemMetrics()` returns:

```go
interfaces.SystemMetrics{
    CPUPercent:    <gopsutil host CPU %>,
    MemoryPercent: <gopsutil used memory %>,
    GPUPercent:    -1, // not sampled in M18
}
```

Rules:

- Failed probes stay `-1` (unavailable), never `0`, so a failed probe is not mistaken for an idle host.
- `UpdateMetrics` preserves `-1` and clamps all other values to `0â€“100`.
- NaN and Â±Inf become `-1`.
- The desktop runtime calls `UpdateMetrics` immediately on startup and every 5 seconds thereafter.

GPU telemetry is not wired yet. Reporting `-1` keeps the UI honest and prevents a fabricated GPU pressure signal.

---

## 4. Pressure thresholds

### CPU

```
cpuThreshold = 100 - reservedCPUPercent
CPU pressure when currentCPU > cpuThreshold
```

With the default 30% reservation, CPU pressure begins above 70% utilization.

### Memory

Memory reserves a fixed block, then allows a percentage of what remains for background work:

```
availableForBackground = (totalMemoryMB - reservedMemoryMB) * maxBackgroundMemoryPercent / 100
totalUsable            = reservedMemoryMB + availableForBackground
threshold              = totalUsable / totalMemoryMB * 100
Memory pressure when currentMemory > threshold
```

This means a larger reserved block or a lower background allowance lowers the utilization at which memory pressure is reported.

### GPU

```
GPU pressure when currentGPU > 80%
```

GPU pressure is inactive while GPU utilization is unavailable (`-1`).

---

## 5. Adaptive throttling

The throttle is a value in `[minThrottleLevel, maxThrottleLevel]` (default `0.0â€“1.0`).

Pressure is normalized to 0â€“1:

```
cpuPressure = clamp((currentCPU - cpuThreshold) / (100 - cpuThreshold), 0, 1)
memPressure = clamp((currentMemory - memThreshold) / (100 - memThreshold), 0, 1)
gpuPressure = clamp((currentGPU - 80) / 20, 0, 1)

overallPressure = max(cpuPressure, memPressure, gpuPressure)
targetThrottle  = minLevel + overallPressure * (maxLevel - minLevel)
```

### Hysteresis

- **Increase** is applied immediately. Rising pressure must be able to protect the user without delay.
- **Decrease** is applied only after `throttle_cooldown_sec` has elapsed since the last change.
- Updating the config clamps the current throttle into the new bounds and recalculates it.

This avoids rapid throttle oscillation when utilization hovers around a threshold.

---

## 6. Background allocation checks

`CanAllocateBackground(resources)`:

1. Rejects if CPU, memory, or GPU pressure is active.
2. Rejects if requested CPU exceeds `(100 - reservedCPU) * maxBackgroundCPU / 100`.
3. Rejects if requested memory exceeds `(totalMemory - reservedMemory) * maxBackgroundMemory / 100`.
4. Otherwise allows the allocation.

`GetReservation()` exposes the reserved capacity used by scheduling:

```go
ResourceAllocation{
    CPUPercent:         reservedCPUPercent,
    MemoryMB:           reservedMemoryMB,
    DiskMB:             10240,
    GPUCount:           0,
    MaxConcurrentTasks: 2,
}
```

---

## 7. Foreground application detection

On Windows, `detectForegroundAppWindows` uses:

1. `GetForegroundWindow`
2. `GetWindowThreadProcessId`
3. `OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION)`
4. `GetModuleFileNameExW`

The executable name is extracted from the full path and exposed as `ForegroundApp`. Detection runs after every metrics update. On non-Windows builds the field remains empty because no equivalent portable API is used in M18.

The foreground application name is informational in M18. Pressure is currently driven by measured utilization, not by a process-name allow/deny list.

---

## 8. Scheduler integration

The scheduler applies host protection **only to the bundled host worker** identified by `LocalWorkerID = "host-worker"`:

```go
if worker.ID == LocalWorkerID && throttle > 0 {
    score *= 1.0 - throttle
}
```

Remote workers are never penalized for the local user's desktop activity.

`CanScheduleWithNetwork` also removes the local worker from the eligible list when `CanAllocateBackground` rejects the requested resources. Remote workers remain eligible.

---

## 9. Rebalancer integration

When host protection reports CPU, memory, or GPU pressure, the rebalancer evaluates host pressure:

- Groups workers by hostname.
- Detects workers on a pressured host with CPU or memory above 80%.
- Finds online workers with free slots on other hosts.
- Proposes moving checkpointed, non-actively-leased tasks away from the pressured host.

The local host-worker identity is used for scheduler scoring; host-pressure rebalancing works from worker hostnames so it can also cover workers co-located on the same physical machine.

---

## 10. Desktop API and UI

| API | Purpose |
|---|---|
| `GetHostResourceProtection()` | Returns settings, live metrics, system info, pressure flags, throttle, and foreground app. |
| `UpdateHostResourceProtection(dto)` | Applies and persists reservations/background caps. |

The **Host Resource Protection** section of the Distribution Control Centre shows editable reservations, CPU/memory bars, throttle percentage, foreground app, and pressure badges. It refreshes with the rest of the live distribution data every 15 seconds.

---

## 11. Lifecycle

- Constructed once at `desktop.NewService` via `initDistribution`.
- Shared by the distribution engine, scheduler, and rebalancer.
- Metrics are pushed by the desktop runtime loop (5 s), not by the protection object itself.
- `Shutdown` stops the metrics loop before the coordinator and database close.

---

## 12. Limitations

- No hard OS-level enforcement; throttling is scheduling pressure only.
- GPU makeup (utilization/VRAM) is not sampled; GPU pressure requires a future telemetry source.
- Foreground detection is Windows-only and reports the executable name, not a rich window title.
- Foreground thresholds are configuration placeholders; current pressure detection uses utilization thresholds.
- Disk reservation is a static value (10 GB) and is not measured against free space.

---

## 13. Tests

`internal/distribution/host_protection_test.go` and `settings_test.go` cover:

- CPU, memory, and GPU pressure transitions
- no-pressure state
- throttle hysteresis and cooldown
- throttle bounds and invalid thresholds
- background allocation allow/deny
- reservation values
- foreground detection helper
- config defaults and sanitization
- metrics sanitization for NaN/Inf
- concurrent access
- interface compliance

