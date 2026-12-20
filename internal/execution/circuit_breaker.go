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

// CircuitBreaker implements a circuit breaker for runtime execution.
type CircuitBreaker struct {
	mu            sync.Mutex
	state         CircuitState
	failureCount  int
	failureThreshold int
	observationWindow time.Duration
	cooldown      time.Duration
	lastFailureTime time.Time
	halfOpenProbes  int
	maxHalfOpenProbes int
	name          string
}

// NewCircuitBreaker creates a new circuit breaker.
func NewCircuitBreaker(name string, failureThreshold int, observationWindow, cooldown time.Duration, maxHalfOpenProbes int) *CircuitBreaker {
	return &CircuitBreaker{
		name:                name,
		failureThreshold:    failureThreshold,
		observationWindow:   observationWindow,
		cooldown:            cooldown,
		maxHalfOpenProbes:   maxHalfOpenProbes,
		state:               CircuitStateClosed,
	}
}

// State returns the current circuit breaker state.
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// CanExecute returns true if the circuit breaker allows execution.
func (cb *CircuitBreaker) CanExecute() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitStateClosed:
		return true
	case CircuitStateOpen:
		// Check if cooldown has elapsed
		if time.Since(cb.lastFailureTime) >= cb.cooldown {
			// Transition to half-open
			cb.state = CircuitStateHalfOpen
			cb.halfOpenProbes = 0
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
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = CircuitStateClosed
	cb.failureCount = 0
	cb.halfOpenProbes = 0
}

// RecordFailure records a failed execution.
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailureTime = time.Now()

	if cb.state == CircuitStateHalfOpen {
		// Any failure during half-open puts us back to open
		cb.state = CircuitStateOpen
		cb.halfOpenProbes = 0
		return
	}

	if cb.failureCount >= cb.failureThreshold {
		cb.state = CircuitStateOpen
	}
}

// String returns a string representation of the circuit breaker state.
func (cb *CircuitBreaker) String() string {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return fmt.Sprintf("CircuitBreaker{%s: state=%s, failures=%d/%d}", cb.name, cb.state, cb.failureCount, cb.failureThreshold)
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
