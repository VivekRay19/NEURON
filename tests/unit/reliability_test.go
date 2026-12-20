package coordinator_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/storage"
	"google.golang.org/protobuf/proto"
)

// startCoordinatorAt opens a coordinator on a specific database path so tests
// can restart the process against the same data.
func startCoordinatorAt(t *testing.T, dbPath string, cfg coordinator.Config) (*coordinator.Server, *storage.DB) {
	t.Helper()

	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	coord := coordinator.NewServer(cfg, db)
	if err := coord.Start(); err != nil {
		db.Close()
		t.Fatalf("Failed to start coordinator: %v", err)
	}

	return coord, db
}

func stopCoordinator(coord *coordinator.Server, db *storage.DB) {
	coord.Shutdown()
	db.Close()
}

func reliabilityConfig(lease time.Duration) coordinator.Config {
	return coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      time.Second,
		LeaseDuration:          lease,
		MaxRetries:             3,
		WorkerSuspectThreshold: 5 * time.Second,
		WorkerOfflineThreshold: 10 * time.Second,
	}
}

func mustCreateJob(t *testing.T, coord *coordinator.Server, jobID string, samples int64, batch int) {
	t.Helper()
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi",
		map[string]any{"samples": float64(samples)}, batch)
	if err != nil {
		t.Fatalf("Failed to create job %s: %v", jobID, err)
	}
}

func leaseOne(t *testing.T, coord *coordinator.Server, workerID string) *v1.LeaseTaskResponse {
	t.Helper()

	// Ensure worker is registered with appropriate slots
	_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           workerID,
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 5,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
		WorkerId:           workerID,
		AvailableSlots:     5,
		SupportedTaskTypes: []string{"monte_carlo_pi"},
	})
	if err != nil {
		t.Fatalf("LeaseTask failed: %v", err)
	}
	if !resp.HasTask {
		t.Fatalf("Expected a task for worker %s, got none", workerID)
	}
	return resp
}

func piResult(t *testing.T, pointsInside, totalSamples int64) []byte {
	t.Helper()
	data, err := proto.Marshal(&v1.MonteCarloPiResult{
		PointsInside: pointsInside,
		TotalSamples: totalSamples,
	})
	if err != nil {
		t.Fatalf("Failed to marshal result: %v", err)
	}
	return data
}

func submitOK(t *testing.T, coord *coordinator.Server, workerID string, resp *v1.LeaseTaskResponse, pointsInside int64) {
	t.Helper()
	submitResp, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
		WorkerId:        workerID,
		TaskId:          resp.TaskId,
		LeaseId:         resp.LeaseId,
		Result:          piResult(t, pointsInside, 1000),
		ExecutionTimeMs: 10,
	})
	if err != nil {
		t.Fatalf("SubmitResult error: %v", err)
	}
	if !submitResp.Accepted {
		t.Fatalf("SubmitResult rejected: %s", submitResp.Message)
	}
}

// TestJobLifecycleQueuedRunningCompleted verifies the full job state machine:
// QUEUED before any lease, RUNNING after the first lease, COMPLETED when every
// task reaches a terminal state.
func TestJobLifecycleQueuedRunningCompleted(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	jobID := "lifecycle-job"
	mustCreateJob(t, coord, jobID, 2000, 1000)

	job, ok := coord.GetJob(jobID)
	if !ok {
		t.Fatalf("Job not found after creation")
	}
	if job["status"] != coordinator.JobStatusQueued {
		t.Fatalf("Expected QUEUED after creation, got %v", job["status"])
	}
	if job["total_tasks"] != 2 {
		t.Fatalf("Expected 2 tasks, got %v", job["total_tasks"])
	}

	first := leaseOne(t, coord, "worker-1")
	job, _ = coord.GetJob(jobID)
	if job["status"] != coordinator.JobStatusRunning {
		t.Fatalf("Expected RUNNING after first lease, got %v", job["status"])
	}

	submitOK(t, coord, "worker-1", first, 785)
	job, _ = coord.GetJob(jobID)
	if job["status"] != coordinator.JobStatusRunning {
		t.Fatalf("Expected RUNNING with one of two tasks complete, got %v", job["status"])
	}
	if job["completed_tasks"] != 1 {
		t.Fatalf("Expected completed_tasks=1, got %v", job["completed_tasks"])
	}

	second := leaseOne(t, coord, "worker-2")
	submitOK(t, coord, "worker-2", second, 785)

	job, _ = coord.GetJob(jobID)
	if job["status"] != coordinator.JobStatusCompleted {
		t.Fatalf("Expected COMPLETED, got %v", job["status"])
	}
	if job["completed_tasks"] != 2 || job["failed_tasks"] != 0 {
		t.Fatalf("Unexpected counters: completed=%v failed=%v", job["completed_tasks"], job["failed_tasks"])
	}

	result, ok := job["result"].(map[string]any)
	if !ok {
		t.Fatalf("Expected aggregated result, got %T", job["result"])
	}
	if result["total_samples"] != int64(2000) {
		t.Errorf("Expected 2000 total samples, got %v", result["total_samples"])
	}
	if _, ok := result["pi_estimate"].(float64); !ok {
		t.Errorf("Expected pi_estimate, got %v", result["pi_estimate"])
	}

	// A finished job cannot be cancelled.
	if err := coord.CancelJob(jobID); err == nil || !strings.Contains(err.Error(), "finished") {
		t.Errorf("Expected 'already finished' when cancelling a completed job, got %v", err)
	}
}

