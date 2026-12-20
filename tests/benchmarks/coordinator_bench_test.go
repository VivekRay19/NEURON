package benchmarks

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/api/neuron/v1"
	"github.com/VivekRay19/NEURON/internal/coordinator"
)

// BenchmarkJobCreation measures job creation throughput
func BenchmarkJobCreation(b *testing.B) {
	coord := setupBenchCoordinator(b)

	b.ResetTimer()
	b.ReportAllocs()

	config := map[string]any{"samples": float64(1000000)}
	taskBatchSize := int64(1000000)

	for i := 0; i < b.N; i++ {
		jobID := fmt.Sprintf("bench-job-%d-%d", time.Now().UnixNano(), i)
		err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize))
		if err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}
	}
}

// BenchmarkTaskLease measures task leasing throughput
func BenchmarkTaskLease(b *testing.B) {
	coord := setupBenchCoordinator(b)

	// Pre-create a large job
	jobID := "bench-lease-job"
	config := map[string]any{"samples": float64(10000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	registerBenchWorkerRange(b, coord, "bench-worker", 100, 1_000_000)

	b.ResetTimer()
	b.ReportAllocs()

	workerID := 0
	for i := 0; i < b.N; i++ {
		resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           fmt.Sprintf("bench-worker-%d", workerID),
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil {
			b.Fatalf("LeaseTask failed: %v", err)
		}
		if !resp.HasTask {
			// Job exhausted, recreate
			jobID = fmt.Sprintf("bench-lease-job-%d", i)
			if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
				b.Fatalf("Recreate job failed: %v", err)
			}
			continue
		}
		workerID = (workerID + 1) % 100
	}
}

// BenchmarkResultSubmission measures result submission throughput
func BenchmarkResultSubmission(b *testing.B) {
	coord := setupBenchCoordinator(b)

	// Register a worker for pre-leasing
	_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
		WorkerId:           "bench-worker-pre",
		Hostname:           "bench-host",
		CpuCores:           4,
		MaxConcurrentTasks: 10,
		AuthToken:          "bench-token",
	})
	if err != nil {
		b.Fatalf("RegisterWorker failed: %v", err)
	}
	registerBenchWorker(b, coord, "bench-worker-submit", 10)

	// Pre-create job and lease tasks
	jobID := "bench-submit-job"
	config := map[string]any{"samples": float64(10000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	// Pre-lease all tasks
	type leasedTask struct {
		taskID  string
		leaseID string
	}
	leased := make([]leasedTask, 0, 10)
	for {
		resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           "bench-worker-pre",
			AvailableSlots:     10,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil || !resp.HasTask {
			break
		}
		leased = append(leased, leasedTask{resp.TaskId, resp.LeaseId})
		if len(leased) >= 10 {
			break
		}
	}

	result := createPiResult(785398, 1000000)

	b.ResetTimer()
	b.ReportAllocs()

	if len(leased) == 0 {
		b.Fatal("No tasks were leased for benchmark")
	}

	idx := 0
	for i := 0; i < b.N; i++ {
		t := leased[idx%len(leased)]
		_, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
			WorkerId:        "bench-worker-pre",
			TaskId:          t.taskID,
			LeaseId:         t.leaseID,
			Result:          result,
			ExecutionTimeMs: 100,
		})
		if err != nil {
			// Task may already be completed, re-lease it
			if err.Error() == "task already completed" || strings.Contains(err.Error(), "already completed") {
				resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
					WorkerId:           "bench-worker-submit",
					AvailableSlots:     2,
					SupportedTaskTypes: []string{"monte_carlo_pi"},
				})
				if err != nil || !resp.HasTask {
					b.Fatalf("Re-lease failed: %v", err)
				}
				leased[idx%len(leased)] = leasedTask{resp.TaskId, resp.LeaseId}
				t = leased[idx%len(leased)]
				_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        "bench-worker-submit",
					TaskId:          t.taskID,
					LeaseId:         t.leaseID,
					Result:          result,
					ExecutionTimeMs: 100,
				})
				if err != nil {
					b.Fatalf("SubmitResult failed after re-lease: %v", err)
				}
			} else {
				b.Fatalf("SubmitResult failed: %v", err)
			}
		}
		idx++
	}
}

