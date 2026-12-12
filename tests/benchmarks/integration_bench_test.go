package benchmarks

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/nexus/api/nexus/v1"
	"github.com/nexus/internal/compute"
	"github.com/nexus/internal/compute/pi"
	"github.com/nexus/internal/coordinator"
)

// BenchmarkIntegrationSingleWorker measures end-to-end with one worker
func BenchmarkIntegrationSingleWorker(b *testing.B) {
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeFastBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Coordinator start failed: %v", err)
	}

	jobID := "bench-integration-single"
	config := map[string]any{"samples": float64(10000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	// Create a compute registry
	registry := compute.NewRegistry()
	registry.Register(pi.NewMonteCarloPiHandler())

	b.ResetTimer()
	b.ReportAllocs()

	// Simulate single worker completing all tasks
	for i := 0; i < b.N; i++ {
		// Reset job for each iteration
		jobID = fmt.Sprintf("bench-integration-single-%d", i)
		if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}

		for {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "bench-worker-single",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				break
			}

			// Execute task locally
			handler, ok := registry.Get(compute.TaskType(resp.TaskType))
			if !ok {
				b.Fatalf("No handler for task type: %s", resp.TaskType)
			}
			resultBytes, err := handler.Execute(context.Background(), resp.Payload)
			if err != nil {
				b.Fatalf("Task execution failed: %v", err)
			}

			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        "bench-worker-single",
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          resultBytes,
				ExecutionTimeMs: 100,
			})
			if err != nil {
				b.Fatalf("SubmitResult failed: %v", err)
			}
		}
	}
}

// BenchmarkIntegrationMultipleWorkers measures end-to-end with multiple workers
func BenchmarkIntegrationMultipleWorkers(b *testing.B) {
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeFastBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Coordinator start failed: %v", err)
	}

	workerCount := runtime.NumCPU()
	jobID := "bench-integration-multi"
	config := map[string]any{"samples": float64(50000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	registry := compute.NewRegistry()
	registry.Register(pi.NewMonteCarloPiHandler())

	b.ResetTimer()
	b.ReportAllocs()

	var wg sync.WaitGroup
	workerID := 0

	for i := 0; i < b.N; i++ {
		wg.Add(1)
		go func(iteration int) {
			defer wg.Done()
			localWorkerID := fmt.Sprintf("bench-worker-multi-%d", workerID)
			workerID = (workerID + 1) % workerCount

			for {
				resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
					WorkerId:           localWorkerID,
					AvailableSlots:     2,
					SupportedTaskTypes: []string{"monte_carlo_pi"},
				})
				if err != nil || !resp.HasTask {
					return
				}

				handler, ok := registry.Get(compute.TaskType(resp.TaskType))
				if !ok {
					return
				}
				resultBytes, err := handler.Execute(context.Background(), resp.Payload)
				if err != nil {
					return
				}

				_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        localWorkerID,
					TaskId:          resp.TaskId,
					LeaseId:         resp.LeaseId,
					Result:          resultBytes,
					ExecutionTimeMs: 100,
				})
				if err != nil {
					return
				}
			}
		}(i)
	}
	wg.Wait()
}

// BenchmarkIntegrationLargeJob measures large job performance (100M samples)
func BenchmarkIntegrationLargeJob(b *testing.B) {
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeFastBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Coordinator start failed: %v", err)
	}

	jobID := "bench-integration-large"
	config := map[string]any{"samples": float64(100000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	registry := compute.NewRegistry()
	registry.Register(pi.NewMonteCarloPiHandler())

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		jobID = fmt.Sprintf("bench-integration-large-%d", i)
		if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}

		for {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "bench-worker-large",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				break
			}

			handler, ok := registry.Get(compute.TaskType(resp.TaskType))
			if !ok {
				b.Fatalf("No handler for task type: %s", resp.TaskType)
			}
			resultBytes, err := handler.Execute(context.Background(), resp.Payload)
			if err != nil {
				b.Fatalf("Task execution failed: %v", err)
			}

			_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
				WorkerId:        "bench-worker-large",
				TaskId:          resp.TaskId,
				LeaseId:         resp.LeaseId,
				Result:          resultBytes,
				ExecutionTimeMs: 100,
			})
			if err != nil {
				b.Fatalf("SubmitResult failed: %v", err)
			}
		}
	}
}

