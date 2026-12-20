package coordinator_test

import (
	"fmt"
	"testing"

	"github.com/VivekRay19/NEURON/internal/storage"
)

// TestStorageRuntimeTelemetry verifies runtime telemetry upsert and retrieval.
func TestStorageRuntimeTelemetry(t *testing.T) {
	db, err := storage.Open(t.TempDir() + "/telemetry_test.db")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	lastSuccess := int64(1000)
	lastFailure := int64(2000)

	telemetry := &storage.RuntimeTelemetry{
		RuntimeID:              "rust",
		WorkerID:               "worker-1",
		RuntimeName:            "Rust Runtime",
		Language:               "Rust",
		RuntimeVersion:         "0.1.0",
		ImplementationVersion:  "0.1.0",
		WorkerStatus:           "ONLINE",
		RuntimeHealth:          "healthy",
		CircuitBreakerState:    "closed",
		SupportedWorkloadTypes: `["rust_vector_sum","rust_vector_dot"]`,
		LastSuccessfulExecution: &lastSuccess,
		LastFailure:             &lastFailure,
		RecentExecutionCount:   10,
		RecentFailureCount:     1,
		AverageExecutionMs:     42,
		Timestamp:              3000,
	}

	if err := db.UpsertRuntimeTelemetry(telemetry); err != nil {
		t.Fatalf("upsert telemetry: %v", err)
	}

	// Retrieve and verify
	all, err := db.GetRuntimeTelemetry()
	if err != nil {
		t.Fatalf("get telemetry: %v", err)
	}

	if len(all) != 1 {
		t.Fatalf("expected 1 telemetry record, got %d", len(all))
	}

	got := all[0]
	if got.RuntimeID != "rust" {
		t.Errorf("expected runtime_id rust, got %s", got.RuntimeID)
	}
	if got.WorkerID != "worker-1" {
		t.Errorf("expected worker_id worker-1, got %s", got.WorkerID)
	}
	if got.RuntimeHealth != "healthy" {
		t.Errorf("expected healthy, got %s", got.RuntimeHealth)
	}
	if got.CircuitBreakerState != "closed" {
		t.Errorf("expected closed, got %s", got.CircuitBreakerState)
	}
	if got.RecentExecutionCount != 10 {
		t.Errorf("expected 10 executions, got %d", got.RecentExecutionCount)
	}
	if got.LastSuccessfulExecution == nil || *got.LastSuccessfulExecution != 1000 {
		t.Errorf("expected last_success 1000, got %v", got.LastSuccessfulExecution)
	}
	if got.LastFailure == nil || *got.LastFailure != 2000 {
		t.Errorf("expected last_failure 2000, got %v", got.LastFailure)
	}
}

// TestStorageRuntimeTelemetryUpsert verifies that updating telemetry replaces the old record.
func TestStorageRuntimeTelemetryUpsert(t *testing.T) {
	db, err := storage.Open(t.TempDir() + "/telemetry_upsert_test.db")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ts := int64(1000)
	telemetry := &storage.RuntimeTelemetry{
		RuntimeID:              "rust",
		WorkerID:               "worker-1",
		RuntimeName:            "Rust Runtime",
		Language:               "Rust",
		RuntimeVersion:         "0.1.0",
		ImplementationVersion:  "0.1.0",
		WorkerStatus:           "ONLINE",
		RuntimeHealth:          "healthy",
		CircuitBreakerState:    "closed",
		SupportedWorkloadTypes: `[]`,
		RecentExecutionCount:   5,
		RecentFailureCount:     0,
		AverageExecutionMs:     10,
		Timestamp:              ts,
	}

	if err := db.UpsertRuntimeTelemetry(telemetry); err != nil {
		t.Fatalf("upsert telemetry: %v", err)
	}

	// Update the same record with new values
	telemetry2 := &storage.RuntimeTelemetry{
		RuntimeID:              "rust",
		WorkerID:               "worker-1",
		RuntimeName:            "Rust Runtime",
		Language:               "Rust",
		RuntimeVersion:         "0.1.0",
		ImplementationVersion:  "0.1.0",
		WorkerStatus:           "ONLINE",
		RuntimeHealth:          "degraded",
		CircuitBreakerState:    "open",
		SupportedWorkloadTypes: `[]`,
		RecentExecutionCount:   100,
		RecentFailureCount:     50,
		AverageExecutionMs:     500,
		Timestamp:              ts + 1000,
	}

	if err := db.UpsertRuntimeTelemetry(telemetry2); err != nil {
		t.Fatalf("upsert telemetry update: %v", err)
	}

	all, err := db.GetRuntimeTelemetry()
	if err != nil {
		t.Fatalf("get telemetry: %v", err)
	}

	if len(all) != 1 {
		t.Fatalf("expected 1 telemetry record after upsert, got %d", len(all))
	}

	got := all[0]
	if got.RuntimeHealth != "degraded" {
		t.Errorf("expected degraded, got %s", got.RuntimeHealth)
	}
	if got.CircuitBreakerState != "open" {
		t.Errorf("expected open, got %s", got.CircuitBreakerState)
	}
	if got.RecentExecutionCount != 100 {
		t.Errorf("expected 100 executions, got %d", got.RecentExecutionCount)
	}
}