// TestAllTasksFailedMarksJobFailed verifies a job where every task fails ends
// as FAILED rather than COMPLETED, and the error is surfaced.
func TestAllTasksFailedMarksJobFailed(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	jobID := "failing-job"
	mustCreateJob(t, coord, jobID, 1000, 1000)

	resp := leaseOne(t, coord, "worker-1")
	failResp, err := coord.Scheduler().ReportTaskFailure(context.Background(), &v1.ReportTaskFailureRequest{
		WorkerId:     "worker-1",
		TaskId:       resp.TaskId,
		LeaseId:      resp.LeaseId,
		ErrorMessage: "simulated permanent failure",
		Retryable:    false,
	})
	if err != nil {
		t.Fatalf("ReportTaskFailure error: %v", err)
	}
	if !failResp.Accepted || failResp.WillRetry {
		t.Fatalf("Expected accepted permanent failure, got accepted=%v retry=%v", failResp.Accepted, failResp.WillRetry)
	}

	job, _ := coord.GetJob(jobID)
	if job["status"] != coordinator.JobStatusFailed {
		t.Fatalf("Expected FAILED, got %v", job["status"])
	}
	if job["failed_tasks"] != 1 {
		t.Errorf("Expected failed_tasks=1, got %v", job["failed_tasks"])
	}
	if msg, _ := job["last_error"].(string); !strings.Contains(msg, "simulated permanent failure") {
		t.Errorf("Expected last_error to contain the failure, got %q", msg)
	}
}

// TestCancelJobReleasesLeasesAndRejectsLateResults verifies cancellation moves
// every unfinished task to CANCELLED, releases the lease, and rejects results
// from workers that did not observe the cancellation.
func TestCancelJobReleasesLeasesAndRejectsLateResults(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	jobID := "cancel-job"
	mustCreateJob(t, coord, jobID, 3000, 1000)

	leased := leaseOne(t, coord, "worker-1")
	if _, ok := coord.LeaseManager().GetLease(leased.LeaseId); !ok {
		t.Fatalf("Expected lease to exist before cancellation")
	}

	if err := coord.CancelJob(jobID); err != nil {
		t.Fatalf("CancelJob failed: %v", err)
	}

	job, _ := coord.GetJob(jobID)
	if job["status"] != coordinator.JobStatusCancelled {
		t.Fatalf("Expected CANCELLED, got %v", job["status"])
	}

	for _, task := range coord.GetJobTasks(jobID) {
		if task["status"] != coordinator.TaskStatusCancelled {
			t.Errorf("Expected task %v CANCELLED, got %v", task["task_id"], task["status"])
		}
	}

	if _, ok := coord.LeaseManager().GetLease(leased.LeaseId); ok {
		t.Errorf("Expected lease to be released on cancellation")
	}

	late, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
		WorkerId: "worker-1",
		TaskId:   leased.TaskId,
		LeaseId:  leased.LeaseId,
		Result:   piResult(t, 785, 1000),
	})
	if err != nil {
		t.Fatalf("Late SubmitResult error: %v", err)
	}
	if late.Accepted {
		t.Errorf("Expected late result for a cancelled job to be rejected")
	}

	// Cancelling twice is a no-op.
	if err := coord.CancelJob(jobID); err != nil {
		t.Errorf("Expected second cancel to be a no-op, got %v", err)
	}
}

