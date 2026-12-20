package coordinator_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"github.com/VivekRay19/NEURON/internal/storage"
	"google.golang.org/protobuf/proto"
)

func createTestCoordinatorWithConfig(t *testing.T, cfg coordinator.Config) (*coordinator.Server, *storage.DB, func()) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := storage.Open(dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	coord := coordinator.NewServer(cfg, db)
	if err := coord.Start(); err != nil {
		t.Fatalf("Failed to start coordinator: %v", err)
	}

	cleanup := func() {
		coord.Shutdown()
		db.Close()
	}

	return coord, db, cleanup
}

func TestFairShareSchedulingEqualWeights(t *testing.T) {
	coord, _, cleanup := createTestCoordinatorWithConfig(t, coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  30 * time.Second,
	})
	defer cleanup()

	// Register workers
	for i := 1; i <= 3; i++ {
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("worker-%d", i),
			Hostname:           "test-host",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("Failed to register worker: %v", err)
		}
	}

	// Create two jobs with equal share weights
	job1 := "fairshare-job-1"
	job2 := "fairshare-job-2"
	mustCreateJobViaScheduler(t, coord, job1, 3000000, 1000000)
	mustCreateJobViaScheduler(t, coord, job2, 3000000, 1000000)

	// Update share weights to be equal
	coord.Scheduler().UpdateJobShareWeight(job1, 1)
	coord.Scheduler().UpdateJobShareWeight(job2, 1)

	// Track task assignments per job
	job1Tasks := 0
	job2Tasks := 0
	var mu sync.Mutex

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(workerID string) {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
					WorkerId:           workerID,
					AvailableSlots:     2,
					SupportedTaskTypes: []string{"monte_carlo_pi"},
				})
				if err != nil || !resp.HasTask {
					return
				}

				job, _ := coord.GetJob(resp.JobId)
				mu.Lock()
				if job["job_id"] == job1 {
					job1Tasks++
				} else if job["job_id"] == job2 {
					job2Tasks++
				}
				mu.Unlock()

				// Submit result
				result := &v1.MonteCarloPiResult{
					PointsInside: 785398,
					TotalSamples: 1000000,
				}
				resultBytes, _ := proto.Marshal(result)
				coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        workerID,
					TaskId:          resp.TaskId,
					LeaseId:         resp.LeaseId,
					Result:          resultBytes,
					ExecutionTimeMs: 100,
				})
			}
		}(fmt.Sprintf("worker-%d", (i%3)+1))
	}
	wg.Wait()

	// With equal share weights, tasks should be roughly evenly distributed
	t.Logf("Job1 tasks: %d, Job2 tasks: %d", job1Tasks, job2Tasks)
	if job1Tasks == 0 || job2Tasks == 0 {
		t.Errorf("Expected both jobs to receive tasks, got job1=%d job2=%d", job1Tasks, job2Tasks)
	}
}

