package coordinator_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
	"google.golang.org/protobuf/proto"
)

// TestConcurrentLeaseAndCompletionDoNotDeadlock exercises the queue -> job
// lock order in DequeueTask against job aggregation. The aggregator must not
// take the task queue lock while holding a job lock; doing so previously
// deadlocked under concurrent lease/submit load.
func TestConcurrentLeaseAndCompletionDoNotDeadlock(t *testing.T) {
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

	const (
		workerCount = 4
		jobCount    = 4
		tasksPerJob = 10
	)

	for i := 0; i < workerCount; i++ {
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("race-worker-%d", i),
			Hostname:           "test-host",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "test-token",
		})
		if err != nil {
			t.Fatalf("register worker %d: %v", i, err)
		}
	}

	var jobIDs []string
	for i := 0; i < jobCount; i++ {
		jobID := fmt.Sprintf("race-job-%d", i)
		jobIDs = append(jobIDs, jobID)
		mustCreateJobViaScheduler(t, coord, jobID, int64(tasksPerJob*1000000), 1000000)
	}

	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func(workerID string) {
			defer wg.Done()
			for {
				response, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
					WorkerId:           workerID,
					AvailableSlots:     2,
					SupportedTaskTypes: []string{"monte_carlo_pi"},
				})
				if err != nil || !response.HasTask {
					return
				}

				result, err := proto.Marshal(&v1.MonteCarloPiResult{
					PointsInside: 785398,
					TotalSamples: 1000000,
				})
				if err != nil {
					return
				}
				submitted, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        workerID,
					TaskId:          response.TaskId,
					LeaseId:         response.LeaseId,
					Result:          result,
					ExecutionTimeMs: 100,
				})
				if err != nil || !submitted.Accepted {
					return
				}
			}
		}(fmt.Sprintf("race-worker-%d", i))
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("concurrent lease/completion deadlocked")
	}

	for _, jobID := range jobIDs {
		tasks := coord.GetJobTasks(jobID)
		if len(tasks) != tasksPerJob {
			t.Fatalf("job %s: expected %d tasks, got %d", jobID, tasksPerJob, len(tasks))
		}
		for _, task := range tasks {
			if fmt.Sprint(task["status"]) != "COMPLETED" {
				t.Fatalf("job %s task %v not completed: %v", jobID, task["task_id"], task["status"])
			}
		}
	}
}

// TestConcurrentTaskCompletionAndFail exercises concurrent task completion
// and failure for the same job, exposing the race between task completion
// (which mutates job fields under job.mu) and persistJob (which reads job
// fields without holding job.mu).
func TestConcurrentTaskCompletionAndFail(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	_, err := coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "w1",
		Hostname:            "w1",
		CpuCores:            4,
		MaxConcurrentTasks:  2,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
		},
	})
	if err != nil {
		t.Fatalf("register worker w1: %v", err)
	}
	_, err = coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "w2",
		Hostname:            "w2",
		CpuCores:            4,
		MaxConcurrentTasks:  2,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
		},
	})
	if err != nil {
		t.Fatalf("register worker w2: %v", err)
	}

	jobID := "race-complete-fail"
	enqueueTaskWithJob(t, coord, jobID+"-a", jobID, "monte_carlo_pi", 0, 3)
	enqueueTaskWithJob(t, coord, jobID+"-b", jobID, "monte_carlo_pi", 0, 3)
	enqueueTaskWithJob(t, coord, jobID+"-c", jobID, "monte_carlo_pi", 0, 3)

	// Lease both tasks to different workers
	lease1 := leaseTaskForWorker(t, scheduler, "w1", []string{"monte_carlo_pi"})
	if !lease1.HasTask {
		t.Fatal("w1 did not get a task")
	}
	lease2 := leaseTaskForWorker(t, scheduler, "w2", []string{"monte_carlo_pi"})
	if !lease2.HasTask {
		t.Fatal("w2 did not get a task")
	}

	var wg sync.WaitGroup
	wg.Add(2)

	// w1 completes its task successfully
	go func() {
		defer wg.Done()
		result, _ := proto.Marshal(&v1.MonteCarloPiResult{
			PointsInside: 785398,
			TotalSamples: 1000000,
		})
		_, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
			WorkerId:    "w1",
			TaskId:      lease1.TaskId,
			LeaseId:     lease1.LeaseId,
			Result:      result,
		})
		if err != nil {
			t.Logf("w1 submit error: %v", err)
		}
	}()

	// w2 fails its task
	go func() {
		defer wg.Done()
		_, err := coord.Scheduler().ReportTaskFailure(context.Background(), &v1.ReportTaskFailureRequest{
			WorkerId:    "w2",
			TaskId:      lease2.TaskId,
			LeaseId:     lease2.LeaseId,
			ErrorMessage: "simulated failure",
			Retryable:    false,
		})
		if err != nil {
			t.Logf("w2 failure report error: %v", err)
		}
	}()

	wg.Wait()

	// Verify the job is in a consistent state
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}

	jobTasks := make(map[string]string)
	for _, tsk := range tasks {
		status := fmt.Sprint(tsk["status"])
		jobTasks[fmt.Sprint(tsk["task_id"])] = status
	}

	completed := 0
	failed := 0
	for _, status := range jobTasks {
		if status == "COMPLETED" {
			completed++
		} else if status == "FAILED" {
			failed++
		}
	}
	if completed == 0 {
		t.Fatal("expected at least 1 completed task")
	}
	if failed == 0 {
		t.Fatal("expected at least 1 failed task")
	}
}