// TestDuplicateResultSubmissionIsIdempotent verifies retries of an already
// accepted result do not inflate counters or fail the job.
func TestDuplicateResultSubmissionIsIdempotent(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	jobID := "duplicate-job"
	mustCreateJob(t, coord, jobID, 1000, 1000)

	resp := leaseOne(t, coord, "worker-1")
	submitOK(t, coord, "worker-1", resp, 785)

	again, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
		WorkerId: "worker-1",
		TaskId:   resp.TaskId,
		LeaseId:  resp.LeaseId,
		Result:   piResult(t, 785, 1000),
	})
	if err != nil {
		t.Fatalf("Duplicate SubmitResult error: %v", err)
	}
	if !again.Accepted {
		t.Fatalf("Expected duplicate submission to be accepted idempotently, got %q", again.Message)
	}

	job, _ := coord.GetJob(jobID)
	if job["status"] != coordinator.JobStatusCompleted {
		t.Fatalf("Expected COMPLETED, got %v", job["status"])
	}
	if job["completed_tasks"] != 1 {
		t.Fatalf("Expected completed_tasks=1 after duplicate, got %v", job["completed_tasks"])
	}
}

// TestTaskQueueReturnsSnapshots verifies callers cannot mutate queue state
// through returned tasks.
func TestTaskQueueReturnsSnapshots(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	jobID := "snapshot-job"
	mustCreateJob(t, coord, jobID, 1000, 1000)

	tasks := coord.TaskQueue().GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(tasks))
	}
	originalPayload := append([]byte(nil), tasks[0].Payload...)

	tasks[0].Status = coordinator.TaskStatusFailed
	tasks[0].Payload[0] ^= 0xff
	tasks[0].LastError = "mutated by caller"

	fresh, ok := coord.TaskQueue().GetTask(tasks[0].TaskID)
	if !ok {
		t.Fatalf("Task disappeared")
	}
	if fresh.Status != coordinator.TaskStatusQueued {
		t.Errorf("Queue state changed through snapshot: status=%s", fresh.Status)
	}
	if fresh.LastError != "" {
		t.Errorf("Queue state changed through snapshot: last_error=%q", fresh.LastError)
	}
	if string(fresh.Payload) != string(originalPayload) {
		t.Errorf("Queue payload changed through snapshot")
	}
}

// TestSchedulerStartStopIdempotent verifies repeated lifecycle calls do not
// panic on a double channel close.
func TestSchedulerStartStopIdempotent(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()
	scheduler.Start()
	scheduler.Start()
	scheduler.Stop()
	scheduler.Stop()
	scheduler.Start()
	scheduler.Start()
}

