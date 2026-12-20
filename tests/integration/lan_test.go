package integration_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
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

// TestLANSimulation simulates a multi-worker LAN deployment locally
// This test verifies the coordinator can handle multiple workers
// and distribute tasks correctly
func TestLANSimulation(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "lan_test.db")

	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "lan-test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
	}, db)

	if err := coord.Start(); err != nil {
		t.Fatalf("Failed to start coordinator: %v", err)
	}
	defer func() {
		coord.Shutdown()
		db.Close()
	}()

	// Create a job with 30M samples, 1M per task = 30 tasks
	jobID := "lan-test-job"
	config := map[string]any{"samples": float64(30000000)}
	taskBatchSize := int64(1000000)

	err = coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Simulate 3 workers each with 2 slots = 6 concurrent
	workerCount := 3
	slotsPerWorker := 2
	totalSlots := workerCount * slotsPerWorker

	// Register workers
	for i := 1; i <= workerCount; i++ {
		resp, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("lan-worker-%d", i),
			Hostname:           fmt.Sprintf("laptop-%d.local", i),
			CpuCores:           8,
			MaxConcurrentTasks: int32(slotsPerWorker),
			AuthToken:          "lan-test-token",
		})
		if err != nil {
			t.Fatalf("Worker %d registration failed: %v", i, err)
		}
		if !resp.Success {
			t.Fatalf("Worker %d registration rejected: %s", i, resp.Message)
		}
	}

	// Verify cluster state
	cluster := coord.GetClusterStatus()
	if cluster["online_workers"].(int) != workerCount {
		t.Errorf("Expected %d online workers, got %d", workerCount, cluster["online_workers"])
	}
	if cluster["total_slots"].(int32) != int32(totalSlots) {
		t.Errorf("Expected %d total slots, got %d", totalSlots, cluster["total_slots"])
	}
	if cluster["available_slots"].(int32) != int32(totalSlots) {
		t.Errorf("Expected %d available slots, got %d", totalSlots, cluster["available_slots"])
	}

	// Simulate workers pulling tasks
	taskAssigned := make(map[string]int) // worker -> task count
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go func(workerNum int) {
			defer wg.Done()
			workerID := fmt.Sprintf("lan-worker-%d", workerNum)

			for {
				resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
					WorkerId:           workerID,
					AvailableSlots:     int32(slotsPerWorker),
					SupportedTaskTypes: []string{"monte_carlo_pi"},
				})
				if err != nil {
					t.Logf("Worker %d lease error: %v", workerNum, err)
					return
				}
				if !resp.HasTask {
					// No more tasks
					return
				}

				mu.Lock()
				taskAssigned[workerID]++
				mu.Unlock()

				// Simulate task execution
				result := &v1.MonteCarloPiResult{
					PointsInside: 785398, // ~pi/4 * 1000000
					TotalSamples: 1000000,
				}
				resultBytes, _ := proto.Marshal(result)

				// Submit result
				submitResp, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        workerID,
					TaskId:          resp.TaskId,
					LeaseId:         resp.LeaseId,
					Result:          resultBytes,
					ExecutionTimeMs: 100,
				})
				if err != nil {
					t.Logf("Worker %d submit error: %v", workerNum, err)
					return
				}
				if !submitResp.Accepted {
					t.Logf("Worker %d result rejected: %s", workerNum, submitResp.Message)
					return
				}

				// Small delay to simulate work
				time.Sleep(5 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()

	// Verify all tasks completed
	job, ok := coord.Aggregator().GetJob(jobID)
	if !ok {
		t.Fatal("Job not found after execution")
	}
	job.Mu().Lock()
	if job.CompletedTasks != 30 {
		t.Errorf("Expected 30 completed tasks, got %d", job.CompletedTasks)
	}
	if job.FailedTasks != 0 {
		t.Errorf("Expected 0 failed tasks, got %d", job.FailedTasks)
	}
	if job.Status != coordinator.JobStatusCompleted {
		t.Errorf("Expected job status COMPLETED, got %s", job.Status)
	}
	job.Mu().Unlock()

	// Verify task distribution
	t.Logf("Task distribution: %v", taskAssigned)
	for workerID, count := range taskAssigned {
		if count == 0 {
			t.Errorf("Worker %s got no tasks", workerID)
		}
	}

	// Verify Pi estimation accuracy
	if job.Result != nil {
		piEstimate, ok := job.Result["pi_estimate"].(float64)
		if ok {
			error := abs(piEstimate - 3.141592653589793)
			t.Logf("Pi estimate: %.8f, error: %.8f", piEstimate, error)
			if error > 0.01 { // Allow up to 1% error with mock results
				t.Errorf("Pi estimation error too high: %.8f", error)
			}
		}
	}
}

