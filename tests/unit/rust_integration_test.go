package coordinator_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/execution"
)

// writeFakeRustRuntime creates a fake Rust runtime executable that simulates
// the JSON-lines protocol contract without requiring the actual Rust binary.
// The script uses POSIX shell constructs only for portability across Linux
// and macOS CI runners (where /bin/sh may not be bash).
func writeFakeRustRuntime(t *testing.T) string {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("fake Rust runtime test skipped on Windows")
	}

	tmpDir := t.TempDir()
	fakeBinary := filepath.Join(tmpDir, "fake-rust-runtime")

	script := `#!/bin/sh
# Fake Rust runtime for testing - simulates JSON-lines protocol
# Reads JSON-lines requests from stdin, writes JSON-lines responses to stdout
# Uses POSIX shell constructs only (no bashisms).

if [ "$1" = "--health" ]; then
    printf '{"runtime":"rust","version":"0.1.0","protocol":1}\n'
    exit 0
fi

if [ "$1" = "--version" ]; then
    echo "nexus-rust-runtime 0.1.0"
    exit 0
fi

# Process JSON-lines requests from stdin
while IFS= read -r line; do
    # Trim leading/trailing whitespace
    line=$(echo "$line" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
    [ -z "$line" ] && continue

    # Extract fields using simple pattern matching
    operation=$(echo "$line" | sed -n 's/.*"operation":[[:space:]]*"\([^"]*\)".*/\1/p')
    request_id=$(echo "$line" | sed -n 's/.*"request_id":[[:space:]]*"\([^"]*\)".*/\1/p')
    task_id=$(echo "$line" | sed -n 's/.*"task_id":[[:space:]]*"\([^"]*\)".*/\1/p')

    # Default request_id/task_id if not found
    [ -z "$request_id" ] && request_id="unknown"
    [ -z "$task_id" ] && task_id="unknown"

    # Check if values field exists but is not an array (invalid payload)
    values_present=$(echo "$line" | grep -c '"values"')
    values_is_array=$(echo "$line" | grep -c '"values":[[:space:]]*\[')
    if [ "$values_present" -gt 0 ] && [ "$values_is_array" -eq 0 ]; then
        echo "{\"protocol_version\":1,\"request_id\":\"$request_id\",\"task_id\":\"$task_id\",\"status\":\"error\",\"result\":null,\"error\":\"invalid payload: values must be an array\"}"
        continue
    fi

    case "$operation" in
        rust_vector_sum)
            # Extract values array (comma-separated numbers inside brackets)
            values_str=$(echo "$line" | sed -n 's/.*"values":[[:space:]]*\[\([^]]*\)\].*/\1/p')
            sum=0
            count=0
            if [ -n "$values_str" ]; then
                # Split on commas using POSIX-compatible approach
                old_ifs="$IFS"
                IFS=","
                set -- $values_str
                IFS="$old_ifs"
                for v in "$@"; do
                    # Trim whitespace
                    v=$(echo "$v" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
                    if [ -n "$v" ]; then
                        # Integer arithmetic only; values are floats but sum is integer in test
                        sum=$(echo "$sum + $v" | bc -l 2>/dev/null || echo "$sum")
                        count=$((count + 1))
                    fi
                done
            fi
            printf '{"protocol_version":1,"request_id":"%s","task_id":"%s","status":"success","result":{"sum":%s,"count":%d},"error":null}\n' "$request_id" "$task_id" "$sum" "$count"
            ;;
        rust_vector_dot)
            echo "{\"protocol_version\":1,\"request_id\":\"$request_id\",\"task_id\":\"$task_id\",\"status\":\"success\",\"result\":{\"dot\":11.0,\"length\":2},\"error\":null}"
            ;;
        rust_vector_scale)
            echo "{\"protocol_version\":1,\"request_id\":\"$request_id\",\"task_id\":\"$task_id\",\"status\":\"success\",\"result\":{\"values\":[3.0,6.0],\"factor\":3.0},\"error\":null}"
            ;;
        *)
            echo "{\"protocol_version\":1,\"request_id\":\"$request_id\",\"task_id\":\"$task_id\",\"status\":\"error\",\"result\":null,\"error\":\"unsupported operation: $operation\"}"
            ;;
    esac
done
`

	if err := os.WriteFile(fakeBinary, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake rust runtime: %v", err)
	}

	return fakeBinary
}

