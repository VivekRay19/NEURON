# M18 â€” System-wide Automatic, Manual & Hybrid Distribution

**Status:** Complete  
**Date:** December 14, 2026  
**Scope:** Distribution policy evaluation, host resource protection, network-aware scheduling, dynamic rebalancing, desktop control centre

---

## 1. Overview

M18 turns NEURON from a cluster that executes explicitly submitted jobs into a system that can decide **whether, where, and when** supported workloads should be distributed. It adds:

- A global **distribution mode** (`manual`, `automatic`, `hybrid`) with per-application overrides.
- A persisted **policy engine** that reuses M17 compatibility and benefit intelligence.
- **Host resource protection** so the local desktop stays responsive.
- **Network-aware scheduling** using latency, bandwidth, packet loss, and transfer cost.
- **Dynamic rebalancing** of checkpointed tasks with lease/fencing safety.
- A six-section **Distribution Control Centre** in the Wails desktop app.

M18 does **not** inject work into arbitrary processes, hook Windows applications, or transparently offload unsupported software. Distribution is only considered for workloads that pass the M17 adapter compatibility pipeline; actual native application integrations are the next milestone (M19).

---

## 2. Architecture

```
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ Wails Desktop (React UI)      â”‚
â”‚ Distribution Control Centre   â”‚
â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
               â”‚ typed Wails DTOs
â”Œâ”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â–¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ desktop.Service               â”‚
â”‚  - composition root           â”‚
â”‚  - runtime settings           â”‚
â”‚  - periodic loops             â”‚
â””â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
       â”‚              â”‚
â”Œâ”€â”€â”€â”€â”€â”€â–¼â”€â”€â”€â”€â”€â”€â” â”Œâ”€â”€â”€â”€â”€â–¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
â”‚ coordinator â”‚ â”‚ internal/distribution     â”‚
â”‚  scheduler  â”‚ â”‚  policy engine            â”‚
â”‚  rebalancer â”‚ â”‚  host protection          â”‚
â”‚  task queue â”‚ â”‚  network monitor          â”‚
â”‚  leases     â”‚ â”‚  settings/persistence     â”‚
â””â”€â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”˜ â””â”€â”€â”€â”€â”€â”¬â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
       â”‚              â”‚
       â”‚       â”Œâ”€â”€â”€â”€â”€â”€â–¼â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”
       â””â”€â”€â”€â”€â”€â”€â–ºâ”‚ internal/interfaces â”‚
               â”‚ shared contracts    â”‚
               â””â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”˜
```

### Dependency direction

The distribution engine needs M17 discovery types (`WorkloadCompatibility`, `OffloadBenefitEstimate`) while discovery needs coordinator types. To keep the dependency graph acyclic:

- Shared value types and narrow interfaces live in `internal/interfaces`.
- `distribution` aliases the canonical `DistributionMode`, `ResourceAllocation`, and `NetworkConstraints` types from `interfaces`.
- `DistributionDecision.CompatResult` and `BenefitEstimate` are intentionally opaque (`any`) at the interface boundary; concrete callers in `desktop` type-assert the M17 concrete types. This breaks the real `interfaces â†’ discovery â†’ coordinator â†’ interfaces` cycle without weakening the value types.
- Concrete construction happens once at the composition root (`desktop.NewService`), not inside the coordinator package.

This removed the import cycle that blocked the M18 build and consolidated duplicate definitions that previously existed in both `distribution` and `coordinator`.

---

## 3. Distribution modes

| Mode | Behaviour | Rebalancer execution |
|---|---|---|
| `manual` | Evaluation is advisory. `decision.Allowed` is false for automatic action, so NEURON never moves work on its own. The user reviews the decision and explicitly starts supported work. | Never auto-executes; plans remain pending for approval. |
| `automatic` | Eligible applications are allowed when all policy, resource, compatibility, benefit, and network checks pass. | Executes every generated plan automatically. |
| `hybrid` | Same eligibility rules as automatic, but policy approval requirements are honoured. | Executes only plans that do **not** require approval; other plans stay pending. |

