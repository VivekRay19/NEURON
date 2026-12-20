package coordinator_test

import (
	"testing"

	"github.com/VivekRay19/NEURON/internal/execution"
)

// TestErrorClassificationTimeout verifies timeout errors are classified correctly.
func TestErrorClassificationTimeout(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusTimeout, "execution timed out")

	if err.Category != execution.ErrorCategoryTimeout {
		t.Errorf("expected TIMEOUT category, got %s", err.Category)
	}
	if !err.RetryEligible {
		t.Error("expected timeout errors to be retryable")
	}
	if err.Code != "E001" {
		t.Errorf("expected code E001, got %s", err.Code)
	}
}

// TestErrorClassificationCancelled verifies cancelled errors are classified correctly.
func TestErrorClassificationCancelled(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusCancelled, "task cancelled")

	if err.Category != execution.ErrorCategoryCancelled {
		t.Errorf("expected CANCELLED category, got %s", err.Category)
	}
	if err.RetryEligible {
		t.Error("expected cancelled errors to NOT be retryable")
	}
}

// TestErrorClassificationUnsupported verifies unsupported task type errors.
func TestErrorClassificationUnsupported(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusUnsupported, "unsupported task type: unknown")

	if err.Category != execution.ErrorCategoryCapabilityMismatch {
		t.Errorf("expected CAPABILITY_MISMATCH category, got %s", err.Category)
	}
	if err.RetryEligible {
		t.Error("expected unsupported task type errors to NOT be retryable")
	}
}

// TestErrorClassificationInvalidInput verifies invalid input errors.
func TestErrorClassificationInvalidInput(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusInvalidInput, "invalid input data")

	if err.Category != execution.ErrorCategoryInputInvalid {
		t.Errorf("expected INPUT_INVALID category, got %s", err.Category)
	}
	if err.RetryEligible {
		t.Error("expected invalid input errors to NOT be retryable")
	}
}

// TestErrorClassificationOOM verifies OOM errors are retryable.
func TestErrorClassificationOOM(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusOOM, "out of memory")

	if err.Category != execution.ErrorCategoryResourceExhausted {
		t.Errorf("expected RESOURCE_EXHAUSTED category, got %s", err.Category)
	}
	if !err.RetryEligible {
		t.Error("expected OOM errors to be retryable")
	}
}

// TestErrorClassificationFailedRuntimeUnavailable verifies runtime unavailable errors.
func TestErrorClassificationFailedRuntimeUnavailable(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "runtime unavailable: executable not found")

	if err.Category != execution.ErrorCategoryRuntimeUnavailable {
		t.Errorf("expected RUNTIME_UNAVAILABLE category, got %s", err.Category)
	}
	if err.RetryEligible {
		t.Error("expected runtime unavailable errors to NOT be retryable")
	}
}

// TestErrorClassificationFailedRuntimeCrash verifies runtime crash errors.
func TestErrorClassificationFailedRuntimeCrash(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "runtime exited with error: signal: killed")

	if err.Category != execution.ErrorCategoryRuntimeCrash {
		t.Errorf("expected RUNTIME_CRASH category, got %s", err.Category)
	}
	if !err.RetryEligible {
		t.Error("expected runtime crash errors to be retryable")
	}
}

// TestErrorClassificationFailedInputInvalid verifies input invalid errors in failed status.
func TestErrorClassificationFailedInputInvalid(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "failed to parse payload: invalid json")

	if err.Category != execution.ErrorCategoryInputInvalid {
		t.Errorf("expected INPUT_INVALID category, got %s", err.Category)
	}
	if err.RetryEligible {
		t.Error("expected input invalid errors to NOT be retryable")
	}
}

// TestErrorClassificationFailedSecurityViolation verifies security errors fail closed.
func TestErrorClassificationFailedSecurityViolation(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "unauthorized access to resource")

	if err.Category != execution.ErrorCategorySecurityViolation {
		t.Errorf("expected SECURITY_VIOLATION category, got %s", err.Category)
	}
	if err.RetryEligible {
		t.Error("expected security violation errors to NOT be retryable")
	}
	if !err.IsSecurityViolation() {
		t.Error("expected IsSecurityViolation() to return true")
	}
}