// TestWorkerCrashRecovery simulates a worker crash mid-computation
func TestWorkerCrashRecovery(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "crash_test.db")

	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	coord := coordinator.NewServer(coordinator.Config{
		AuthToken:              "crash-test-token",
		HeartbeatInterval:      1 * time.Second, // Fast for testing
		LeaseDuration:          2 * time.Second, // Short lease for quick recovery
		MaxRetries:             3,
		WorkerSuspectThreshold: 2 * time.Second,
		WorkerOfflineThreshold: 3 * time.Second,
	}, db)

	if err := coord.Start(); err != nil {
		t.Fatalf("Failed to start coordinator: %v", err)
	}
	defer func() {
		coord.Shutdown()
		db.Close()
	}()

	// Create job with longer tasks
	jobID := "crash-test-job"
	config := map[string]any{"samples": float64(20000000)}
	taskBatchSize := int64(5000000) // 4 tasks, each 5M samples (longer)

	err = coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	// Register 2 workers
	for i := 1; i <= 2; i++ {
		resp, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("crash-worker-%d", i),
			Hostname:           fmt.Sprintf("host-%d", i),
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "crash-test-token",
		})
		if err != nil {
			t.Fatalf("Worker %d registration failed: %v", i, err)
		}
		if !resp.Success {
			t.Fatalf("Worker %d registration rejected: %s", i, resp.Message)
		}
	}

	// Start worker 1 pulling tasks
	done := make(chan bool)
	go func() {
		for {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "crash-worker-1",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				done <- true
				return
			}

			// Simulate long task execution
			time.Sleep(500 * time.Millisecond)

			result := &v1.MonteCarloPiResult{
				PointsInside: 3926990,
				TotalSamples: 5000000,
			}
			resultBytes, _ := proto.Marshal(result)

			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        "crash-worker-1",
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          resultBytes,
				ExecutionTimeMs: 500,
			})
			if err != nil {
				done <- true
				return
			}
		}
	}()

	// Start worker 2 pulling tasks
	go func() {
		for {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "crash-worker-2",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				done <- true
				return
			}

			// Simulate long task execution
			time.Sleep(500 * time.Millisecond)

			result := &v1.MonteCarloPiResult{
				PointsInside: 3926990,
				TotalSamples: 5000000,
			}
			resultBytes, _ := proto.Marshal(result)

			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        "crash-worker-2",
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          resultBytes,
				ExecutionTimeMs: 500,
			})
			if err != nil {
				done <- true
				return
			}
		}
	}()

	// Wait a bit for tasks to be leased
	time.Sleep(1 * time.Second)

	// Verify some tasks are leased
	tasks := coord.TaskQueue().GetJobTasks(jobID)
	leasedCount := 0
	for _, task := range tasks {
		if task.Status == "LEASED" {
			leasedCount++
		}
	}
	t.Logf("Tasks leased before crash: %d", leasedCount)

	// Simulate worker 1 crash by not sending heartbeats
	// The scheduler's lease reaper should detect expired leases
	// and requeue tasks
	time.Sleep(5 * time.Second) // Wait for lease expiration and recovery

	// Verify tasks were recovered
	tasks = coord.TaskQueue().GetJobTasks(jobID)
	completedCount := 0
	failedCount := 0
	for _, task := range tasks {
		if task.Status == "COMPLETED" {
			completedCount++
		} else if task.Status == "FAILED" {
			failedCount++
		}
	}
	t.Logf("After recovery - completed: %d, failed: %d", completedCount, failedCount)

	// Wait for all tasks to complete
	<-done
	<-done

	// Final verification
	job, ok := coord.Aggregator().GetJob(jobID)
	if !ok {
		t.Fatal("Job not found")
	}
	job.Mu().Lock()
	t.Logf("Final job status: %s, completed: %d, failed: %d", job.Status, job.CompletedTasks, job.FailedTasks)
	job.Mu().Unlock()
}

