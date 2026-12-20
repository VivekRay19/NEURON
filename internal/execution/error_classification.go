package execution

import (
	"fmt"
	"strings"
	"time"
)

// ErrorCategory classifies execution failures for recovery decisions.
type ErrorCategory string

const (
	// ErrorCategoryRuntimeUnavailable indicates the runtime executable is missing or failed health check.
	ErrorCategoryRuntimeUnavailable ErrorCategory = "RUNTIME_UNAVAILABLE"
	// ErrorCategoryRuntimeCrash indicates the runtime process crashed unexpectedly.
	ErrorCategoryRuntimeCrash ErrorCategory = "RUNTIME_CRASH"
	// ErrorCategoryWorkerUnavailable indicates the worker is not reachable or overloaded.
	ErrorCategoryWorkerUnavailable ErrorCategory = "WORKER_UNAVAILABLE"
	// ErrorCategoryResourceExhausted indicates insufficient CPU, memory, or disk resources.
	ErrorCategoryResourceExhausted ErrorCategory = "RESOURCE_EXHAUSTED"
	// ErrorCategoryInputInvalid indicates the input data is malformed or invalid.
	ErrorCategoryInputInvalid ErrorCategory = "INPUT_INVALID"
	// ErrorCategoryOutputInvalid indicates the output data is malformed or invalid.
	ErrorCategoryOutputInvalid ErrorCategory = "OUTPUT_INVALID"
	// ErrorCategoryAssetIntegrityFailure indicates a SHA256 or checksum mismatch.
	ErrorCategoryAssetIntegrityFailure ErrorCategory = "ASSET_INTEGRITY_FAILURE"
	// ErrorCategoryTimeout indicates the execution exceeded its time limit.
	ErrorCategoryTimeout ErrorCategory = "TIMEOUT"
	// ErrorCategoryCancelled indicates the task was cancelled by user or system.
	ErrorCategoryCancelled ErrorCategory = "CANCELLED"
	// ErrorCategoryCapabilityMismatch indicates the worker lacks required capabilities.
	ErrorCategoryCapabilityMismatch ErrorCategory = "CAPABILITY_MISMATCH"
	// ErrorCategorySecurityViolation indicates a security policy was violated.
	ErrorCategorySecurityViolation ErrorCategory = "SECURITY_VIOLATION"
	// ErrorCategoryInternalError indicates an unexpected internal error.
	ErrorCategoryInternalError ErrorCategory = "INTERNAL_ERROR"
)

// ClassifiedError is a structured error with recovery metadata.
type ClassifiedError struct {
	// Category classifies the type of failure.
	Category ErrorCategory `json:"category"`
	// Code is a machine-readable error code.
	Code string `json:"code"`
	// Component identifies which component failed.
	Component string `json:"component"`
	// Timestamp is when the error occurred.
	Timestamp time.Time `json:"timestamp"`
	// Message is a user-friendly explanation.
	Message string `json:"message"`
	// RetryEligible indicates whether the task can be retried.
	RetryEligible bool `json:"retry_eligible"`
	// DiagnosticRef is a reference to detailed diagnostics (e.g., log location).
	DiagnosticRef string `json:"diagnostic_ref,omitempty"`
}

// Error implements the error interface.
func (e *ClassifiedError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.Category, e.Code, e.Message)
}

// ClassifyError determines the error category and retry eligibility from
// an execution status and error message.
func ClassifyError(status ExecutionStatus, errMsg string) *ClassifiedError {
	now := time.Now()

	// Map execution status to error category
	var category ErrorCategory
	var retryEligible bool
	var code string

	switch status {
	case ExecutionStatusTimeout:
		category = ErrorCategoryTimeout
		retryEligible = true // Timeouts may succeed on retry with different resources
		code = "E001"
	case ExecutionStatusCancelled:
		category = ErrorCategoryCancelled
		retryEligible = false // Cancellation is intentional
		code = "E002"
	case ExecutionStatusUnsupported:
		category = ErrorCategoryCapabilityMismatch
		retryEligible = false // Unsupported task types won't become supported
		code = "E003"
	case ExecutionStatusInvalidInput:
		category = ErrorCategoryInputInvalid
		retryEligible = false // Invalid input won't become valid on retry
		code = "E004"
	case ExecutionStatusOOM:
		category = ErrorCategoryResourceExhausted
		retryEligible = true // May succeed with more memory available
		code = "E005"
	case ExecutionStatusResourceExhausted:
		category = ErrorCategoryResourceExhausted
		retryEligible = true // May succeed with different resources
		code = "E006"
	case ExecutionStatusFailed:
		// Analyze error message for more specific classification
		category, retryEligible, code = classifyFailedError(errMsg)
	default:
		category = ErrorCategoryInternalError
		retryEligible = false
		code = "E999"
	}

	return &ClassifiedError{
		Category:      category,
		Code:          code,
		Component:     "execution",
		Timestamp:     now,
		Message:       errMsg,
		RetryEligible: retryEligible,
	}
}