// TestRestartRecoveryRequeuesTasksAndCompletesJob verifies coordinator restart
// loses no work: an expired lease is requeued, completed tasks are preserved,
// and the job can finish after restart.
func TestRestartRecoveryRequeuesTasksAndCompletesJob(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "restart.db")
	cfg := reliabilityConfig(300 * time.Millisecond)

	coord1, db1 := startCoordinatorAt(t, dbPath, cfg)

	jobID := "restart-lifecycle-job"
	mustCreateJob(t, coord1, jobID, 2000, 1000)

	first := leaseOne(t, coord1, "worker-1")
	submitOK(t, coord1, "worker-1", first, 785)

	second := leaseOne(t, coord1, "worker-2")
	_ = second

	stopCoordinator(coord1, db1)

	// Let the persisted lease expire while the coordinator is down.
	time.Sleep(450 * time.Millisecond)

	coord2, db2 := startCoordinatorAt(t, dbPath, cfg)
	defer stopCoordinator(coord2, db2)

	job, ok := coord2.GetJob(jobID)
	if !ok {
		t.Fatalf("Job missing after restart")
	}
	if job["status"] != coordinator.JobStatusRunning {
		t.Fatalf("Expected RUNNING after restart, got %v", job["status"])
	}
	if job["completed_tasks"] != 1 {
		t.Fatalf("Expected completed_tasks=1 after restart, got %v", job["completed_tasks"])
	}

	var queued *coordinator.Task
	for _, task := range coord2.TaskQueue().GetJobTasks(jobID) {
		if task.Status == coordinator.TaskStatusQueued {
			queued = task
		}
	}
	if queued == nil {
		t.Fatalf("Expected the interrupted task to be requeued after restart")
	}

	retry := leaseOne(t, coord2, "worker-3")
	if retry.TaskId != queued.TaskID {
		t.Fatalf("Expected to lease %s, got %s", queued.TaskID, retry.TaskId)
	}
	submitOK(t, coord2, "worker-3", retry, 785)

	job, _ = coord2.GetJob(jobID)
	if job["status"] != coordinator.JobStatusCompleted {
		t.Fatalf("Expected COMPLETED after restart recovery, got %v", job["status"])
	}
	if job["completed_tasks"] != 2 {
		t.Fatalf("Expected completed_tasks=2, got %v", job["completed_tasks"])
	}
}

// TestConcurrentResultSubmission exercises the aggregation path concurrently.
// Run with -race to validate the locking changes.
func TestConcurrentResultSubmission(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	const taskCount = 20
	jobID := "concurrent-results-job"
	mustCreateJob(t, coord, jobID, taskCount*1000, 1000)

	// Use 5 slots per worker so 4 workers * 5 = 20 slots total
	// Register workers with 5 slots each
	for i := 0; i < 4; i++ {
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("worker-%d", i),
			Hostname:           "test-host",
			CpuCores:           8,
			MaxConcurrentTasks: 5,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("Failed to register worker: %v", err)
		}
	}

	leased := make([]*v1.LeaseTaskResponse, 0, taskCount)
	for i := 0; i < taskCount; i++ {
		leased = append(leased, leaseOne(t, coord, fmt.Sprintf("worker-%d", i%4)))
	}

	var wg sync.WaitGroup
	errs := make(chan error, taskCount)
	for i, resp := range leased {
		wg.Add(1)
		go func(i int, resp *v1.LeaseTaskResponse) {
			defer wg.Done()
			result, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        fmt.Sprintf("worker-%d", i%4),
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          piResult(t, 785, 1000),
				ExecutionTimeMs: 5,
			})
			if err != nil {
				errs <- err
				return
			}
			if !result.Accepted {
				errs <- fmt.Errorf("task %s rejected: %s", resp.TaskId, result.Message)
			}
		}(i, resp)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	job, _ := coord.GetJob(jobID)
	if job["status"] != coordinator.JobStatusCompleted {
		t.Fatalf("Expected COMPLETED, got %v", job["status"])
	}
	if job["completed_tasks"] != taskCount {
		t.Fatalf("Expected %d completed tasks, got %v", taskCount, job["completed_tasks"])
	}

	result := job["result"].(map[string]any)
	if result["total_samples"] != int64(taskCount*1000) {
		t.Errorf("Expected %d total samples, got %v", taskCount*1000, result["total_samples"])
	}
}

// TestActivityFeedReflectsJobLifecycle verifies the activity API is backed by
// real coordinator events rather than dashboard placeholders.
func TestActivityFeedReflectsJobLifecycle(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	jobID := "activity-job"
	mustCreateJob(t, coord, jobID, 1000, 1000)
	resp := leaseOne(t, coord, "worker-1")
	submitOK(t, coord, "worker-1", resp, 785)

	var messages []string
	for _, entry := range coord.GetActivity(50) {
		messages = append(messages, entry.Message)
	}
	joined := strings.Join(messages, "\n")

	if !strings.Contains(joined, jobID+" queued") {
		t.Errorf("Expected queued activity for %s, got:\n%s", jobID, joined)
	}
	if !strings.Contains(joined, jobID+" started") {
		t.Errorf("Expected started activity for %s, got:\n%s", jobID, joined)
	}
	if !strings.Contains(joined, jobID+" completed") {
		t.Errorf("Expected completed activity for %s, got:\n%s", jobID, joined)
	}
}