// TestConcurrentTaskCompletion exercises concurrent completion of multiple
// tasks for the same job, exposing the race between task completion
// (which mutates job.CompletedTasks and job.Result under job.mu) and
// persistJob (which reads those fields without holding job.mu).
func TestConcurrentTaskCompletion(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	scheduler := coord.Scheduler()

	_, err := coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "w1",
		Hostname:            "w1",
		CpuCores:            4,
		MaxConcurrentTasks:  2,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
		},
	})
	if err != nil {
		t.Fatalf("register worker w1: %v", err)
	}
	_, err = coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "w2",
		Hostname:            "w2",
		CpuCores:            4,
		MaxConcurrentTasks:  2,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
		},
	})
	if err != nil {
		t.Fatalf("register worker w2: %v", err)
	}

	jobID := "race-concurrent-complete"
	enqueueTaskWithJob(t, coord, jobID+"-a", jobID, "monte_carlo_pi", 0, 3)
	enqueueTaskWithJob(t, coord, jobID+"-b", jobID, "monte_carlo_pi", 0, 3)
	enqueueTaskWithJob(t, coord, jobID+"-c", jobID, "monte_carlo_pi", 0, 3)

	// Lease all 3 tasks to workers
	var leases []*v1.LeaseTaskResponse
	for i := 0; i < 3; i++ {
		resp := leaseTaskForWorker(t, scheduler, fmt.Sprintf("w%d", i%2+1), []string{"monte_carlo_pi"})
		if !resp.HasTask {
			t.Fatal("worker did not get a task")
		}
		leases = append(leases, resp)
	}

	// Complete all tasks concurrently
	var wg sync.WaitGroup
	for i, lr := range leases {
		wg.Add(1)
		go func(lr *v1.LeaseTaskResponse) {
			defer wg.Done()
			result, _ := proto.Marshal(&v1.MonteCarloPiResult{
				PointsInside: 785398,
				TotalSamples: 1000000,
			})
			_, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:    fmt.Sprintf("w%d", i%2+1),
				TaskId:      lr.TaskId,
				LeaseId:     lr.LeaseId,
				Result:      result,
			})
			if err != nil {
				t.Logf("submit error for %s: %v", lr.TaskId, err)
			}
		}(lr)
	}
	wg.Wait()

	// Verify all 3 tasks are completed
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %d", len(tasks))
	}
	completed := 0
	for _, tsk := range tasks {
		status := fmt.Sprint(tsk["status"])
		if status == "COMPLETED" {
			completed++
		}
	}
	if completed != 3 {
		t.Fatalf("expected 3 completed tasks, got %d", completed)
	}
}

