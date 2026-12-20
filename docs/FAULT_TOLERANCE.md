# NEURON Fault Tolerance

## Overview

NEURON M10 introduces comprehensive fault tolerance mechanisms including:

- **Reliable lease management** with persistence guarantees and fencing
- **Proactive lease renewal** with heartbeat acknowledgements
- **Task checkpointing** for long-running computations
- **Network partition handling** with safe stale-worker fencing
- **Coordinator restart recovery** preserving completed work
- **Worker crash recovery** with task reassignment

## Lease Management

### Lease Lifecycle

```
Created â†’ Assigned â†’ Renewed (heartbeat) â†’ Completed/Failed/Cancelled/Expired
                    â†“
              Released/Recovered
```

### Persistence Guarantees

- `CreateLease()` returns `nil` if database persistence fails
- In-memory and database state are always consistent
- Lease creation, renewal, and release use atomic database operations

### Lease Fencing

Every task attempt is associated with its exact lease ID (fencing token). The coordinator:

1. Validates lease ownership on every operation
2. Rejects results from expired leases
3. Rejects results from stale leases (superseded by newer attempts)
4. Uses monotonically increasing checkpoint sequence numbers

## Heartbeat-Based Lease Renewal

### Protocol

Workers send heartbeats containing active lease IDs. The coordinator:

1. Validates each reported lease belongs to the worker
2. Confirms lease is not expired
3. Renews valid leases with new expiration time
4. Persists renewal to database
5. Returns acknowledged renewals in heartbeat response

### Response Format

```protobuf
message HeartbeatResponse {
  bool success = 1;
  repeated string rejected_lease_ids = 2;
  int64 server_time = 3;
  int32 retry_delay_ms = 4;
  repeated LeaseRenewal renewed_leases = 5;
}

message LeaseRenewal {
  string lease_id = 1;
  int64 new_expires_at = 2; // Unix timestamp in milliseconds
}
```

### Worker Behavior

- Updates local `ActiveLease.ExpiresAt` from coordinator response
- Cancels tasks with rejected leases
- Uses coordinator time for clock synchronization

### Configuration

```go
Config{
    HeartbeatInterval:     5 * time.Second,
    LeaseDuration:         20 * time.Second,
    WorkerSuspectThreshold: 10 * time.Second,
    WorkerOfflineThreshold: 15 * time.Second,
    MaxRenewalFailures:    3,
}
```

**Safety Rule**: Heartbeat interval should be significantly shorter than lease duration (default 5s vs 20s).

## Task Checkpointing

### Interface

```go
// CheckpointableTaskHandler extends TaskHandler with checkpoint support
type CheckpointableTaskHandler interface {
    TaskHandler
    ExecuteWithCheckpoint(ctx context.Context, payload []byte, checkpoint []byte, checkpointReporter CheckpointReporter) ([]byte, error)
}

// CheckpointReporter is called by handler to save progress
type CheckpointReporter func(checkpointData []byte) error
```

### Database Schema (Tasks table)

```sql
ALTER TABLE tasks ADD COLUMN checkpoint_data BLOB;
ALTER TABLE tasks ADD COLUMN checkpoint_version INTEGER NOT NULL DEFAULT 0;
ALTER TABLE tasks ADD COLUMN checkpoint_sequence INTEGER NOT NULL DEFAULT 0;
ALTER TABLE tasks ADD COLUMN checkpoint_updated_at INTEGER;
```

### Checkpoint Protocol

**Worker â†’ Coordinator (SaveCheckpoint):**
```protobuf
message SaveCheckpointRequest {
  string worker_id = 1;
  string task_id = 2;
  string lease_id = 3;
  int64 sequence = 4;       // Monotonically increasing
  int32 version = 5;        // Checkpoint format version
  bytes data = 6;           // Checkpoint payload
}
```

**Coordinator Validation:**
1. Worker authentication
2. Lease ownership verification
3. Task-lease ID match
4. Task status = LEASED
5. Sequence number > current stored sequence
6. Payload size â‰¤ 1MB

### Monte Carlo Pi Checkpoint Implementation

Checkpoints save:
- Seed (for deterministic RNG replay)
- Next sample index
- Accumulated points-inside count
- Total samples

Checkpoint interval: 100,000 samples (configurable)

Recovery replays RNG from seed to `next_sample`, then continues.

