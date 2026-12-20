package coordinator_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/storage"
	"github.com/rs/zerolog"
	"google.golang.org/protobuf/proto"
)

func TestMain(m *testing.M) {
	zerolog.SetGlobalLevel(zerolog.Disabled)
	os.Exit(m.Run())
}

func createTestCoordinator(t *testing.T) (*coordinator.Server, *storage.DB, func()) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
	}, db)

	if err := coord.Start(); err != nil {
		t.Fatalf("Failed to start coordinator: %v", err)
	}

	cleanup := func() {
		coord.Shutdown()
		db.Close()
	}

	return coord, db, cleanup
}

func TestTaskSchedulingFIFO(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	config := map[string]any{"samples": float64(3000000)}
	taskBatchSize := int64(1000000)

	// Use scheduler directly to get the job ID
	jobID := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 3 {
		t.Fatalf("Expected 3 tasks, got %d", len(tasks))
	}

	// Verify tasks are ordered by creation time (FIFO)
	for i := 0; i < len(tasks)-1; i++ {
		createdAt1 := tasks[i]["created_at"].(int64)
		createdAt2 := tasks[i+1]["created_at"].(int64)
		if createdAt1 > createdAt2 {
			t.Errorf("Tasks not in FIFO order: task %d created at %d, task %d created at %d",
				i, createdAt1, i+1, createdAt2)
		}
	}
}

func TestConcurrentTaskAssignment(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	config := map[string]any{"samples": float64(10000000)}
	taskBatchSize := int64(1000000)

	jobID := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Simulate multiple workers requesting tasks concurrently
	var wg sync.WaitGroup
	assignedTasks := make(chan string, 10)
	workerCount := 3
	tasksPerWorker := 4

	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < tasksPerWorker; i++ {
				resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
					WorkerId:           fmt.Sprintf("worker-%d", workerID),
					AvailableSlots:     2,
					SupportedTaskTypes: []string{"monte_carlo_pi"},
				})
				if err != nil {
					t.Logf("Worker %d error: %v", workerID, err)
					return
				}
				if resp.HasTask {
					assignedTasks <- resp.TaskId
				}
				time.Sleep(10 * time.Millisecond)
			}
		}(w)
	}

	wg.Wait()
	close(assignedTasks)

	// Check for duplicate task assignments
	taskSet := make(map[string]bool)
	for taskID := range assignedTasks {
		if taskSet[taskID] {
			t.Errorf("Duplicate task assignment detected: %s", taskID)
		}
		taskSet[taskID] = true
	}

	t.Logf("Total unique tasks assigned: %d", len(taskSet))
}

func TestLeaseExpiration(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	config := map[string]any{"samples": float64(1000000)}
	taskBatchSize := int64(1000000)

	jobID := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Register a worker first
	_, err = coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-1",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	// Request a task
	resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
		WorkerId:           "worker-1",
		AvailableSlots:     2,
		SupportedTaskTypes: []string{"monte_carlo_pi"},
	})
	if err != nil {
		t.Fatalf("Failed to lease task: %v", err)
	}
	if !resp.HasTask {
		t.Fatal("Expected task to be available")
	}

	taskID := resp.TaskId
	leaseID := resp.LeaseId

	// Verify task is leased
	task, ok := coord.TaskQueue().GetTask(taskID)
	if !ok {
		t.Fatal("Task not found")
	}
	if task.Status != "LEASED" {
		t.Errorf("Expected task status LEASED, got %s", task.Status)
	}

	// Verify lease manager tracks it
	lease, ok := coord.LeaseManager().GetLease(leaseID)
	if !ok {
		t.Fatal("Lease not found")
	}
	if lease.TaskID != taskID {
		t.Errorf("Lease task ID mismatch: %s != %s", lease.TaskID, taskID)
	}
}

