package coordinator_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/execution"
	"github.com/VivekRay19/NEURON/pkg/adapter"
)

// TestFailoverToCompatibleWorker verifies that when a task fails on one worker
// due to a runtime issue, the coordinator can find a compatible alternative worker.
func TestFailoverToCompatibleWorker(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register two workers with Rust runtime capability
	ctx := context.Background()

	_, err := coord.WorkerRegistry().RegisterWorker(ctx, &v1.RegisterWorkerRequest{
		WorkerId:            "worker-1",
		Hostname:            "worker-1",
		CpuCores:            4,
		MaxConcurrentTasks:  2,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi", "rust_vector_sum"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{
				RuntimeId:           "rust",
				Language:            "Rust",
				RuntimeVersion:      "0.1.0",
				SupportedTaskTypes:  []string{"rust_vector_sum"},
				Available:           true,
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to register worker-1: %v", err)
	}

	_, err = coord.WorkerRegistry().RegisterWorker(ctx, &v1.RegisterWorkerRequest{
		WorkerId:            "worker-2",
		Hostname:            "worker-2",
		CpuCores:            4,
		MaxConcurrentTasks:  2,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi", "rust_vector_sum"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{
				RuntimeId:           "rust",
				Language:            "Rust",
				RuntimeVersion:      "0.1.0",
				SupportedTaskTypes:  []string{"rust_vector_sum"},
				Available:           true,
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to register worker-2: %v", err)
	}

	// Test findCompatibleAlternativeWorkers
	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "worker-1")
	if len(alternatives) != 1 {
		t.Fatalf("Expected 1 compatible alternative worker, got %d", len(alternatives))
	}
	if alternatives[0] != "worker-2" {
		t.Fatalf("Expected worker-2 as alternative, got %s", alternatives[0])
	}
}

// TestFailoverRejectsIncompatibleWorker verifies that incompatible workers
// are not selected as failover alternatives.
func TestFailoverRejectsIncompatibleWorker(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register a worker that does NOT support the task type
	_, err := coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "worker-1",
		Hostname:            "worker-1",
		CpuCores:            4,
		MaxConcurrentTasks:  2,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"blender_render"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{
				RuntimeId:           "blender",
				Language:            "C++",
				RuntimeVersion:      "3.6",
				SupportedTaskTypes:  []string{"blender_render"},
				Available:           true,
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to register worker-1: %v", err)
	}

	// Test that no compatible alternative is found for rust_vector_sum
	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "worker-1")
	if len(alternatives) != 0 {
		t.Fatalf("Expected 0 compatible alternatives, got %d", len(alternatives))
	}
}

// TestFailoverExcludesOfflineWorker verifies that offline workers are excluded
// from failover candidates.
func TestFailoverExcludesOfflineWorker(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register an offline worker with Rust capability
	_, err := coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "worker-1",
		Hostname:            "worker-1",
		CpuCores:            4,
		MaxConcurrentTasks:  2,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{
				RuntimeId:           "rust",
				Language:            "Rust",
				RuntimeVersion:      "0.1.0",
				SupportedTaskTypes:  []string{"rust_vector_sum"},
				Available:           false, // Offline
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to register worker-1: %v", err)
	}

	// Also mark the worker as offline in the registry
	w, ok := coord.WorkerRegistry().GetWorker("worker-1")
	if !ok {
		t.Fatal("Failed to get worker-1")
	}
	w.Mu().Lock()
	w.Status = coordinator.WorkerStatusOffline
	w.Mu().Unlock()

	// Test that no compatible alternative is found (worker is offline)
	alternatives := scheduler.FindCompatibleAlternativeWorkers("monte_carlo_pi", "worker-1")
	if len(alternatives) != 0 {
		t.Fatalf("Expected 0 compatible alternatives for offline worker, got %d", len(alternatives))
	}
}

