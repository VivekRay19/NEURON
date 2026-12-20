package coordinator

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/interfaces"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rebalancerHarness owns a coordinator backed by a temporary SQLite database.
// Cleanup is registered immediately so a failing assertion never leaves the
// database open (which would make t.TempDir cleanup fail on Windows).
type rebalancerHarness struct {
	coord *Server
	db    *storage.DB
}

func defaultRebalancerTestConfig() Config {
	return Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		MaxWorkerCPUUtil:       80.0,
		MaxWorkerMemoryUtil:    80.0,
		EnableResourceScoring:  true,
	}
}

func newRebalancerHarness(t *testing.T, cfg Config) *rebalancerHarness {
	t.Helper()
	zerolog.SetGlobalLevel(zerolog.Disabled)

	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := storage.Open(dbPath)
	require.NoError(t, err)
	// Registered first, so it runs after the coordinator has been shut down.
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	coord := NewServer(cfg, db)
	require.NoError(t, coord.Start())
	t.Cleanup(coord.Shutdown)

	return &rebalancerHarness{coord: coord, db: db}
}

// registerWorker registers a worker and sends an initial idle heartbeat.
func (h *rebalancerHarness) registerWorker(t *testing.T, workerID, hostname string, cpuCores, slots int32, cpuUtil, memUtil float64) {
	t.Helper()

	_, err := h.coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           workerID,
		Hostname:           hostname,
		CpuCores:           cpuCores,
		MaxConcurrentTasks: slots,
		AuthToken:          "test-token",
		TotalMemoryBytes:   16 * 1024 * 1024 * 1024,
		TotalDiskBytes:     100 * 1024 * 1024 * 1024,
	})
	require.NoError(t, err)

	h.heartbeat(t, workerID, nil, nil, slots, cpuUtil, memUtil)
}

// heartbeat reports worker state, including active tasks and leases.
func (h *rebalancerHarness) heartbeat(t *testing.T, workerID string, taskIDs, leaseIDs []string, availableSlots int32, cpuUtil, memUtil float64) {
	t.Helper()

	if taskIDs == nil {
		taskIDs = []string{}
	}
	if leaseIDs == nil {
		leaseIDs = []string{}
	}

	_, err := h.coord.Heartbeat(context.Background(), &v1.HeartbeatRequest{
		WorkerId:          workerID,
		ActiveTaskIds:     taskIDs,
		ActiveLeaseIds:    leaseIDs,
		AvailableSlots:    availableSlots,
		CpuUtilization:    cpuUtil,
		MemoryUtilization: memUtil,
		Timestamp:         time.Now().UnixMilli(),
	})
	require.NoError(t, err)
}

// createJob creates a monte_carlo_pi job; with the default batch size it
// produces ten tasks, enough to lease several tasks to one worker.
func (h *rebalancerHarness) createJob(t *testing.T, jobID string) {
	t.Helper()
	err := h.coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi",
		map[string]any{"samples": float64(10000000)}, 1000000)
	require.NoError(t, err)
}

type testLease struct {
	taskID  string
	leaseID string
}

// leaseTasks leases count tasks to workerID and returns their task/lease IDs.
func (h *rebalancerHarness) leaseTasks(t *testing.T, workerID string, count int) []testLease {
	t.Helper()

	leases := make([]testLease, 0, count)
	for i := 0; i < count; i++ {
		resp, err := h.coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           workerID,
			AvailableSlots:     int32(count),
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		require.NoError(t, err)
		require.True(t, resp.HasTask, "expected task lease %d for %s", i, workerID)
		leases = append(leases, testLease{taskID: resp.TaskId, leaseID: resp.LeaseId})
	}
	return leases
}

// saveCheckpoint persists checkpoint metadata through the real coordinator API
// and verifies that the in-memory task also carries it.
func (h *rebalancerHarness) saveCheckpoint(t *testing.T, workerID string, lease testLease, sequence int64) {
	t.Helper()

	resp, err := h.coord.SaveCheckpoint(context.Background(), &v1.SaveCheckpointRequest{
		WorkerId: workerID,
		TaskId:   lease.taskID,
		LeaseId:  lease.leaseID,
		Sequence: sequence,
		Version:  1,
		Data:     []byte("checkpoint-data"),
	})
	require.NoError(t, err)
	require.True(t, resp.Accepted, "checkpoint rejected: %s", resp.Message)

	task, ok := h.coord.TaskQueue().GetTask(lease.taskID)
	require.True(t, ok)
	assert.NotEmpty(t, task.CheckpointData)
	assert.Greater(t, task.CheckpointSequence, int64(0))
}