// classifyFailedError analyzes a failed execution error message to determine
// the specific error category and retry eligibility.
func classifyFailedError(errMsg string) (ErrorCategory, bool, string) {
	errLower := strings.ToLower(errMsg)

	// Runtime unavailable - not retryable (runtime won't appear spontaneously)
	if strings.Contains(errLower, "runtime unavailable") ||
		strings.Contains(errLower, "executable not found") ||
		strings.Contains(errLower, "health check failed") {
		return ErrorCategoryRuntimeUnavailable, false, "E100"
	}

	// Runtime crash - retryable (may succeed on different worker)
	if strings.Contains(errLower, "runtime exited with error") ||
		strings.Contains(errLower, "process crashed") ||
		strings.Contains(errLower, "runtime crashed") ||
		strings.Contains(errLower, "signal: killed") {
		return ErrorCategoryRuntimeCrash, true, "E101"
	}

	// Worker unavailable - retryable (may succeed on different worker)
	if strings.Contains(errLower, "worker unavailable") ||
		strings.Contains(errLower, "connection refused") ||
		strings.Contains(errLower, "connection reset") {
		return ErrorCategoryWorkerUnavailable, true, "E102"
	}

	// Resource exhausted - retryable (may succeed with different resources)
	if strings.Contains(errLower, "out of memory") ||
		strings.Contains(errLower, "oom") ||
		strings.Contains(errLower, "no space left") ||
		strings.Contains(errLower, "resource exhausted") {
		return ErrorCategoryResourceExhausted, true, "E103"
	}

	// Output invalid - retryable (may produce valid output on retry)
	// Check this BEFORE input invalid to avoid misclassifying response parsing errors
	if strings.Contains(errLower, "invalid output") ||
		strings.Contains(errLower, "failed to parse response") ||
		strings.Contains(errLower, "output file not created") {
		return ErrorCategoryOutputInvalid, true, "E105"
	}

	// Input invalid - not retryable (input won't become valid)
	if strings.Contains(errLower, "invalid input") ||
		strings.Contains(errLower, "failed to parse payload") ||
		strings.Contains(errLower, "unsupported input") {
		return ErrorCategoryInputInvalid, false, "E104"
	}

	// Asset integrity failure - not retryable (corrupted asset won't fix itself)
	if strings.Contains(errLower, "checksum mismatch") ||
		strings.Contains(errLower, "sha256") ||
		strings.Contains(errLower, "integrity") {
		return ErrorCategoryAssetIntegrityFailure, false, "E106"
	}

	// Capability mismatch - not retryable (worker lacks required capabilities)
	if strings.Contains(errLower, "capability mismatch") ||
		strings.Contains(errLower, "unsupported task type") ||
		strings.Contains(errLower, "required capability") {
		return ErrorCategoryCapabilityMismatch, false, "E107"
	}

	// Security violation - not retryable (security policies don't change)
	if strings.Contains(errLower, "security") ||
		strings.Contains(errLower, "unauthorized") ||
		strings.Contains(errLower, "forbidden") ||
		strings.Contains(errLower, "permission denied") {
		return ErrorCategorySecurityViolation, false, "E108"
	}

	// Default: internal error - not retryable by default
	return ErrorCategoryInternalError, false, "E109"
}

// IsRetryable determines if a classified error can be retried.
func (e *ClassifiedError) IsRetryable() bool {
	return e.RetryEligible
}

// IsSecurityViolation determines if the error represents a security violation.
// Security violations must NEVER trigger insecure fallback.
func (e *ClassifiedError) IsSecurityViolation() bool {
	return e.Category == ErrorCategorySecurityViolation
}

// IsRuntimeUnavailable determines if the runtime is unavailable.
func (e *ClassifiedError) IsRuntimeUnavailable() bool {
	return e.Category == ErrorCategoryRuntimeUnavailable
}

// RecoveryLevel indicates the recommended recovery action for an error.
type RecoveryLevel int

const (
	// RecoveryLevelNone indicates no recovery is possible or appropriate.
	RecoveryLevelNone RecoveryLevel = 0
	// RecoveryLevelProcessRestart indicates the process should be restarted.
	RecoveryLevelProcessRestart RecoveryLevel = 1
	// RecoveryLevelWorkerFailover indicates the task should be reassigned to another worker.
	RecoveryLevelWorkerFailover RecoveryLevel = 2
	// RecoveryLevelRuntimeFailover indicates a compatible alternative runtime should be used.
	RecoveryLevelRuntimeFailover RecoveryLevel = 3
	// RecoveryLevelGracefulDegradation indicates partial results should be preserved.
	RecoveryLevelGracefulDegradation RecoveryLevel = 4
	// RecoveryLevelSafeFailure indicates the task should be stopped with a clear error.
	RecoveryLevelSafeFailure RecoveryLevel = 5
)

// DetermineRecoveryLevel returns the recommended recovery level for an error.
func DetermineRecoveryLevel(err *ClassifiedError) RecoveryLevel {
	// Security violations always fail closed
	if err.IsSecurityViolation() {
		return RecoveryLevelSafeFailure
	}

	switch err.Category {
	case ErrorCategoryRuntimeUnavailable:
		// Runtime won't appear spontaneously; fail safe
		return RecoveryLevelSafeFailure
	case ErrorCategoryRuntimeCrash:
		// Process restart may help
		return RecoveryLevelProcessRestart
	case ErrorCategoryWorkerUnavailable:
		// Try another worker
		return RecoveryLevelWorkerFailover
	case ErrorCategoryResourceExhausted:
		// Try another worker with more resources
		return RecoveryLevelWorkerFailover
	case ErrorCategoryTimeout:
		// Retry with same resources may help
		return RecoveryLevelProcessRestart
	case ErrorCategoryCancelled:
		// Cancellation is intentional
		return RecoveryLevelNone
	case ErrorCategoryInputInvalid:
		// Input won't become valid
		return RecoveryLevelSafeFailure
	case ErrorCategoryOutputInvalid:
		// Retry may produce valid output
		return RecoveryLevelProcessRestart
	case ErrorCategoryAssetIntegrityFailure:
		// Corrupted asset won't fix itself
		return RecoveryLevelSafeFailure
	case ErrorCategoryCapabilityMismatch:
		// Worker lacks capabilities; try another
		return RecoveryLevelWorkerFailover
	case ErrorCategoryInternalError:
		// Unknown error; fail safe
		return RecoveryLevelSafeFailure
	default:
		return RecoveryLevelSafeFailure
	}
}
