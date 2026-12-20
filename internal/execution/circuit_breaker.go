package execution

import (
	"fmt"
	"sync"
	"time"
)

// CircuitState represents the state of a circuit breaker.
type CircuitState int

const (
	// CircuitStateClosed means the circuit is closed and requests flow normally.
	CircuitStateClosed CircuitState = iota
	// CircuitStateOpen means the circuit is open and requests are rejected immediately.
	CircuitStateOpen
	// CircuitStateHalfOpen means the circuit is half-open and allows a limited probe.
	CircuitStateHalfOpen
)

// failureRecord tracks a single failure with its timestamp for windowed counting.
type failureRecord struct {
	timestamp time.Time
}

// CircuitBreaker implements a circuit breaker for runtime execution.
// It uses a time-windowed failure counter: only failures within the
// observationWindow count toward the threshold. Expired failures are
// evicted so they do not accumulate indefinitely.
type CircuitBreaker struct {
	mu                 sync.Mutex
	state              CircuitState
	failures           []failureRecord // sliding window of failure timestamps
	failureThreshold   int
	observationWindow  time.Duration
	cooldown           time.Duration
	lastStateChange    time.Time
	halfOpenProbes     int
	maxHalfOpenProbes  int
	successfulProbes   int
	requiredSuccessfulProbes int
	name               string
	now                func() time.Time // injectable clock for testing
}

// NewCircuitBreaker creates a new circuit breaker.
func NewCircuitBreaker(name string, failureThreshold int, observationWindow, cooldown time.Duration, maxHalfOpenProbes int) *CircuitBreaker {
	if failureThreshold <= 0 {
		failureThreshold = 1
	}
	if observationWindow <= 0 {
		observationWindow = time.Minute
	}
	if cooldown <= 0 {
		cooldown = 30 * time.Second
	}
	if maxHalfOpenProbes <= 0 {
		maxHalfOpenProbes = 1
	}

	return &CircuitBreaker{
		name:                         name,
		failureThreshold:             failureThreshold,
		observationWindow:            observationWindow,
		cooldown:                     cooldown,
		maxHalfOpenProbes:            maxHalfOpenProbes,
		requiredSuccessfulProbes:     1,
		state:                        CircuitStateClosed,
		lastStateChange:              time.Now(),
		failures:                     make([]failureRecord, 0),
		now:                          time.Now,
	}
}

// State returns the current circuit breaker state.
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// CanExecute returns true if the circuit breaker allows execution.
// In CLOSED state, execution is always allowed.
// In OPEN state, execution is rejected until cooldown elapses, then transitions to HALF_OPEN.
// In HALF_OPEN state, a limited number of probes are allowed.
func (cb *CircuitBreaker) CanExecute() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := cb.now()

	switch cb.state {
	case CircuitStateClosed:
		return true

	case CircuitStateOpen:
		// Check if cooldown has elapsed since last state change
		if now.Sub(cb.lastStateChange) >= cb.cooldown {
			// Transition to half-open
			cb.state = CircuitStateHalfOpen
			cb.lastStateChange = now
			cb.halfOpenProbes = 0
			cb.successfulProbes = 0
			// Evict old failures outside the observation window
			cb.evictExpiredFailuresLocked(now)
			return true
		}
		return false

	case CircuitStateHalfOpen:
		if cb.halfOpenProbes < cb.maxHalfOpenProbes {
			cb.halfOpenProbes++
			return true
		}
		return false

	default:
		return false
	}
}

// RecordSuccess records a successful execution.
// In CLOSED or HALF_OPEN, success transitions to CLOSED.
// In OPEN, success is recorded but state remains OPEN (only probes matter in HALF_OPEN).
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := cb.now()

	switch cb.state {
	case CircuitStateHalfOpen:
		cb.successfulProbes++
		// If enough successful probes, close the circuit
		if cb.successfulProbes >= cb.requiredSuccessfulProbes {
			cb.state = CircuitStateClosed
			cb.lastStateChange = now
			cb.halfOpenProbes = 0
			cb.successfulProbes = 0
			cb.failures = make([]failureRecord, 0) // Clear failure history on recovery
		}
	case CircuitStateClosed:
		// In closed state, successes don't change state but we can optionally
		// decay old failures. For simplicity, we keep the window as-is.
	case CircuitStateOpen:
		// Success while open doesn't change state; only HALF_OPEN probes can close.
	}
}

// RecordFailure records a failed execution.
// Only qualifying runtime failures count. Invalid input, cancellation,
// and security violations should NOT call this method.
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := cb.now()

	// Evict failures outside the observation window before counting
	cb.evictExpiredFailuresLocked(now)

	cb.failures = append(cb.failures, failureRecord{timestamp: now})

	switch cb.state {
	case CircuitStateHalfOpen:
		// Any failure during half-open puts us back to open
		cb.state = CircuitStateOpen
		cb.lastStateChange = now
		cb.halfOpenProbes = 0
		cb.successfulProbes = 0
	case CircuitStateClosed:
		// Check if threshold is reached within the observation window
		if len(cb.failures) >= cb.failureThreshold {
			cb.state = CircuitStateOpen
			cb.lastStateChange = now
		}
	case CircuitStateOpen:
		// Already open; update last state change time to extend cooldown
		cb.lastStateChange = now
	}
}

// evictExpiredFailuresLocked removes failure records older than the observation window.
// Must be called with the mutex held.
func (cb *CircuitBreaker) evictExpiredFailuresLocked(now time.Time) {
	cutoff := now.Add(-cb.observationWindow)
	valid := make([]failureRecord, 0, len(cb.failures))
	for _, f := range cb.failures {
		if f.timestamp.After(cutoff) {
			valid = append(valid, f)
		}
	}
	cb.failures = valid
}