func (h *rebalancerHarness) getTask(t *testing.T, taskID string) *Task {
	t.Helper()
	task, ok := h.coord.TaskQueue().GetTask(taskID)
	require.True(t, ok, "task %s not found", taskID)
	return task
}

// expireLeases removes the worker's leases without requeueing its tasks. This
// simulates a lease that has expired while the task still reports LEASED; the
// rebalancer must then use the checkpoint to move it safely.
func (h *rebalancerHarness) expireLeases(workerID string) {
	h.coord.LeaseManager().ExpireWorkerLeases(workerID)
}

// setupOverloadedPair creates the standard overload fixture: worker-1 is
// overloaded with checkpointed tasks, worker-2 is healthy, and the source
// leases have expired.
func setupOverloadedPair(t *testing.T, cfg Config, taskCount int) (*rebalancerHarness, []testLease) {
	t.Helper()

	h := newRebalancerHarness(t, cfg)
	h.registerWorker(t, "worker-1", "test-host", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "test-host", 8, 4, 10.0, 10.0)
	h.createJob(t, "test-job-rebalance")

	leases := h.leaseTasks(t, "worker-1", taskCount)
	for i, lease := range leases {
		h.saveCheckpoint(t, "worker-1", lease, int64(i+1))
	}

	taskIDs := make([]string, 0, len(leases))
	leaseIDs := make([]string, 0, len(leases))
	for _, lease := range leases {
		taskIDs = append(taskIDs, lease.taskID)
		leaseIDs = append(leaseIDs, lease.leaseID)
	}

	// Source becomes overloaded and reports running tasks.
	h.heartbeat(t, "worker-1", taskIDs, leaseIDs, 1, 95.0, 30.0)
	// Destination stays healthy with free capacity.
	h.heartbeat(t, "worker-2", nil, nil, 4, 20.0, 20.0)

	h.expireLeases("worker-1")
	return h, leases
}

// TestRebalancerWorkerOverload tests that rebalancer detects overloaded workers and proposes moves.
func TestRebalancerWorkerOverload(t *testing.T) {
	h, _ := setupOverloadedPair(t, defaultRebalancerTestConfig(), 2)

	r := NewRebalancer(h.coord)
	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, plan)

	// Should propose moving tasks from the overloaded worker to the healthy one.
	assert.NotEmpty(t, plan.Moves)
	assert.Equal(t, "worker-1", plan.Moves[0].SourceWorkerID)
	assert.Equal(t, "worker-2", plan.Moves[0].DestWorkerID)
	assert.Equal(t, TriggerWorkerOverload, plan.Trigger)
	assert.True(t, plan.Moves[0].RequiresCheckpoint)
	assert.Greater(t, plan.EstimatedBenefit, 0.0)
}

// TestRebalancerWorkerDisconnect tests that rebalancer handles worker disconnect.
func TestRebalancerWorkerDisconnect(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "test-host", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "test-host", 8, 4, 10.0, 10.0)
	h.createJob(t, "test-job-disconnect")

	leases := h.leaseTasks(t, "worker-1", 2)
	for i, lease := range leases {
		h.saveCheckpoint(t, "worker-1", lease, int64(i+1))
	}

	taskIDs := []string{leases[0].taskID, leases[1].taskID}
	leaseIDs := []string{leases[0].leaseID, leases[1].leaseID}

	// Worker-1 is still healthy utilization-wise but then disconnects.
	h.heartbeat(t, "worker-1", taskIDs, leaseIDs, 2, 50.0, 30.0)
	h.heartbeat(t, "worker-2", nil, nil, 4, 20.0, 20.0)
	h.expireLeases("worker-1")
	require.NoError(t, h.coord.WorkerRegistry().UpdateWorkerStatus("worker-1", WorkerStatusOffline))

	r := NewRebalancer(h.coord)
	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, plan)

	assert.NotEmpty(t, plan.Moves)
	assert.Equal(t, TriggerWorkerDisconnect, plan.Trigger)
	for _, move := range plan.Moves {
		assert.Equal(t, "worker-1", move.SourceWorkerID)
		assert.Equal(t, "worker-2", move.DestWorkerID)
	}
}

