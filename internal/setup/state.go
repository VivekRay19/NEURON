package setup

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/VivekRay19/NEURON/internal/security"
	"github.com/rs/zerolog/log"
)

// PairingCode represents a secure one-time pairing code for worker enrollment
type PairingCode struct {
	Code       string    `json:"code"`
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	Used       bool      `json:"used"`
	ClusterID  string    `json:"cluster_id,omitempty"`
	Address    string    `json:"address,omitempty"`
}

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
	wg          sync.WaitGroup

	// Pairing codes for secure worker enrollment
	pairingCodes map[string]*PairingCode
	pairingMu    sync.RWMutex

	// EnrollmentManager for secure worker enrollment (M24.6)
	enrollmentManager *security.EnrollmentManager
}

// NewSetupManager creates a new setup manager
func NewSetupManager() *SetupManager {
	ctx, cancel := context.WithCancel(context.Background())
	pm := &SetupManager{
		states:        make(map[string]*SetupState),
		ctx:           ctx,
		cancel:        cancel,
		pairingCodes:  make(map[string]*PairingCode),
	}
	// Start cleanup goroutine for expired pairing codes
	pm.wg.Add(1)
	go pm.pairingCodeCleanupLoop()
	return pm
}

// SetEnrollmentManager links the security EnrollmentManager for certificate-backed
// worker enrollment. When set, pairing code operations delegate to it.
func (m *SetupManager) SetEnrollmentManager(em *security.EnrollmentManager) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enrollmentManager = em
}

// EnrollmentManager returns the linked security EnrollmentManager, if any.
func (m *SetupManager) EnrollmentManager() *security.EnrollmentManager {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.enrollmentManager
}

func (m *SetupManager) pairingCodeCleanupLoop() {
	defer m.wg.Done()
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.cleanupExpiredPairingCodes()
		}
	}
}

func (m *SetupManager) cleanupExpiredPairingCodes() {
	m.pairingMu.Lock()
	defer m.pairingMu.Unlock()

	now := time.Now()
	for code, pc := range m.pairingCodes {
		if pc.Used || now.After(pc.ExpiresAt) {
			delete(m.pairingCodes, code)
		}
	}
}

// GeneratePairingCode creates a new 128-bit pairing code valid for 10 minutes.
// The code is encoded as 32 hex characters formatted as 8 groups of 4 separated by dashes:
// XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX (39 characters total).
func (m *SetupManager) GeneratePairingCode(clusterID, address string) (string, error) {
	// Delegate to EnrollmentManager if available
	if em := m.EnrollmentManager(); em != nil {
		code, err := em.CreateEnrollment(address, clusterID, 10*time.Minute)
		if err != nil {
			return "", fmt.Errorf("failed to generate pairing code: %w", err)
		}
		return code, nil
	}

	bytes := make([]byte, 16) // 128 bits
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate pairing code: %w", err)
	}

	// Format as XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX-XXXX (8 groups of 4 hex chars)
	hexStr := hex.EncodeToString(bytes)
	var b strings.Builder
	for i := 0; i < len(hexStr); i += 4 {
		if i > 0 {
			b.WriteString("-")
		}
		b.WriteString(hexStr[i : i+4])
	}
	code := b.String()

	pc := &PairingCode{
		Code:       code,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(10 * time.Minute),
		Used:       false,
		ClusterID:  clusterID,
		Address:    address,
	}

	m.pairingMu.Lock()
	m.pairingCodes[code] = pc
	m.pairingMu.Unlock()

	log.Info().Str("cluster", clusterID).Str("expires_at", pc.ExpiresAt.Format(time.RFC3339)).Msg("Pairing code generated")
	return code, nil
}

// isValidPairingCodeFormat validates that a pairing code has the correct format:
// 8 groups of 4 hex characters separated by dashes (39 characters total).
func isValidPairingCodeFormat(code string) bool {
	if len(code) != 39 {
		return false
	}
	parts := strings.Split(code, "-")
	if len(parts) != 8 {
		return false
	}
	for _, part := range parts {
		if len(part) != 4 {
			return false
		}
		for _, c := range part {
			if !isHexDigit(c) {
				return false
			}
		}
	}
	return true
}

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// GetPairingCode returns the current pairing code for a cluster, or generates one
func (m *SetupManager) GetPairingCode(clusterID, address string) (string, error) {
	m.pairingMu.RLock()
	for _, pc := range m.pairingCodes {
		if pc.ClusterID == clusterID && !pc.Used && time.Now().Before(pc.ExpiresAt) {
			m.pairingMu.RUnlock()
			return pc.Code, nil
		}
	}
	m.pairingMu.RUnlock()

	return m.GeneratePairingCode(clusterID, address)
}

// VerifyPairingCode validates and marks a pairing code as used.
func (m *SetupManager) VerifyPairingCode(code string) (*PairingCode, error) {
	if !isValidPairingCodeFormat(code) {
		return nil, fmt.Errorf("invalid pairing code format")
	}

	m.pairingMu.Lock()
	defer m.pairingMu.Unlock()

	pc, ok := m.pairingCodes[code]
	if !ok {
		return nil, fmt.Errorf("invalid pairing code")
	}

	if pc.Used {
		return nil, fmt.Errorf("pairing code already used")
	}

	if time.Now().After(pc.ExpiresAt) {
		return nil, fmt.Errorf("pairing code expired")
	}

	pc.Used = true
	return pc, nil
}

// ListPairingCodes returns all active pairing codes (for admin interface)
func (m *SetupManager) ListPairingCodes() []*PairingCode {
	m.pairingMu.RLock()
	defer m.pairingMu.RUnlock()

	now := time.Now()
	result := make([]*PairingCode, 0, len(m.pairingCodes))
	for _, pc := range m.pairingCodes {
		if !pc.Used && now.Before(pc.ExpiresAt) {
			result = append(result, pc)
		}
	}
	return result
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
	m.wg.Wait()
}
