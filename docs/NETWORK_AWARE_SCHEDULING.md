# Network-Aware Scheduling

**Milestone:** M18 â€” System-wide Distribution  
**Status:** Complete  
**Primary implementation:** `internal/distribution/network.go`, `internal/coordinator/scheduler.go`, `internal/coordinator/worker_capability.go`

---

## 1. Purpose

Transferring work to a worker is only worthwhile if the link is fast and reliable enough. M18 adds a network model that:

- measures/records per-worker latency, bandwidth, and packet loss;
- aggregates recent measurements with recency weighting and staleness detection;
- estimates transfer time and a normalized cost score for a payload size;
- feeds that cost into scheduler worker scoring and compatible-worker ordering;
- excludes clearly unhealthy links while tolerating unknown links;
- drives the rebalancer's network-degradation trigger.

---

## 2. Measurement model

`NetworkMeasurement`:

| Field | Unit |
|---|---|
| `WorkerID` | worker identity |
| `LatencyMs` | milliseconds |
| `BandwidthMBps` | megabytes per second |
| `PacketLossPct` | 0â€“100 |
| `Timestamp` | measurement time |

`NetworkMonitorImpl` keeps up to **100** measurements per worker, a **5-minute** staleness TTL, and conservative defaults for unknown or stale links:

| Default | Value |
|---|---|
| Latency | 50 ms |
| Bandwidth | 100 MB/s |
| Packet loss | 0% |

### Validation

`RecordMeasurement` ignores invalid input:

- empty worker ID;
- NaN/Inf or negative latency;
- NaN/Inf, zero, or negative bandwidth.

Packet loss is clamped to 0â€“100; missing timestamps are filled with the current time. This prevents corrupt measurements from poisoning scoring.

### Aggregation

`GetHealth(workerID)` returns nil when no measurements exist. Otherwise:

- latency, bandwidth, and packet loss are weighted averages; newer measurements receive linearly higher weight (1.0 for oldest up to 2.0 for newest);
- `IsStale` is true when the latest measurement is older than the staleness TTL;
- measurement count and latest timestamp are reported.

### Periodic measurement lifecycle

`StartPeriodicMeasurement(provider, interval)` starts one background loop (default interval 30 s when non-positive):

- measures immediately so the first UI render has data;
- then measures all online workers on each interval;
- calling it again while running updates the provider without starting a second loop;
- `StopPeriodicMeasurement` closes the loop and waits for it to exit.

The desktop runtime injects `coordinator.NewWorkerProvider(coordinator.WorkerRegistry())` and stops the loop during shutdown before the coordinator closes.

> **Implementation note:** In M18, the periodic loop derives conservative latency/bandwidth/loss values from worker-reported CPU load with jitter rather than issuing active gRPC RTT probes. Real probe results can be supplied directly through `RecordMeasurement`; active network benchmarking is a tracked limitation.

---

## 3. Transfer-cost estimation

`EstimateTransferCost(workerID, dataSizeBytes)` uses health data when fresh, otherwise defaults with a **1.5Ã— cost penalty**.

Let:

```
dataMB          = dataSizeBytes / (1024 * 1024)
roundTrips      = 1 + dataMB / 100
latencySec      = latencyMs * roundTrips / 1000
overheadPct     = min(packetLossPct * 2, 50)
effectiveBW     = max(bandwidthMBps * (1 - overheadPct/100), 0.1)
transferTimeSec = dataMB / effectiveBW + latencySec

baseTime        = 100MB / 100MBps + 50ms * 2 / 1000 = 1.1 s
costScore       = (transferTimeSec / baseTime) * (1 + packetLossPct / 10)
costScore      *= 1.5 when using defaults/stale data
```

The result includes transfer time, cost score, payload size, effective bandwidth/latency, and overhead percentage. Lower cost scores are better.

Behavioural consequences:

- Large payloads are dominated by bandwidth; small payloads are sensitive to latency.
- Packet loss both reduces effective bandwidth and multiplies the cost score.
- Unknown/stale workers are not excluded, but rank worse than healthy measured links.

---

## 4. Scheduler worker scoring

`Scheduler.scoreWorkerSuitability(worker, taskType, dataSizeBytes)` starts from a neutral **50** and adds resource factors:

- available slots (up to +20)
- low CPU utilization (up to +15, with a small penalty above 80%)
- low memory utilization (up to +10, with a small penalty above 90%)
- CPU cores (up to +10 for CPU-oriented work)

When a network monitor and a positive payload size are present:

```
penalty = min(costScore * 10, 40)
score  -= penalty
```

When the worker is the bundled host worker and host protection reports throttle `t`:

```
score *= (1 - t)
```

Remote workers are not throttled by local desktop activity. The final score is clamped to `[0, 100]`.

---

## 5. Compatible-worker ordering

`WorkerCapabilityMatcher.FilterCompatibleWorkersWithNetwork(ctx, requirements, dataSizeBytes, monitor)`:

1. Gets M17 capability-compatible workers.
2. If no monitor, no payload, or fewer than two candidates, returns the original list.
3. For each candidate:
   - excludes a link with fresh health showing latency **> 500 ms** or packet loss **> 20%**;
   - estimates transfer cost and excludes NaN/Inf or cost **> 100**.
4. Sorts remaining workers by ascending cost, breaking ties by worker ID.

Unknown/stale links use defaults and are kept unless their default-derived cost exceeds the ceiling.

`Scheduler.CanScheduleWithNetwork` uses this ordering, then applies host protection: if background allocation is denied, the local host worker is removed while remote workers stay eligible. It returns whether any worker remains and the ordered list.

---

## 6. Rebalancer network trigger

`checkNetworkDegradation` treats a worker as degraded when:

- its measurement is stale, or
- latency exceeds **100 ms**, or
- packet loss exceeds **5%**.

For degraded workers with checkpointed, non-actively-leased tasks, the rebalancer selects another online worker with:

- available slots; and
- fresh health measurements.

It picks the destination with the lowest estimated transfer cost for the task payload. If no measured healthy destination exists, no move is proposed. Plans still pass through the normal checkpoint, lease, and approval safety checks.

---

## 7. Unknown and stale metrics policy

| Situation | Scheduler ranking | Compatible-worker filter | Rebalancer destination |
|---|---|---|---|
| Fresh measurement | Cost penalty from actual values | Excluded only if extreme (>500 ms, >20% loss, cost >100) | Eligible; cost-ranked |
| Stale measurement | Uses defaults Ã— 1.5 cost | Uses default-derived cost; kept unless above ceiling | Not used as destination; source can trigger degradation |
| No measurement | Uses defaults Ã— 1.5 cost | Uses default-derived cost; kept unless above ceiling | Not used as destination; source silently skipped |

This balances safety and availability: NEURON never assumes an unknown link is perfect, but it does not refuse to schedule simply because a measurement has not arrived yet.

---

## 8. Desktop API and UI

`GetNetworkHealth()` returns one entry per registered worker plus any worker with recorded measurements:

- latency, bandwidth, packet loss
- last measurement time and count
- stale flag
- `measured` flag (false when the worker exists but has no samples yet)

The **Network Intelligence** section of the Distribution Control Centre shows cards with `Live`, `Stale`, or `No data` state and the three core metrics. It refreshes every 15 seconds.

---

## 9. Tests

`internal/distribution/network_test.go` covers:

- transfer-cost estimation
- health aggregation and recency weighting
- stale detection
- unknown workers
- all-worker health map
- history trimming
- concurrent recording
- cost-score calculation
- packet-loss impact

`internal/coordinator/scheduler_network_test.go` covers:

- network-aware suitability scoring
- local-worker-only host throttling
- invalid throttle rejection
- cost-ordered compatible workers
- local-worker exclusion under host pressure
- no-eligible-worker result

`internal/coordinator/rebalancer_test.go` covers network-degradation plans alongside overload, disconnect, host pressure, checkpoint, lease/fencing, approval, and lifecycle cases.

---

## 10. Limitations

- Active RTT/throughput probing is not implemented; the periodic loop uses load-derived estimates until a probe client is added.
- Bandwidth is modeled as megabytes per second (as named by the field), not megabits per second.
- Link quality is per worker, not per network path or interface.
- Packet-loss retransmission overhead is a simplified 2Ã— factor capped at 50%.
- No historical persistence of network measurements across coordinator restarts.