// fakeNetworkMonitor provides deterministic network health for tests.
type fakeNetworkMonitor struct {
	health map[string]*interfaces.NetworkHealth
	cost   map[string]interfaces.TransferCostEstimate
}

func (f *fakeNetworkMonitor) GetHealth(workerID string) *interfaces.NetworkHealth {
	return f.health[workerID]
}

func (f *fakeNetworkMonitor) RecordMeasurement(interfaces.NetworkMeasurement) {}

func (f *fakeNetworkMonitor) EstimateTransferCost(workerID string, dataSizeBytes int64) interfaces.TransferCostEstimate {
	if estimate, ok := f.cost[workerID]; ok {
		return estimate
	}
	return interfaces.TransferCostEstimate{
		TransferTimeSec: 1,
		CostScore:       1,
		DataSizeMB:      float64(dataSizeBytes) / (1024 * 1024),
	}
}

func (f *fakeNetworkMonitor) GetAllHealth() map[string]*interfaces.NetworkHealth {
	return f.health
}

func (f *fakeNetworkMonitor) StartPeriodicMeasurement(interfaces.WorkerProvider, time.Duration) {}

// TestRebalancerNetworkDegraded tests that rebalancer detects network degradation.
func TestRebalancerNetworkDegraded(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "test-host", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "test-host", 8, 4, 10.0, 10.0)
	h.createJob(t, "test-job-network")

	leases := h.leaseTasks(t, "worker-1", 1)
	h.saveCheckpoint(t, "worker-1", leases[0], 1)

	h.heartbeat(t, "worker-1", []string{leases[0].taskID}, []string{leases[0].leaseID}, 3, 60.0, 30.0)
	h.heartbeat(t, "worker-2", nil, nil, 4, 10.0, 20.0)
	h.expireLeases("worker-1")

	r := NewRebalancer(h.coord)
	r.SetNetworkMonitor(&fakeNetworkMonitor{
		health: map[string]*interfaces.NetworkHealth{
			"worker-1": {WorkerID: "worker-1", LatencyMs: 250, BandwidthMBps: 10, IsStale: false},
			"worker-2": {WorkerID: "worker-2", LatencyMs: 10, BandwidthMBps: 1000, IsStale: false},
		},
		cost: map[string]interfaces.TransferCostEstimate{
			"worker-2": {CostScore: 5, TransferTimeSec: 2, DataSizeMB: 1},
		},
	})

	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, plan)

	assert.Equal(t, TriggerNetworkDegraded, plan.Trigger)
	require.NotEmpty(t, plan.Moves)
	assert.Equal(t, "worker-1", plan.Moves[0].SourceWorkerID)
	assert.Equal(t, "worker-2", plan.Moves[0].DestWorkerID)
}

// fakeHostProtection reports deterministic host pressure for tests.
type fakeHostProtection struct {
	status interfaces.HostProtectionStatus
}

func (f *fakeHostProtection) GetStatus() interfaces.HostProtectionStatus {
	return f.status
}

func (f *fakeHostProtection) UpdateMetrics(interfaces.SystemMetrics) {}

func (f *fakeHostProtection) CanAllocateBackground(interfaces.ResourceAllocation) bool {
	return true
}

func (f *fakeHostProtection) GetReservation() interfaces.ResourceAllocation {
	return interfaces.ResourceAllocation{}
}