### Resume Behavior

1. Task requeued after worker failure
2. Latest valid checkpoint preserved in task
3. New lease created for next attempt
4. `LeaseTaskResponse` includes `checkpoint_data` and `checkpoint_sequence`
5. New worker receives checkpoint in `ActiveTask.CheckpointData`
6. Checkpointable handler resumes from checkpoint

## Network Partition Handling

### Worker-Side

When coordinator connection lost:
- Stop requesting new tasks
- Continue only while lease valid
- Save checkpoints when connectivity available
- Exponential backoff reconnection
- Cancel tasks when lease explicitly rejected

### Coordinator-Side

When worker heartbeats stop:
1. Mark suspect after `WorkerSuspectThreshold`
2. Mark offline after `WorkerOfflineThreshold`
3. `ExpireWorkerLeases()` reclaims tasks immediately
4. Tasks requeued (if retries remain) or failed
5. Reservations released

### Stale Worker Fencing

- Old lease permanently invalidated when new lease created
- Expired lease check on every worker operation
- `ValidateLease()` checks expiration and ownership
- Results from fenced leases rejected with clear error

## Coordinator Restart Recovery

### Startup Sequence

1. Load workers (mark OFFLINE)
2. Load leases from LEASED tasks
3. Load tasks (requeue orphaned LEASED tasks)
4. Load jobs
5. Reconcile job counters from task state
6. Start scheduler
7. `RecoverNow()`: expire stale leases, check worker health

### Recovery Guarantees

- Completed tasks remain completed (never re-executed)
- Queued tasks remain queued
- Leased tasks with expired/invalid leases requeued
- Valid checkpoints preserved
- Job aggregation only when all tasks terminal

## Worker Crash Recovery

1. Worker process terminates
2. Heartbeats stop
3. Coordinator marks worker suspect â†’ offline
4. `ExpireWorkerLeases()` reclaims unfinished tasks
5. Tasks requeued with preserved checkpoints
6. Another worker receives task with checkpoint data
7. Checkpointable handler resumes from last checkpoint

## Configuration

```go
Config{
    // Lease timing
    LeaseDuration:          20 * time.Second,
    HeartbeatInterval:      5 * time.Second,
    WorkerSuspectThreshold: 10 * time.Second,
    WorkerOfflineThreshold: 15 * time.Second,
    
    // Renewal
    MaxRenewalFailures:     3,
    RenewalSafetyMargin:    2 * time.Second,
    
    // Checkpointing
    MaxCheckpointSize:      1024 * 1024,  // 1 MB
    CheckpointInterval:     100_000,       // samples (Pi)
    
    // Reconnection
    ReconnectInitialDelay:  1 * time.Second,
    ReconnectMultiplier:    2.0,
    ReconnectMaxDelay:      30 * time.Second,
    ReconnectJitter:        0.1,
}
```

## Limitations

1. **Single coordinator** - No multi-coordinator HA or leader election
2. **No distributed consensus** - SQLite is single-writer
3. **Checkpoint size limit** - 1MB per checkpoint
4. **Clock synchronization** - Relies on coordinator server_time
5. **Mandelbrot checkpointing** - Not implemented (tile-based makes it complex)

## Testing

Run fault tolerance tests:

```bash
# Unit tests (includes lease, checkpoint, recovery tests)
go test ./tests/unit/... -run "Lease|Checkpoint|Recovery" -v

# Integration tests (LAN simulation, crash recovery, partition handling)
go test ./tests/integration/... -v

# All tests
go test ./tests/... -count=1
```

### Chaos Test Scenarios

- Worker crash mid-task with checkpoint recovery
- Coordinator restart with active jobs
- Network partition with lease expiry
- Stale worker result rejection
- Checkpoint sequence validation
- Renewal failure handling
- Retry exhaustion

## Dashboard Observability

Worker cards show:
- Online/Suspect/Offline status
- Last heartbeat time
- Active leases count
- Recovered tasks count
- Reconnection status

Job/Task cards show:
- Current attempt / max attempts
- Last failure reason
- Checkpoint availability
- Last checkpoint timestamp
- Recovery status (resumed from checkpoint)

Activity events:
- Worker marked suspect/offline
- Lease renewed/expired
- Task requeued/recovered
- Checkpoint saved/restored
- Stale lease rejected
- Job recovered after coordinator restart