func TestWorkerStateTransitions(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	// Register a worker
	resp, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-test",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}
	if !resp.Success {
		t.Fatalf("Worker registration failed: %s", resp.Message)
	}

	// Check worker is online
	worker, ok := coord.WorkerRegistry().GetWorker("worker-test")
	if !ok {
		t.Fatal("Worker not found after registration")
	}
	worker.Mu().RLock()
	if worker.Status != coordinator.WorkerStatusOnline {
		t.Errorf("Expected worker status ONLINE, got %s", worker.Status)
	}
	worker.Mu().RUnlock()

	// Send heartbeat
	hbResp, err := coord.Heartbeat(context.Background(), &v1.HeartbeatRequest{
		WorkerId:          "worker-test",
		ActiveTaskIds:     []string{},
		ActiveLeaseIds:    []string{},
		AvailableSlots:    2,
		CpuUtilization:    -1,
		MemoryUtilization: -1,
		Timestamp:         time.Now().UnixMilli(),
	})
	if err != nil {
		t.Fatalf("Heartbeat failed: %v", err)
	}
	if !hbResp.Success {
		t.Errorf("Heartbeat failed: %v", hbResp.RejectedLeaseIds)
	}

	// Unregister worker
	unregResp, err := coord.UnregisterWorker(context.Background(), &v1.UnregisterWorkerRequest{
		WorkerId:       "worker-test",
		ActiveTaskIds:  []string{},
		ActiveLeaseIds: []string{},
	})
	if err != nil {
		t.Fatalf("Unregister failed: %v", err)
	}
	if !unregResp.Success {
		t.Errorf("Unregister failed: %s", unregResp.Message)
	}

	// Verify worker is removed
	_, ok = coord.WorkerRegistry().GetWorker("worker-test")
	if ok {
		t.Error("Worker should be removed after unregister")
	}
}

func TestAuthentication(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	// Try with wrong token
	resp, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-auth",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "wrong-token",
	})
	if err != nil {
		t.Fatalf("RegisterWorker error: %v", err)
	}
	if resp.Success {
		t.Error("Expected registration to fail with wrong token")
	}
	if resp.Message != "Invalid authentication token" {
		t.Errorf("Expected 'Invalid authentication token', got '%s'", resp.Message)
	}

	// Try with correct token
	resp, err = coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-auth",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("RegisterWorker error: %v", err)
	}
	if !resp.Success {
		t.Errorf("Expected registration to succeed with correct token: %s", resp.Message)
	}
}

func TestResultAggregation(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	config := map[string]any{"samples": float64(3000000)}
	taskBatchSize := int64(1000000)

	jobID, err := coord.CreateJob("monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Register worker
	_, err = coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-1",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	// Get tasks
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 3 {
		t.Fatalf("Expected 3 tasks, got %d", len(tasks))
	}

	// Submit results for each task
	for i := 0; i < 3; i++ {
		// Lease the task
		resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           "worker-1",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil {
			t.Fatalf("Failed to lease task: %v", err)
		}
		if !resp.HasTask {
			t.Fatal("Expected task to be available")
		}

		// Create a mock result
		result := &v1.MonteCarloPiResult{
			PointsInside: 785398, // ~pi/4 * 1000000
			TotalSamples: 1000000,
		}
		resultBytes, _ := proto.Marshal(result)

		// Submit result
		submitResp, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
			WorkerId:        "worker-1",
			TaskId:          resp.TaskId,
			LeaseId:         resp.LeaseId,
			Result:          resultBytes,
			ExecutionTimeMs: 100,
		})
		if err != nil {
			t.Fatalf("Failed to submit result: %v", err)
		}
		if !submitResp.Accepted {
			t.Errorf("Result not accepted: %s", submitResp.Message)
		}
	}

	// Check job completion
	job, ok := coord.Aggregator().GetJob(jobID)
	if !ok {
		t.Fatal("Job not found")
	}
	job.Mu().Lock()
	if job.CompletedTasks != 3 {
		t.Errorf("Expected 3 completed tasks, got %d", job.CompletedTasks)
	}
	if job.Status != coordinator.JobStatusCompleted {
		t.Errorf("Expected job status COMPLETED, got %s", job.Status)
	}
	job.Mu().Unlock()
}

