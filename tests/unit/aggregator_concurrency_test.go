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


