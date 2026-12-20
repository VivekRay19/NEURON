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

// TestConcurrentLeaseReservationsDoNotStrandTasks reproduces the reservation
// race that previously allowed two LeaseTask calls to dequeue tasks, then fail
// converting their anonymous reservations and leave those tasks stuck in
// LEASED with no worker.
func TestConcurrentLeaseReservationsDoNotStrandTasks(t *testing.T) {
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

	_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "reservation-worker",
		Hostname:           "test-host",
		CpuCores:           4,
		MaxConcurrentTasks: 2,
		AuthToken:          "test-token",
	})
	if err != nil {
		t.Fatalf("register worker: %v", err)
	}

	jobID := "reservation-job"
	mustCreateJobViaScheduler(t, coord, jobID, 4000000, 1000000)

	// Issue more concurrent leases than capacity to force the former
	// anonymous-reservation collision path.
	var mu sync.Mutex
	var leased []*v1.LeaseTaskResponse
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			response, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "reservation-worker",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !response.HasTask {
				return
			}
			mu.Lock()
			leased = append(leased, response)
			mu.Unlock()
		}()
	}
	close(start)
	wg.Wait()

	if len(leased) > 2 {
		t.Fatalf("worker exceeded capacity: %d leases for 2 slots", len(leased))
	}

	// Every task reported as LEASED must correspond to a successful lease.
	// Before the fix, failed reservation conversions left extra tasks leased.
	leasedInQueue := 0
	for _, task := range coord.GetJobTasks(jobID) {
		if fmt.Sprint(task["status"]) == "LEASED" {
			leasedInQueue++
		}
	}
	if leasedInQueue != len(leased) {
		t.Fatalf("stranded leased tasks: queue has %d, successful responses %d", leasedInQueue, len(leased))
	}

	// Drain the queue, submitting every successfully leased task.
	submitAdapterLeaseResult := func(response *v1.LeaseTaskResponse) {
		t.Helper()
		result, err := proto.Marshal(&v1.MonteCarloPiResult{PointsInside: 785398, TotalSamples: 1000000})
		if err != nil {
			t.Fatalf("marshal result: %v", err)
		}
		submitted, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
			WorkerId:        "reservation-worker",
			TaskId:          response.TaskId,
			LeaseId:         response.LeaseId,
			Result:          result,
			ExecutionTimeMs: 100,
		})
		if err != nil || !submitted.Accepted {
			t.Fatalf("submit result for %s: %v (%s)", response.TaskId, err, submitted.GetMessage())
		}
	}

	for _, response := range leased {
		submitAdapterLeaseResult(response)
	}

	for {
		response, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           "reservation-worker",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil {
			t.Fatalf("lease remaining task: %v", err)
		}
		if !response.HasTask {
			break
		}
		submitAdapterLeaseResult(response)
	}

	tasks := coord.GetJobTasks(jobID)
	if len(tasks) != 4 {
		t.Fatalf("expected 4 tasks, got %d", len(tasks))
	}
	for _, task := range tasks {
		if fmt.Sprint(task["status"]) != "COMPLETED" {
			t.Fatalf("task %v not completed: %v", task["task_id"], task["status"])
		}
	}
}