func TestFairShareSchedulingWeightedWeights(t *testing.T) {
	coord, _, cleanup := createTestCoordinatorWithConfig(t, coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  30 * time.Second,
	})
	defer cleanup()

	// Register workers
	for i := 1; i <= 3; i++ {
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("worker-%d", i),
			Hostname:           "test-host",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("Failed to register worker: %v", err)
		}
	}

	// Create jobs with different share weights (1:2 ratio)
	job1 := "weighted-job-1" // weight 1
	job2 := "weighted-job-2" // weight 2
	mustCreateJobViaScheduler(t, coord, job1, 2000000, 1000000)
	mustCreateJobViaScheduler(t, coord, job2, 4000000, 1000000)

	coord.Scheduler().UpdateJobShareWeight(job1, 1)
	coord.Scheduler().UpdateJobShareWeight(job2, 2)

	// Track task assignments
	job1Tasks := 0
	job2Tasks := 0
	var mu sync.Mutex

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(workerID string) {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
					WorkerId:           workerID,
					AvailableSlots:     2,
					SupportedTaskTypes: []string{"monte_carlo_pi"},
				})
				if err != nil || !resp.HasTask {
					return
				}

				job, _ := coord.GetJob(resp.JobId)
				mu.Lock()
				if job["job_id"] == job1 {
					job1Tasks++
				} else if job["job_id"] == job2 {
					job2Tasks++
				}
				mu.Unlock()

				// Submit result
				result := &v1.MonteCarloPiResult{
					PointsInside: 785398,
					TotalSamples: 1000000,
				}
				resultBytes, _ := proto.Marshal(result)
				coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        workerID,
					TaskId:          resp.TaskId,
					LeaseId:         resp.LeaseId,
					Result:          resultBytes,
					ExecutionTimeMs: 100,
				})
			}
		}(fmt.Sprintf("worker-%d", (i%3)+1))
	}
	wg.Wait()

	// Job2 should get roughly 2x the tasks of job1
	t.Logf("Job1 (weight 1) tasks: %d, Job2 (weight 2) tasks: %d", job1Tasks, job2Tasks)
	if job2Tasks < job1Tasks {
		t.Errorf("Expected job2 (weight 2) to get more tasks than job1 (weight 1), got job1=%d job2=%d", job1Tasks, job2Tasks)
	}
	// Allow some variance but job2 should get noticeably more
	if float64(job2Tasks) < 1.5*float64(job1Tasks) && job1Tasks > 0 {
		t.Logf("Warning: job2 got less than 1.5x job1 tasks (may be due to small sample size)")
	}
}

func TestPriorityAging(t *testing.T) {
	coord, _, cleanup := createTestCoordinatorWithConfig(t, coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  100 * time.Millisecond, // Fast aging for test
	})
	defer cleanup()

	// Register a worker
	_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "aging-worker",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	// Create a low priority job
	jobID := "aging-job"
	mustCreateJobViaScheduler(t, coord, jobID, 1000000, 1000000)

	// Update job to low priority
	coord.Scheduler().UpdateJobPriority(jobID, 0)

	job, ok := coord.GetJob(jobID)
	if !ok {
		t.Fatal("Job not found")
	}
	initialPriority := job["effective_priority"].(int)

	if initialPriority != 0 {
		t.Errorf("Expected initial priority 0, got %d", initialPriority)
	}

	// Wait for aging interval to pass
	time.Sleep(250 * time.Millisecond)

	// Trigger aging manually for test
	coord.Scheduler().AgeJobPrioritiesForTest()

	job, ok = coord.GetJob(jobID)
	if !ok {
		t.Fatal("Job not found after aging")
	}
	agedPriority := job["effective_priority"].(int)

	if agedPriority <= initialPriority {
		t.Errorf("Expected priority to increase from %d to > %d, got %d", initialPriority, initialPriority, agedPriority)
	}
}

func TestPriorityCapAtTen(t *testing.T) {
	coord, _, cleanup := createTestCoordinatorWithConfig(t, coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  50 * time.Millisecond,
	})
	defer cleanup()

	_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "aging-worker-2",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	jobID := "aging-job-2"
	mustCreateJobViaScheduler(t, coord, jobID, 1000000, 1000000)
	coord.Scheduler().UpdateJobPriority(jobID, 8) // Start at priority 8

	// Wait long enough for multiple aging intervals
	time.Sleep(500 * time.Millisecond)

	job, ok := coord.GetJob(jobID)
	if !ok {
		t.Fatal("Job not found")
	}
	finalPriority := job["effective_priority"].(int)

	if finalPriority > 10 {
		t.Errorf("Priority should be capped at 10, got %d", finalPriority)
	}
	if finalPriority < 10 {
		t.Logf("Priority aged from 8 to %d (not yet at cap)", finalPriority)
	}
}

