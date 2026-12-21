package process

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestProcessStartAndReadiness verifies that StartCoordinator returns without
// deadlocking and the process transitions out of "starting" state.
func TestProcessStartAndReadiness(t *testing.T) {
	pm := NewProcessManager()
	defer pm.Shutdown()

	proc, err := pm.StartCoordinator(context.Background(), map[string]string{
		"grpc_listen":   "127.0.0.1:0",
		"http_listen":   "127.0.0.1:0",
		"database_path": "/tmp/test.db",
		"auth_token":    "test-token",
	})
	if err != nil {
		t.Fatalf("StartCoordinator failed: %v", err)
	}

	if proc.Status != "starting" && proc.Status != "running" {
		t.Fatalf("expected starting or running status, got %s", proc.Status)
	}

	// Wait for readiness check to complete (executable doesn't exist, so it will fail)
	time.Sleep(3 * time.Second)

	// Re-fetch current status from the manager
	current, ok := pm.GetProcessStatus("coordinator")
	if !ok {
		t.Fatal("coordinator not found in process manager")
	}

	if current.Status == "starting" {
		t.Fatal("process stuck in starting state - readiness deadlock")
	}
}

// TestProcessStartFailure verifies that a missing executable results in
// an error status, not a hang.
func TestProcessStartFailure(t *testing.T) {
	pm := NewProcessManager()
	defer pm.Shutdown()

	_, err := pm.StartCoordinator(context.Background(), map[string]string{
		"grpc_listen":   "127.0.0.1:0",
		"http_listen":   "127.0.0.1:0",
		"database_path": "/tmp/test.db",
		"auth_token":    "test-token",
	})
	if err != nil {
		t.Fatalf("StartCoordinator failed: %v", err)
	}

	// Wait for the process to fail (executable not found)
	time.Sleep(3 * time.Second)

	current, ok := pm.GetProcessStatus("coordinator")
	if !ok {
		t.Fatal("coordinator not found in process manager")
	}

	if current.Status != "error" {
		t.Fatalf("expected error status for missing executable, got %s", current.Status)
	}
	if current.Error == "" {
		t.Fatal("expected error message for missing executable")
	}
}

// TestProcessRestartExponentialBackoff verifies that restart uses exponential
// backoff (2s, 4s, 8s) and stops after max attempts.
func TestProcessRestartExponentialBackoff(t *testing.T) {
	pm := NewProcessManagerWithConfig(RestartConfig{
		MaxAttempts: 3,
		Backoff:     2 * time.Second,
	})
	defer pm.Shutdown()

	_, err := pm.StartCoordinator(context.Background(), map[string]string{
		"grpc_listen":   "127.0.0.1:0",
		"http_listen":   "127.0.0.1:0",
		"database_path": "/tmp/test.db",
		"auth_token":    "test-token",
	})
	if err != nil {
		t.Fatalf("StartCoordinator failed: %v", err)
	}

	// The process will fail immediately (no real binary), triggering restart.
	// 3 attempts with exponential backoff: 2s + 4s + 8s = 14s total wait.
	time.Sleep(15 * time.Second)

	pm.mu.Lock()
	count := pm.restartCounts["coordinator"]
	pm.mu.Unlock()

	if count != 3 {
		t.Fatalf("expected 3 restart attempts, got %d", count)
	}
}