// FailureCount returns the number of failures within the current observation window.
func (cb *CircuitBreaker) FailureCount() int {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	now := cb.now()
	cb.evictExpiredFailuresLocked(now)
	return len(cb.failures)
}

// CooldownRemaining returns the remaining cooldown time when the circuit is OPEN.
// Returns 0 if the circuit is not OPEN or cooldown has already elapsed.
func (cb *CircuitBreaker) CooldownRemaining() time.Duration {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state != CircuitStateOpen {
		return 0
	}
	now := cb.now()
	remaining := cb.cooldown - now.Sub(cb.lastStateChange)
	if remaining < 0 {
		return 0
	}
	return remaining
}

// FailureThreshold returns the configured failure threshold.
func (cb *CircuitBreaker) FailureThreshold() int {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.failureThreshold
}

// ObservationWindow returns the configured observation window.
func (cb *CircuitBreaker) ObservationWindow() time.Duration {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.observationWindow
}

// Cooldown returns the configured cooldown duration.
func (cb *CircuitBreaker) Cooldown() time.Duration {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.cooldown
}

// SetClock allows injecting a deterministic clock for testing.
func (cb *CircuitBreaker) SetClock(now func() time.Time) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.now = now
}

// String returns a string representation of the circuit breaker state.
func (cb *CircuitBreaker) String() string {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return fmt.Sprintf("CircuitBreaker{%s: state=%s, failures=%d/%d, cooldown_remaining=%v}",
		cb.name, cb.state, len(cb.failures), cb.failureThreshold, cb.CooldownRemaining())
}

// String returns a string representation of a CircuitState.
func (s CircuitState) String() string {
	switch s {
	case CircuitStateClosed:
		return "closed"
	case CircuitStateOpen:
		return "open"
	case CircuitStateHalfOpen:
		return "half-open"
	default:
		return fmt.Sprintf("unknown(%d)", int(s))
	}
}

// CircuitBreakerRegistry manages circuit breakers for multiple runtimes.
type CircuitBreakerRegistry struct {
	mu       sync.RWMutex
	breakers map[string]*CircuitBreaker
}

// NewCircuitBreakerRegistry creates a new circuit breaker registry.
func NewCircuitBreakerRegistry() *CircuitBreakerRegistry {
	return &CircuitBreakerRegistry{
		breakers: make(map[string]*CircuitBreaker),
	}
}

// GetOrCreate gets an existing circuit breaker or creates a new one.
func (r *CircuitBreakerRegistry) GetOrCreate(name string, failureThreshold int, observationWindow, cooldown time.Duration, maxHalfOpenProbes int) *CircuitBreaker {
	r.mu.Lock()
	defer r.mu.Unlock()

	if cb, ok := r.breakers[name]; ok {
		return cb
	}

	cb := NewCircuitBreaker(name, failureThreshold, observationWindow, cooldown, maxHalfOpenProbes)
	r.breakers[name] = cb
	return cb
}

// Get returns an existing circuit breaker or nil if it doesn't exist.
func (r *CircuitBreakerRegistry) Get(name string) *CircuitBreaker {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.breakers[name]
}

// All returns all circuit breakers.
func (r *CircuitBreakerRegistry) All() map[string]*CircuitBreaker {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]*CircuitBreaker, len(r.breakers))
	for k, v := range r.breakers {
		result[k] = v
	}
	return result
}

// CircuitBreakerInfo returns serializable information about a circuit breaker.
type CircuitBreakerInfo struct {
	Name                string        `json:"name"`
	State               string        `json:"state"`
	FailureCount        int           `json:"failure_count"`
	FailureThreshold    int           `json:"failure_threshold"`
	ObservationWindow   string        `json:"observation_window"`
	Cooldown            string        `json:"cooldown"`
	CooldownRemaining   string        `json:"cooldown_remaining"`
	LastStateChange     string        `json:"last_state_change"`
	HalfOpenProbes      int           `json:"half_open_probes"`
	MaxHalfOpenProbes   int           `json:"max_half_open_probes"`
}

// GetInfo returns serializable information about this circuit breaker.
func (cb *CircuitBreaker) GetInfo() CircuitBreakerInfo {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	now := cb.now()
	cb.evictExpiredFailuresLocked(now)

	// Calculate cooldown remaining inline to avoid re-locking
	cooldownRemaining := time.Duration(0)
	if cb.state == CircuitStateOpen {
		remaining := cb.cooldown - now.Sub(cb.lastStateChange)
		if remaining > 0 {
			cooldownRemaining = remaining
		}
	}

	return CircuitBreakerInfo{
		Name:               cb.name,
		State:              cb.state.String(),
		FailureCount:       len(cb.failures),
		FailureThreshold:   cb.failureThreshold,
		ObservationWindow:  cb.observationWindow.String(),
		Cooldown:           cb.cooldown.String(),
		CooldownRemaining:  cooldownRemaining.String(),
		LastStateChange:    cb.lastStateChange.Format(time.RFC3339),
		HalfOpenProbes:     cb.halfOpenProbes,
		MaxHalfOpenProbes:  cb.maxHalfOpenProbes,
	}
}

// GetAllInfos returns serializable information about all circuit breakers.
func (r *CircuitBreakerRegistry) GetAllInfos() map[string]CircuitBreakerInfo {
	r.mu.RLock()
	breakers := make(map[string]*CircuitBreaker, len(r.breakers))
	for k, v := range r.breakers {
		breakers[k] = v
	}
	r.mu.RUnlock()

	result := make(map[string]CircuitBreakerInfo, len(breakers))
	for k, cb := range breakers {
		result[k] = cb.GetInfo()
	}
	return result
}