// BenchmarkConcurrentWorkers simulates multiple workers leasing and submitting concurrently
func BenchmarkConcurrentWorkers(b *testing.B) {
	coord := setupBenchCoordinator(b)

	// Create a large job
	jobID := "bench-concurrent-job"
	config := map[string]any{"samples": float64(50000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	result := createPiResult(785398, 1000000)

	// Register more workers than RunParallel can create goroutines.
	registerBenchWorkerRange(b, coord, "bench-worker", 512, 1_000_000)

	b.ResetTimer()
	b.ReportAllocs()

	var workerCounter int64
	b.RunParallel(func(pb *testing.PB) {
		workerID := fmt.Sprintf("bench-worker-%d", atomic.AddInt64(&workerCounter, 1))
		for pb.Next() {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           workerID,
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				return
			}

			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        workerID,
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          result,
				ExecutionTimeMs: 100,
			})
			if err != nil {
				b.Errorf("SubmitResult failed: %v", err)
				return
			}
		}
	})
}

// BenchmarkTaskQueueDequeue measures the internal task queue dequeue operation
func BenchmarkTaskQueueDequeue(b *testing.B) {
	coord := setupBenchCoordinator(b)

	jobID := "bench-queue-job"
	config := map[string]any{"samples": float64(10000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	leaseDuration := 20 * time.Second
	maxRetries := 3

	for i := 0; i < b.N; i++ {
		_, _, err := coord.TaskQueue().DequeueTask(
			fmt.Sprintf("bench-worker-%d", i),
			[]string{"monte_carlo_pi"},
			leaseDuration,
			maxRetries,
			nil, // runtimeCapabilities
		)
		if err != nil {
			b.Fatalf("DequeueTask failed: %v", err)
		}
	}
}

// BenchmarkLeaseManagerOperations measures lease creation and validation
func BenchmarkLeaseManagerOperations(b *testing.B) {
	coord := setupBenchCoordinator(b)
	registerBenchWorker(b, coord, "bench-worker-lease", 10)

	jobID := "bench-lease-mgr-job"
	config := map[string]any{"samples": float64(10000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	// Pre-lease a task
	resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
		WorkerId:           "bench-worker-lease",
		AvailableSlots:     2,
		SupportedTaskTypes: []string{"monte_carlo_pi"},
	})
	if err != nil || !resp.HasTask {
		b.Fatal("Failed to pre-lease task")
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := coord.LeaseManager().ValidateLease(resp.LeaseId, "bench-worker-lease")
		if err != nil {
			b.Fatalf("ValidateLease failed: %v", err)
		}
	}
}

// BenchmarkAggregatorOperations measures job aggregation throughput
func BenchmarkAggregatorOperations(b *testing.B) {
	coord := setupBenchCoordinator(b)
	registerBenchWorker(b, coord, "bench-worker-agg-pre", 10)

	jobID := "bench-agg-job"
	config := map[string]any{"samples": float64(10000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	// Pre-lease all tasks
	type leasedTask struct {
		taskID  string
		leaseID string
	}
	leased := make([]leasedTask, 0, 10)
	for {
		resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           "bench-worker-agg-pre",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil || !resp.HasTask {
			break
		}
		leased = append(leased, leasedTask{resp.TaskId, resp.LeaseId})
		if len(leased) >= 10 {
			break
		}
	}

	result := createPiResult(785398, 1000000)

	b.ResetTimer()
	b.ReportAllocs()

	idx := 0
	for i := 0; i < b.N; i++ {
		t := leased[idx%len(leased)]
		_, err := coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
			WorkerId:        "bench-worker-agg-pre",
			TaskId:          t.taskID,
			LeaseId:         t.leaseID,
			Result:          result,
			ExecutionTimeMs: 100,
		})
		if err != nil {
			b.Fatalf("SubmitResult failed: %v", err)
		}
		idx++
	}
}

// BenchmarkWorkerRegistration measures worker registration throughput
func BenchmarkWorkerRegistration(b *testing.B) {
	coord := setupBenchCoordinator(b)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("bench-worker-reg-%d", i),
			Hostname:           "bench-host",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "bench-token",
		})
		if err != nil {
			b.Fatalf("RegisterWorker failed: %v", err)
		}
	}
}

// BenchmarkHeartbeatProcessing measures heartbeat processing throughput
func BenchmarkHeartbeatProcessing(b *testing.B) {
	coord := setupBenchCoordinator(b)

	// Register workers
	const workerCount = 100
	for i := 0; i < workerCount; i++ {
		_, err := coord.RegisterWorker(context.Background(), &v1.RegisterWorkerRequest{
			WorkerId:           fmt.Sprintf("bench-worker-hb-%d", i),
			Hostname:           "bench-host",
			CpuCores:           4,
			MaxConcurrentTasks: 2,
			AuthToken:          "bench-token",
		})
		if err != nil {
			b.Fatalf("RegisterWorker failed: %v", err)
		}
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		workerID := fmt.Sprintf("bench-worker-hb-%d", i%workerCount)
		_, err := coord.Heartbeat(context.Background(), &v1.HeartbeatRequest{
			WorkerId:          workerID,
			ActiveTaskIds:     []string{},
			ActiveLeaseIds:    []string{},
			AvailableSlots:    2,
			CpuUtilization:    50.0,
			MemoryUtilization: 40.0,
			Timestamp:         time.Now().UnixMilli(),
		})
		if err != nil {
			b.Fatalf("Heartbeat failed: %v", err)
		}
	}
}

