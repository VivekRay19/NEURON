package coordinator_test

import (
	"context"
	"testing"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/execution"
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
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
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
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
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
	alternatives := scheduler.FindCompatibleAlternativeWorkers("monte_carlo_pi", "worker-1")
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