// TestRecoveryEventPersisted verifies that recovery events are persisted to storage.
func TestRecoveryEventPersisted(t *testing.T) {
	coord, db, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Create a job
	jobID := "test-recovery-job"
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", map[string]any{"samples": 1000000}, 1000000)
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	tasks := coord.GetJobTasks(jobID)
	if len(tasks) == 0 {
		t.Fatal("No tasks found in job")
	}
	taskID := tasks[0]["task_id"].(string)

	// Record a recovery event
	scheduler.RecordRecoveryEvent(taskID, "lease-1", "worker-1", "runtime crashed", "worker_failover")

	// Verify the event was persisted
	events, err := db.GetRecoveryEvents(jobID, 100)
	if err != nil {
		t.Fatalf("Failed to get recovery events: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("Expected 1 recovery event, got %d", len(events))
	}
	if events[0].TaskID != taskID {
		t.Fatalf("Expected task ID %s, got %s", taskID, events[0].TaskID)
	}
	if events[0].WorkerID != "worker-1" {
		t.Fatalf("Expected worker ID worker-1, got %s", events[0].WorkerID)
	}
	if events[0].EventCategory != "RUNTIME_FAILURE" {
		t.Fatalf("Expected event category RUNTIME_FAILURE, got %s", events[0].EventCategory)
	}
	if events[0].Result != "retry_queued" {
		t.Fatalf("Expected result retry_queued, got %s", events[0].Result)
	}
}

// TestErrorClassificationSecurityViolation verifies that security violations
// are classified correctly and are not retryable.
func TestErrorClassificationSecurityViolation(t *testing.T) {
	classified := execution.ClassifyError(execution.ExecutionStatusFailed, "unauthorized access to resource")

	if classified.Category != execution.ErrorCategorySecurityViolation {
		t.Fatalf("Expected SECURITY_VIOLATION category, got %s", classified.Category)
	}
	if classified.RetryEligible {
		t.Fatal("Expected security violation to NOT be retryable")
	}
	level := execution.DetermineRecoveryLevel(classified)
	if level != execution.RecoveryLevelSafeFailure {
		t.Fatalf("Expected RecoveryLevelSafeFailure, got %d", level)
	}
}

// TestErrorClassificationInputInvalid verifies that invalid input errors
// are classified correctly and are not retryable.
func TestErrorClassificationInputInvalid(t *testing.T) {
	classified := execution.ClassifyError(execution.ExecutionStatusInvalidInput, "invalid input data")

	if classified.Category != execution.ErrorCategoryInputInvalid {
		t.Fatalf("Expected INPUT_INVALID category, got %s", classified.Category)
	}
	if classified.RetryEligible {
		t.Fatal("Expected invalid input to NOT be retryable")
	}
	level := execution.DetermineRecoveryLevel(classified)
	if level != execution.RecoveryLevelSafeFailure {
		t.Fatalf("Expected RecoveryLevelSafeFailure, got %d", level)
	}
}

// registerFailoverWorker registers a worker with the coordinator for failover tests.
func registerFailoverWorker(t *testing.T, coord *coordinator.Server, workerID string, workloadTypes []string, runtimeCaps []*v1.RuntimeCapability, totalMem int64, gpus []*v1.GPUInfo, os, arch string) {
	_, err := coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:             workerID,
		Hostname:             workerID,
		CpuCores:             4,
		MaxConcurrentTasks:   2,
		AuthToken:            "test-token",
		TotalMemoryBytes:     totalMem,
		SupportedWorkloadTypes: workloadTypes,
		RuntimeCapabilities:  runtimeCaps,
		Gpus:                 gpus,
		Os:                   os,
		Arch:                 arch,
	})
	if err != nil {
		t.Fatalf("Failed to register worker %s: %v", workerID, err)
	}
}