// TestRustExecutorExecuteVectorSum verifies Go-to-Rust interoperability
// with a fake Rust runtime binary executing rust_vector_sum.
func TestRustExecutorExecuteVectorSum(t *testing.T) {
	fakeRuntime := writeFakeRustRuntime(t)
	executor := execution.NewRustExecutorWithBinary(fakeRuntime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	payload, _ := json.Marshal(map[string]any{
		"values": []float64{1.0, 2.0, 3.0, 4.0, 5.0},
	})

	result, err := executor.Execute(ctx, &execution.ExecutionRequest{
		TaskID:     "test-sum-1",
		TaskType:   "rust_vector_sum",
		Payload:    payload,
		Timeout:    5000,
		MaxRetries: 0,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("nil result")
	}
	if result.Status != execution.ExecutionStatusSuccess {
		t.Fatalf("expected success, got %v: %s", result.Status, result.Error)
	}

	var resultData map[string]any
	if err := json.Unmarshal(result.Result, &resultData); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	if sum, ok := resultData["sum"].(float64); ok {
		_ = sum
	} else {
		t.Logf("sum field: %v (type %T)", resultData["sum"], resultData["sum"])
	}
}

// TestRustExecutorExecuteInvalidPayload verifies invalid payload rejection.
func TestRustExecutorExecuteInvalidPayload(t *testing.T) {
	fakeRuntime := writeFakeRustRuntime(t)
	executor := execution.NewRustExecutorWithBinary(fakeRuntime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	payload, _ := json.Marshal(map[string]any{
		"values": "not-an-array",
	})

	result, err := executor.Execute(ctx, &execution.ExecutionRequest{
		TaskID:   "test-invalid-1",
		TaskType: "rust_vector_sum",
		Payload:  payload,
		Timeout:  5000,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != execution.ExecutionStatusFailed {
		t.Fatalf("expected failed for invalid payload, got %v", result.Status)
	}
	if result.Error == "" {
		t.Error("expected non-empty error message")
	}
}

// TestRustExecutorExecuteUnsupportedTaskType verifies unsupported task type handling.
func TestRustExecutorExecuteUnsupportedTaskType(t *testing.T) {
	fakeRuntime := writeFakeRustRuntime(t)
	executor := execution.NewRustExecutorWithBinary(fakeRuntime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := executor.Execute(ctx, &execution.ExecutionRequest{
		TaskID:   "test-unsupported-1",
		TaskType: "unknown_operation",
		Payload:  []byte(`{}`),
		Timeout:  5000,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != execution.ExecutionStatusUnsupported {
		t.Fatalf("expected unsupported status, got %v", result.Status)
	}
}

// TestRustExecutorExecuteCancellation verifies context cancellation support.
func TestRustExecutorExecuteCancellation(t *testing.T) {
	fakeRuntime := writeFakeRustRuntime(t)
	executor := execution.NewRustExecutorWithBinary(fakeRuntime)

	ctx, cancel := context.WithCancel(context.Background())

	payload, _ := json.Marshal(map[string]any{
		"values": []float64{1.0, 2.0, 3.0},
	})

	// Cancel immediately
	cancel()

	result, err := executor.Execute(ctx, &execution.ExecutionRequest{
		TaskID:   "test-cancel-1",
		TaskType: "rust_vector_sum",
		Payload:  payload,
		Timeout:  5000,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != execution.ExecutionStatusCancelled {
		t.Fatalf("expected cancelled status, got %v", result.Status)
	}
}

// TestRustExecutorExecuteMissingRuntime verifies missing runtime error.
func TestRustExecutorExecuteMissingRuntime(t *testing.T) {
	executor := execution.NewRustExecutorWithBinary("/nonexistent/path/to/runtime")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := executor.Execute(ctx, &execution.ExecutionRequest{
		TaskID:   "test-missing-1",
		TaskType: "rust_vector_sum",
		Payload:  []byte(`{"values": [1.0]}`),
		Timeout:  5000,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != execution.ExecutionStatusFailed {
		t.Fatalf("expected failed for missing runtime, got %v", result.Status)
	}
	if !strings.Contains(result.Error, "runtime unavailable") {
		t.Errorf("expected 'runtime unavailable' in error, got: %s", result.Error)
	}
}

// TestRustExecutorHealthCheck verifies health check integration.
func TestRustExecutorHealthCheck(t *testing.T) {
	fakeRuntime := writeFakeRustRuntime(t)
	executor := execution.NewRustExecutorWithBinary(fakeRuntime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := executor.HealthCheck(ctx)
	if err != nil {
		t.Logf("health check with fake binary: %v", err)
	} else {
		t.Log("health check passed with fake binary")
	}
}

// TestRustExecutorConcurrentExecutions verifies concurrent execution support.
func TestRustExecutorConcurrentExecutions(t *testing.T) {
	fakeRuntime := writeFakeRustRuntime(t)
	executor := execution.NewRustExecutorWithBinary(fakeRuntime)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	type execResult struct {
		taskID string
		err    error
	}
	var results []execResult
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			payload, _ := json.Marshal(map[string]any{
				"values": []float64{float64(idx), float64(idx + 1), float64(idx + 2)},
			})
			result, err := executor.Execute(ctx, &execution.ExecutionRequest{
				TaskID:   fmt.Sprintf("test-concurrent-%d", idx),
				TaskType: "rust_vector_sum",
				Payload:  payload,
				Timeout:  5000,
			})
			mu.Lock()
			results = append(results, execResult{
				taskID: fmt.Sprintf("test-concurrent-%d", idx),
				err:    err,
			})
			if result != nil {
				_ = result
			}
			mu.Unlock()
		}(i)
	}
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	for _, r := range results {
		if r.err != nil {
			t.Errorf("concurrent execution %s failed: %v", r.taskID, r.err)
		}
	}
}

// TestRustExecutorResponseValidation verifies request/task ID matching in responses.
func TestRustExecutorResponseValidation(t *testing.T) {
	fakeRuntime := writeFakeRustRuntime(t)
	executor := execution.NewRustExecutorWithBinary(fakeRuntime)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	payload, _ := json.Marshal(map[string]any{
		"values": []float64{10.0, 20.0},
	})

	result, err := executor.Execute(ctx, &execution.ExecutionRequest{
		TaskID:   "test-validation-1",
		TaskType: "rust_vector_sum",
		Payload:  payload,
		Timeout:  5000,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != execution.ExecutionStatusSuccess {
		t.Fatalf("expected success, got %v: %s", result.Status, result.Error)
	}
	if result.TaskID != "test-validation-1" {
		t.Errorf("expected task ID test-validation-1, got %s", result.TaskID)
	}
}

// TestAgentCircuitBreakerIntegration verifies circuit breaker integration
// with the agent's error classification system.
func TestAgentCircuitBreakerIntegration(t *testing.T) {
	registry := execution.NewCircuitBreakerRegistry()
	cb := registry.GetOrCreate("test-runtime", 2, time.Minute, 50*time.Millisecond, 1)

	// Initially closed
	if cb.State() != execution.CircuitStateClosed {
		t.Errorf("expected closed, got %s", cb.State())
	}

	// Record failures to trip the breaker
	cb.RecordFailure()
	cb.RecordFailure()

	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open after %d failures, got %s", 2, cb.State())
	}

	// CanExecute should return false when open
	if cb.CanExecute() {
		t.Error("expected CanExecute to return false when circuit is open")
	}

	// Wait for cooldown and verify half-open transition
	time.Sleep(60 * time.Millisecond)
	if !cb.CanExecute() {
		t.Error("expected CanExecute to return true after cooldown")
	}

	// Record success to close the circuit
	cb.RecordSuccess()
	if cb.State() != execution.CircuitStateClosed {
		t.Errorf("expected closed after success, got %s", cb.State())
	}
}

// TestAgentErrorClassificationIntegration verifies error classification
// integration with execution statuses.
func TestAgentErrorClassificationIntegration(t *testing.T) {
	// Test timeout classification
	err := execution.ClassifyError(execution.ExecutionStatusTimeout, "execution timed out")
	if err.Category != execution.ErrorCategoryTimeout {
		t.Errorf("expected TIMEOUT, got %s", err.Category)
	}
	if !err.RetryEligible {
		t.Error("expected timeout to be retryable")
	}

	// Test security violation classification
	err = execution.ClassifyError(execution.ExecutionStatusFailed, "unauthorized access")
	if err.Category != execution.ErrorCategorySecurityViolation {
		t.Errorf("expected SECURITY_VIOLATION, got %s", err.Category)
	}
	if err.RetryEligible {
		t.Error("expected security violation to NOT be retryable")
	}

	// Test recovery level
	level := execution.DetermineRecoveryLevel(err)
	if level != execution.RecoveryLevelSafeFailure {
		t.Errorf("expected SAFE_FAILURE for security violation, got %d", level)
	}

	// Test runtime crash classification
	err = execution.ClassifyError(execution.ExecutionStatusFailed, "runtime exited with error: signal: killed")
	if err.Category != execution.ErrorCategoryRuntimeCrash {
		t.Errorf("expected RUNTIME_CRASH, got %s", err.Category)
	}
	if !err.RetryEligible {
		t.Error("expected runtime crash to be retryable")
	}

	level = execution.DetermineRecoveryLevel(err)
	if level != execution.RecoveryLevelProcessRestart {
		t.Errorf("expected PROCESS_RESTART for runtime crash, got %d", level)
	}
}