A per-application policy overrides the global mode **only when the policy exists and `enabled` is true**. An incompatible workload forces the effective mode to `manual` because distribution is not possible.

### Approval rules

- `policy.require_approval = true` marks an allowed decision as `requires_approval`.
- Rebalance plans with estimated benefit below `5.0` are marked `requires_approval`.
- `hybrid` leaves approval-required plans pending; `automatic` executes them anyway.
- Manual approval is available through `ApproveRebalancePlan`; rejection through `CancelRebalancePlan`.

---

## 4. Per-application policy

`distribution.DistributionPolicy` (persisted as JSON-tagged columns in SQLite):

| Field | Default | Meaning |
|---|---|---|
| `application_id` | required | Discovered application ID (or executable path in the UI). |
| `mode` | `manual` | Per-application mode override. |
| `enabled` | `false` | Disabled policies block distribution. |
| `require_approval` | `false` | Require explicit approval before acting. |
| `allowed_workload_types` | empty | Empty means any compatible workload type. |
| `approved_adapter_ids` | empty | Empty means any trusted compatible adapter. |
| `min_compatibility_confidence` | `0.7` | Minimum M17 confidence. |
| `min_benefit_threshold` | `1.2` | Minimum estimated speedup. |
| `max_resource_allocation` | 50% CPU, 4096 MB RAM, 10240 MB disk, 0 GPU, 2 tasks | Resource ceiling for the application. |
| `network_constraints.max_latency_ms` | `100` | Reject links above this latency. |
| `network_constraints.min_bandwidth_mbps` | `10.0` | Reject links below this bandwidth. |
| `network_constraints.allowed_worker_ids` | empty | Empty means any worker. |
| `network_constraints.excluded_worker_ids` | empty | Workers never used. |
| `local_execution_preference` | `false` | In automatic mode, keep execution local. |
| `priority` | `0` | User-facing priority (0â€“10). |

### Evaluation pipeline

`DistributionEngine.Evaluate` performs, in order:

1. Load the application policy, or use global defaults.
2. Run the M17 compatibility engine when no compatibility result was supplied.
3. Run the M17 benefit estimator when no estimate was supplied.
4. Check host resource protection status and adapter resource compatibility.
5. Check network health against policy latency/bandwidth limits.
6. Evaluate policy gates:
   - policy enabled
   - compatibility outcome
   - minimum confidence
   - approved adapter list
   - allowed workload types
   - benefit threshold
   - resource check
   - network check
   - local execution preference
   - approval requirement
   - effective mode restrictions
7. Cache the decision and return an explanation plus constraint list.

The UI exposes the same decision, including the M17 compatibility and benefit payloads, so the user can see why a workload was allowed or blocked.

---

## 5. Runtime settings and persistence

### SQLite schema

`distribution_policies` stores one row per application:

- identity: `application_id`
- policy: mode, enabled, approval, lists, thresholds
- resources: CPU %, memory MB, disk MB, GPU count, max tasks
- network: max latency, min bandwidth, allowed/excluded workers
- local preference, priority, created/updated timestamps

`distribution_settings` stores key/value JSON. The `runtime` key contains:

```json
{
  "global_mode": "manual",
  "host_protection": { "...": "..." },
  "rebalance_cooldown_sec": 30,
  "min_rebalance_improvement": 0.1,
  "network_measurement_interval_sec": 30,
  "rebalance_interval_sec": 30
}
```

Settings are sanitized on load and save. Unknown modes fall back to `manual`, non-positive intervals fall back to defaults, and host-protection values are clamped. Persisted settings override compiled defaults on the next start; first run uses `Config.Distribution` defaults.

### Config defaults (`internal/desktop/config.go`)

| Setting | Default |
|---|---|
| Global mode | `manual` |
| Reserved CPU | 30% |
| Reserved memory | 2048 MB |
| Reserved GPU memory | 1024 MB |
| Max background CPU | 50% |
| Max background memory | 60% |
| Rebalance cooldown | 30 s |
| Minimum rebalance improvement | 0.1 |
| Network measurement interval | 30 s |
| Rebalance interval | 30 s |