// TestErrorClassificationFailedAssetIntegrity verifies asset integrity errors.
func TestErrorClassificationFailedAssetIntegrity(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "checksum mismatch: sha256 verification failed")

	if err.Category != execution.ErrorCategoryAssetIntegrityFailure {
		t.Errorf("expected ASSET_INTEGRITY_FAILURE category, got %s", err.Category)
	}
	if err.RetryEligible {
		t.Error("expected asset integrity errors to NOT be retryable")
	}
}

// TestErrorClassificationFailedOutputInvalid verifies output invalid errors.
func TestErrorClassificationFailedOutputInvalid(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "failed to parse response: invalid json")

	if err.Category != execution.ErrorCategoryOutputInvalid {
		t.Errorf("expected OUTPUT_INVALID category, got %s", err.Category)
	}
	if !err.RetryEligible {
		t.Error("expected output invalid errors to be retryable")
	}
}

// TestRecoveryLevelSecurityViolation verifies security violations fail closed.
func TestRecoveryLevelSecurityViolation(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "security violation detected")

	level := execution.DetermineRecoveryLevel(err)
	if level != execution.RecoveryLevelSafeFailure {
		t.Errorf("expected RecoveryLevelSafeFailure for security violations, got %d", level)
	}
}

// TestRecoveryLevelRuntimeUnavailable verifies runtime unavailable fails safe.
func TestRecoveryLevelRuntimeUnavailable(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "runtime unavailable")

	level := execution.DetermineRecoveryLevel(err)
	if level != execution.RecoveryLevelSafeFailure {
		t.Errorf("expected RecoveryLevelSafeFailure for runtime unavailable, got %d", level)
	}
}

// TestRecoveryLevelRuntimeCrash verifies runtime crash suggests process restart.
func TestRecoveryLevelRuntimeCrash(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "runtime crashed")

	level := execution.DetermineRecoveryLevel(err)
	if level != execution.RecoveryLevelProcessRestart {
		t.Errorf("expected RecoveryLevelProcessRestart for runtime crash, got %d", level)
	}
}

// TestRecoveryLevelWorkerUnavailable verifies worker unavailable suggests failover.
func TestRecoveryLevelWorkerUnavailable(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusFailed, "worker unavailable: connection refused")

	level := execution.DetermineRecoveryLevel(err)
	if level != execution.RecoveryLevelWorkerFailover {
		t.Errorf("expected RecoveryLevelWorkerFailover for worker unavailable, got %d", level)
	}
}

// TestRecoveryLevelCancelled verifies cancelled tasks have no recovery.
func TestRecoveryLevelCancelled(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusCancelled, "task cancelled by user")

	level := execution.DetermineRecoveryLevel(err)
	if level != execution.RecoveryLevelNone {
		t.Errorf("expected RecoveryLevelNone for cancelled tasks, got %d", level)
	}
}

// TestRecoveryLevelInputInvalid verifies invalid input fails safe.
func TestRecoveryLevelInputInvalid(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusInvalidInput, "invalid input")

	level := execution.DetermineRecoveryLevel(err)
	if level != execution.RecoveryLevelSafeFailure {
		t.Errorf("expected RecoveryLevelSafeFailure for invalid input, got %d", level)
	}
}

//TestClassifiedErrorErrorMessage verifies the error message format.
func TestClassifiedErrorErrorMessage(t *testing.T) {
	err := execution.ClassifyError(execution.ExecutionStatusTimeout, "execution timed out")

	msg := err.Error()
	if msg == "" {
		t.Error("expected non-empty error message")
	}
	if !contains(msg, "TIMEOUT") {
		t.Errorf("expected error message to contain category, got: %s", msg)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