// TestRebalancerHostPressure tests that rebalancer detects host pressure.
func TestRebalancerHostPressure(t *testing.T) {
	cfg := defaultRebalancerTestConfig()
	// Raise overload thresholds so the overload trigger does not fire first;
	// host pressure uses its own 80% threshold.
	cfg.MaxWorkerCPUUtil = 99
	cfg.MaxWorkerMemoryUtil = 99

	h := newRebalancerHarness(t, cfg)
	h.registerWorker(t, "worker-1", "host-1", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "host-2", 8, 4, 10.0, 10.0)
	h.createJob(t, "test-job-host-pressure")

	leases := h.leaseTasks(t, "worker-1", 1)
	h.saveCheckpoint(t, "worker-1", leases[0], 1)

	h.heartbeat(t, "worker-1", []string{leases[0].taskID}, []string{leases[0].leaseID}, 3, 85.0, 30.0)
	h.heartbeat(t, "worker-2", nil, nil, 4, 20.0, 20.0)
	h.expireLeases("worker-1")

	r := NewRebalancer(h.coord)
	r.SetHostProtection(&fakeHostProtection{
		status: interfaces.HostProtectionStatus{CPUPressure: true, ThrottleLevel: 0.8},
	})

	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, plan)

	assert.Equal(t, TriggerHostPressure, plan.Trigger)
	require.NotEmpty(t, plan.Moves)
	assert.Equal(t, "worker-1", plan.Moves[0].SourceWorkerID)
	assert.Equal(t, "worker-2", plan.Moves[0].DestWorkerID)
}

// TestRebalancerOnlyCheckpointableTasks tests that only checkpointable tasks are rebalanced.
func TestRebalancerOnlyCheckpointableTasks(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "test-host", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "test-host", 8, 4, 10.0, 10.0)
	h.createJob(t, "test-job-checkpoint")

	leases := h.leaseTasks(t, "worker-1", 2)
	// Only the first task has a checkpoint.
	h.saveCheckpoint(t, "worker-1", leases[0], 1)

	h.heartbeat(t, "worker-1",
		[]string{leases[0].taskID, leases[1].taskID},
		[]string{leases[0].leaseID, leases[1].leaseID},
		2, 95.0, 30.0)
	h.heartbeat(t, "worker-2", nil, nil, 4, 20.0, 20.0)
	h.expireLeases("worker-1")

	r := NewRebalancer(h.coord)
	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, plan)

	require.Len(t, plan.Moves, 1)
	assert.Equal(t, leases[0].taskID, plan.Moves[0].TaskID)
	assert.True(t, plan.Moves[0].RequiresCheckpoint)

	// Every proposed task must actually carry checkpoint data.
	for _, move := range plan.Moves {
		task := h.getTask(t, move.TaskID)
		assert.NotEmpty(t, task.CheckpointData, "only checkpointed tasks should be moved")
	}
}

// TestRebalancerSkipsMissingCheckpoint verifies that an overloaded worker's
// task without a checkpoint is never proposed for a move.
func TestRebalancerSkipsMissingCheckpoint(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "test-host", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "test-host", 8, 4, 10.0, 10.0)
	h.createJob(t, "test-job-no-checkpoint")

	leases := h.leaseTasks(t, "worker-1", 1)
	h.heartbeat(t, "worker-1", []string{leases[0].taskID}, []string{leases[0].leaseID}, 3, 95.0, 30.0)
	h.heartbeat(t, "worker-2", nil, nil, 4, 20.0, 20.0)
	h.expireLeases("worker-1")

	r := NewRebalancer(h.coord)
	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	assert.Nil(t, plan, "no move should be planned without checkpoint data")
}

// TestRebalancerRespectsLeasesAndFencing tests that rebalancer respects active leases.
func TestRebalancerRespectsLeasesAndFencing(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "test-host", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "test-host", 8, 4, 10.0, 10.0)
	h.createJob(t, "test-job-lease")

	leases := h.leaseTasks(t, "worker-1", 1)
	h.saveCheckpoint(t, "worker-1", leases[0], 1)
	h.heartbeat(t, "worker-1", []string{leases[0].taskID}, []string{leases[0].leaseID}, 3, 95.0, 30.0)
	h.heartbeat(t, "worker-2", nil, nil, 4, 20.0, 20.0)

	r := NewRebalancer(h.coord)

	// The lease is still active: no plan may be produced and direct reassignment
	// must be refused.
	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	assert.Nil(t, plan)

	task := h.getTask(t, leases[0].taskID)
	canMove, reason := r.CanSafelyReassignTask(task, "worker-2")
	assert.False(t, canMove)
	assert.Contains(t, reason, "lease")

	// A stale result with the old lease must be rejected (duplicate execution
	// protection), even after the lease is removed.
	h.expireLeases("worker-1")
	resp, err := h.coord.SubmitResult(context.Background(), &v1.SubmitResultRequest{
		WorkerId:        "worker-1",
		TaskId:          leases[0].taskID,
		LeaseId:         leases[0].leaseID,
		Result:          []byte("late-result"),
		ExecutionTimeMs: 10,
	})
	require.NoError(t, err)
	assert.False(t, resp.Accepted, "late result from an expired lease must be rejected")

	// With the lease gone, the checkpointed task can be safely reassigned.
	task = h.getTask(t, leases[0].taskID)
	canMove, reason = r.CanSafelyReassignTask(task, "worker-2")
	assert.True(t, canMove, "checkpointed task with expired lease should be safe to move: %s", reason)
}