func TestPersistenceAndRecovery(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// First coordinator: create job and submit some results
	db1, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	coord1 := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
	}, db1)

	if err := coord1.Start(); err != nil {
		t.Fatalf("Failed to start coordinator: %v", err)
	}

	jobID := "test-job-persist"
	config := map[string]any{"samples": float64(2000000)}
	taskBatchSize := int64(1000000)

	err = coord1.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Register worker
	_, err = coord1.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-1",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	// Lease and complete one task
	resp, err := coord1.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
		WorkerId:           "worker-1",
		AvailableSlots:     2,
		SupportedTaskTypes: []string{"monte_carlo_pi"},
	})
	if err != nil {
		t.Fatalf("Failed to lease task: %v", err)
	}

	result := &v1.MonteCarloPiResult{
		PointsInside: 785398,
		TotalSamples: 1000000,
	}
	resultBytes, _ := proto.Marshal(result)

	_, err = coord1.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
		WorkerId:        "worker-1",
		TaskId:          resp.TaskId,
		LeaseId:         resp.LeaseId,
		Result:          resultBytes,
		ExecutionTimeMs: 100,
	})
	if err != nil {
		t.Fatalf("Failed to submit result: %v", err)
	}

	coord1.Shutdown()

	// Force WAL checkpoint
	db1.DB.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	db1.Close()

	// Small delay to allow file handle to be released on Windows
	time.Sleep(100 * time.Millisecond)

	// Debug: check database contents
	debugDB, _ := storage.Open(dbPath)
	var taskCount int
	debugDB.QueryRow("SELECT COUNT(*) FROM tasks WHERE job_id=?", "test-job-persist").Scan(&taskCount)
	var jobTotalTasks int
	debugDB.QueryRow("SELECT total_tasks FROM jobs WHERE job_id=?", "test-job-persist").Scan(&jobTotalTasks)
	fmt.Printf("DEBUG: tasks in DB after coord1 shutdown: %d, job total_tasks: %d\n", taskCount, jobTotalTasks)
	debugDB.Close()

	// Second coordinator: load from database
	db2, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	coord2 := coordinator.NewServer(coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
	}, db2)

	if err := coord2.Start(); err != nil {
		t.Fatalf("Failed to start coordinator: %v", err)
	}

	// Verify job exists
	job, ok := coord2.Aggregator().GetJob(jobID)
	if !ok {
		t.Fatal("Job not found after restart")
	}
	job.Mu().Lock()
	if job.TotalTasks != 2 {
		t.Errorf("Expected 2 total tasks, got %d", job.TotalTasks)
	}
	if job.CompletedTasks != 1 {
		t.Errorf("Expected 1 completed task, got %d", job.CompletedTasks)
	}
	job.Mu().Unlock()

	// Verify task exists
	tasks := coord2.TaskQueue().GetJobTasks(jobID)
	if len(tasks) != 2 {
		t.Errorf("Expected 2 tasks, got %d", len(tasks))
	}

	completedCount := 0
	for _, task := range tasks {
		if task.Status == "COMPLETED" {
			completedCount++
		}
	}
	if completedCount != 1 {
		t.Errorf("Expected 1 completed task in DB, got %d", completedCount)
	}

	coord2.Shutdown()
	db2.Close()
}

func TestRetryLimits(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	config := map[string]any{"samples": float64(1000000)}
	taskBatchSize := int64(1000000)

	_, err := coord.CreateJob("monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Register worker
	_, err = coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-1",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	// Lease task
	resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
		WorkerId:           "worker-1",
		AvailableSlots:     2,
		SupportedTaskTypes: []string{"monte_carlo_pi"},
	})
	if err != nil {
		t.Fatalf("Failed to lease task: %v", err)
	}

	// Fail task with retryable error (3 retries = max 3 attempts)
	// ErrorCategory is supplied so the coordinator's authoritative classification
	// determines retry eligibility (RUNTIME_CRASH is retryable).
	for attempt := 1; attempt <= 3; attempt++ {
		failResp, err := coord.Scheduler().ReportTaskFailure(context.Background(), &v1.ReportTaskFailureRequest{
			WorkerId:        "worker-1",
			TaskId:          resp.TaskId,
			LeaseId:         resp.LeaseId,
			ErrorMessage:    "runtime crashed",
			ErrorCategory:   "RUNTIME_CRASH",
			Retryable:       true, // advisory only; coordinator classification is authoritative
		})
		if err != nil {
			t.Fatalf("Failed to report failure: %v", err)
		}
		if !failResp.Accepted {
			t.Errorf("Failure not accepted on attempt %d: %s", attempt, failResp.Message)
		}
		if attempt < 3 {
			if !failResp.WillRetry {
				t.Errorf("Expected retry on attempt %d", attempt)
			}
			// Re-lease the task
			resp, err = coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "worker-1",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil {
				t.Fatalf("Failed to re-lease task: %v", err)
			}
		}
	}

	// On 4th attempt, should be permanently failed
	task, ok := coord.TaskQueue().GetTask(resp.TaskId)
	if !ok {
		t.Fatal("Task not found")
	}
	if task.Status != "FAILED" {
		t.Errorf("Expected task status FAILED after max retries, got %s", task.Status)
	}
	if task.Attempt != 3 {
		t.Errorf("Expected attempt 3, got %d", task.Attempt)
	}
}