// BenchmarkSchedulerRecovery measures lease recovery performance
func BenchmarkSchedulerRecovery(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		db, _ := openBenchDB(b)
		coord := coordinator.NewServer(makeBenchConfig(), db)
		if err := coord.Start(); err != nil {
			b.Fatalf("Start failed: %v", err)
		}

		// Create job with many tasks
		jobID := fmt.Sprintf("bench-recovery-job-%d", i)
		config := map[string]any{"samples": float64(100000000)}
		taskBatchSize := int64(1000000)
		if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}

		// Lease some tasks
		registerBenchWorkerRange(b, coord, "bench-worker-rec", 50, 1_000_000)
		for j := 0; j < 50; j++ {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           fmt.Sprintf("bench-worker-rec-%d", j),
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				break
			}
		}

		coord.Shutdown()
		db.Close()

		// Small delay for Windows file handle
		time.Sleep(10 * time.Millisecond)

		// Restart and recover
		db2, _ := openBenchDB(b)
		coord2 := coordinator.NewServer(makeBenchConfig(), db2)
		if err := coord2.Start(); err != nil {
			b.Fatalf("Restart failed: %v", err)
		}
		coord2.Shutdown()
		db2.Close()
	}
}

// BenchmarkDatabaseOperations measures SQLite read/write performance
func BenchmarkDatabaseOperations(b *testing.B) {
	coord := setupBenchCoordinator(b)
	// Cleanup handled by setupBenchCoordinator

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		jobID := fmt.Sprintf("bench-db-job-%d", i)
		config := map[string]any{"samples": float64(1000000)}
		taskBatchSize := int64(1000000)
		if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}
	}
}

// BenchmarkFullJobLifecycle measures end-to-end job completion
func BenchmarkFullJobLifecycle(b *testing.B) {
	b.ReportAllocs()

	// Single-threaded full lifecycle
	for i := 0; i < b.N; i++ {
		db, _ := openBenchDB(b)
		coord := coordinator.NewServer(makeBenchConfig(), db)
		if err := coord.Start(); err != nil {
			b.Fatalf("Start failed: %v", err)
		}

		jobID := fmt.Sprintf("bench-full-%d", i)
		config := map[string]any{"samples": float64(5000000)}
		taskBatchSize := int64(1000000)
		if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}
		registerBenchWorker(b, coord, "bench-worker-full", 1_000_000)

		// Complete all tasks
		for {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "bench-worker-full",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				break
			}
			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        "bench-worker-full",
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          createPiResult(785398, 1000000),
				ExecutionTimeMs: 100,
			})
			if err != nil {
				b.Fatalf("SubmitResult failed: %v", err)
			}
		}

		coord.Shutdown()
		db.Close()
	}
}

// BenchmarkConcurrentJobs measures multiple concurrent jobs
func BenchmarkConcurrentJobs(b *testing.B) {
	coord := setupBenchCoordinator(b)

	jobCount := runtime.NumCPU() * 2
	config := map[string]any{"samples": float64(1000000)}
	taskBatchSize := int64(1000000)

	// Pre-create jobs
	jobIDs := make([]string, jobCount)
	for i := 0; i < jobCount; i++ {
		jobIDs[i] = fmt.Sprintf("bench-concurrent-job-%d", i)
		if err := coord.Scheduler().CreateJob(context.Background(), jobIDs[i], "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}
	}

	result := createPiResult(785398, 1000000)

	registerBenchWorkerRange(b, coord, "bench-worker-cj", jobCount, 1_000_000)

	b.ResetTimer()
	b.ReportAllocs()

	var wg sync.WaitGroup

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func(jobIdx int) {
			defer wg.Done()
			_ = jobIDs[jobIdx]
			for {
				resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
					WorkerId:           fmt.Sprintf("bench-worker-cj-%d", jobIdx),
					AvailableSlots:     2,
					SupportedTaskTypes: []string{"monte_carlo_pi"},
				})
				if err != nil || !resp.HasTask {
					return
				}
				_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        fmt.Sprintf("bench-worker-cj-%d", jobIdx),
					TaskId:          resp.TaskId,
					LeaseId:         resp.LeaseId,
					Result:          result,
					ExecutionTimeMs: 100,
				})
				if err != nil {
					return
				}
			}
		}(i % jobCount)
	}
	wg.Wait()
}