// TestStorageRecoveryEvent verifies recovery event persistence and retrieval.
func TestStorageRecoveryEvent(t *testing.T) {
	db, err := storage.Open(t.TempDir() + "/recovery_test.db")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	errorCode := "E101"
	event := &storage.RecoveryEvent{
		EventID:        "evt-001",
		JobID:          "job-001",
		TaskID:         "task-001",
		RuntimeID:      "rust",
		WorkerID:       "worker-1",
		Timestamp:      1000,
		EventCategory:  "RUNTIME_CRASH",
		ErrorCode:      &errorCode,
		RecoveryAction: "WORKER_FAILOVER",
		Result:         "recovered",
	}

	if err := db.RecordRecoveryEvent(event); err != nil {
		t.Fatalf("record recovery event: %v", err)
	}

	// Retrieve by job ID
	events, err := db.GetRecoveryEvents("job-001", 100)
	if err != nil {
		t.Fatalf("get recovery events: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	got := events[0]
	if got.EventID != "evt-001" {
		t.Errorf("expected event_id evt-001, got %s", got.EventID)
	}
	if got.TaskID != "task-001" {
		t.Errorf("expected task_id task-001, got %s", got.TaskID)
	}
	if got.EventCategory != "RUNTIME_CRASH" {
		t.Errorf("expected RUNTIME_CRASH, got %s", got.EventCategory)
	}
	if got.ErrorCode == nil || *got.ErrorCode != "E101" {
		t.Errorf("expected error_code E101, got %v", got.ErrorCode)
	}
	if got.RecoveryAction != "WORKER_FAILOVER" {
		t.Errorf("expected WORKER_FAILOVER, got %s", got.RecoveryAction)
	}
	if got.Result != "recovered" {
		t.Errorf("expected recovered, got %s", got.Result)
	}
}

// TestStorageRecoveryEventPagination verifies pagination limits.
func TestStorageRecoveryEventPagination(t *testing.T) {
	db, err := storage.Open(t.TempDir() + "/recovery_pagination_test.db")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	// Insert 15 events
	for i := 0; i < 15; i++ {
		event := &storage.RecoveryEvent{
			EventID:        fmt.Sprintf("evt-%03d", i),
			JobID:          "job-001",
			TaskID:         fmt.Sprintf("task-%03d", i),
			RuntimeID:      "rust",
			WorkerID:       "worker-1",
			Timestamp:      int64(1000 + i),
			EventCategory:  "RUNTIME_CRASH",
			RecoveryAction: "WORKER_FAILOVER",
			Result:         "recovered",
		}
		if err := db.RecordRecoveryEvent(event); err != nil {
			t.Fatalf("record recovery event %d: %v", i, err)
		}
	}

	// Request only 5 events
	events, err := db.GetRecoveryEvents("job-001", 5)
	if err != nil {
		t.Fatalf("get recovery events: %v", err)
	}

	if len(events) != 5 {
		t.Fatalf("expected 5 events with pagination, got %d", len(events))
	}

	// Events should be ordered by timestamp descending
	if events[0].Timestamp < events[1].Timestamp {
		t.Error("expected events ordered by timestamp descending")
	}

	// Request all events (limit larger than count)
	allEvents, err := db.GetRecoveryEvents("job-001", 1000)
	if err != nil {
		t.Fatalf("get all recovery events: %v", err)
	}

	if len(allEvents) != 15 {
		t.Fatalf("expected 15 total events, got %d", len(allEvents))
	}
}

// TestStorageRecoveryEventCleanup verifies old event cleanup.
func TestStorageRecoveryEventCleanup(t *testing.T) {
	db, err := storage.Open(t.TempDir() + "/recovery_cleanup_test.db")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	// Insert old and new events
	oldEvent := &storage.RecoveryEvent{
		EventID:        "evt-old",
		JobID:          "job-001",
		TaskID:         "task-old",
		RuntimeID:      "rust",
		WorkerID:       "worker-1",
		Timestamp:      1000,
		EventCategory:  "RUNTIME_CRASH",
		RecoveryAction: "WORKER_FAILOVER",
		Result:         "recovered",
	}
	newEvent := &storage.RecoveryEvent{
		EventID:        "evt-new",
		JobID:          "job-001",
		TaskID:         "task-new",
		RuntimeID:      "rust",
		WorkerID:       "worker-1",
		Timestamp:      5000,
		EventCategory:  "RUNTIME_CRASH",
		RecoveryAction: "WORKER_FAILOVER",
		Result:         "recovered",
	}

	if err := db.RecordRecoveryEvent(oldEvent); err != nil {
		t.Fatalf("record old event: %v", err)
	}
	if err := db.RecordRecoveryEvent(newEvent); err != nil {
		t.Fatalf("record new event: %v", err)
	}

	// Cleanup events older than timestamp 2000
	deleted, err := db.CleanupOldRecoveryEvents(2000)
	if err != nil {
		t.Fatalf("cleanup events: %v", err)
	}

	if deleted != 1 {
		t.Errorf("expected 1 deleted event, got %d", deleted)
	}

	// Only the new event should remain
	events, err := db.GetRecoveryEvents("job-001", 100)
	if err != nil {
		t.Fatalf("get recovery events after cleanup: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("expected 1 event after cleanup, got %d", len(events))
	}
	if events[0].EventID != "evt-new" {
		t.Errorf("expected evt-new to remain, got %s", events[0].EventID)
	}
}