// TestRebalancerCooldownPeriod tests that rebalancer respects cooldown period.
func TestRebalancerCooldownPeriod(t *testing.T) {
	h, _ := setupOverloadedPair(t, defaultRebalancerTestConfig(), 1)

	r := NewRebalancer(h.coord)

	first, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, first)

	// The second evaluation immediately after must be blocked by cooldown.
	second, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	assert.Nil(t, second)
}

// TestRebalancerExecuteRebalance tests the execution of a rebalance plan.
func TestRebalancerExecuteRebalance(t *testing.T) {
	h, leases := setupOverloadedPair(t, defaultRebalancerTestConfig(), 1)

	// The task is still LEASED even though its lease has been removed.
	task := h.getTask(t, leases[0].taskID)
	require.Equal(t, TaskStatusLeased, task.Status)

	r := NewRebalancer(h.coord)
	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, plan)
	require.NotEmpty(t, plan.Moves)

	require.NoError(t, r.ExecuteRebalance(context.Background(), plan))

	// The task is requeued for any eligible worker to pick up.
	task = h.getTask(t, leases[0].taskID)
	assert.Equal(t, TaskStatusQueued, task.Status)
	assert.Empty(t, task.AssignedWorker)
	assert.Empty(t, task.LeaseID)
}

// TestRebalancerRejectsNonCheckpointableTask verifies that tasks that are
// neither checkpointable nor known-idempotent cannot be moved.
func TestRebalancerRejectsNonCheckpointableTask(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "test-host", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "test-host", 8, 4, 10.0, 10.0)

	r := NewRebalancer(h.coord)
	task := &Task{
		TaskID:      "non-checkpointable",
		TaskType:    "ffmpeg_render",
		Status:      TaskStatusQueued,
		Attempt:     0,
		MaxAttempts: 3,
	}

	canMove, reason := r.CanSafelyReassignTask(task, "worker-2")
	assert.False(t, canMove)
	assert.Contains(t, reason, "not checkpointable")
}

// TestRebalancerInvalidDestination verifies destination validation.
func TestRebalancerInvalidDestination(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	h.registerWorker(t, "worker-1", "test-host", 8, 4, 10.0, 10.0)
	h.registerWorker(t, "worker-2", "test-host", 8, 1, 10.0, 10.0)
	h.createJob(t, "test-job-invalid-dest")

	leases := h.leaseTasks(t, "worker-1", 1)
	h.saveCheckpoint(t, "worker-1", leases[0], 1)
	h.expireLeases("worker-1")

	// worker-2 is online but reports no available slots.
	h.heartbeat(t, "worker-2", nil, nil, 0, 10.0, 10.0)

	r := NewRebalancer(h.coord)
	task := h.getTask(t, leases[0].taskID)

	canMove, reason := r.CanSafelyReassignTask(task, "missing-worker")
	assert.False(t, canMove)
	assert.Contains(t, reason, "not found")

	canMove, reason = r.CanSafelyReassignTask(task, "worker-2")
	assert.False(t, canMove)
	assert.Contains(t, reason, "no available slots")
}