// BenchmarkIntegrationJobWithFailures measures performance with task failures and retries
func BenchmarkIntegrationJobWithFailures(b *testing.B) {
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeFastBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Coordinator start failed: %v", err)
	}

	config := map[string]any{"samples": float64(5000000)}
	taskBatchSize := int64(1000000)
	registry := compute.NewRegistry()
	registry.Register(pi.NewMonteCarloPiHandler())

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		jobID := fmt.Sprintf("bench-integration-fail-%d", i)
		if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}

		for {
			resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           "bench-worker-fail",
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				break
			}

			// 20% chance of failure
			if i%5 == 0 {
				_, err = coord.Scheduler().ReportTaskFailure(context.Background(), &v1.ReportTaskFailureRequest{
					WorkerId:     "bench-worker-fail",
					TaskId:       resp.TaskId,
					LeaseId:      resp.LeaseId,
					ErrorMessage: "simulated failure",
					Retryable:    true,
				})
				if err != nil {
					b.Fatalf("ReportTaskFailure failed: %v", err)
				}
			} else {
				handler, ok := registry.Get(compute.TaskType(resp.TaskType))
				if !ok {
					b.Fatalf("No handler for task type: %s", resp.TaskType)
				}
				resultBytes, err := handler.Execute(context.Background(), resp.Payload)
				if err != nil {
					b.Fatalf("Task execution failed: %v", err)
				}

				_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        "bench-worker-fail",
					TaskId:          resp.TaskId,
					LeaseId:         resp.LeaseId,
					Result:          resultBytes,
					ExecutionTimeMs: 100,
				})
				if err != nil {
					b.Fatalf("SubmitResult failed: %v", err)
				}
			}
		}
	}
}

// BenchmarkIntegrationCoordinatorRestartRecovery measures restart recovery time
func BenchmarkIntegrationCoordinatorRestartRecovery(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		// Create coordinator and job
		db1, _ := openBenchDB(b)
		coord1 := coordinator.NewServer(makeFastBenchConfig(), db1)
		if err := coord1.Start(); err != nil {
			b.Fatalf("Start failed: %v", err)
		}

		jobID := fmt.Sprintf("bench-restart-%d", i)
		config := map[string]any{"samples": float64(20000000)}
		taskBatchSize := int64(1000000)
		if err := coord1.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
			b.Fatalf("CreateJob failed: %v", err)
		}

		// Lease some tasks (simulate partial completion)
		for j := 0; j < 5; j++ {
			resp, err := coord1.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
				WorkerId:           fmt.Sprintf("bench-worker-restart-%d", j),
				AvailableSlots:     2,
				SupportedTaskTypes: []string{"monte_carlo_pi"},
			})
			if err != nil || !resp.HasTask {
				break
			}
			// Complete some
			if j < 3 {
				resultBytes := createPiResult(785398, 1000000)
				_, err = coord1.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
					WorkerId:        fmt.Sprintf("bench-worker-restart-%d", j),
					TaskId:          resp.TaskId,
					LeaseId:         resp.LeaseId,
					Result:          resultBytes,
					ExecutionTimeMs: 100,
				})
				if err != nil {
					b.Fatalf("SubmitResult failed: %v", err)
				}
			}
		}

		coord1.Shutdown()
		db1.Close()

		// Small delay for Windows file handle release
		time.Sleep(50 * time.Millisecond)

		// Restart and measure recovery time
		start := time.Now()
		db2, _ := openBenchDB(b)
		coord2 := coordinator.NewServer(makeFastBenchConfig(), db2)
		if err := coord2.Start(); err != nil {
			b.Fatalf("Restart failed: %v", err)
		}
		recoveryTime := time.Since(start)

		coord2.Shutdown()
		db2.Close()

		b.Logf("Recovery time: %v", recoveryTime)
	}
}

// BenchmarkIntegrationNetworkLatency simulates network latency
func BenchmarkIntegrationNetworkLatency(b *testing.B) {
	db, _ := openBenchDB(b)
	coord := coordinator.NewServer(makeFastBenchConfig(), db)
	if err := coord.Start(); err != nil {
		b.Fatalf("Coordinator start failed: %v", err)
	}

	jobID := "bench-integration-latency"
	config := map[string]any{"samples": float64(10000000)}
	taskBatchSize := int64(1000000)
	if err := coord.Scheduler().CreateJob(context.Background(), jobID, "monte_carlo_pi", config, int(taskBatchSize)); err != nil {
		b.Fatalf("CreateJob failed: %v", err)
	}

	registry := compute.NewRegistry()
	registry.Register(pi.NewMonteCarloPiHandler())

	latencies := []time.Duration{
		1 * time.Millisecond,
		5 * time.Millisecond,
		10 * time.Millisecond,
		50 * time.Millisecond,
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		latency := latencies[i%len(latencies)]

		resp, err := coord.Scheduler().LeaseTask(context.Background(), &v1.LeaseTaskRequest{
			WorkerId:           "bench-worker-latency",
			AvailableSlots:     2,
			SupportedTaskTypes: []string{"monte_carlo_pi"},
		})
		if err != nil || !resp.HasTask {
			break
		}

		// Simulate network latency
		time.Sleep(latency)

		handler, ok := registry.Get(compute.TaskType(resp.TaskType))
		if !ok {
			b.Fatalf("No handler for task type: %s", resp.TaskType)
		}
		resultBytes, err := handler.Execute(context.Background(), resp.Payload)
		if err != nil {
			b.Fatalf("Task execution failed: %v", err)
		}

		// Simulate network latency on submit
		time.Sleep(latency)

		_, err = coord.Scheduler().SubmitResult(context.Background(), &v1.SubmitResultRequest{
			WorkerId:        "bench-worker-latency",
			TaskId:          resp.TaskId,
			LeaseId:         resp.LeaseId,
			Result:          resultBytes,
			ExecutionTimeMs: 100,
		})
		if err != nil {
			b.Fatalf("SubmitResult failed: %v", err)
		}
	}
}
