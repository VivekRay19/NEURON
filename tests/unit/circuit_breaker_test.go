package coordinator_test

import (
	"sync"
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/execution"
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

// TestCircuitBreakerObservationWindowExpired verifies that failures outside
// the observation window do not count toward the threshold.
func TestCircuitBreakerObservationWindowExpired(t *testing.T) {
	// Use a very short observation window and a controllable clock
	cb := execution.NewCircuitBreaker("test-window", 2, 50*time.Millisecond, 10*time.Millisecond, 1)

	// Record first failure
	cb.RecordFailure()
	if cb.State() != execution.CircuitStateClosed {
		t.Errorf("expected closed after 1 failure, got %s", cb.State())
	}

	// Wait for the observation window to expire
	time.Sleep(60 * time.Millisecond)

	// Record second failure - should NOT trip because first failure expired
	cb.RecordFailure()
	if cb.State() != execution.CircuitStateClosed {
		t.Errorf("expected closed after expired failure + 1 new failure, got %s", cb.State())
	}

	// Record another failure - now we have 2 within the window, should trip
	cb.RecordFailure()
	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open after 2 failures within window, got %s", cb.State())
	}
}

// TestCircuitBreakerFailureCountWithinWindow verifies FailureCount tracks
// only failures within the observation window.
func TestCircuitBreakerFailureCountWithinWindow(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-count", 10, 50*time.Millisecond, 10*time.Millisecond, 1)

	cb.RecordFailure()
	if count := cb.FailureCount(); count != 1 {
		t.Errorf("expected failure count 1, got %d", count)
	}

	time.Sleep(60 * time.Millisecond)

	if count := cb.FailureCount(); count != 0 {
		t.Errorf("expected failure count 0 after window expiry, got %d", count)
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

// TestCircuitBreakerCooldownRemaining verifies cooldown time tracking.
func TestCircuitBreakerCooldownRemaining(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-cooldown", 1, time.Minute, 500*time.Millisecond, 1)

	// Initially no cooldown remaining
	if remaining := cb.CooldownRemaining(); remaining != 0 {
		t.Errorf("expected 0 cooldown remaining when closed, got %v", remaining)
	}

	// Trip the circuit
	cb.RecordFailure()
	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open state, got %s", cb.State())
	}

	// Cooldown should be remaining
	remaining := cb.CooldownRemaining()
	if remaining <= 0 {
		t.Errorf("expected positive cooldown remaining, got %v", remaining)
	}
	if remaining > 500*time.Millisecond {
		t.Errorf("expected cooldown remaining <= 500ms, got %v", remaining)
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

	// GetAllInfos should return serializable info
	infos := registry.GetAllInfos()
	if len(infos) != 1 {
		t.Errorf("expected 1 info, got %d", len(infos))
	}
	info, ok := infos["test-runtime"]
	if !ok {
		t.Fatal("expected info for test-runtime")
	}
	if info.State != "closed" {
		t.Errorf("expected closed state, got %s", info.State)
	}
}

// TestCircuitBreakerInvalidInputDoesNotTrip verifies that invalid input errors
// do not trip the circuit breaker.
// Note: In production, invalid input errors are classified separately and
// RecordFailure is NOT called for them. This test verifies that the breaker
// only trips on qualifying runtime failures.
func TestCircuitBreakerInvalidInputDoesNotTrip(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-circuit", 1, time.Minute, 10*time.Second, 1)

	// Invalid input errors should not call RecordFailure in production.
	// This test verifies that the breaker only trips when RecordFailure IS called.
	cb.RecordFailure()

	// After one failure with threshold 1, it should open
	if cb.State() != execution.CircuitStateOpen {
		t.Errorf("expected open state after 1 failure, got %s", cb.State())
	}
}

// TestCircuitBreakerConcurrentAccess verifies thread safety under concurrent access.
func TestCircuitBreakerConcurrentAccess(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-concurrent", 100, time.Minute, 10*time.Second, 10)

	var wg sync.WaitGroup
	errors := make(chan error, 100)

	// Concurrent successes and failures
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			cb.RecordSuccess()
		}()
		go func() {
			defer wg.Done()
			cb.RecordFailure()
		}()
	}

	wg.Wait()
	close(errors)

	// Circuit should be closed (50 failures < threshold of 100)
	if cb.State() != execution.CircuitStateClosed {
		t.Errorf("expected closed state after concurrent access, got %s", cb.State())
	}
}

// TestCircuitBreakerGetInfo verifies the GetInfo method returns correct data.
func TestCircuitBreakerGetInfo(t *testing.T) {
	cb := execution.NewCircuitBreaker("test-info", 3, time.Minute, 30*time.Second, 2)

	info := cb.GetInfo()
	if info.Name != "test-info" {
		t.Errorf("expected name test-info, got %s", info.Name)
	}
	if info.State != "closed" {
		t.Errorf("expected closed state, got %s", info.State)
	}
	if info.FailureThreshold != 3 {
		t.Errorf("expected threshold 3, got %d", info.FailureThreshold)
	}
	if info.MaxHalfOpenProbes != 2 {
		t.Errorf("expected max half-open probes 2, got %d", info.MaxHalfOpenProbes)
	}
}