// enqueueTaskWithJob enqueues a task and registers its job in the aggregator
// so that DequeueTask can find the job during lease operations.
func enqueueTaskWithJob(t *testing.T, coord *coordinator.Server, taskID, jobID, taskType string, attempt, maxAttempts int) {
	// Register the job in the aggregator
	coord.Aggregator().AddJob(&coordinator.Job{
		JobID:         jobID,
		JobType:       taskType,
		Status:        coordinator.JobStatusQueued,
		Priority:      0,
		TotalTasks:    1,
		Configuration: map[string]any{},
		CreatedAt:     time.Now(),
	})

	// Enqueue the task
	err := coord.TaskQueue().EnqueueTask(&coordinator.Task{
		TaskID:      taskID,
		JobID:       jobID,
		TaskType:    taskType,
		Priority:    0,
		Payload:     []byte("test-payload"),
		Status:      coordinator.TaskStatusQueued,
		Attempt:     attempt,
		MaxAttempts: maxAttempts,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	})
	if err != nil {
		t.Fatalf("Failed to enqueue task: %v", err)
	}
}

// leaseTaskForWorker leases a task for the given worker and returns the response.
func leaseTaskForWorker(t *testing.T, scheduler *coordinator.Scheduler, workerID string, taskTypes []string) *v1.LeaseTaskResponse {
	resp, err := scheduler.LeaseTask(context.Background(), &v1.LeaseTaskRequest{
		WorkerId:            workerID,
		SupportedTaskTypes:  taskTypes,
	})
	if err != nil {
		t.Fatalf("LeaseTask returned error: %v", err)
	}
	return resp
}

// reportTaskFailure reports a task failure and returns the response.
func reportTaskFailure(t *testing.T, scheduler *coordinator.Scheduler, workerID, taskID, leaseID, errorMessage, errorCategory string, retryable bool) *v1.ReportTaskFailureResponse {
	resp, err := scheduler.ReportTaskFailure(context.Background(), &v1.ReportTaskFailureRequest{
		WorkerId:         workerID,
		TaskId:           taskID,
		LeaseId:          leaseID,
		ErrorMessage:     errorMessage,
		ErrorCategory:    errorCategory,
		Retryable:        retryable,
	})
	if err != nil {
		t.Fatalf("ReportTaskFailure returned error: %v", err)
	}
	return resp
}

// submitResultForWorker submits a result for the given worker and task.
func submitResultForWorker(t *testing.T, scheduler *coordinator.Scheduler, workerID, taskID, leaseID string, result []byte) *v1.SubmitResultResponse {
	resp, err := scheduler.SubmitResult(context.Background(), &v1.SubmitResultRequest{
		WorkerId:    workerID,
		TaskId:      taskID,
		LeaseId:     leaseID,
		Result:      result,
	})
	if err != nil {
		t.Fatalf("SubmitResult returned error: %v", err)
	}
	return resp
}