// TestRebalancerCancelledExecution verifies that cancellation stops execution
// before any task is requeued.
func TestRebalancerCancelledExecution(t *testing.T) {
	h, leases := setupOverloadedPair(t, defaultRebalancerTestConfig(), 1)

	r := NewRebalancer(h.coord)
	plan := &RebalancePlan{
		ID:      "cancel-plan",
		Trigger: TriggerWorkerOverload,
		Moves: []RebalanceMove{
			{
				TaskID:             leases[0].taskID,
				SourceWorkerID:     "worker-1",
				DestWorkerID:       "worker-2",
				Reason:             "test cancellation",
				EstimatedBenefit:   10,
				RequiresCheckpoint: true,
			},
		},
		CreatedAt: time.Now(),
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := r.ExecuteRebalance(ctx, plan)
	require.ErrorIs(t, err, context.Canceled)

	task := h.getTask(t, leases[0].taskID)
	assert.Equal(t, TaskStatusLeased, task.Status, "cancelled execution must not requeue the task")
}

// TestRebalancerOnWorkerConditionChange tests the event hook.
func TestRebalancerOnWorkerConditionChange(t *testing.T) {
	h, _ := setupOverloadedPair(t, defaultRebalancerTestConfig(), 1)

	r := NewRebalancer(h.coord)

	// Should not panic and should update internal state.
	r.OnWorkerConditionChange("worker-1")
}

// TestRebalancerCancelPendingPlan verifies approval cancellation semantics.
func TestRebalancerCancelPendingPlan(t *testing.T) {
	h, _ := setupOverloadedPair(t, defaultRebalancerTestConfig(), 1)

	r := NewRebalancer(h.coord)
	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, plan)

	pending := r.GetPendingPlan()
	require.NotNil(t, pending)
	assert.Equal(t, plan.ID, pending.ID)

	assert.False(t, r.CancelPendingPlan("wrong-plan-id"), "mismatched IDs must not cancel")
	assert.NotNil(t, r.GetPendingPlan())

	assert.True(t, r.CancelPendingPlan(plan.ID))
	assert.Nil(t, r.GetPendingPlan())
	assert.False(t, r.CancelPendingPlan(plan.ID), "second cancellation must be a no-op")
}

// TestRebalancerApprovePendingPlan verifies that approval executes and clears
// the pending plan.
func TestRebalancerApprovePendingPlan(t *testing.T) {
	h, leases := setupOverloadedPair(t, defaultRebalancerTestConfig(), 1)

	r := NewRebalancer(h.coord)
	plan, err := r.Evaluate(context.Background())
	require.NoError(t, err)
	require.NotNil(t, plan)

	require.Error(t, r.ApprovePendingPlan(context.Background(), "wrong-plan-id"))
	require.NotNil(t, r.GetPendingPlan(), "rejected approval must keep the plan pending")

	require.NoError(t, r.ApprovePendingPlan(context.Background(), plan.ID))
	assert.Nil(t, r.GetPendingPlan())

	task := h.getTask(t, leases[0].taskID)
	assert.Equal(t, TaskStatusQueued, task.Status)
	assert.Empty(t, task.AssignedWorker)
	assert.Empty(t, task.LeaseID)
}

// TestRebalancerApproveWithoutPendingPlan verifies the error path.
func TestRebalancerApproveWithoutPendingPlan(t *testing.T) {
	h := newRebalancerHarness(t, defaultRebalancerTestConfig())
	r := NewRebalancer(h.coord)

	require.Error(t, r.ApprovePendingPlan(context.Background(), "missing"))
	assert.Nil(t, r.GetPendingPlan())
}

// TestRebalancerLifecycleReleasesDatabase verifies that the shutdown order used
// by the harness releases the SQLite file so temporary-directory cleanup can
// remove it on Windows.
func TestRebalancerLifecycleReleasesDatabase(t *testing.T) {
	zerolog.SetGlobalLevel(zerolog.Disabled)

	tmpDir := t.TempDir()
	db, err := storage.Open(filepath.Join(tmpDir, "test.db"))
	require.NoError(t, err)

	coord := NewServer(defaultRebalancerTestConfig(), db)
	require.NoError(t, coord.Start())

	coord.Shutdown()
	require.NoError(t, db.Close())

	// The database file is no longer held open; this must not fail on cleanup.
	require.FileExists(t, filepath.Join(tmpDir, "test.db"))
}