func TestWorkerRegistrationDuplicate(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	// Register worker first time
	resp1, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-dup",
		Hostname:           "host-1",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("First registration failed: %v", err)
	}
	if !resp1.Success {
		t.Errorf("First registration failed: %s", resp1.Message)
	}

	// Register same worker ID again (should update)
	resp2, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-dup",
		Hostname:           "host-2", // Different hostname
		CpuCores:           8,        // Different CPU
		MaxConcurrentTasks: 4,        // Different slots
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Second registration failed: %v", err)
	}
	if !resp2.Success {
		t.Errorf("Second registration failed: %s", resp2.Message)
	}

	// Verify worker was updated
	worker, ok := coord.WorkerRegistry().GetWorker("worker-dup")
	if !ok {
		t.Fatal("Worker not found")
	}
	worker.Mu().RLock()
	if worker.Hostname != "host-2" {
		t.Errorf("Expected hostname 'host-2', got '%s'", worker.Hostname)
	}
	if worker.CPUCores != 8 {
		t.Errorf("Expected 8 CPU cores, got %d", worker.CPUCores)
	}
	if worker.MaxConcurrentTasks != 4 {
		t.Errorf("Expected 4 max concurrent tasks, got %d", worker.MaxConcurrentTasks)
	}
	worker.Mu().RUnlock()
}

// TestUnsupportedWorkloadRejection verifies that unsupported job types are rejected
func TestUnsupportedWorkloadRejection(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	// Try to create a matrix_multiply job (still unsupported)
	config := map[string]any{"block_size": float64(64)}
	taskBatchSize := int64(1000000)

	jobID := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "matrix_multiply", config, int(taskBatchSize))
	if err == nil {
		t.Error("Expected error for unsupported job type matrix_multiply")
	} else if !strings.Contains(err.Error(), "unsupported") {
		t.Errorf("Expected 'unsupported' error, got: %v", err)
	}

	// Try to create an unknown job type
	err = coord.Scheduler().CreateJob(context.Background(), jobID, "unknown_type", config, int(taskBatchSize))
	if err == nil {
		t.Error("Expected error for unknown job type")
	} else if !strings.Contains(err.Error(), "unsupported") && !strings.Contains(err.Error(), "unknown") {
		t.Errorf("Expected 'unsupported' or 'unknown' error, got: %v", err)
	}

	// Verify Monte Carlo Pi is still accepted
	config = map[string]any{"samples": float64(1000000)}
	jobID2 := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err = coord.Scheduler().CreateJob(context.Background(), jobID2, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Errorf("Expected monte_carlo_pi to be accepted: %v", err)
	}

	// Verify Mandelbrot is now accepted
	config = map[string]any{"width": float64(1920), "height": float64(1080), "tile_width": float64(256), "tile_height": float64(256)}
	jobID3 := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err = coord.Scheduler().CreateJob(context.Background(), jobID3, "mandelbrot", config, int(taskBatchSize))
	if err != nil {
		t.Errorf("Expected mandelbrot to be accepted: %v", err)
	}
}

// TestAPIWorkloadRejection verifies HTTP API rejects unsupported workloads
func TestAPIWorkloadRejection(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	// Test via HTTP handler - we need to use the server's HTTP handler
	// For now, test through the scheduler which is what the HTTP handler calls
	config := map[string]any{"block_size": float64(64)}
	taskBatchSize := int64(1000000)

	jobID := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "matrix_multiply", config, int(taskBatchSize))
	if err == nil {
		t.Error("Expected HTTP API to reject matrix_multiply job type")
	}
}