// TestConcurrentPriorityAndShareWeightUpdates exercises concurrent calls to
// UpdateJobPriority and UpdateJobShareWeight while tasks are being completed.
// These functions previously self-deadlocked because they held job.mu while
// calling persistJob (which re-acquires job.mu).
func TestConcurrentPriorityAndShareWeightUpdates(t *testing.T) {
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

	_, err := coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "w1",
		Hostname:            "w1",
		CpuCores:            4,
		MaxConcurrentTasks:  10,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
		},
	})
	if err != nil {
		t.Fatalf("register worker w1: %v", err)
	}

	jobID := "race-priority-shareweight"
	mustCreateJobViaScheduler(t, coord, jobID, int64(6*1000000), 1000000)

	// Lease all 6 tasks to the single worker
	var leases []*v1.LeaseTaskResponse
	for i := 0; i < 6; i++ {
		resp := leaseTaskForWorker(t, coord.Scheduler(), "w1", []string{"monte_carlo_pi"})
		if !resp.HasTask {
			t.Fatalf("worker did not get task %d", i)
		}
		leases = append(leases, resp)
	}

	// Concurrently update priority and share weight while completing tasks
	var wg sync.WaitGroup

	// Goroutine 1: repeatedly update share weight
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			coord.Scheduler().UpdateJobShareWeight(jobID, i)
			time.Sleep(5 * time.Millisecond)
		}
	}()

	// Goroutine 2: repeatedly update priority
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			coord.Scheduler().UpdateJobPriority(jobID, i)
			time.Sleep(5 * time.Millisecond)
		}
	}()

	// Goroutine 3: complete all tasks
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, lr := range leases {
			result, _ := proto.Marshal(&v1.MonteCarloPiResult{
				PointsInside: 785398,
				TotalSamples: 1000000,
			})
			_, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:    "w1",
				TaskId:      lr.TaskId,
				LeaseId:     lr.LeaseId,
				Result:      result,
				ExecutionTimeMs: 100,
			})
			if err != nil {
				t.Logf("submit error for %s: %v", lr.TaskId, err)
			}
		}
	}()

	wg.Wait()

	// Verify all tasks completed and job is in a consistent state
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 6 {
		t.Fatalf("expected 6 tasks, got %d", len(tasks))
	}
	completed := 0
	for _, tsk := range tasks {
		status := fmt.Sprint(tsk["status"])
		if status == "COMPLETED" {
			completed++
		}
	}
	if completed != 6 {
		t.Fatalf("expected 6 completed tasks, got %d", completed)
	}

	// Verify job fields are consistent (not zeroed or corrupted)
	job, ok := coord.Aggregator().GetJob(jobID)
	if !ok {
		t.Fatal("job not found")
	}
	job.Mu().Lock()
	if job.Status != coordinator.JobStatusCompleted {
		t.Fatalf("expected job status COMPLETED, got %s", job.Status)
	}
	if job.CompletedTasks != 6 {
		t.Fatalf("expected CompletedTasks=6, got %d", job.CompletedTasks)
	}
	if job.ShareWeight < 1 || job.ShareWeight > 10 {
		t.Fatalf("share weight out of range: %d", job.ShareWeight)
	}
	if job.EffectivePriority < 0 || job.EffectivePriority > 10 {
		t.Fatalf("effective priority out of range: %d", job.EffectivePriority)
	}
	job.Mu().Unlock()
}

// TestConcurrentReconcileAndCompletion exercises concurrent job
// reconciliation (ReconcileJobs) against task completion. ReconcileJobs
// repairs job counters from persisted task states and must not corrupt
// concurrent task completion state.
func TestConcurrentReconcileAndCompletion(t *testing.T) {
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

	_, err := coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "w1",
		Hostname:            "w1",
		CpuCores:            4,
		MaxConcurrentTasks:  10,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
		},
	})
	if err != nil {
		t.Fatalf("register worker w1: %v", err)
	}

	jobID := "race-reconcile"
	mustCreateJobViaScheduler(t, coord, jobID, int64(4*1000000), 1000000)

	// Lease all 4 tasks
	var leases []*v1.LeaseTaskResponse
	for i := 0; i < 4; i++ {
		resp := leaseTaskForWorker(t, coord.Scheduler(), "w1", []string{"monte_carlo_pi"})
		if !resp.HasTask {
			t.Fatalf("worker did not get task %d", i)
		}
		leases = append(leases, resp)
	}

	var wg sync.WaitGroup

	// Goroutine 1: repeatedly reconcile jobs
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			coord.Aggregator().ReconcileJobs()
			time.Sleep(10 * time.Millisecond)
		}
	}()

	// Goroutine 2: complete all tasks
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, lr := range leases {
			result, _ := proto.Marshal(&v1.MonteCarloPiResult{
				PointsInside: 785398,
				TotalSamples: 1000000,
			})
			_, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:    "w1",
				TaskId:      lr.TaskId,
				LeaseId:     lr.LeaseId,
				Result:      result,
				ExecutionTimeMs: 100,
			})
			if err != nil {
				t.Logf("submit error for %s: %v", lr.TaskId, err)
			}
		}
	}()

	wg.Wait()

	// Final reconciliation to ensure persisted state matches
	coord.Aggregator().ReconcileJobs()

	// Verify all tasks completed and job is terminal
	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 4 {
		t.Fatalf("expected 4 tasks, got %d", len(tasks))
	}
	completed := 0
	for _, tsk := range tasks {
		status := fmt.Sprint(tsk["status"])
		if status == "COMPLETED" {
			completed++
		}
	}
	if completed != 4 {
		t.Fatalf("expected 4 completed tasks, got %d", completed)
	}

	job, ok := coord.Aggregator().GetJob(jobID)
	if !ok {
		t.Fatal("job not found")
	}
	job.Mu().Lock()
	if job.Status != coordinator.JobStatusCompleted {
		t.Fatalf("expected job status COMPLETED, got %s", job.Status)
	}
	if job.CompletedTasks != 4 {
		t.Fatalf("expected CompletedTasks=4, got %d", job.CompletedTasks)
	}
	job.Mu().Unlock()
}