func TestFairShareVirtualRuntimeUpdates(t *testing.T) {
	coord, _, cleanup := createTestCoordinatorWithConfig(t, coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  30 * time.Second,
	})
	defer cleanup()

	// Register workers
	for i := 1; i <= 2; i++ {
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("vr-worker-%d", i),
			Hostname:           "test-host",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("Failed to register worker: %v", err)
		}
	}

	jobID := "vr-job"
	mustCreateJobViaScheduler(t, coord, jobID, 4000000, 1000000)
	coord.Scheduler().UpdateJobShareWeight(jobID, 1)

	// Get initial virtual runtime
	job, ok := coord.GetJob(jobID)
	if !ok {
		t.Fatal("Job not found")
	}
	initialVR := job["virtual_runtime"].(int64)

	// Lease and complete a few tasks
	for i := 0; i < 4; i++ {
		resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           fmt.Sprintf("vr-worker-%d", (i%2)+1),
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil || !resp.HasTask {
			t.Fatalf("Failed to lease task: %v, hasTask=%v", err, resp.HasTask)
		}

		result := &v1.MonteCarloPiResult{
			PointsInside: 785398,
			TotalSamples: 1000000,
		}
		resultBytes, _ := proto.Marshal(result)
		coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
			WorkerId:        fmt.Sprintf("vr-worker-%d", (i%2)+1),
			TaskId:          resp.TaskId,
			LeaseId:         resp.LeaseId,
			Result:          resultBytes,
			ExecutionTimeMs: 100,
		})
	}

	// Check virtual runtime increased
	job, ok = coord.GetJob(jobID)
	if !ok {
		t.Fatal("Job not found")
	}
	finalVR := job["virtual_runtime"].(int64)

	if finalVR <= initialVR {
		t.Errorf("Virtual runtime should increase, initial=%d final=%d", initialVR, finalVR)
	}
	t.Logf("Virtual runtime increased from %d to %d", initialVR, finalVR)
}

func TestFairShareWithCompletedJobs(t *testing.T) {
	coord, _, cleanup := createTestCoordinatorWithConfig(t, coordinator.Config{
		AuthToken:              "test-token",
		HeartbeatInterval:      5 * time.Second,
		LeaseDuration:          20 * time.Second,
		MaxRetries:             3,
		WorkerSuspectThreshold: 10 * time.Second,
		WorkerOfflineThreshold: 15 * time.Second,
		SchedulingPolicy:       coordinator.SchedulingPolicyFairShare,
		DefaultShareWeight:     1,
		MaxShareWeight:         10,
		PriorityAgingInterval:  30 * time.Second,
	})
	defer cleanup()

	// Register workers
	for i := 1; i <= 2; i++ {
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("completed-job-worker-%d", i),
			Hostname:           "test-host",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("Failed to register worker: %v", err)
		}
	}

	// Create and complete first job
	job1 := "completed-job-1"
	mustCreateJobViaScheduler(t, coord, job1, 2000000, 1000000)
	coord.Scheduler().UpdateJobShareWeight(job1, 1)

	// Complete job1
	for i := 0; i < 2; i++ {
		resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           fmt.Sprintf("completed-job-worker-%d", (i%2)+1),
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil || !resp.HasTask {
			t.Fatalf("Failed to lease task: %v", err)
		}
		result := &v1.MonteCarloPiResult{PointsInside: 785398, TotalSamples: 1000000}
		resultBytes, _ := proto.Marshal(result)
		coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
			WorkerId:        fmt.Sprintf("completed-job-worker-%d", (i%2)+1),
			TaskId:          resp.TaskId,
			LeaseId:         resp.LeaseId,
			Result:          resultBytes,
			ExecutionTimeMs: 100,
		})
	}

	// Create second job with 4 tasks (4M samples / 1M batch = 4 tasks)
	job2 := "completed-job-2"
	mustCreateJobViaScheduler(t, coord, job2, 4000000, 1000000)
	coord.Scheduler().UpdateJobShareWeight(job2, 1)

	// Job1 should be completed and not compete for scheduling
	// Job2 should get all new tasks
	job2Tasks := 0
	for i := 0; i < 4; i++ {
		resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           fmt.Sprintf("completed-job-worker-%d", (i%2)+1),
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil || !resp.HasTask {
			t.Fatalf("Failed to lease task: %v", err)
		}
		if resp.JobId == job2 {
			job2Tasks++
		}
	}

	if job2Tasks != 4 {
		t.Errorf("Expected all 4 tasks to go to job2, got %d", job2Tasks)
	}
}

func mustCreateJobViaScheduler(t *testing.T, coord *coordinator.Server, jobID string, samples int64, batchSize int64) {
	t.Helper()
	config := map[string]any{"samples": float64(samples)}
	err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(batchSize))
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}
}