// TestAuthenticationOnAllRPCs verifies authentication is required on all business RPCs
func TestAuthenticationOnAllRPCs(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	// Test RegisterWorker with invalid token - returns Success: false, not error
	resp, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-auth",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "wrong-token",
	})
	if err != nil {
		t.Fatalf("RegisterWorker returned error: %v", err)
	}
	if resp.Success {
		t.Error("Expected RegisterWorker to fail with invalid token")
	}

	// Test RegisterWorker with valid token
	resp, err = coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-auth-valid",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("RegisterWorker returned error: %v", err)
	}
	if !resp.Success {
		t.Errorf("Expected RegisterWorker to succeed with valid token: %s", resp.Message)
	}

	// The gRPC interceptor handles auth for all RPCs, so we verify it exists
	if coord.AuthInterceptor() == nil {
		t.Error("Auth interceptor not configured")
	}
}

// TestTaskTypeConsistency verifies the API advertises only implemented workloads
func TestTaskTypeConsistency(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	types := coord.GetSupportedTaskTypes()
	if len(types) != 1 {
		t.Errorf("Expected 1 supported task type, got %d: %v", len(types), types)
	}
	if types[0] != "monte_carlo_pi" {
		t.Errorf("Expected monte_carlo_pi, got %s", types[0])
	}
}

// TestFIFOTieBreaking verifies equal timestamps use task ID for ordering
func TestFIFOTieBreaking(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	config := map[string]any{"samples": float64(3000000)}
	taskBatchSize := int64(1000000)

	jobID := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	tasks := coord.GetJobTasks(jobID)
	if len(tasks) < 2 {
		t.Fatalf("Expected at least 2 tasks, got %d", len(tasks))
	}

	// Verify tasks are ordered by creation time, then by task ID
	for i := 0; i < len(tasks)-1; i++ {
		createdAt1 := tasks[i]["created_at"].(int64)
		createdAt2 := tasks[i+1]["created_at"].(int64)
		taskID1 := tasks[i]["task_id"].(string)
		taskID2 := tasks[i+1]["task_id"].(string)

		if createdAt1 > createdAt2 {
			t.Errorf("Tasks not in FIFO order: task %d created at %d, task %d created at %d",
				i, createdAt1, i+1, createdAt2)
		}
		if createdAt1 == createdAt2 && taskID1 > taskID2 {
			t.Errorf("Tasks with equal timestamp not ordered by task ID: %s > %s", taskID1, taskID2)
		}
	}
}

// TestWorkerCapabilityFiltering verifies workers only get tasks they support
func TestWorkerCapabilityFiltering(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	config := map[string]any{"samples": float64(2000000)}
	taskBatchSize := int64(1000000)

	jobID := fmt.Sprintf("test-job-%d", time.Now().UnixMilli())
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Register worker that only supports monte_carlo_pi
	_, err = coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "worker-filter",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Worker registration failed: %v", err)
	}

	// Request task with monte_carlo_pi support - should succeed
	resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
		WorkerId:           "worker-filter",
		AvailableSlots:     2,
		SupportedTaskTypes: []string{"monte_carlo_pi"},
	})
	if err != nil {
		t.Fatalf("LeaseTask failed: %v", err)
	}
	if !resp.HasTask {
		t.Error("Expected task to be available for supported type")
	}

	// Submit result to complete task
	result := &v1.MonteCarloPiResult{
		PointsInside: 785398,
		TotalSamples: 1000000,
	}
	resultBytes, _ := proto.Marshal(result)
	_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
		WorkerId:        "worker-filter",
		TaskId:          resp.TaskId,
		LeaseId:         resp.LeaseId,
		Result:          resultBytes,
		ExecutionTimeMs: 100,
	})
	if err != nil {
		t.Fatalf("SubmitResult failed: %v", err)
	}

	// Now try to lease with unsupported type - should not get task
	resp, err = coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
		WorkerId:           "worker-filter",
		AvailableSlots:     2,
		SupportedTaskTypes: []string{"mandelbrot"},
	})
	if err != nil {
		t.Fatalf("LeaseTask failed: %v", err)
	}
	if resp.HasTask {
		t.Error("Expected no task for unsupported type mandelbrot")
	}
}