// TestConcurrentJobReadsAndWrites exercises multiple goroutines reading job
// state via GetJob/GetJobs while other goroutines complete tasks. This
// verifies that jobToMap and GetAllJobs observe a consistent snapshot under
// job.mu.
func TestConcurrentJobReadsAndWrites(t *testing.T) {
	coord, _, cleanup := createTestCoordinator(t)
	defer cleanup()

	_, err := coord.WorkerRegistry().RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:            "w1",
		Hostname:            "w1",
		CpuCores:            4,
		MaxConcurrentTasks:  10,
		AuthToken:           "test-token",
		SupportedWorkloadTypes: []string{"monte_carlo_pi"},
		RuntimeCapabilities: []*v1.RuntimeCapability{
			{RuntimeId: "go", Language: "Go", RuntimeVersion: "1.21", SupportedTaskTypes: []string{"monte_carlo_pi"}, Available: true},
		},
	})
	if err != nil {
		t.Fatalf("register worker w1: %v", err)
	}

	jobID := "race-reads-writes"
	mustCreateJobViaScheduler(t, coord, jobID, int64(4*1000000), 1000000)

	// Lease all 4 tasks
	var leases []*v1.LeaseTaskResponse
	for i := 0; i < 4; i++ {
		resp := leaseTaskForWorker(t, coord.Scheduler(), "w1", []string{"monte_carlo_pi"})
		if !resp.HasTask {
			t.Fatalf("worker did not get task %d", i)
		}
		leases = append(leases, resp)
	}

	var wg sync.WaitGroup
	readErrors := make([]error, 0)

	// Goroutine 1: repeatedly read job state via GetJob
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			job, ok := coord.Aggregator().GetJob(jobID)
			if !ok {
				continue
			}
			job.Mu().Lock()
			_ = job.Status
			_ = job.CompletedTasks
			_ = job.FailedTasks
			_ = job.Result
			_ = job.LastError
			job.Mu().Unlock()
			time.Sleep(1 * time.Millisecond)
		}
	}()

	// Goroutine 2: repeatedly read all jobs via GetJobs
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			jobs := coord.GetJobs()
			_ = jobs
			time.Sleep(2 * time.Millisecond)
		}
	}()

	// Goroutine 3: complete all tasks
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, lr := range leases {
			result, _ := proto.Marshal(&v1.MonteCarloPiResult{
				PointsInside: 785398,
				TotalSamples: 1000000,
			})
			_, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:    "w1",
				TaskId:      lr.TaskId,
				LeaseId:     lr.LeaseId,
				Result:      result,
				ExecutionTimeMs: 100,
			})
			if err != nil {
				t.Logf("submit error for %s: %v", lr.TaskId, err)
			}
		}
	}()

	wg.Wait()

	// Verify no read errors and all tasks completed
	if len(readErrors) > 0 {
		for _, err := range readErrors {
			t.Errorf("read error: %v", err)
		}
	}

	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 4 {
		t.Fatalf("expected 4 tasks, got %d", len(tasks))
	}
	completed := 0
	for _, tsk := range tasks {
		status := fmt.Sprint(tsk["status"])
		if status == "COMPLETED" {
			completed++
		}
	}
	if completed != 4 {
		t.Fatalf("expected 4 completed tasks, got %d", completed)
	}
}