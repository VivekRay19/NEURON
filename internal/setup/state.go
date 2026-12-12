package setup

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// SetupState represents the state of a setup wizard
type SetupState struct {
	mu          sync.RWMutex
	Role        string            `json:"role"` // "coordinator" or "worker"
	Step        int               `json:"step"`
	Status      string            `json:"status"` // "pending", "running", "success", "error"
	Message     string            `json:"message"`
	Data        map[string]string `json:"data"`
	Error       string            `json:"error,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	CompletedAt *time.Time        `json:"completed_at,omitempty"`
}

// SetupManager manages setup wizard state
type SetupManager struct {
	mu          sync.RWMutex
	states      map[string]*SetupState
	ctx         context.Context
	cancel      context.CancelFunc
	procManager ProcessManagerInterface
}

// NewSetupManager creates a new setup manager
func NewSetupManager() *SetupManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &SetupManager{
		states: make(map[string]*SetupState),
		ctx:    ctx,
		cancel: cancel,
	}
}

// SetProcessManager sets the process manager for the setup manager
func (m *SetupManager) SetProcessManager(pm ProcessManagerInterface) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.procManager = pm
}

// CreateState creates a new setup state
func (m *SetupManager) CreateState(role string) *SetupState {
	m.mu.Lock()
	defer m.mu.Unlock()

	state := &SetupState{
		Role:      role,
		Step:      1,
		Status:    "pending",
		Message:   "Setup initialized",
		Data:      make(map[string]string),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	key := m.stateKey(role)
	m.states[key] = state
	log.Info().Str("role", role).Msg("Setup state created")
	return state
}

// GetState retrieves a setup state
func (m *SetupManager) GetState(role string) (*SetupState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := m.stateKey(role)
	state, ok := m.states[key]
	return state, ok
}

// UpdateStep updates the current step
func (m *SetupManager) UpdateStep(role string, step int, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := m.stateKey(role)
	state, ok := m.states[key]
	if !ok {
		return
	}

	state.Step = step
	state.Message = message
	state.UpdatedAt = time.Now()
}

// UpdateStatus updates the setup status
func (m *SetupManager) UpdateStatus(role string, status, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := m.stateKey(role)
	state, ok := m.states[key]
	if !ok {
		return
	}

	state.Status = status
	state.Message = message
	state.UpdatedAt = time.Now()

	if status == "success" || status == "error" {
		now := time.Now()
		state.CompletedAt = &now
	}
}

// SetError sets an error on the setup state
func (m *SetupManager) SetError(role string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := m.stateKey(role)
	state, ok := m.states[key]
	if !ok {
		return
	}

	state.Status = "error"
	state.Error = err.Error()
	state.Message = "Setup failed: " + err.Error()
	state.UpdatedAt = time.Now()
	now := time.Now()
	state.CompletedAt = &now
}

// SetData sets a data value
func (m *SetupManager) SetData(role, key, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	stateKey := m.stateKey(role)
	state, ok := m.states[stateKey]
	if !ok {
		return
	}

	state.Data[key] = value
	state.UpdatedAt = time.Now()
}

// GetData gets a data value
func (m *SetupManager) GetData(role, key string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stateKey := m.stateKey(role)
	state, ok := m.states[stateKey]
	if !ok {
		return "", false
	}

	value, ok := state.Data[key]
	return value, ok
}

// ToJSON serializes the state to JSON
func (s *SetupState) ToJSON() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return json.Marshal(s)
}

// stateKey generates the state key for a role
func (m *SetupManager) stateKey(role string) string {
	return "setup:" + role
}

// Shutdown shuts down the setup manager
func (m *SetupManager) Shutdown() {
	m.cancel()
}