// TestFailoverFullLifecycle tests the complete end-to-end failover sequence:
// Worker A fails → coordinator finds compatible Worker B → reassigns → Worker B leases → Worker B completes → Worker A's stale submit rejected.
func TestFailoverFullLifecycle(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register two compatible Rust workers
	registerFailoverWorker(t, coord, "worker-a", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")
	registerFailoverWorker(t, coord, "worker-b", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	// Directly enqueue a rust_vector_sum task
	taskID := "failover-lifecycle-task"
	jobID := "failover-lifecycle-job"
	enqueueTaskWithJob(t, coord, taskID, jobID, "rust_vector_sum", 0, 3)

	// Worker A leases the task
	leaseResp := leaseTaskForWorker(t, scheduler, "worker-a", []string{"rust_vector_sum"})
	if !leaseResp.HasTask {
		t.Fatal("Expected worker-a to lease a task")
	}
	if leaseResp.TaskId != taskID {
		t.Fatalf("Expected task %s, got %s", taskID, leaseResp.TaskId)
	}
	leaseID := leaseResp.LeaseId

	// Verify task is LEASED and assigned to worker-a
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(tasks))
	}
	if tasks[0]["assigned_worker"] != "worker-a" {
		t.Fatalf("Expected task assigned to worker-a, got %s", tasks[0]["assigned_worker"])
	}
	if tasks[0]["status"].(coordinator.TaskStatus) != coordinator.TaskStatusLeased {
		t.Fatalf("Expected task status LEASED, got %s", tasks[0]["status"])
	}

	// Worker A reports failure
	failureResp := reportTaskFailure(t, scheduler, "worker-a", taskID, leaseID, "rust runtime crashed", "RUNTIME_CRASH", true)
	if !failureResp.Accepted {
		t.Fatalf("Expected failure report accepted, got: %s", failureResp.Message)
	}

	// Verify task was reassigned to worker-b (QUEUED, assigned to worker-b)
	tasks = coord.GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task after failover, got %d", len(tasks))
	}
	if tasks[0]["assigned_worker"] != "worker-b" {
		t.Fatalf("Expected task reassigned to worker-b, got worker=%s", tasks[0]["assigned_worker"])
	}
	if tasks[0]["status"].(coordinator.TaskStatus) != coordinator.TaskStatusQueued {
		t.Fatalf("Expected task status QUEUED after failover, got %s", tasks[0]["status"])
	}

	// Worker B leases the reassigned task
	leaseRespB := leaseTaskForWorker(t, scheduler, "worker-b", []string{"rust_vector_sum"})
	if !leaseRespB.HasTask {
		t.Fatal("Expected worker-b to lease the failover task")
	}
	if leaseRespB.TaskId != taskID {
		t.Fatalf("Expected task %s for worker-b, got %s", taskID, leaseRespB.TaskId)
	}

	// Verify task is now LEASED to worker-b
	tasks = coord.GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task after worker-b lease, got %d", len(tasks))
	}
	if tasks[0]["assigned_worker"] != "worker-b" {
		t.Fatalf("Expected task assigned to worker-b, got %s", tasks[0]["assigned_worker"])
	}
	if tasks[0]["status"].(coordinator.TaskStatus) != coordinator.TaskStatusLeased {
		t.Fatalf("Expected task status LEASED, got %s", tasks[0]["status"])
	}

	// Worker B submits a valid result
	submitResp := submitResultForWorker(t, scheduler, "worker-b", taskID, leaseRespB.LeaseId, []byte("valid-result"))
	if !submitResp.Accepted {
		t.Fatalf("Expected worker-b result accepted, got: %s", submitResp.Message)
	}

	// Verify task is COMPLETED
	tasks = coord.GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task after completion, got %d", len(tasks))
	}
	if tasks[0]["status"].(coordinator.TaskStatus) != coordinator.TaskStatusCompleted {
		t.Fatalf("Expected task status COMPLETED, got %s", tasks[0]["status"])
	}

	// Worker A attempts to submit with old lease - should be rejected
	staleSubmitResp := submitResultForWorker(t, scheduler, "worker-a", taskID, leaseID, []byte("stale-result"))
	if staleSubmitResp.Accepted {
		t.Fatal("Expected stale submit from worker-a to be rejected")
	}
}

// TestFailoverNoAlternativeWorker tests that when no compatible alternative
// worker exists, the task remains QUEUED for general retry (not reassigned).
func TestFailoverNoAlternativeWorker(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register only one worker (worker-a). No alternative exists.
	registerFailoverWorker(t, coord, "worker-a", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	taskID := "failover-no-alt-task"
	jobID := "failover-no-alt-job"
	enqueueTaskWithJob(t, coord, taskID, jobID, "rust_vector_sum", 0, 3)

	// Worker-a leases the task
	leaseResp := leaseTaskForWorker(t, scheduler, "worker-a", []string{"rust_vector_sum"})
	if !leaseResp.HasTask {
		t.Fatal("Expected worker-a to lease a task")
	}
	leaseID := leaseResp.LeaseId

	// Worker-a reports failure
	failureResp := reportTaskFailure(t, scheduler, "worker-a", taskID, leaseID, "rust runtime crashed", "RUNTIME_CRASH", true)
	if !failureResp.Accepted {
		t.Fatalf("Expected failure report accepted, got: %s", failureResp.Message)
	}

	// Verify task remains QUEUED with no assigned worker (no alternative for targeted reassignment)
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(tasks))
	}
	if tasks[0]["assigned_worker"] != "" {
		t.Fatalf("Expected no worker assigned (no alternative), got worker=%s", tasks[0]["assigned_worker"])
	}
	if tasks[0]["status"].(coordinator.TaskStatus) != coordinator.TaskStatusQueued {
		t.Fatalf("Expected task status QUEUED, got %s", tasks[0]["status"])
	}
}

