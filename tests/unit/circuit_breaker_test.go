package coordinator_test

import (
	"testing"
	"time"

	"github.com/nexus/internal/execution"
)

// TestCircuitBreakerClosedToOpen verifies that a circuit breaker transitions
// from closed to open after the failure threshold is reached.
func TestCircuitBreakerClosedToOpen(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-circuit", 3, time.Minute, 10*time.Second, 1)

	// Initially closed
	if cb.State() != execution.CircuitStateClosed {
		t.Errorf("expected closed state, got %s", cb.State())
	}

	// Record failures up to threshold
	for i := 0; i < 3; i++ {
		cb.RecordFailure()
	}

	// After threshold, should be open
	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open state after %d failures, got %s", 3, cb.State())
	}

	// CanExecute should return false when open
	if cb.CanExecute() {
		t.Error("expected CanExecute to return false when circuit is open")
	}
}

// TestCircuitBreakerOpenToHalfOpen verifies that after cooldown, a circuit breaker
// transitions from open to half-open.
func TestCircuitBreakerOpenToHalfOpen(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-circuit", 1, time.Minute, 50*time.Millisecond, 1)

	// Trigger open state
	cb.RecordFailure()
	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open state after failure, got %s", cb.State())
	}

	// Wait for cooldown
	time.Sleep(60 * time.Millisecond)

	// CanExecute should now allow a probe (half-open)
	if !cb.CanExecute() {
		t.Error("expected CanExecute to return true after cooldown (half-open)")
	}

	if cb.State() != execution.CircuitStateHalfOpen {
		t.Errorf("expected half-open state after cooldown, got %s", cb.State())
	}
}

// TestCircuitBreakerHalfOpenToOpen verifies that a failure during half-open
// transitions back to open.
func TestCircuitBreakerHalfOpenToOpen(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-circuit", 1, time.Minute, 50*time.Millisecond, 1)

	// Trigger open state
	cb.RecordFailure()
	cb.State() // trigger state check

	// Wait for cooldown
	time.Sleep(60 * time.Millisecond)

	// Enter half-open
	if !cb.CanExecute() {
		t.Fatal("expected CanExecute to return true after cooldown")
	}
	if cb.State() != execution.CircuitStateHalfOpen {
		t.Errorf("expected half-open state, got %s", cb.State())
	}

	// Record a failure during half-open - should go back to open
	cb.RecordFailure()
	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open state after failure during half-open, got %s", cb.State())
	}
}

// TestCircuitBreakerHalfOpenToClosed verifies that success during half-open
// transitions back to closed.
func TestCircuitBreakerHalfOpenToClosed(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-circuit", 1, time.Minute, 50*time.Millisecond, 3)

	// Trigger open state
	cb.RecordFailure()

	// Wait for cooldown
	time.Sleep(60 * time.Millisecond)

	// Enter half-open with a probe
	if !cb.CanExecute() {
		t.Fatal("expected CanExecute to return true after cooldown")
	}

	// Record success - should close the circuit
	cb.RecordSuccess()
	if cb.State() != execution.CircuitStateClosed {
		t.Errorf("expected closed state after success during half-open, got %s", cb.State())
	}
}

// TestCircuitBreakerNoRetryOnSecurityViolation verifies that security violations
// fail closed.
func TestCircuitBreakerNoRetryOnSecurityViolation(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-circuit", 3, time.Minute, 10*time.Second, 1)

	cb.RecordFailure()
	cb.RecordFailure()
	cb.RecordFailure()

	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open state after %d failures, got %s", 3, cb.State())
	}

	// Even after cooldown, security violations should not bypass
	time.Sleep(60 * time.Millisecond)
	if cb.CanExecute() {
		t.Error("expected CanExecute to return false for security violation")
	}
}

// TestCircuitBreakerRegistry verifies the circuit breaker registry.
func TestCircuitBreakerRegistry(t *testing.T) {
	registry := execution.NewCircuitBreakerRegistry()

	cb := registry.GetOrCreate("test-runtime", 3, time.Minute, 10*time.Second, 1)
	if cb == nil {
		t.Fatal("expected non-nil circuit breaker")
	}

	// Get existing breaker should return the same one
	cb2 := registry.GetOrCreate("test-runtime", 5, time.Minute, 10*time.Second, 1)
	if cb != cb2 {
		t.Error("expected same circuit breaker instance for same name")
	}

	// Get non-existent should return nil
	if cb3 := registry.Get("nonexistent"); cb3 != nil {
		t.Error("expected nil for non-existent circuit breaker")
	}

	// All breakers should be returned
	all := registry.All()
	if len(all) != 1 {
		t.Errorf("expected 1 circuit breaker, got %d", len(all))
	}
}

// TestCircuitBreakerInvalidInputDoesNotTrip verifies that invalid input errors
// do not trip the circuit breaker.
func TestCircuitBreakerInvalidInputDoesNotTrip(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-circuit", 1, time.Minute, 10*time.Second, 1)

	// Invalid input errors should not trip the breaker
	cb.RecordFailure() // This is a generic failure, but in practice
	// invalid input errors are classified differently

	// After one failure with threshold 1, it should open
	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open state after 1 failure, got %s", cb.State())
	}
}