---

## 6. Startup and shutdown lifecycle

Construction happens in `desktop.NewService` â†’ `initDistribution`:

1. Load runtime settings (SQLite, or config defaults on first run).
2. Create host protection, network monitor, policy store, distribution engine, and rebalancer.
3. Inject the network monitor and host protection into the coordinator scheduler.
4. Configure rebalancer cooldown and minimum improvement.

`App.Startup` calls `Service.StartRuntime`:

- Populates host metrics immediately.
- Starts a 5-second host metrics loop.
- Starts a 60-second policy evaluation loop.
- Runs one policy evaluation at startup.
- Starts periodic network measurement.
- Starts background rebalancing using the mode-aware auto-execution policy.

`Service.Shutdown` calls `StopRuntime` before shutting down the coordinator:

- Cancels runtime loops and waits for the startup evaluation to finish.
- Stops and waits for periodic network measurement.
- Stops and waits for the rebalancer background loop.
- Then closes the coordinator and database resources.

`StartRuntime` and `StopRuntime` are idempotent. A service lifecycle test covers restart persistence and repeated start/stop calls.

---

## 7. Rebalancing

Triggers, evaluated in order:

1. **Worker overload** â€” CPU or memory above `MaxWorkerCPUUtil` / `MaxWorkerMemoryUtil` while holding active work.
2. **Worker disconnect** â€” offline or suspect worker with assigned tasks.
3. **Network degradation** â€” stale measurement, latency above 100 ms, or packet loss above 5%.
4. **Host pressure** â€” local host CPU/memory above 80% with work on that host and healthy workers on other hosts.

Plans contain moves, estimated benefit, resource delta, network impact, and safety checks. A task can move only when:

- it is leased or queued, never terminal;
- it has a valid checkpoint (sequence > 0), or is a known-idempotent retryable type with attempts left;
- its lease is expired or released â€” an active lease blocks the move;
- the destination is online with a free slot;
- execution re-checks the lease immediately before requeueing, so a renewed lease cancels the move.

Moved tasks return to the queue; the destination worker naturally picks them up. Late results carrying an old lease ID are rejected by the lease manager, preventing duplicate execution. Every successful move is written to the audit log and activity feed.

---

## 8. Wails APIs

All M18 methods return typed DTOs (no `map[string]any`):

| Method | Returns |
|---|---|
| `GetDistributionMode` | string (`manual`/`automatic`/`hybrid`) |
| `SetDistributionMode` | error |
| `GetDistributionPolicies` | `[]DistributionPolicyDTO` |
| `UpdateDistributionPolicy` | error |
| `DeleteDistributionPolicy` | error |
| `EvaluateDistributionPolicy` | `DistributionDecisionDTO` with optional M17 compatibility/benefit DTOs |
| `GetHostResourceProtection` | `HostResourceProtectionDTO` |
| `UpdateHostResourceProtection` | error |
| `GetNetworkHealth` | `[]NetworkHealthDTO` |
| `GetRebalanceStatus` / `GetRebalancePlan` | `RebalancerPlanDTO` or null |
| `EvaluateRebalance` | `RebalancerPlanDTO` or null |
| `ApproveRebalancePlan` | error |
| `CancelRebalancePlan` | error |
| `GetDistributionActivity` | `[]DistributionActivityDTO` |

Bindings are regenerated with `wails generate module -tags bindings`; the production build uses the same bindings.

---

## 9. Distribution Control Centre

`desktop/frontend/src/pages/DistributionControl.tsx` contains exactly six sections:

1. **Distribution Mode** â€” global mode selector with descriptions and save feedback.
2. **Application Policies** â€” discovered applications and persisted policies, inline editor for mode, thresholds, resources, workload/adapter lists, worker allow/exclude lists, enable/approval/local preference, evaluate and delete actions.
3. **Host Resource Protection** â€” reservations and background caps, live CPU/memory bars, throttle level, pressure badges, foreground app.
4. **Network Intelligence** â€” per-worker latency, bandwidth, packet loss, freshness, and measurement count.
5. **Distribution Activity** â€” distribution/rebalance events from the coordinator activity log.
6. **Dynamic Rebalancing** â€” worker load, pending plan, moves, safety checks, network impact, evaluate/approve/cancel actions.

The page loads real Wails APIs on mount and refreshes live data every 15 seconds. It has explicit loading, error, empty, and partial-failure states. There is no production mock data.

---

## 10. Security and safety

- Only M17-compatible, trusted adapters can be considered; the engine never executes arbitrary processes.
- Policy IDs, modes, and settings are validated before persistence.
- NaN/Inf and out-of-range metrics are normalized so they cannot influence decisions or throttle math.
- Active leases, checkpoint requirements, destination checks, and lease revalidation prevent duplicate execution during rebalancing.
- M13 TLS/mTLS, authentication, adapter trust, and audit logging remain in force.
- Rebalance moves are audited; distribution decisions are recorded as activity events when state changes.

---

## 11. Honest limitations

- Manual mode is advisory: NEURON records eligibility and recommendations but does not auto-execute, and there is no bypass that force-distributes an incompatible application.
- Actual offload execution depends on adapters; M18 provides the policy/scheduling foundation, while M19 adds native Blender/FFmpeg/Python integrations.
- Periodic network measurements currently derive conservative values from worker-reported load with jitter. Real RTT/throughput probes can be supplied through `RecordMeasurement`; active gRPC benchmarking is pending.
- GPU utilization is not sampled yet and is reported as unavailable (`-1`) rather than inferred.
- Host protection informs scheduling; it does not enforce OS-level CPU affinity or hard memory limits.
- Automatic mode can execute approval-required rebalance plans by design; operators who want a confirmation gate should use hybrid mode.
- Rebalancing only moves checkpointed or known-idempotent work; streaming/non-checkpointable tasks are never migrated.

---

## 12. Verification

- `go build ./...` â€” PASS
- `go vet ./...` â€” PASS
- `go test ./... -count=1` â€” PASS (unit, integration, distribution, coordinator, desktop)
- Scheduler network tests: 6 tests covering scoring, local-only host throttling, invalid throttles, cost ordering, local-worker exclusion, no eligible workers
- Rebalancer tests: overload, disconnect, network degradation, host pressure, checkpoint requirements, missing checkpoint, lease/fencing, cooldown, execution, cancellation, approval, lifecycle/DB release
- Distribution tests: persistence, settings round-trip/defaults/sanitize, host protection pressure/hysteresis/bounds/foreground detection, network health/cost/staleness/history, policy engine outcomes
- Frontend: `npx tsc --noEmit` PASS; `npm run build` PASS
- Wails production build: PASS (verified in the milestone build)

---

## 13. File map

| Area | Files |
|---|---|
| Shared contracts | `internal/interfaces/interfaces.go` |
| Policy types/persistence | `internal/distribution/types.go`, `persistence.go` |
| Policy engine | `internal/distribution/engine.go` |
| Host protection | `internal/distribution/host_protection.go`, `host_protection_windows.go`, `metrics.go` |
| Network monitor | `internal/distribution/network.go` |
| Runtime settings | `internal/distribution/settings.go` |
| Rebalancer | `internal/coordinator/rebalancer.go` |
| Worker provider bridge | `internal/coordinator/network_provider.go` |
| Scheduler integration | `internal/coordinator/scheduler.go`, `worker_capability.go` |
| Desktop service | `internal/desktop/service.go`, `service_distribution.go`, `distribution_dto.go` |
| Wails methods | `internal/desktop/app.go` |
| UI | `desktop/frontend/src/pages/DistributionControl.tsx`, `store/appStore.ts`, `App.tsx`, `components/Layout.tsx` |
| Migrations | `internal/storage/sqlite.go` |