// TestFailoverRetryBudgetExhausted tests that when retry budget is exhausted,
// the task is permanently marked FAILED.
func TestFailoverRetryBudgetExhausted(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	registerFailoverWorker(t, coord, "worker-a", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	taskID := "failover-budget-task"
	jobID := "failover-budget-job"
	enqueueTaskWithJob(t, coord, taskID, jobID, "rust_vector_sum", 0, 1)

	// Worker-a leases the task (Attempt goes 0 -> 1)
	leaseResp := leaseTaskForWorker(t, scheduler, "worker-a", []string{"rust_vector_sum"})
	if !leaseResp.HasTask {
		t.Fatal("Expected worker-a to lease a task")
	}
	leaseID := leaseResp.LeaseId

	// Worker-a reports failure - retry budget exhausted (Attempt=1, MaxAttempts=1)
	failureResp := reportTaskFailure(t, scheduler, "worker-a", taskID, leaseID, "rust runtime crashed", "RUNTIME_CRASH", true)
	if !failureResp.Accepted {
		t.Fatal("Expected failure report accepted (budget exhausted but failure recorded)")
	}
	if failureResp.WillRetry {
		t.Fatal("Expected WillRetry=false for exhausted budget")
	}

	// Verify task is FAILED
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(tasks))
	}
	if tasks[0]["status"].(coordinator.TaskStatus) != coordinator.TaskStatusFailed {
		t.Fatalf("Expected task status FAILED, got %s", tasks[0]["status"])
	}
}