// TestIntentionalStopNoRestart verifies that an intentional stop does not
// trigger automatic restart.
func TestIntentionalStopNoRestart(t *testing.T) {
	pm := NewProcessManager()
	defer pm.Shutdown()

	_, err := pm.StartCoordinator(context.Background(), map[string]string{
		"grpc_listen":   "127.0.0.1:0",
		"http_listen":   "127.0.0.1:0",
		"database_path": "/tmp/test.db",
		"auth_token":    "test-token",
	})
	if err != nil {
		t.Fatalf("StartCoordinator failed: %v", err)
	}

	// Wait briefly for process to start (it will fail immediately since no binary)
	time.Sleep(1 * time.Second)

	// Manually stop it (simulating intentional user stop)
	if err := pm.StopCoordinator(context.Background()); err != nil {
		t.Fatalf("StopCoordinator failed: %v", err)
	}

	current, ok := pm.GetProcessStatus("coordinator")
	if !ok {
		t.Fatal("coordinator not found in process manager")
	}

	if current.Status != "stopped" {
		t.Fatalf("expected stopped status after intentional stop, got %s", current.Status)
	}

	// Wait to ensure no restart happens
	time.Sleep(5 * time.Second)

	pm.mu.Lock()
	count := pm.restartCounts["coordinator"]
	pm.mu.Unlock()

	if count != 0 {
		t.Fatalf("expected 0 restart attempts after intentional stop, got %d", count)
	}
}

// TestDuplicateStartPrevention verifies that starting the same process twice
// is prevented.
func TestDuplicateStartPrevention(t *testing.T) {
	pm := NewProcessManager()
	defer pm.Shutdown()

	_, err := pm.StartCoordinator(context.Background(), map[string]string{
		"grpc_listen":   "127.0.0.1:0",
		"http_listen":   "127.0.0.1:0",
		"database_path": "/tmp/test.db",
		"auth_token":    "test-token",
	})
	if err != nil {
		t.Fatalf("first StartCoordinator failed: %v", err)
	}

	// Second start should fail because coordinator is starting/running
	_, err = pm.StartCoordinator(context.Background(), map[string]string{
		"grpc_listen":   "127.0.0.1:0",
		"http_listen":   "127.0.0.1:0",
		"database_path": "/tmp/test.db",
		"auth_token":    "test-token",
	})
	if err == nil {
		t.Fatal("expected error for duplicate coordinator start")
	}
	if !strings.Contains(err.Error(), "already running") {
		t.Fatalf("expected 'already running' error, got: %v", err)
	}
}

// TestWorkerStartAndStop verifies worker process lifecycle.
func TestWorkerStartAndStop(t *testing.T) {
	pm := NewProcessManager()
	defer pm.Shutdown()

	_, err := pm.StartWorker(context.Background(), map[string]string{
		"worker_id":   "test-worker",
		"coordinator": "localhost:50051",
		"auth_token":  "test-token",
		"slots":       "2",
	})
	if err != nil {
		t.Fatalf("StartWorker failed: %v", err)
	}

	// Stop the worker
	if err := pm.StopWorker(context.Background(), "test-worker"); err != nil {
		t.Fatalf("StopWorker failed: %v", err)
	}

	current, ok := pm.GetProcessStatus("worker:test-worker")
	if !ok {
		t.Fatal("worker not found in process manager")
	}

	if current.Status != "stopped" {
		t.Fatalf("expected stopped status, got %s", current.Status)
	}
}

// TestShutdownReapsAllProcesses verifies that Shutdown waits for all
// processes to complete.
func TestShutdownReapsAllProcesses(t *testing.T) {
	pm := NewProcessManager()

	_, err := pm.StartCoordinator(context.Background(), map[string]string{
		"grpc_listen":   "127.0.0.1:0",
		"http_listen":   "127.0.0.1:0",
		"database_path": "/tmp/test.db",
		"auth_token":    "test-token",
	})
	if err != nil {
		t.Fatalf("StartCoordinator failed: %v", err)
	}

	// Shutdown should complete without hanging
	done := make(chan struct{})
	go func() {
		pm.Shutdown()
		close(done)
	}()

	select {
	case <-done:
		// Good - shutdown completed
	case <-time.After(10 * time.Second):
		t.Fatal("shutdown did not complete within 10 seconds")
	}

	current, ok := pm.GetProcessStatus("coordinator")
	if !ok {
		t.Fatal("coordinator not found in process manager")
	}

	if current.Status != "stopped" && current.Status != "error" {
		t.Fatalf("expected stopped or error status after shutdown, got %s", current.Status)
	}
}