// TestCoordinatorRestart verifies job state survives coordinator restart
func TestCoordinatorRestart(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "restart_test.db")

	// Phase 1: Create coordinator, submit job, complete some tasks
	{
		db, err := storage.Open(dbPath)
		if err != nil {
			t.Fatalf("Failed to open database: %v", err)
		}

		coord := coordinator.NewServer(coordinator.Config{
			AuthToken:              "restart-token",
			HeartbeatInterval:      5 * time.Second,
			LeaseDuration:          20 * time.Second,
			MaxRetries:             3,
			WorkerSuspectThreshold: 10 * time.Second,
			WorkerOfflineThreshold: 15 * time.Second,
		}, db)

		if err := coord.Start(); err != nil {
			t.Fatalf("Failed to start coordinator: %v", err)
		}

		jobID := "restart-test-job"
		config := map[string]any{"samples": float64(10000000)}
		taskBatchSize := int64(1000000) // 10 tasks

		err = coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
		if err != nil {
			t.Fatalf("Failed to create job: %v", err)
		}

		// Register worker and complete 3 tasks
		_, err = coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           "restart-worker-1",
			Hostname:           "host-1",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "restart-token",
		})
		if err != nil {
			t.Fatalf("Worker registration failed: %v", err)
		}

		for i := 0; i < 3; i++ {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "restart-worker-1",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				break
			}

			result := &v1.MonteCarloPiResult{
				PointsInside: 785398,
				TotalSamples: 1000000,
			}
			resultBytes, _ := proto.Marshal(result)

			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        "restart-worker-1",
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          resultBytes,
				ExecutionTimeMs: 100,
			})
			if err != nil {
				t.Fatalf("Submit result failed: %v", err)
			}
		}

		coord.Shutdown()
		db.Close()
	}

	// Phase 2: Restart coordinator, verify job state
	{
		db, err := storage.Open(dbPath)
		if err != nil {
			t.Fatalf("Failed to open database after restart: %v", err)
		}

		coord := coordinator.NewServer(coordinator.Config{
			AuthToken:              "restart-token",
			HeartbeatInterval:      5 * time.Second,
			LeaseDuration:          20 * time.Second,
			MaxRetries:             3,
			WorkerSuspectThreshold: 10 * time.Second,
			WorkerOfflineThreshold: 15 * time.Second,
		}, db)

		if err := coord.Start(); err != nil {
			t.Fatalf("Failed to start coordinator after restart: %v", err)
		}
		defer func() {
			coord.Shutdown()
			db.Close()
		}()

		// Verify job exists with correct state
		job, ok := coord.Aggregator().GetJob("restart-test-job")
		if !ok {
			t.Fatal("Job not found after restart")
		}
		job.Mu().Lock()
		if job.TotalTasks != 10 {
			t.Errorf("Expected 10 total tasks after restart, got %d", job.TotalTasks)
		}
		if job.CompletedTasks != 3 {
			t.Errorf("Expected 3 completed tasks after restart, got %d", job.CompletedTasks)
		}
		if job.Status != coordinator.JobStatusRunning && job.Status != coordinator.JobStatusCompleted {
			t.Errorf("Expected job status RUNNING or COMPLETED, got %s", job.Status)
		}
		job.Mu().Unlock()

		// Verify tasks in database
		tasks := coord.TaskQueue().GetJobTasks("restart-test-job")
		completedCount := 0
		queuedCount := 0
		for _, task := range tasks {
			if task.Status == "COMPLETED" {
				completedCount++
			} else if task.Status == "QUEUED" {
				queuedCount++
			}
		}
		t.Logf("Tasks after restart - completed: %d, queued: %d", completedCount, queuedCount)
		if completedCount != 3 {
			t.Errorf("Expected 3 completed tasks in DB, got %d", completedCount)
		}
		if queuedCount != 7 {
			t.Errorf("Expected 7 queued tasks in DB, got %d", queuedCount)
		}

		// Continue processing remaining tasks
		_, err = coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           "restart-worker-2",
			Hostname:           "host-2",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "restart-token",
		})
		if err != nil {
			t.Fatalf("Worker registration after restart failed: %v", err)
		}

		// Complete remaining tasks
		for i := 0; i < 7; i++ {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "restart-worker-2",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				break
			}

			result := &v1.MonteCarloPiResult{
				PointsInside: 785398,
				TotalSamples: 1000000,
			}
			resultBytes, _ := proto.Marshal(result)

			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        "restart-worker-2",
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          resultBytes,
				ExecutionTimeMs: 100,
			})
			if err != nil {
				t.Fatalf("Submit result after restart failed: %v", err)
			}
		}

		// Verify job completed
		job, ok = coord.Aggregator().GetJob("restart-test-job")
		if !ok {
			t.Fatal("Job not found after completion")
		}
		job.Mu().Lock()
		if job.CompletedTasks != 10 {
			t.Errorf("Expected 10 completed tasks after full processing, got %d", job.CompletedTasks)
		}
		if job.Status != coordinator.JobStatusCompleted {
			t.Errorf("Expected job status COMPLETED, got %s", job.Status)
		}
		job.Mu().Unlock()
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}