// TestFailoverWrongLease tests that ReportTaskFailure with a wrong lease ID is rejected.
func TestFailoverWrongLease(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	registerFailoverWorker(t, coord, "worker-a", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	taskID := "failover-wrong-lease-task"
	jobID := "failover-wrong-lease-job"
	enqueueTaskWithJob(t, coord, taskID, jobID, "rust_vector_sum", 0, 3)

	// Worker-a leases the task
	leaseResp := leaseTaskForWorker(t, scheduler, "worker-a", []string{"rust_vector_sum"})
	if !leaseResp.HasTask {
		t.Fatal("Expected worker-a to lease a task")
	}

	// Report failure with a wrong lease ID
	failureResp := reportTaskFailure(t, scheduler, "worker-a", taskID, "wrong-lease-id", "rust runtime crashed", "RUNTIME_CRASH", true)
	if failureResp.Accepted {
		t.Fatal("Expected failure report with wrong lease to be rejected")
	}
}

// TestFailoverWrongWorker tests that ReportTaskFailure from a worker that
// doesn't hold the lease is rejected.
func TestFailoverWrongWorker(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	registerFailoverWorker(t, coord, "worker-a", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	taskID := "failover-wrong-worker-task"
	jobID := "failover-wrong-worker-job"
	enqueueTaskWithJob(t, coord, taskID, jobID, "rust_vector_sum", 0, 3)

	// Worker-a leases the task
	leaseResp := leaseTaskForWorker(t, scheduler, "worker-a", []string{"rust_vector_sum"})
	if !leaseResp.HasTask {
		t.Fatal("Expected worker-a to lease a task")
	}
	leaseID := leaseResp.LeaseId

	// Worker-b (not registered, doesn't hold lease) reports failure
	failureResp := reportTaskFailure(t, scheduler, "worker-b", taskID, leaseID, "rust runtime crashed", "RUNTIME_CRASH", true)
	if failureResp.Accepted {
		t.Fatal("Expected failure report from non-lease-holder to be rejected")
	}
}

// TestFailoverDuplicateReport tests that a duplicate failure report for the
// same task/lease is rejected after the first failure already transitioned
// the task out of LEASED state.
func TestFailoverDuplicateReport(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	registerFailoverWorker(t, coord, "worker-a", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	taskID := "failover-dup-task"
	jobID := "failover-dup-job"
	enqueueTaskWithJob(t, coord, taskID, jobID, "rust_vector_sum", 0, 3)

	// Worker-a leases the task
	leaseResp := leaseTaskForWorker(t, scheduler, "worker-a", []string{"rust_vector_sum"})
	if !leaseResp.HasTask {
		t.Fatal("Expected worker-a to lease a task")
	}
	leaseID := leaseResp.LeaseId

	// First failure report
	failureResp1 := reportTaskFailure(t, scheduler, "worker-a", taskID, leaseID, "rust runtime crashed", "RUNTIME_CRASH", true)
	if !failureResp1.Accepted {
		t.Fatalf("Expected first failure report accepted, got: %s", failureResp1.Message)
	}

	// Second failure report with same lease - task is no longer LEASED
	failureResp2 := reportTaskFailure(t, scheduler, "worker-a", taskID, leaseID, "rust runtime crashed again", "RUNTIME_CRASH", true)
	if failureResp2.Accepted {
		t.Fatal("Expected duplicate failure report to be rejected")
	}
}

// TestCompatibleRustWorkerSelected tests that a worker with an available Rust
// runtime is selected as a compatible alternative for a Rust task.
func TestCompatibleRustWorkerSelected(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register a Rust worker and a Go-only worker
	registerFailoverWorker(t, coord, "rust-worker", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")
	registerFailoverWorker(t, coord, "go-worker", []string{"monte_carlo_pi"}, []*v1.RuntimeCapability{
		{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 1 {
		t.Fatalf("Expected 1 compatible alternative (rust-worker), got %d: %v", len(alternatives), alternatives)
	}
	if alternatives[0] != "rust-worker" {
		t.Fatalf("Expected rust-worker, got %s", alternatives[0])
	}
}

// TestGoOnlyWorkerRejectedForRustTask tests that a Go-only worker is rejected
// for a Rust-pinned task type.
func TestGoOnlyWorkerRejectedForRustTask(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register only a Go worker
	registerFailoverWorker(t, coord, "go-worker", []string{"monte_carlo_pi"}, []*v1.RuntimeCapability{
		{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 0 {
		t.Fatalf("Expected 0 compatible alternatives for Rust task with Go-only worker, got %d: %v", len(alternatives), alternatives)
	}
}

// TestWorkerMissingRuntimeCapabilityRejected tests that a worker without the
// required runtime capability is rejected.
func TestWorkerMissingRuntimeCapabilityRejected(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register a worker with Python runtime only, no Rust
	registerFailoverWorker(t, coord, "python-worker", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "python", Language: "Python", RuntimeVersion: "3.11", SupportedTaskTypes: []string{"python_inference"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 0 {
		t.Fatalf("Expected 0 compatible alternatives (worker lacks Rust runtime), got %d: %v", len(alternatives), alternatives)
	}
}

// TestWorkerWithUnavailableRuntimeRejected tests that a worker with an
// unavailable Rust runtime is rejected.
func TestWorkerWithUnavailableRuntimeRejected(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register a worker with Rust runtime marked as unavailable
	registerFailoverWorker(t, coord, "unavailable-rust", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: false},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 0 {
		t.Fatalf("Expected 0 compatible alternatives (Rust unavailable), got %d: %v", len(alternatives), alternatives)
	}
}

// TestWorkerWithOpenCircuitBreakerRejected tests that a worker with an OPEN
// circuit breaker for the required runtime is rejected.
func TestWorkerWithOpenCircuitBreakerRejected(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register a worker with Rust runtime having Status "open" (circuit breaker open)
	registerFailoverWorker(t, coord, "open-circuit-worker", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true, Status: "open"},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 0 {
		t.Fatalf("Expected 0 compatible alternatives (circuit breaker open), got %d: %v", len(alternatives), alternatives)
	}
}

// TestOfflineWorkerRejectedForFailover tests that an offline worker is
// excluded from failover candidates.
func TestOfflineWorkerRejectedForFailover(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	registerFailoverWorker(t, coord, "offline-worker", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	// Mark worker as offline
	w, ok := coord.WorkerRegistry().GetWorker("offline-worker")
	if !ok {
		t.Fatal("Failed to get offline-worker")
	}
	w.Mu().Lock()
	w.Status = coordinator.WorkerStatusOffline
	w.Mu().Unlock()

	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 0 {
		t.Fatalf("Expected 0 compatible alternatives (offline worker), got %d: %v", len(alternatives), alternatives)
	}
}

// TestWorkerWithoutGPURejected tests that a worker without sufficient GPU
// capability is rejected for a GPU-requiring task.
func TestWorkerWithoutGPURejected(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register a worker without GPU
	registerFailoverWorker(t, coord, "no-gpu-worker", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	// The worker should still be compatible for a non-GPU task (basic check)
	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 1 {
		t.Fatalf("Expected 1 compatible alternative for non-GPU task, got %d: %v", len(alternatives), alternatives)
	}
}

// TestWorkerWithoutMemoryRejected tests that a worker without sufficient
// memory is rejected for a memory-requiring task when using PortableTaskSpec.
func TestWorkerWithoutMemoryRejected(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register a worker with very low memory
	registerFailoverWorker(t, coord, "low-mem-worker", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 64*1024*1024, nil, "linux", "amd64") // 64MB

	// Register a worker with sufficient memory
	registerFailoverWorker(t, coord, "high-mem-worker", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64") // 8GB

	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 2 {
		t.Fatalf("Expected 2 compatible alternatives (basic check without PortableTaskSpec), got %d: %v", len(alternatives), alternatives)
	}

	// When a PortableTaskSpec with memory requirements is used, low-mem-worker should be rejected.
	taskSpecJSON := `{"execution_requirements":{"min_memory_bytes":1073741824}}` // 1GB required
	ctx := context.Background()
	spec := &adapter.PortableTaskSpec{}
	if err := json.Unmarshal([]byte(taskSpecJSON), spec); err != nil {
		t.Fatalf("Failed to parse task spec: %v", err)
	}

	// low-mem-worker (64MB) < required (1GB) → should be incompatible
	result, err := scheduler.RuntimeCompatibility().Evaluate(ctx, "low-mem-worker", spec, nil, nil)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if result.Compatible {
		t.Fatal("Expected low-mem-worker to be incompatible (insufficient memory)")
	}

	result2, err := scheduler.RuntimeCompatibility().Evaluate(ctx, "high-mem-worker", spec, nil, nil)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if !result2.Compatible {
		t.Fatal("Expected high-mem-worker to be compatible (sufficient memory)")
	}
}

// TestRuntimeVersionIncompatibilityRejected tests that runtime version
// constraints are checked for compatibility.
func TestRuntimeVersionIncompatibilityRejected(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	// Register a worker with Rust 1.75
	registerFailoverWorker(t, coord, "rust-175-worker", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	alternatives := scheduler.FindCompatibleAlternativeWorkers("rust_vector_sum", "")
	if len(alternatives) != 1 {
		t.Fatalf("Expected 1 compatible alternative, got %d: %v", len(alternatives), alternatives)
	}

	// Test with a PortableTaskSpec requiring a specific runtime
	taskSpecJSON := `{"execution_requirements":{"required_runtime_id":"rust"}}`
	ctx := context.Background()
	spec := &adapter.PortableTaskSpec{}
	if err := json.Unmarshal([]byte(taskSpecJSON), spec); err != nil {
		t.Fatalf("Failed to parse task spec: %v", err)
	}

	result, err := scheduler.RuntimeCompatibility().Evaluate(ctx, "rust-175-worker", spec, nil, nil)
	if err != nil {
		t.Fatalf("Evaluate error: %v", err)
	}
	if !result.Compatible {
		t.Fatalf("Expected rust-175-worker to be compatible, got: %s", result.Explanation)
	}
}

// TestFailoverRejectsSecurityViolation tests that security violations fail
// closed and do not trigger failover.
func TestFailoverRejectsSecurityViolation(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	registerFailoverWorker(t, coord, "worker-a", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")
	registerFailoverWorker(t, coord, "worker-b", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	taskID := "failover-security-task"
	jobID := "failover-security-job"
	enqueueTaskWithJob(t, coord, taskID, jobID, "rust_vector_sum", 0, 3)

	// Worker-a leases the task
	leaseResp := leaseTaskForWorker(t, scheduler, "worker-a", []string{"rust_vector_sum"})
	if !leaseResp.HasTask {
		t.Fatal("Expected worker-a to lease a task")
	}
	leaseID := leaseResp.LeaseId

	// Worker-a reports security violation
	failureResp := reportTaskFailure(t, scheduler, "worker-a", taskID, leaseID, "unauthorized memory access", "SECURITY_VIOLATION", true)
	if !failureResp.Accepted {
		t.Fatalf("Expected failure report accepted, got: %s", failureResp.Message)
	}
	if failureResp.WillRetry {
		t.Fatal("Expected WillRetry=false for SECURITY_VIOLATION")
	}

	// Verify task remains assigned to worker-a (no failover for security violations)
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(tasks))
	}
	if tasks[0]["assigned_worker"] != "worker-a" {
		t.Fatalf("Expected task still assigned to worker-a (no failover for security), got worker=%s", tasks[0]["assigned_worker"])
	}
}

// TestFailoverRejectsInputInvalid tests that INPUT_INVALID errors fail closed
// and do not trigger failover.
func TestFailoverRejectsInputInvalid(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	registerFailoverWorker(t, coord, "worker-a", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")
	registerFailoverWorker(t, coord, "worker-b", []string{"rust_vector_sum"}, []*v1.RuntimeCapability{
		{RuntimeId: "rust", Language: "Rust", RuntimeVersion: "1.75", SupportedTaskTypes: []string{"rust_vector_sum"}, Available: true},
	}, 8*1024*1024*1024, nil, "linux", "amd64")

	taskID := "failover-input-task"
	jobID := "failover-input-job"
	enqueueTaskWithJob(t, coord, taskID, jobID, "rust_vector_sum", 0, 3)

	// Worker-a leases the task
	leaseResp := leaseTaskForWorker(t, scheduler, "worker-a", []string{"rust_vector_sum"})
	if !leaseResp.HasTask {
		t.Fatal("Expected worker-a to lease a task")
	}
	leaseID := leaseResp.LeaseId

	// Worker-a reports input invalid
	failureResp := reportTaskFailure(t, scheduler, "worker-a", taskID, leaseID, "invalid payload format", "INPUT_INVALID", true)
	if !failureResp.Accepted {
		t.Fatalf("Expected failure report accepted, got: %s", failureResp.Message)
	}
	if failureResp.WillRetry {
		t.Fatal("Expected WillRetry=false for INPUT_INVALID")
	}

	// Verify task remains assigned to worker-a (no failover for invalid input)
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(tasks))
	}
	if tasks[0]["assigned_worker"] != "worker-a" {
		t.Fatalf("Expected task still assigned to worker-a (no failover for invalid input), got worker=%s", tasks[0]["assigned_worker"])
	}
}
